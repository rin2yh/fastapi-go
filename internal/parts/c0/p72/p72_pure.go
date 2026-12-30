//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p71"
	"unsafe"
)

func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, eB, b, bA, bB, r, bC, aQ, aR, bD, aS, bE, aT, bF, bG, bH int32
	var eC, bI, eD, bJ, bK, aU, aV, eE, aW, aX, C, D, eF, eG, eH, eI int32
	var bL, aY, bM, aZ, bN, a0, bO, ar, eJ, eK, eL, eM, bP, i, c, eN int32
	var bQ, eO, eP, d, j, as, bR, eQ, a1, eR, aa, bS, bT, eS, eT, eU int32
	var bU, s, bV, bW, bX, bY, bZ, eV, a2, eW, ab, b0, b1, eX, eY, eZ int32
	var b2, t, b3, b4, b5, b6, b7, e0, a3, e1, ac, b8, b9, e2, e3, e4 int32
	var ca, u, cb, cc, cd, ce, cf, e5, a4, e6, ad, cg, ch, e7, e8, e9 int32
	var ci, v, cj, ck, cl, cm, cn, co, ae, fa, fb, cp, cq, cr, cs, ct int32
	var fc, a5, fd, af, cu, cv, fe, ff, fg, cw, h, cx, cy, cz, cA, fh int32
	var fi, fj, fk, E, cB, cC, fl, cD, fm, cE, fn, fo, n, a6, fp, fq int32
	var F, cF, cG, cH, cI, cJ, cK, cL, a7, fr, fs, G, at, cM, cN, au int32
	var H, ft, fu, f, fv, cO, fw, cP, fx, fy, w, fz, fA, k, cQ, cR int32
	var cS, fB, cT, fC, cU, fD, fE, o, fF, cV, fG, cW, fH, fI, x, cX int32
	var I, cY, cZ, c0, c1, c2, c3, fJ, fK, ag, c4, c5, fL, fM, a8, a9 int32
	var c6, c7, c8, c9, ba, da, db, ah, dc, dd, de, df, dg, dh, di, av int32
	var fN, fO, dj, dk, fP, dl, fQ, dm, fR, fS, p, bb, fT, fU, J, dn int32
	var do, aw, dp, dq, dr, ds, dt, bc, fV, fW, K, ax, du, dv, ay, L int32
	var fX, fY, g, fZ, dw, f0, dx, f1, f2, y, f3, f4, l, dy, dz, f5 int32
	var dA, f6, dB, f7, f8, q, f9, dC, ga, dD, gb, gc, z, dE, N, dF int32
	var dG, dH, dI, dJ, gd, ge, ai, dK, dL, gf, gg, bd, be, dM, dN, dO int32
	var dP, bf, dQ, dR, aj, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, bg, bh, bi, bj, bk, d6, d7, d8, ak, A, B, d9, bl int32
	var bm, O, P, Q, R, ea, az, aA, aB, aC, aD, aE, eb, aF, aG, ec int32
	var al, am, an, ao, aH, bn, bo, bp, bq, br, bs, bt, ed, ee, ef, eg int32
	var eh, bu, bv, bw, bx, by, bz, ei, S, T, U, V, W, X, Y, Z int32
	var ej, e, aI, ek, el, aJ, em, en, aK, eo, ep, eq, er, ap, aL, gh int32
	var gi, gj, aM, es, et, aN, eu, ev, aO, ew, ex, ey, ez, eA, aq int32
	var gk, gl int64
	_, _ = eL, gj
	aP = 0
	eB = m.G0
	b = eB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bA = 3
	if bA < l2 {
		goto al
	}
	bB = bA
am:
	r = m.Env.PyTuple_FromArray(m, l1+12, bB+-3)
	a = m.M
	if r == 0 {
		aq = aP
		goto f
	}
	bC = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	if l3 == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto z
	}
	if aQ == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
an:
	bG = 3
	if l2 < bG {
		goto at
	}
	bH = bG
au:
	eC = m.G1
	bI = 0
	eD = Fn529(m, l3, l1+l2<<2, b+80, 0, b+64, bH, aQ, eC+66911, bI)
	a = m.M
	if eD < bI {
		goto z
	}
	if 2 < l2 {
		goto g
	}
	bJ = 3
	bK = l2 & bJ
	if bK == bJ {
		aX = l2
		goto av
	}
	aU = b + 64 + l2<<2
	aV = 0
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eE == 0 {
		goto ax
	}
	aW = aV + 1
	if bK^aW != 3 {
		aU = aU + 4
		aV = aW
		goto aw
	}
	aX = l2 + aW
av:
	if uint32(l2) < 3 {
		goto g
	}
	C = aX
	D = b + 64 + aX<<2
ay:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if eF == 0 {
		ap = C
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eG != 0 {
		goto az
	}
	ap = C + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 24710
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aL+98279, b+32)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aM == 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto i
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto m
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto n
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= ey {
		goto A
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez
	if ez != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	eA = m.G1
	Fn393(m, eA+66682, 284, eA+1936)
	a = m.M
	aq = aP
f:
	m.G0 = b + 96
	return aq
al:
	bB = l2
	goto am
aA:
	ap = C + 2
	goto h
aB:
	ap = C + 3
	goto h
ax:
	ap = l2 + aV
	goto h
g:
	eM = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[2])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bQ == 0 {
		goto aC
	}
	eO = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	d = eO
aD:
	j = 285
	as = 0
	if d == as {
		A = as
		B = j
		goto b
	}
	bR = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	eR = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a1, eR)
	a = m.M
	if aa == 0 {
		goto aE
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
B:
	bV = 0
	bW = Fn397(m, d, s)
	a = m.M
	if bW < bV {
		al = s
		am = d
		an = bV
		ao = j
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if bW != 0 {
		goto o
	}
	bZ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	eW = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eV, a2, eW)
	a = m.M
	if ab == 0 {
		goto aF
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		t = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0 + 1
	t = ab
D:
	b3 = 0
	b4 = Fn397(m, d, t)
	a = m.M
	if b4 < b3 {
		al = t
		am = d
		an = b3
		ao = j
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if b4 != 0 {
		goto o
	}
	b7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[6])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a3, e1)
	a = m.M
	if ac == 0 {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		u = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	u = ac
F:
	cb = 0
	cc = Fn397(m, d, u)
	a = m.M
	if cc < cb {
		al = u
		am = d
		an = cb
		ao = j
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if cc != 0 {
		goto o
	}
	cf = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a4, e6)
	a = m.M
	if ad == 0 {
		goto aH
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		v = ad
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg + 1
	v = ad
H:
	cj = 0
	ck = Fn397(m, d, v)
	a = m.M
	if ck < cj {
		al = v
		am = d
		an = cj
		ao = j
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto J
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if ck != 0 {
		goto j
	}
	ae = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[8])))
	cp = Fn551(m, i, fb, ae)
	a = m.M
	if ae <= cp {
		goto aI
	}
	cq = 0
	O = ae
	P = 288
	Q = cq
	R = cq
d:
	ea = 0
	az = O
	aA = ea
	aB = P
	aC = ea
	aD = Q
	aE = R
p:
	eb = 0
	S = eb
	T = eb
	U = az
	V = aA
	W = aB
	X = aC
	Y = aD
	Z = aE
e:
	Fn373(m, T)
	a = m.M
	Fn373(m, S)
	a = m.M
	Fn373(m, V)
	a = m.M
	Fn373(m, X)
	a = m.M
	Fn373(m, Z)
	a = m.M
	Fn373(m, Y)
	a = m.M
	Fn373(m, U)
	a = m.M
	ej = m.G1
	Fn393(m, ej+66682, W, ej+1936)
	a = m.M
	e = 0
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aI == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= eq {
		aq = e
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		aq = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aq = e
	goto f
y:
	if l2 < 3 {
		goto aJ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bM + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bO + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	goto g
at:
	bH = l2
	goto au
az:
	eH = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eH == 0 {
		goto aA
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if eI == 0 {
		goto aB
	}
	bL = C + 4
	if bL != 3 {
		C = bL
		D = D + 16
		goto ay
	}
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 24710
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ar+98279, b)
	a = m.M
	goto i
aC:
	eP = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	d = eP
	goto aD
t:
	ei = 0
	S = ei
	T = bu
	U = bv
	V = ei
	W = bw
	X = bx
	Y = by
	Z = bz
	goto e
K:
	bu = ed
	bv = ee
	bw = ef
	bx = 0
	by = eg
	bz = eh
	goto t
u:
	ed = bq
	ee = br
	ef = bs
	eg = bt
	eh = 0
	goto K
v:
	bq = bn
	br = bo
	bs = bp
	bt = 0
	goto u
c:
	aH = 0
	S = al
	T = am
	U = an
	V = aH
	W = ao
	X = aH
	Y = aH
	Z = aH
	goto e
k:
	ec = 0
	bq = aF
	br = ec
	bs = aG
	bt = ec
	goto u
l:
	aF = d
	aG = 286
	goto k
w:
	bm = 0
	O = bm
	P = bl
	Q = bm
	R = bm
	goto d
L:
	bl = 287
	goto w
b:
	d9 = 0
	O = A
	P = B
	Q = d9
	R = d9
	goto d
aE:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aN
	}
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bT, eT)
	a = m.M
	if eU == 0 {
		bn = d
		bo = as
		bp = j
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bU = Fn415(m, a1)
	a = m.M
	if bU == 0 {
		bn = d
		bo = as
		bp = j
		goto v
	}
	s = bU
	goto B
aI:
	if cp == 0 {
		goto aO
	}
	fl = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[2])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cE == 0 {
		goto aP
	}
	fn = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	n = fn
aQ:
	a6 = 289
	if n == 0 {
		A = ae
		B = a6
		goto b
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[9])))
	F = Fn387(m, fq)
	a = m.M
	if F == 0 {
		d6 = n
		d7 = ae
		d8 = a6
		goto M
	}
	cF = 0
	cG = Fn397(m, n, F)
	a = m.M
	if cG < cF {
		al = n
		am = F
		an = cF
		ao = a6
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto N
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto O
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if cG == 0 {
		goto aR
	}
	cL = 290
	a7 = 0
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[10])))
	G = Fn387(m, fs)
	a = m.M
	if G == a7 {
		A = a7
		B = cL
		goto b
	}
	at = Fn541(m, G, i)
	a = m.M
	if at == 0 {
		bn = G
		bo = a7
		bp = cL
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		e = at
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = at
	goto a
j:
	ct = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
	fd = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a5, fd)
	a = m.M
	if af == 0 {
		goto aS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		h = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cu + 1
	h = af
P:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if cz == 0 {
		goto Q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if cA == 0 {
		goto Q
	}
	fh = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	E = fh
R:
	if E != 0 {
		goto aT
	}
	aF = h
	aG = 287
	goto k
o:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
aF:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aU
	}
	eX = m.G11
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, b1, eY)
	a = m.M
	if eZ == 0 {
		aF = d
		aG = j
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b2 = Fn415(m, a2)
	a = m.M
	if b2 == 0 {
		aF = d
		aG = j
		goto k
	}
	t = b2
	goto D
aG:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto aV
	}
	e2 = m.G11
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, b9, e3)
	a = m.M
	if e4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	ca = Fn415(m, a3)
	a = m.M
	if ca == 0 {
		goto l
	}
	u = ca
	goto F
aH:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aW
	}
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, ch, e8)
	a = m.M
	if e9 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	ci = Fn415(m, a4)
	a = m.M
	if ci == 0 {
		goto l
	}
	v = ci
	goto H
aS:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto aX
	}
	fe = m.G11
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cv, ff)
	a = m.M
	if fg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cw = Fn415(m, a5)
	a = m.M
	if cw == 0 {
		goto L
	}
	h = cw
	goto P
Q:
	if cy == 0 {
		goto aY
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if fi != 0 {
		fj = Fn539(m, h, i)
		a = m.M
		E = fj
		goto R
	}
aY:
	fk = Fn540(m, h, i)
	a = m.M
	E = fk
	goto R
aT:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		e = E
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = E
	goto a
M:
	ak = 0
	S = d6
	T = ak
	U = d7
	V = ak
	W = d8
	X = ak
	Y = ak
	Z = ak
	goto e
x:
	az = bg
	aA = bh
	aB = bi
	aC = 0
	aD = bj
	aE = bk
	goto p
S:
	d5 = 0
	bg = d2
	bh = d3
	bi = d4
	bj = d5
	bk = d5
	goto x
aO:
	av = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[11])))
	dj = Fn551(m, i, fO, 1)
	a = m.M
	if av <= dj {
		goto aZ
	}
	dk = 0
	O = av
	P = 293
	Q = dk
	R = dk
	goto d
aP:
	fo = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	n = fo
	goto aQ
aR:
	au = 291
	H = 0
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[12])))
	f = Fn387(m, fu)
	a = m.M
	if f == H {
		A = H
		B = au
		goto b
	}
	fv = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[13])))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cP == 0 {
		goto a0
	}
	fx = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	w = fx
a1:
	if w == 0 {
		d2 = H
		d3 = f
		d4 = au
		goto S
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[14])))
	k = m.Env.PyNumber_Multiply(m, fA, w)
	a = m.M
	if k != 0 {
		goto a2
	}
	cQ = 0
	az = H
	aA = f
	aB = au
	aC = w
	aD = cQ
	aE = cQ
	goto p
a0:
	fy = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	w = fy
	goto a1
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	fB = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[15])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cU == 0 {
		goto a3
	}
	fD = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	o = fD
a4:
	if o != 0 {
		goto a5
	}
	bg = H
	bh = f
	bi = 292
	bj = 0
	bk = k
	goto x
a3:
	fE = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	o = fE
	goto a4
a5:
	fF = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[13])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cW == 0 {
		goto a6
	}
	fH = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	x = fH
a7:
	if x != 0 {
		goto a8
	}
	az = H
	aA = f
	aB = 292
	aC = o
	aD = 0
	aE = k
	goto p
a6:
	fI = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	x = fI
	goto a7
a8:
	cX = 0
	I = Fn399(m, o, x, cX)
	a = m.M
	if I == 0 {
		cY = 0
		S = cX
		T = cY
		U = cY
		V = f
		W = 292
		X = o
		Y = x
		Z = k
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	c3 = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[11])))
	ag = Fn552(m, I, fK, 1, c3)
	a = m.M
	if ag == 0 {
		bg = I
		bh = f
		bi = 292
		bj = c3
		bk = k
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c4 {
		goto W
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c5
	if c5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fM = m.G43
	if fL == fM {
		goto a9
	}
	ba = 0
	da = b + 80 | 4
	db = -2147483645
	ah = f
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	dc = Fn404(m, ah, da, db)
	a = m.M
	Fn373(m, ba)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto Z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	if dc != 0 {
		e = dc
		goto a
	}
	bl = au
	goto w
a9:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c6 + 1
bb:
	c7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c7 + 1
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	ba = a9
	da = b + 80
	db = 4
	ah = a8
	goto ba
aZ:
	if dj == 0 {
		goto bd
	}
	fP = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if dm == 0 {
		goto be
	}
	fR = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	p = fR
bf:
	bb = 294
	if p == 0 {
		A = av
		B = bb
		goto b
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[16])))
	J = Fn387(m, fU)
	a = m.M
	if J == 0 {
		d6 = p
		d7 = av
		d8 = bb
		goto M
	}
	dn = 0
	do = Fn397(m, p, J)
	a = m.M
	if dn <= do {
		goto bg
	}
	aw = 0
	S = p
	T = aw
	U = dn
	V = J
	W = bb
	X = aw
	Y = aw
	Z = aw
	goto e
bd:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		e = dZ
		goto a
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	e = d1
	goto a
be:
	fS = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	p = fS
	goto bf
bg:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto ac
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if do == 0 {
		goto bh
	}
	dt = 295
	bc = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[10])))
	K = Fn387(m, fW)
	a = m.M
	if K == bc {
		A = bc
		B = dt
		goto b
	}
	ax = Fn541(m, K, i)
	a = m.M
	if ax == 0 {
		d2 = bc
		d3 = K
		d4 = dt
		goto S
	}
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		e = ax
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		e = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = ax
	goto a
bh:
	ay = 296
	L = 0
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[12])))
	g = Fn387(m, fY)
	a = m.M
	if g == L {
		A = L
		B = ay
		goto b
	}
	fZ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[13])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dx == 0 {
		goto bi
	}
	f1 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	y = f1
bj:
	if y != 0 {
		goto bk
	}
	O = L
	P = ay
	Q = g
	R = 0
	goto d
bi:
	f2 = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	y = f2
	goto bj
bk:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[14])))
	l = m.Env.PyNumber_Multiply(m, f4, y)
	a = m.M
	if l == 0 {
		O = L
		P = ay
		Q = g
		R = y
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	f5 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[15])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dB == 0 {
		goto bl
	}
	f7 = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	q = f7
bm:
	if q != 0 {
		goto bn
	}
	bq = l
	br = L
	bs = 297
	bt = g
	goto u
bl:
	f8 = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	q = f8
	goto bm
bn:
	f9 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[13])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dD == 0 {
		goto bo
	}
	gb = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	z = gb
bp:
	if z != 0 {
		goto bq
	}
	ed = l
	ee = L
	ef = 297
	eg = g
	eh = q
	goto K
bo:
	gc = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	z = gc
	goto bp
bq:
	dE = 0
	N = Fn399(m, q, z, dE)
	a = m.M
	if N == 0 {
		bu = l
		bv = z
		bw = 297
		bx = dE
		by = g
		bz = q
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ae
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto af
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dI
	if dI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	dJ = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[11])))
	ai = Fn552(m, N, ge, 1, dJ)
	a = m.M
	if ai == 0 {
		bu = l
		bv = dJ
		bw = 297
		bx = N
		by = g
		bz = 0
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	gf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gg = m.G43
	if gf == gg {
		goto br
	}
	bf = 0
	dQ = b + 80 | 4
	dR = -2147483645
	aj = g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	dS = Fn404(m, aj, dQ, dR)
	a = m.M
	Fn373(m, bf)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto ai
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	dX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	if dS == 0 {
		bl = ay
		goto w
	}
	e = dS
	goto a
br:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bt:
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dN {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dN + 1
bu:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto ak
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	bf = be
	dQ = b + 80
	dR = 4
	aj = bd
	goto bs
}
func Fn562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, dv, h, aj, dw, dx, aJ, aK, dy, ak, dz, L, aL, aM, dA, dB int32
	var dC, aN, y, aO, aP, aQ, aR, aS, dD, dE, dF, aT, al, aU, aV, aW int32
	var dG, dH, dI, dJ, dK, dL, aX, aY, dM, N, j, dN, dO, dP, dQ, aZ int32
	var a0, a1, a2, a3, a4, dR, am, dS, O, a5, a6, dT, dU, dV, a7, a8 int32
	var dW, an, dX, P, a9, ba, dY, dZ, d0, bb, r, d1, d2, ao, ap, bc int32
	var bd, be, bf, bg, Q, D, bh, bi, b, bj, bk, bl, bm, d3, d4, d5 int32
	var bn, Y, bo, d6, d7, bp, bq, d8, d9, ea, eb, ec, ed, br, aq, bs int32
	var ee, k, bt, ef, eg, bu, eh, Z, n, bv, bw, bx, by, bz, ei, ej int32
	var ek, el, em, en, eo, ep, R, E, eq, aa, ar, as, bA, d, bB, er int32
	var es, bC, at, et, bD, bE, eu, ev, ew, ex, ey, ez, eA, eB, bF, bG int32
	var eC, i, bH, bI, eD, bJ, eE, bK, eF, eG, bL, bM, bN, eH, eI, eJ int32
	var bO, ab, bP, eK, eL, bQ, bR, eM, eN, eO, eP, eQ, eR, bS, au, bT int32
	var eS, l, bU, eT, eU, bV, eV, o, F, ac, bW, bX, bY, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, bZ, b0, e4, G, H, S, z, b1, b2, b3, e5 int32
	var e6, e, b4, b5, b6, e7, e8, b7, av, b8, b9, ca, cb, e9, fa, fb int32
	var fc, fd, fe, ff, fg, T, fh, aw, ad, cc, s, fi, cd, fj, ce, fk int32
	var fl, cf, cg, ch, fm, ci, fn, cj, fo, fp, g, ck, fq, fr, I, ax int32
	var cl, cm, cn, fs, ft, fu, fv, fw, fx, fy, fz, co, cp, fA, J, v int32
	var cq, cr, fB, cs, fC, ct, fD, fE, cu, cv, cw, cx, fF, ay, fG, U int32
	var cy, cz, fH, fI, fJ, cA, w, fK, cB, fL, cC, fM, fN, cD, cE, cF int32
	var cG, cH, cI, fO, cJ, fP, fQ, cK, fR, cL, fS, fT, fU, fV, V, fW int32
	var fX, fY, cM, A, cN, fZ, cO, f0, cP, cQ, f1, cR, f2, cS, f3, f4 int32
	var cT, cU, cV, cW, cX, B, C, cY, cZ, p, c0, c1, t, q, x, c2 int32
	var c3, c4, az, f5, ae, aA, aB, c5, f, aC, f6, c6, c7, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, af, aD, ag, aE, c8, u, gi, gj int32
	var W, ah, c9, gk, gl, X, da, db, ai, dc, dd, de, aF, df, c, dg int32
	var dh, di, K int32
	var dj, dk, gm, gn, dl, aG, dm, gp, gq, dn, do, gr, gs, dp, aH, dq int64
	var gt, gu, dr, ds, gv, gw, dt, du int64
	var gx, gy, gz, gA, gB float64
	aI = 0
	dv = m.G0
	h = dv - 16
	m.G0 = h
	aj = 433
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[8])))
	aJ = Fn563(m, l1, dx)
	a = m.M
	if aJ < aI {
		c = aj
		goto a
	}
	if aJ != 0 {
		goto r
	}
	aK = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	dz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dy, ak, dz)
	a = m.M
	if L == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aL {
		y = L
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aL + 1
	y = L
s:
	aO = 0
	aP = 433
	aQ = Fn564(m, l1, y)
	a = m.M
	if aQ < aO {
		t = aO
		q = y
		x = aP
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if aQ != 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dE = m.G36
	dF = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	if dD != dE {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al&1 == 0 {
		goto ag
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aU {
		j = l1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
	j = l1
u:
	dN = m.G31
	if j == dN {
		goto v
	}
	dO = m.G30
	if j == dO {
		goto v
	}
	dP = m.G5
	if j != dP {
		goto ah
	}
v:
	dQ = m.G31
	a1 = base.B2i32(j == dQ)
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if a1 == 0 {
		goto aj
	}
r:
	a4 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
	dS = *(*int32)(unsafe.Add(a, uint32(am)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dR, am, dS)
	a = m.M
	if O == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		f = O
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a5 + 1
	f = O
x:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = m.G17
	if aC != f6 {
		goto al
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto am
	}
	u = f
n:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[20])))
	W = m.Env.PyUnicode_Concat(m, gj, u)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if W == 0 {
		goto an
	}
	if 1073741823 < ah {
		goto y
	}
	c9 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	gk = m.G25
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	X = Fn404(m, gl, h+8, -2147483647)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	ai = 434
	if X == 0 {
		c = ai
		goto a
	}
	dc = 0
	Fn406(m, X, dc, dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dd {
		c = ai
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = de
	if de != 0 {
		c = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = ai
a:
	dg = m.G1
	Fn393(m, dg+4840, c, dg+1936)
	a = m.M
	K = aI
d:
	m.G0 = h + 16
	return K
A:
	K = 0
	goto d
an:
	if 1073741823 < ah {
		goto B
	}
	dh = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	di = m.G1
	Fn393(m, di+4840, 434, di+1936)
	a = m.M
	goto A
C:
	if 1073741823 < aB {
		K = ae
		goto d
	}
	c5 = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c5
	if c5 != 0 {
		K = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	K = ae
	goto d
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	ae = 0
	aA = az
	aB = f5
	goto C
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	c4 = m.G1
	Fn393(m, c4+4840, x, c4+1936)
	a = m.M
	if t == 0 {
		goto A
	}
	az = t
	goto D
aj:
	a8 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
	dX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dW, an, dX)
	a = m.M
	if P == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		r = P
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a9 + 1
	r = P
F:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G43
	if d1 == d2 {
		goto ap
	}
	bg = h + 8
	Q = r
	D = 0
	bh = -2147483648
aq:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	b = Fn404(m, Q, bg, bh)
	a = m.M
	if D == bi {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	if b != 0 {
		goto ar
	}
	c = 437
	goto a
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto as
	}
	dA = m.G11
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, aM, dB)
	a = m.M
	if dC == 0 {
		c = aj
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aN = Fn415(m, ak)
	a = m.M
	if aN == 0 {
		c = aj
		goto a
	}
	y = aN
	goto s
h:
	if N != 0 {
		j = N
		goto u
	}
	c = 433
	goto a
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV != 0 {
		goto au
	}
	aY = aX
av:
	dM = m.Env.PyLong_FromLong(m, aY&31)
	a = m.M
	N = dM
	goto h
af:
	dL = m.Env.PyNumber_Remainder(m, l1, aT)
	a = m.M
	N = dL
	goto h
ag:
	aV = al & 2
	aW = int32(uint32(al) >> 3)
	if aW == 1 {
		goto at
	}
	if aW != 2 {
		goto aw
	}
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	if aV != 0 {
		goto ax
	}
	dk = dj
ay:
	dG = m.Env.PyLong_FromLongLong(m, dk&31)
	a = m.M
	N = dG
	goto h
aw:
	dH = m.G36
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, l1, aT)
	a = m.M
	N = dK
	goto h
ax:
	dk = 0 - dj
	goto ay
au:
	aY = 0 - aX
	goto av
ah:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a0 < aZ {
		t = aZ
		q = j
		x = aP
		goto c
	}
	a1 = a0
	goto ai
ak:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto H
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, a6, dU)
	a = m.M
	if dV != 0 {
		goto az
	}
	c = 435
	goto a
H:
	a7 = Fn415(m, am)
	a = m.M
	if a7 != 0 {
		f = a7
		goto x
	}
	c = 435
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ao:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ba, dZ)
	a = m.M
	if d0 != 0 {
		goto aA
	}
	c = 437
	goto a
I:
	bb = Fn415(m, an)
	a = m.M
	if bb != 0 {
		r = bb
		goto F
	}
	c = 437
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ap:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bc {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + 1
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + 1
aC:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bg = h + 4
	Q = ao
	D = ap
	bh = 1
	goto aq
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d4 = m.G36
	d5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[19])))
	if d3 != d4 {
		goto aD
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y&1 == 0 {
		goto aE
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo + 1
aF:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[22])))
	Z = Y
	n = l1
	bv = d7
aG:
	if Z&1 == 0 {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw <= 1073741823 {
		goto aI
	}
	d = n
p:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G36
	es = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[23])))
	if bB != er {
		goto aJ
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at&1 == 0 {
		goto aK
	}
	et = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	i = et
e:
	if i != 0 {
		goto aL
	}
	B = d
	C = 438
i:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		p = C
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		p = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = C
b:
	c0 = m.G1
	Fn393(m, c0+4840, p, c0+1936)
	a = m.M
	az = b
	goto D
K:
	t = b
	q = c1
	x = 438
	goto c
L:
	if 1073741823 < as {
		d = aa
		goto p
	}
	bA = as + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	if bA != 0 {
		d = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	d = aa
	goto p
j:
	if R == 0 {
		c1 = E
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = R
	ar = E
	as = eq
	goto L
aM:
	en = m.G35
	if bt != en {
		goto aN
	}
	gx = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eo = m.Env.PyFloat_FromDouble(m, base.F64_mul(gx, float64(9)))
	a = m.M
	R = eo
	E = k
	goto j
k:
	if k != 0 {
		goto aO
	}
	p = 438
	goto b
aP:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bp != 0 {
		goto aQ
	}
	aq = br
aR:
	bs = base.I32_div_s(aq, int32(32))
	ee = m.Env.PyLong_FromLong(m, bs-base.B2i32(aq < bs<<5))
	a = m.M
	k = ee
	goto k
aD:
	ed = m.Env.PyNumber_FloorDivide(m, l1, bn)
	a = m.M
	k = ed
	goto k
aE:
	bp = Y & 2
	bq = int32(uint32(Y) >> 3)
	if bq == 1 {
		goto aP
	}
	if bq != 2 {
		goto aS
	}
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	dl = gm<<30 | gn
	if bp != 0 {
		goto aT
	}
	aG = dl
aU:
	dm = base.I64_div_s(aG, int64(32))
	d8 = m.Env.PyLong_FromLongLong(m, dm-base.I64_extend_i32_u(base.B2i32(aG < dm<<5)))
	a = m.M
	k = d8
	goto k
aS:
	d9 = m.G36
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+116))
	ec = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, l1, bn)
	a = m.M
	k = ec
	goto k
aT:
	aG = 0 - dl
	goto aU
aQ:
	aq = 0 - br
	goto aR
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G36
	eg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[22])))
	if bt != ef {
		goto aM
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = eh
	n = k
	bv = bu
	goto aG
aH:
	if Z&-8 != 8 {
		goto aV
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z&2 != 0 {
		goto aW
	}
	bz = by
aX:
	ei = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bz)*9)
	a = m.M
	R = ei
	E = n
	goto j
aI:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	aa = n
	ar = n
	as = bx
	goto L
aV:
	ej = m.G36
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bv, n)
	a = m.M
	R = em
	E = n
	goto j
aW:
	bz = 0 - by
	goto aX
aN:
	ep = m.Env.PyNumber_Multiply(m, bu, k)
	a = m.M
	R = ep
	E = k
	goto j
aY:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bD != 0 {
		goto aZ
	}
	bG = bF
a0:
	eC = m.Env.PyLong_FromLong(m, bG+-2)
	a = m.M
	i = eC
	goto e
aJ:
	ez = m.G35
	if bB != ez {
		goto a1
	}
	gy = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_add(gy, float64(-2)))
	a = m.M
	i = eA
	goto e
aK:
	bD = at & 2
	bE = int32(uint32(at) >> 3)
	if bE == 1 {
		goto aY
	}
	if bE != 2 {
		goto a2
	}
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dn = gp<<30 | gq
	if bD != 0 {
		goto a3
	}
	do = dn
a4:
	eu = m.Env.PyLong_FromLongLong(m, do+-2)
	a = m.M
	i = eu
	goto e
a2:
	ev = m.G36
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ey = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	i = ey
	goto e
a3:
	do = 0 - dn
	goto a4
a1:
	eB = m.Env.PyNumber_Subtract(m, d, bC)
	a = m.M
	i = eB
	goto e
aZ:
	bG = 0 - bF
	goto a0
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	eD = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[13])))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eE)+76))
	if bK == 0 {
		goto a5
	}
	eF = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, b, bJ, i)
	a = m.M
	bL = eF
a6:
	if bL < 0 {
		c1 = i
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eI = m.G36
	eJ = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[24])))
	if eH != eI {
		goto a7
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab&1 == 0 {
		goto a8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bP + 1
a9:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[25])))
	o = l1
	F = eL
	ac = ab
ba:
	if ac&1 == 0 {
		goto bb
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		S = o
		z = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	S = o
	z = F
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	b3 = 439
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[11])))
	e = m.Env.PyNumber_Lshift(m, e6, z)
	a = m.M
	if e == 0 {
		B = z
		C = b3
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G36
	e8 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[25])))
	if b6 != e7 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av&1 == 0 {
		goto bd
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b8 <= 1073741823 {
		goto be
	}
	s = e
q:
	fi = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[15])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if ce == 0 {
		goto bf
	}
	fk = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, b, cd, s)
	a = m.M
	cf = fk
bg:
	if cf < 0 {
		B = s
		C = b3
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	fm = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[15])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cj == 0 {
		goto bh
	}
	fo = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	g = fo
bi:
	if g != 0 {
		goto bj
	}
	p = 440
	goto b
a5:
	eG = m.Env.PyObject_SetAttr(m, b, bJ, i)
	a = m.M
	bL = eG
	goto a6
f:
	if H != 0 {
		S = G
		z = H
		goto O
	}
	t = b
	q = G
	x = 439
	goto c
bk:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bX != 0 {
		goto bl
	}
	b0 = bZ
bm:
	e4 = m.Env.PyLong_FromLong(m, b0+3)
	a = m.M
	G = o
	H = e4
	goto f
bn:
	e1 = m.G35
	if bU != e1 {
		goto bo
	}
	gz = *(*float64)(unsafe.Add(a, uint32(l)+8))
	e2 = m.Env.PyFloat_FromDouble(m, base.F64_add(gz, float64(3)))
	a = m.M
	G = l
	H = e2
	goto f
l:
	if l != 0 {
		goto bp
	}
	p = 439
	goto b
bq:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bQ != 0 {
		goto br
	}
	au = bS
bs:
	bT = base.I32_div_s(au, int32(16))
	eS = m.Env.PyLong_FromLong(m, bT-base.B2i32(au < bT<<4))
	a = m.M
	l = eS
	goto l
a7:
	eR = m.Env.PyNumber_FloorDivide(m, l1, bO)
	a = m.M
	l = eR
	goto l
a8:
	bQ = ab & 2
	bR = int32(uint32(ab) >> 3)
	if bR == 1 {
		goto bq
	}
	if bR != 2 {
		goto bt
	}
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	dp = gr<<30 | gs
	if bQ != 0 {
		goto bu
	}
	aH = dp
bv:
	dq = base.I64_div_s(aH, int64(16))
	eM = m.Env.PyLong_FromLongLong(m, dq-base.I64_extend_i32_u(base.B2i32(aH < dq<<4)))
	a = m.M
	l = eM
	goto l
bt:
	eN = m.G36
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+48))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+116))
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, l1, bO)
	a = m.M
	l = eQ
	goto l
bu:
	aH = 0 - dp
	goto bv
br:
	au = 0 - bS
	goto bs
bp:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eT = m.G36
	eU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
	if bU != eT {
		goto bn
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = l
	F = bV
	ac = eV
	goto ba
bb:
	bX = ac & 2
	bY = int32(uint32(ac) >> 3)
	if bY == 1 {
		goto bk
	}
	if bY != 2 {
		goto bw
	}
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	dr = gt<<30 | gu
	if bX != 0 {
		goto bx
	}
	ds = dr
by:
	eW = m.Env.PyLong_FromLongLong(m, ds+3)
	a = m.M
	G = o
	H = eW
	goto f
bw:
	eX = m.G36
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, o, F)
	a = m.M
	G = o
	H = e0
	goto f
bx:
	ds = 0 - dr
	goto by
bo:
	e3 = m.Env.PyNumber_Add(m, l, bV)
	a = m.M
	G = l
	H = e3
	goto f
bl:
	b0 = 0 - bZ
	goto bm
S:
	if 1073741823 < aw {
		s = ad
		goto q
	}
	cc = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		s = ad
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = ad
	goto q
m:
	if T != 0 {
		goto bz
	}
	t = b
	q = e
	x = 439
	goto c
bc:
	fe = m.G35
	if b6 != fe {
		goto bA
	}
	gA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ff = m.Env.PyFloat_FromDouble(m, base.F64_mul(gA, float64(3)))
	a = m.M
	T = ff
	goto m
bd:
	if av&-8 != 8 {
		goto bB
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av&2 != 0 {
		goto bC
	}
	cb = ca
bD:
	e9 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cb)*3)
	a = m.M
	T = e9
	goto m
be:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	aw = b9
	ad = e
	goto S
bB:
	fa = m.G36
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+48))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	fd = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, b7, e)
	a = m.M
	T = fd
	goto m
bC:
	cb = 0 - ca
	goto bD
bA:
	fg = m.Env.PyNumber_Multiply(m, b7, e)
	a = m.M
	T = fg
	goto m
bz:
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = fh
	ad = T
	goto S
bf:
	fl = m.Env.PyObject_SetAttr(m, b, cd, s)
	a = m.M
	cf = fl
	goto bg
bh:
	fp = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	g = fp
	goto bi
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = m.G36
	fr = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[11])))
	if ck != fq {
		goto bE
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax&1 == 0 {
		goto bF
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		v = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cl + 1
	v = I
T:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	fB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[26])))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if ct == 0 {
		goto bG
	}
	fD = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, b, cs, v)
	a = m.M
	cu = fD
bH:
	if 0 <= cu {
		goto bI
	}
	t = b
	q = v
	x = 440
	goto c
g:
	if J != 0 {
		v = J
		goto T
	}
	B = g
	C = 440
	goto i
bJ:
	co = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cm != 0 {
		goto bK
	}
	cp = 0 - co
bL:
	fA = m.Env.PyLong_FromLong(m, cp+1)
	a = m.M
	J = fA
	goto g
bE:
	fx = m.G35
	if ck != fx {
		goto bM
	}
	gB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fy = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), gB))
	a = m.M
	J = fy
	goto g
bF:
	cm = ax & 2
	cn = int32(uint32(ax) >> 3)
	if cn == 1 {
		goto bJ
	}
	if cn != 2 {
		goto bN
	}
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	dt = gv<<30 | gw
	if cm != 0 {
		goto bO
	}
	du = 0 - dt
bP:
	fs = m.Env.PyLong_FromLongLong(m, du+1)
	a = m.M
	J = fs
	goto g
bN:
	ft = m.G36
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, I, g)
	a = m.M
	J = fw
	goto g
bO:
	du = dt
	goto bP
bM:
	fz = m.Env.PyNumber_Subtract(m, I, g)
	a = m.M
	J = fz
	goto g
bK:
	cp = co
	goto bL
bG:
	fE = m.Env.PyObject_SetAttr(m, b, cs, v)
	a = m.M
	cu = fE
	goto bH
bI:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	cx = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	ay = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[5])))
	fG = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fF, ay, fG)
	a = m.M
	if U == 0 {
		goto bQ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		w = U
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cy + 1
	w = U
W:
	fK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[2])))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fL)+76))
	if cC == 0 {
		goto bR
	}
	fM = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, b, cB, w)
	a = m.M
	cD = fM
bS:
	if 0 <= cD {
		goto bT
	}
	t = b
	q = w
	x = 441
	goto c
bQ:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto X
	}
	fH = m.G11
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cz, fI)
	a = m.M
	if fJ != 0 {
		goto bU
	}
	p = 441
	goto b
X:
	cA = Fn415(m, ay)
	a = m.M
	if cA != 0 {
		w = cA
		goto W
	}
	p = 441
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bR:
	fN = m.Env.PyObject_SetAttr(m, b, cB, w)
	a = m.M
	cD = fN
	goto bS
bT:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[11])))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[27])))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if cJ == 0 {
		goto bV
	}
	fP = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, b, cI, cH)
	a = m.M
	cK = fP
bW:
	if 0 <= cK {
		goto bX
	}
	p = 442
	goto b
bV:
	fQ = m.Env.PyObject_SetAttr(m, b, cI, cH)
	a = m.M
	cK = fQ
	goto bW
bX:
	fR = m.G9
	cL = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cL {
		goto bY
	}
	fS = m.G9
	*(*int32)(unsafe.Add(a, uint32(fS))) = cL + 1
bY:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[28])))
	fV = m.G9
	V = Fn387(m, fU)
	a = m.M
	if V == 0 {
		B = fV
		C = 443
		goto i
	}
	fW = m.G30
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[29])))
	cM = m.G9
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cM
	A = m.Env.PyObject_VectorcallMethod(m, fY, h+4, int32(-2147483645), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		goto Z
	}
	fZ = m.G9
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cO
	if cO != 0 {
		goto Z
	}
	f0 = m.G9
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	if A == 0 {
		p = 443
		goto b
	}
	f1 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[30])))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(f2)+76))
	if cS == 0 {
		goto bZ
	}
	f3 = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, b, cR, A)
	a = m.M
	cT = f3
b0:
	if 0 <= cT {
		goto b1
	}
	t = b
	q = A
	x = 443
	goto c
bZ:
	f4 = m.Env.PyObject_SetAttr(m, b, cR, A)
	a = m.M
	cT = f4
	goto b0
b1:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(cW <= 1073741823) {
		K = b
		goto d
	}
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	ae = b
	aA = b
	aB = cX
	goto C
b2:
	aF = 435
	if 1073741823 < aD {
		c = aF
		goto a
	}
	df = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		c = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aF
	goto a
ac:
	if 1073741823 < aE {
		u = ag
		goto n
	}
	c8 = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		u = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = ag
	goto n
al:
	f7 = m.G36
	if aC != f7 {
		goto b3
	}
	f8 = m.G36
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+44))
	ga = m.T0[f9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	af = ga
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if af == 0 {
		goto b2
	}
	ag = af
	aE = aD
	goto ac
am:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	ag = f
	aE = c7
	goto ac
b3:
	gb = m.G35
	if aC == gb {
		gc = m.G35
		gd = *(*int32)(unsafe.Add(a, uint32(gc)+44))
		ge = m.T0[gd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		af = ge
		goto ad
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[18])))
	gh = m.Env.PyObject_Format(m, f, gg)
	a = m.M
	af = gh
	goto ad
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, c, bY, et, a7, a8, bZ, a9, b0, ba, eu, ev, b1, ew, b2, ex int32
	var b3, bb, ey, am, ez, eA, eB, an, b4, b5, ao, b6, bc, bd, b7, eC int32
	var b8, eD, b9, d, ca, eE, eF, be, eG, J, cb, eH, D, eI, cc, cd int32
	var ce, eJ, eK, eL, ap, cf, cg, ch, ci, cj, eM, eN, eO, bf, eP, K int32
	var bg, ck, eQ, eR, bh, eS, eT, h, cl, cm, eU, eV, cn, E, co, cp int32
	var cq, cr, eW, eX, eY, aq, cs, ct, g, cu, e, eZ, bi, cv, e0, e1 int32
	var L, cw, e2, bj, e3, N, cx, cy, e4, e5, e6, cz, o, e7, cA, e8 int32
	var cB, e9, fa, p, bk, bl, cC, cD, fb, fc, bm, bn, cE, cF, cG, cH int32
	var O, cI, F, cJ, cK, j, cL, cM, cN, cO, cP, fd, fe, cQ, cR, cS int32
	var ar, ff, cT, cU, fg, bo, as, at, au, cV, av, f, P, cW, aw, cX int32
	var b, v, k, w, q, x, l, y, fh, fi, cY, fj, bp, cZ, bq, c0 int32
	var c1, br, bs, c2, c3, fk, fl, fm, c4, c5, n, ax, c6, c7, c8, c9 int32
	var da, db, fn, fo, G, bt, dc, dd, de, fp, fq, fr, fs, ft, fu, fv int32
	var fw, df, dg, fx, H, i, dh, di, fy, Q, fz, dj, fA, fB, fC, fD int32
	var dk, fE, R, bu, dl, bv, dm, dn, do, dp, S, dq, bw, bx, by, fF int32
	var fG, bz, dr, fH, bA, fI, ds, r, fJ, fK, fL, fM, fN, ay, dt, du int32
	var fO, fP, fQ, dv, fR, fS, dw, fT, az, bB, aA, fU, fV, bC, fW, aB int32
	var dx, fX, aC, bD, aD, fY, dy, fZ, bE, f0, aE, dz, f1, dA, f2, aF int32
	var bF, aG, dB, f3, dC, f4, bG, f5, aH, dD, f6, aI, bH, aJ, dE, f7 int32
	var f8, bI, f9, aK, dF, s, ga, gb, gc, gd, ge, aL, dG, dH, u, dI int32
	var gf, gg, dJ, T, dK, dL, dM, dN, dO, dP, dQ, z, U, V, dR, dS int32
	var dT, bJ, t, aM, aN, aO, dU, aP, dV, gh, gi, dW, dX, dY, aQ, bK int32
	var bL, W, bM, bN, bO, bP, bQ, dZ, d0, X, Y, Z, aa, ab, ac, ad int32
	var ae, aR, aS, aT, aU, aV, aW, aX, aY, d1, d2, aZ, a0, a1, a2, a3 int32
	var A, B, a4, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bR, bS, bT int32
	var bU, bV, bW, bX, ed, af, C, ag, ah, ai, aj, ee, ef, eg, eh, ei int32
	var ej, ek, el, a5, em, en, a6, eo, ep, ak, al int32
	var gj, gk, gl, eq, er int64
	var gm, gn, gp, I float64
	_, _, _ = eB, eI, eL
	es = m.G0
	c = es - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	bY = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = et
	gj = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gj
	if l3 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto o
	}
	if a7 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 55437
	eI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cc = D + 5792
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cc
	if l2 < 1 {
		goto au
	}
	cd = 2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	if l2 < 1 {
		goto aw
	}
	ce = D + 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, D+98279, c)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ap == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	ch = m.G1
	Fn1639(m, ch+55433, 355, ch+787)
	a = m.M
	ak = c
	al = 0
h:
	m.G0 = ak + 80
	return al
K:
	if ah == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if a5 == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+76))
	if a6 == 0 {
		ak = C
		al = ai
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		ak = C
		al = ai
		goto h
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		ak = C
		al = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ak = C
	al = ai
	goto h
v:
	ed = m.G1
	Fn1639(m, ed+55433, bW, ed+787)
	a = m.M
	af = bS
	C = bT
	ag = bU
	ah = bV
	ai = 0
	aj = bX
	goto K
L:
	bR = 0
	bS = bR
	bT = c
	bU = eb
	bV = bR
	bW = ec
	bX = bR
	goto v
M:
	eb = 0
	ec = 361
	goto L
N:
	ea = 0
	bS = ea
	bT = c
	bU = d7
	bV = d8
	bW = d9
	bX = ea
	goto v
i:
	if B == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		goto x
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bS = a2
	bT = aZ
	bU = a0
	bV = a1
	bW = a3
	bX = a4
	goto v
O:
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		aZ = c
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		A = aW
		B = aX
		a4 = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aZ = c
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	A = aW
	B = aX
	a4 = aY
	goto i
j:
	if X == 0 {
		aZ = c
		a0 = Y
		a1 = Z
		a2 = aa
		a3 = ab
		A = ac
		B = ad
		a4 = ae
		goto i
	}
	aR = X
	aS = Y
	aT = Z
	aU = aa
	aV = ab
	aW = ac
	aX = ad
	aY = ae
	goto O
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	X = bK
	Y = bM
	Z = bN
	aa = bO
	ab = bP
	ac = bQ
	ad = 0
	ae = bL
	goto j
d:
	cu = 0
	e = m.Env.PyList_New(m, cu)
	a = m.M
	if e != 0 {
		goto ay
	}
	d7 = cu
	d8 = g
	d9 = 366
	goto N
z:
	bh = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[33])))
	h = Fn1628(m, eT, bh, bh)
	a = m.M
	if h != 0 {
		goto az
	}
	eb = bh
	ec = 363
	goto L
Q:
	if 1073741823 < bg {
		goto R
	}
	ck = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	eQ = m.G5
	if K == eQ {
		goto z
	}
	g = 0
	goto d
aA:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aB
	}
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cj, eN)
	a = m.M
	if eO == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bf = Fn1646(m, be)
	a = m.M
	if bf == 0 {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bf
	bg = eP
	goto Q
aC:
	ci = cb + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	K = J
	bg = ci
	goto Q
k:
	ca = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[34])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[35])))
	eG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eF, be, eG)
	a = m.M
	if J == 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb < 1073741824 {
		goto aC
	}
	eH = m.G5
	if J == eH {
		goto z
	}
	g = 0
	goto d
H:
	switch l2 + -1 {
	case 0:
		bc = 0
		goto S
	case 1:
		goto aD
	default:
		goto ar
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b5
	if b5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
I:
	ba = 0
	eu = m.G1
	ev = Fn1757(m, l3, l1+l2<<2, c+56, ba, c+72, l2, a7, eu+55437, ba)
	a = m.M
	if ev < ba {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if b1 != 0 {
		bb = b1
		goto aE
	}
	ew = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < b2 {
		goto aF
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = b2 + 1
aF:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b3
	bb = b3
aE:
	if l2 != 0 {
		d = bb
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ey != 0 {
		d = bb
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am + 55437
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am + 98896
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+98279, c+32)
	a = m.M
	goto o
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a9
	goto I
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a8
	goto J
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bd
	if bc != 0 {
		d = bc
		goto k
	}
	eC = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < b8 {
		goto aJ
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b8 + 1
aJ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b9
	d = b9
	goto k
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	bc = ao
	goto S
as:
	cc = D + 6863
	goto at
au:
	cd = 1
	goto av
aw:
	ce = D + 98896
	goto ax
R:
	eR = m.G5
	if K == eR {
		goto z
	}
	g = 0
	goto d
az:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cl + 1
aL:
	cm = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cn = 0
	E = m.Env.PyObject_VectorcallMethod(m, eV, c+56, int32(-2147483646), cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if E == 0 {
		d7 = cn
		d8 = h
		d9 = 364
		goto N
	}
	cq = 0
	cr = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[34])))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[35])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, E)
	a = m.M
	if !(cq <= eY) {
		aq = 0
		bK = cq
		bL = aq
		W = E
		bM = aq
		bN = h
		bO = aq
		bP = 364
		bQ = aq
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		g = h
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = h
	goto d
ay:
	eZ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[38])))
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cv {
		L = bi
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cv + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[38])))
	L = e1
aM:
	cw = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	bj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bj, e3)
	a = m.M
	if N == 0 {
		goto aN
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		o = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cx + 1
	o = N
U:
	e7 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[39])))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cB == 0 {
		goto aO
	}
	e9 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, o, cA)
	a = m.M
	p = e9
aP:
	bk = 367
	if p != 0 {
		goto aQ
	}
	bl = 0
	X = L
	Y = bl
	Z = g
	aa = e
	ab = bk
	ac = bl
	ad = o
	ae = bl
	goto j
V:
	aQ = 0
	X = L
	Y = aQ
	Z = g
	aa = e
	ab = dY
	ac = aQ
	ad = aQ
	ae = aQ
	goto j
W:
	dY = 367
	goto V
aN:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aR
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cy, e5)
	a = m.M
	if e6 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	cz = Fn1646(m, bj)
	a = m.M
	if cz == 0 {
		goto W
	}
	o = cz
	goto U
aO:
	fa = m.Env.PyObject_GetAttr(m, o, cA)
	a = m.M
	p = fa
	goto aP
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fc = m.G43
	if fb == fc {
		goto aS
	}
	O = p
	cI = c + 60
	F = 0
	cJ = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	cK = 0
	j = Fn1637(m, O, cI, cJ, cK)
	a = m.M
	if F == cK {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if j == 0 {
		dY = bk
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fd = m.G20
	if cP == fd {
		goto aU
	}
	fe = m.G21
	if cP != fe {
		goto aV
	}
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cQ <= 1073741823 {
		goto aW
	}
	av = 0
	f = j
	P = 0
B:
	cW = 16
	aw = d + cW
	cX = 0
	v = L
	w = cX
	x = av
	y = cX
	b = v
	k = w
	q = x
	l = y
C:
	if P != 0 {
		goto aX
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G20
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fh != fi {
		goto aY
	}
	if cY <= q {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fj+q<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cZ < 1073741824 {
		c1 = cZ
		br = bp
		goto Z
	}
	bs = bp
aa:
	n = bs
	ax = q + 1
aZ:
	if k == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c8 + 1
a0:
	if l == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn = m.G36
	fo = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[38])))
	if db != fn {
		goto a1
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt&1 == 0 {
		goto a2
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		i = G
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
	i = G
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	fy = m.G5
	if d == fy {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = m.G35
	if Q != fz {
		goto a3
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = m.G35
	if dj != fA {
		goto a4
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(gn, gp) == 0 {
		goto a
	}
b:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if dM <= 1073741823 {
		goto a5
	}
	z = i
	U = n
	V = b
m:
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dR {
		goto ad
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dS
	if dS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
a6:
	af = e
	C = c
	ag = U
	ah = g
	ai = e
	aj = V
	goto K
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + 1
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	O = bm
	cI = c + 56
	F = bn
	cJ = 2
	goto aT
af:
	if 1073741823 < bo {
		av = as
		f = at
		P = au
		goto B
	}
	cV = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		av = as
		f = at
		P = au
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = as
	f = at
	P = au
	goto B
aV:
	ar = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ar != 0 {
		goto a9
	}
	cU = 0
ba:
	bK = L
	bL = 0
	W = j
	bM = 0
	bN = g
	bO = e
	bP = 367
	bQ = cU
	goto y
aW:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	cS = 0
	bo = cR
	as = cS
	at = j
	au = cS
	goto af
bb:
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = fg
	as = -1
	at = ar
	au = cT
	goto af
a9:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cT != 0 {
		goto bb
	}
	cU = ar
	goto ba
bc:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dU <= aP {
		goto ag
	}
	if aP <= dU>>1 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP + 1
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gh+aP<<2))) = t
be:
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		v = i
		w = n
		x = ax
		y = b
		b = v
		k = w
		q = x
		l = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = i
	w = n
	x = ax
	y = b
	b = v
	k = w
	q = x
	l = y
	goto C
n:
	aR = aM
	aS = n
	aT = g
	aU = e
	aV = aN
	aW = f
	aX = aO
	aY = b
	goto O
a:
	bJ = 0
	t = Fn1784(m, n, bJ, bJ)
	a = m.M
	if t != 0 {
		goto bc
	}
	aM = i
	aN = 370
	aO = bJ
	goto n
ah:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = dO
	U = dP
	V = dQ
	goto m
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c4 <= 1073741823 {
		goto bf
	}
	z = b
	U = k
	V = l
	goto m
aX:
	c2 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if c2 != 0 {
		n = c2
		ax = q
		goto aZ
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto l
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn1661(m, c3, fl)
	a = m.M
	if fm != 0 {
		goto bg
	}
	X = b
	Y = k
	Z = g
	aa = e
	ab = bk
	ac = f
	ad = 0
	ae = l
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
	bs = br
	goto aa
aY:
	if cY <= q {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+cW+q<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c0 {
		bs = bq
		goto aa
	}
	c1 = c0
	br = bq
	goto Z
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bf:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 == 0 {
		dO = b
		dP = k
		dQ = l
		goto ah
	}
	z = b
	U = k
	V = l
	goto m
f:
	if H != 0 {
		i = H
		goto ab
	}
	aM = b
	aN = 367
	aO = 0
	goto n
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dd != 0 {
		goto bi
	}
	dg = df
bj:
	fx = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	H = fx
	goto f
a1:
	fu = m.G35
	if db != fu {
		goto bk
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gm, float64(1)))
	a = m.M
	H = fv
	goto f
a2:
	dd = bt & 2
	de = int32(uint32(bt) >> 3)
	if de == 1 {
		goto bh
	}
	if de != 2 {
		goto bl
	}
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eq = gk<<30 | gl
	if dd != 0 {
		goto bm
	}
	er = eq
bn:
	fp = m.Env.PyLong_FromLongLong(m, er+1)
	a = m.M
	H = fp
	goto f
bl:
	fq = m.G36
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	H = ft
	goto f
bm:
	er = 0 - eq
	goto bn
bk:
	fw = m.Env.PyNumber_Add(m, b, G)
	a = m.M
	H = fw
	goto f
bi:
	dg = 0 - df
	goto bj
ai:
	if dL <= 0 {
		goto a
	}
	goto b
F:
	if T == 0 {
		goto a
	}
	if R&2 != 0 {
		goto bo
	}
	dK = T
bp:
	dL = dK
	goto ai
G:
	aM = i
	aN = 368
	aO = 0
	goto n
aj:
	if dJ == 0 {
		goto a
	}
	goto b
bq:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = gf - gg
	goto F
c:
	dI = 0
	if dI <= u {
		dJ = u
		goto aj
	}
	aM = i
	aN = 368
	aO = dI
	goto n
e:
	s = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if s == 0 {
		goto G
	}
	ga = m.G31
	if s == ga {
		goto ak
	}
	gb = m.G30
	if s == gb {
		goto ak
	}
	gc = m.G5
	if s != gc {
		goto br
	}
ak:
	gd = m.G31
	aL = base.B2i32(s == gd)
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		u = aL
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		u = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = aL
	goto c
a3:
	fD = m.G36
	if Q != fD {
		goto bt
	}
	if b == d {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G36
	if dk != fE {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R != bu {
		goto bv
	}
	S = int32(uint32(R) >> 3)
bw:
	if S == 0 {
		goto a
	}
	if S == 1 {
		goto bq
	}
	dq = S << 2
	bw = S
	bx = d + 8 + dq
	by = b + dq + 8
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	fG = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = fF - fG
	if uint32(bw) < 2 {
		T = bz
		goto F
	}
	dr = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + dr
		by = by + dr
		goto bx
	}
	T = bz
	goto F
a4:
	fB = m.G36
	if dj != fB {
		goto e
	}
	fC = Fn1758(m, b, d)
	a = m.M
	u = fC
	goto c
bt:
	fO = m.G17
	if Q != fO {
		goto by
	}
	if b == d {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G17
	if fP != fQ {
		goto e
	}
	dv = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dv != -1 {
		goto bz
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		goto G
	}
bz:
	dJ = base.B2i32(0 < dv)
	goto aj
bu:
	fH = m.G35
	if dk != fH {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_lt(I, base.F64_convert_i32_s(fI*(1-bA&3))) == 0 {
		goto a
	}
	goto b
bv:
	dl = 3
	bv = R & dl
	dm = bu & dl
	if !(uint32(bv) <= uint32(dm)) {
		goto a
	}
	if !(uint32(dm) <= uint32(bv)) {
		goto b
	}
	dn = 3
	do = int32(uint32(R) >> (uint(dn) % 32))
	dp = (do - int32(uint32(bu)>>(uint(dn)%32))) * (1 - bv)
	if dp != 0 {
		dL = dp
		goto ai
	}
	S = do
	goto bw
bA:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(I, float64(0)) == 0 {
		goto a
	}
	goto b
bB:
	ds = bA & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(ds) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto b
	}
bD:
	r = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if r == 0 {
		goto G
	}
	fJ = m.G31
	if r == fJ {
		goto al
	}
	fK = m.G30
	if r == fK {
		goto al
	}
	fL = m.G5
	if r != fL {
		goto bE
	}
al:
	fM = m.G31
	ay = base.B2i32(r == fM)
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		u = ay
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		u = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = ay
	goto c
bC:
	if ds == 0 {
		goto b
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bD
bE:
	fN = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ay = fN
	goto bF
by:
	fS = m.G37
	if Q != fS {
		goto bG
	}
	if b == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G37
	if dw != fT {
		goto bH
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az < bB {
		goto bI
	}
	aA = bB
bJ:
	if aA != 0 {
		goto bK
	}
	if az == 0 {
		goto a
	}
	goto b
bG:
	f1 = m.G38
	if Q != f1 {
		goto e
	}
	if b == d {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G38
	if dA != f2 {
		goto bL
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bF {
		goto bM
	}
	aG = bF
bN:
	if aG != 0 {
		goto bO
	}
	if aF == 0 {
		goto a
	}
	goto b
bH:
	fX = m.G38
	if dw != fX {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC < bD {
		goto bP
	}
	aD = bD
bQ:
	if aD != 0 {
		goto bR
	}
	if aC == 0 {
		goto a
	}
	goto b
bK:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bC = fU - fV
	if aA < 2 {
		aB = bC
		goto am
	}
	if bC != 0 {
		aB = bC
		goto am
	}
	fW = m.Env.Memcmp(m, b+16, aw, aA)
	a = m.M
	aB = fW
am:
	if aB != 0 {
		goto bS
	}
	dx = az - bB
bT:
	if dx <= 0 {
		goto a
	}
	goto b
bI:
	aA = az
	goto bJ
bS:
	dx = aB
	goto bT
bR:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	bE = fY - fZ
	if aD < 2 {
		aE = bE
		goto an
	}
	if bE != 0 {
		aE = bE
		goto an
	}
	f0 = m.Env.Memcmp(m, b+16, dy, aD)
	a = m.M
	aE = f0
an:
	if aE != 0 {
		goto bU
	}
	dz = aC - bD
bV:
	if dz <= 0 {
		goto a
	}
	goto b
bP:
	aD = aC
	goto bQ
bU:
	dz = aE
	goto bV
bL:
	f6 = m.G37
	if dA != f6 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bH {
		goto bW
	}
	aJ = bH
bX:
	if aJ != 0 {
		goto bY
	}
	if aI == 0 {
		goto a
	}
	goto b
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	bG = f3 - f4
	if aG < 2 {
		aH = bG
		goto ao
	}
	if bG != 0 {
		aH = bG
		goto ao
	}
	f5 = m.Env.Memcmp(m, dB, dC, aG)
	a = m.M
	aH = f5
ao:
	if aH != 0 {
		goto bZ
	}
	dD = aF - bF
b0:
	if dD <= 0 {
		goto a
	}
	goto b
bM:
	aG = aF
	goto bN
bZ:
	dD = aH
	goto b0
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bI = f7 - f8
	if aJ < 2 {
		aK = bI
		goto ap
	}
	if bI != 0 {
		aK = bI
		goto ap
	}
	f9 = m.Env.Memcmp(m, dE, aw, aJ)
	a = m.M
	aK = f9
ap:
	if aK != 0 {
		goto b1
	}
	dF = aI - bH
b2:
	if dF <= 0 {
		goto a
	}
	goto b
bW:
	aJ = aI
	goto bX
b1:
	dF = aK
	goto b2
br:
	ge = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aL = ge
	goto bs
bo:
	dK = 0 - T
	goto bp
a5:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		z = i
		U = n
		V = b
		goto m
	}
	dO = i
	dP = n
	dQ = b
	goto ah
ag:
	gi = m.Env.PyList_Append(m, e, t)
	a = m.M
	if gi != -1 {
		goto be
	}
	bK = i
	bL = b
	W = t
	bM = n
	bN = g
	bO = e
	bP = 370
	bQ = f
	goto y
}
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eF, b, bM, eG, aH, bN, a4, bO, a5, bP, a6, eH, eI, a7, bQ, a8 int32
	var bR, aI, eJ, eK, eL, a9, eM, eN, bS, ba, bb, bT, eO, bU, bV, bc int32
	var Z, aa, eP, eQ, eR, eS, bW, bX, J, o, eT, bd, eU, aj, bY, bZ int32
	var eV, eW, eX, b0, D, eY, eZ, be, bf, b1, b2, b3, b4, ak, b5, b6 int32
	var ab, b7, p, b8, b9, ca, cb, cc, e0, e1, cd, ce, cf, cg, ch, aJ int32
	var ac, e2, ci, al, e3, bg, aK, aL, aM, cj, aN, d, am, an, h, t int32
	var l, n, e, i, e4, e5, ck, e6, bh, cl, bi, cm, cn, bj, bk, co int32
	var cp, e7, e8, e9, cq, cr, cs, g, ao, ct, fa, fb, cu, cv, aO, cw int32
	var fc, cx, bl, cy, cz, ap, fd, fe, ff, fg, bm, cA, cB, cC, fh, fi int32
	var fj, aP, cD, bn, cE, bo, cF, cG, aq, ar, cH, cI, q, cJ, cK, fk int32
	var bp, E, as, fl, fm, cL, cM, cN, cO, cP, c, f, cQ, cR, cS, cT int32
	var fn, fo, bq, j, cU, cV, cW, fp, fq, cX, cY, cZ, aQ, fr, c0, c1 int32
	var fs, br, ft, at, c2, c3, fu, fv, fw, c4, K, c5, c6, c7, c8, fx int32
	var fy, au, c9, da, bs, db, dc, fz, fA, dd, fB, k, bt, aR, u, s int32
	var fC, fD, de, fE, bu, df, bv, dg, dh, bw, bx, di, dj, fF, fG, fH int32
	var dk, dl, dm, dn, do, fI, fJ, fK, fL, fM, dp, fN, fO, fP, dq, av int32
	var F, dr, ds, dt, fQ, by, fR, aw, du, dv, fS, fT, fU, dw, L, dx int32
	var dy, dz, dA, fV, fW, G, dB, dC, dD, dE, dF, dG, dH, fX, bz, fY int32
	var ax, dI, dJ, fZ, f0, f1, dK, N, dL, dM, dN, f2, dO, H, dP, aS int32
	var dQ, f3, f4, bA, bB, dR, dS, dT, dU, dV, dW, dX, dY, f5, dZ, d0 int32
	var f6, f7, f8, bC, d1, d2, d3, d4, d5, d6, ay, az, aA, aB, aC, v int32
	var r, w, x, y, z, A, B, C, d7, d8, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, O, P, Q, R, S, T, U, V, W, d9, ea, aT, X int32
	var aU, aV, aW, aX, Y, aY, eb, ec, ed, ee, aD, ef, eg, eh, ei, ej int32
	var ek, el, I, ad, ae, af, ag, ah, ai, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, aZ, ew, ex, a0, ey, ez, aE, a1, f9, ga, gb, a2, eA int32
	var eB, a3, eC, eD, eE, aF, aG int32
	var gc int64
	_, _, _, _, _, _ = eL, fg, fj, fM, f8, gb
	eF = m.G0
	b = eF - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bM = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eG
	gc = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gc
	if l3 == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto c
	}
	if aH == 0 {
		goto I
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto J
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 12008
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 24710
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aI+98279, b+64)
	a = m.M
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a3 == 0 {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eC {
		goto n
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eD
	if eD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
n:
	eE = m.G1
	Fn1639(m, eE+11988, 591, eE+787)
	a = m.M
	aF = b
	aG = 0
e:
	m.G0 = aF + 144
	return aG
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a2 == 0 {
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eA {
		goto d
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eB
	if eB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1 + 12008
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 24710
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, a1+98279, b+96)
	a = m.M
	goto c
aB:
	aE = Z + 2
	goto b
aC:
	aE = Z + 3
	goto b
f:
	bX = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[42])))
	eU = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bd, eU)
	a = m.M
	if aj == 0 {
		goto aD
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bY {
		D = aj
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY + 1
	D = aj
K:
	eY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eZ = m.G43
	if eY == eZ {
		goto aE
	}
	ak = D
	b5 = -2147483647
	b6 = b + 124
	ab = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	b7 = 0
	p = Fn1637(m, ak, b6, b5, b7)
	a = m.M
	if ab == b7 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if p == 0 {
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e0 = m.G20
	if cc == e0 {
		goto aG
	}
	e1 = m.G21
	if cc != e1 {
		goto aH
	}
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if cd <= 1073741823 {
		goto aI
	}
	aN = 0
	d = p
	am = 0
q:
	an = 0
	h = an
	t = aN
	l = an
	n = an
	e = an
	i = an
g:
	if am != 0 {
		goto aJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = m.G20
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e4 != e5 {
		goto aK
	}
	if ck <= t {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e6+t<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cl < 1073741824 {
		cn = cl
		bj = bh
		goto M
	}
	bk = bh
N:
	g = bk
	ao = t + 1
aL:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fa = m.G21
	if ct == fa {
		goto aM
	}
	fb = m.G20
	if ct != fb {
		goto aN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cu != 2 {
		ap = cu
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cw {
		cx = cv
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = fc
aO:
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cy <= 1073741823 {
		bo = bl
		cF = cy
		cG = aO
		goto P
	}
	aq = bl
	ar = aO
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		c = aq
		f = ar
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI == 0 {
		cN = aq
		cO = g
		cP = ar
		goto R
	}
	c = aq
	f = ar
i:
	if i == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+87)))
	if fo&2 == 0 {
		goto aP
	}
	bq = 0
	j = m.Env.PyList_New(m, bq)
	a = m.M
	if j != 0 {
		goto aQ
	}
	ay = c
	az = bq
	aA = 594
	aB = e
	aC = f
j:
	O = ay
	P = az
	Q = aA
	R = d
	S = n
	T = aB
	U = aC
	V = 0
	W = l
k:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d9 {
		aT = O
		X = P
		aU = Q
		aV = S
		aW = T
		aX = U
		Y = V
		aY = W
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ea
	if ea != 0 {
		aT = O
		X = P
		aU = Q
		aV = S
		aW = T
		aX = U
		Y = V
		aY = W
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aT = O
	X = P
	aU = Q
	aV = S
	aW = T
	aX = U
	Y = V
	aY = W
t:
	if X == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	if Y == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	ef = aU
	eg = aX
	eh = aT
	ei = aY
	ej = aV
	ek = aW
aR:
	el = m.G1
	Fn1639(m, el+11988, ef, el+787)
	a = m.M
	I = b
	ad = eg
	ae = eh
	af = 0
	ag = ei
	ah = ej
	ai = ek
S:
	if ad == 0 {
		goto w
	}
	em = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < em {
		goto w
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = en
	if en != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto x
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eq {
		goto y
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = er
	if er != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	if ai == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eu {
		goto A
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ev
	if ev != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+136))
	if aZ == 0 {
		goto B
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ew {
		goto B
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ex
	if ex != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+140))
	if a0 == 0 {
		aF = I
		aG = af
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ey {
		aF = I
		aG = af
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ez
	if ez != 0 {
		aF = I
		aG = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aF = I
	aG = af
	goto e
T:
	bS = (2 - l2) & 3
	if bS == 0 {
		bc = l2
		goto aS
	}
	ba = l2
	bb = b + 136 + l2<<2
	bT = bS
aT:
	eO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if eO == 0 {
		aE = ba
		goto b
	}
	bU = ba + 1
	bV = bT + -1
	if bV != 0 {
		ba = bU
		bb = bb + 4
		bT = bV
		goto aT
	}
	bc = bU
aS:
	if uint32(l2+1) < 3 {
		goto f
	}
	Z = bc
	aa = b + 136 + bc<<2
aU:
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eP == 0 {
		aE = Z
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if eQ != 0 {
		goto aV
	}
	aE = Z + 1
	goto b
ay:
	a9 = 0
	eM = m.G1
	eN = Fn1757(m, l3, bN, b+120, a9, b+136, l2, aH, eM+12008, a9)
	a = m.M
	if eN < a9 {
		goto c
	}
	goto T
I:
	if l2 != 2 {
		goto aA
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bQ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bR + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	goto f
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bP + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = 0
	eH = m.G1
	eI = Fn1757(m, l3, bN, b+120, a6, b+136, l2, aH, eH+12008, a6)
	a = m.M
	if eI < a6 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto T
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	goto J
aV:
	eR = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if eR == 0 {
		goto aB
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if eS == 0 {
		goto aC
	}
	bW = Z + 4
	if bW != 2 {
		Z = bW
		aa = aa + 16
		goto aU
	}
	goto f
p:
	aD = 0
	ef = 592
	eg = aD
	eh = aD
	ei = aD
	ej = aD
	ek = aD
	goto aR
aD:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a0
	}
	eV = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, bZ, eW)
	a = m.M
	if eX == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b0 = Fn1646(m, bd)
	a = m.M
	if b0 == 0 {
		goto p
	}
	D = b0
	goto K
aE:
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b1 + 1
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	ak = be
	b5 = 2
	b6 = b + 120
	ab = bf
	goto aF
V:
	bL = 0
	if bG == bL {
		aT = bD
		X = bE
		aU = bF
		aV = bH
		aW = bI
		aX = bJ
		Y = bL
		aY = bK
		goto t
	}
	O = bD
	P = bE
	Q = bF
	R = bG
	S = bH
	T = bI
	U = bJ
	V = bL
	W = bK
	goto k
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto W
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bD = y
	bE = v
	bF = w
	bG = z
	bH = B
	bI = C
	bJ = x
	bK = A
	goto V
X:
	if 1073741823 < bg {
		aN = aK
		d = aL
		am = aM
		goto q
	}
	cj = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		aN = aK
		d = aL
		am = aM
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aN = aK
	d = aL
	am = aM
	goto q
aH:
	cg = 592
	ch = 0
	aJ = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aJ != 0 {
		goto a3
	}
	ac = 0
	v = ac
	r = p
	w = cg
	x = ch
	y = ac
	z = ac
	A = ac
	B = ac
	C = ac
	goto a
aI:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	cf = 0
	bg = ce
	aK = cf
	aL = p
	aM = cf
	goto X
a3:
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e2)+112))
	if ci == 0 {
		al = 0
		v = al
		r = p
		w = cg
		x = ch
		y = al
		z = aJ
		A = al
		B = al
		C = al
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = e3
	aK = -1
	aL = aJ
	aM = ci
	goto X
C:
	O = h
	P = d1
	Q = 592
	R = d
	S = n
	T = e
	U = i
	V = d2
	W = l
	goto k
a4:
	d6 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto C
Y:
	ay = h
	az = d4
	aA = d5
	aB = e
	aC = i
	goto j
a5:
	d4 = bC
	d5 = 592
	goto Y
Z:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d3 <= 1073741823 {
		goto a4
	}
	goto C
aa:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto ab
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	f5 = Fn1762(m)
	a = m.M
	if f5 != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	dZ = m.G1
	if E != 0 {
		goto a7
	}
	d0 = 24710
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ + d0
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, dZ+49421, b+48)
	a = m.M
a6:
	bC = 0
	if E == bC {
		goto a5
	}
	d1 = bC
	d2 = 0
	goto Z
ac:
	v = 0
	r = dT
	w = dU
	x = f
	y = c
	z = d
	A = j
	B = dV
	C = e
	goto a
ad:
	dT = dR
	dU = 595
	dV = dS
	goto ac
D:
	v = bA
	r = k
	w = bB
	x = f
	y = c
	z = d
	A = j
	B = F
	C = e
	goto a
ae:
	bA = 0
	bB = 596
	goto D
a9:
	dT = k
	dU = 603
	dV = H
	goto ac
h:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		I = b
		ad = i
		ae = h
		af = J
		ag = l
		ah = n
		ai = e
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
	I = b
	ad = i
	ae = h
	af = J
	ag = l
	ah = n
	ai = e
	goto S
aJ:
	co = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if co != 0 {
		g = co
		ao = t
		goto aL
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto h
	}
	e7 = m.G22
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = Fn1661(m, cp, e8)
	a = m.M
	if e9 != 0 {
		goto ba
	}
	d4 = 0
	d5 = 592
	goto Y
M:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cn + 1
	bk = bj
	goto N
aK:
	if ck <= t {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cm {
		bk = bi
		goto N
	}
	cn = cm
	bj = bi
	goto M
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
R:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	c = cN
	f = cP
	goto i
bb:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto ag
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	fk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	E = m.T0[bp].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if E != 0 {
		goto bc
	}
	dW = 0
	goto aa
ah:
	v = 0
	r = g
	w = 592
	x = i
	y = h
	z = d
	A = l
	B = n
	C = e
	goto a
aN:
	q = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if q != 0 {
		goto bb
	}
	goto ah
P:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cF + 1
	aq = bo
	ar = cG
	goto Q
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cD {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cD + 1
be:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cE {
		aq = bn
		ar = aP
		goto Q
	}
	bo = bn
	cF = cE
	cG = aP
	goto P
O:
	if ap < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	fd = m.G1
	fe = m.G25
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, fd+98363, b+16)
	a = m.M
	goto ah
aM:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cz == 2 {
		goto bd
	}
	ap = cz
	goto O
bf:
	bm = 0
	cA = 592
	if ap < bm {
		v = bm
		r = g
		w = cA
		x = i
		y = h
		z = d
		A = l
		B = n
		C = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	cB = m.G1
	if ap != 0 {
		goto bg
	}
	cC = 24710
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB + cC
	fh = m.G25
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, cB+49421, b+32)
	a = m.M
	v = bm
	r = g
	w = cA
	x = i
	y = h
	z = d
	A = l
	B = n
	C = e
	goto a
bg:
	cC = 98896
	goto bh
bc:
	as = m.T0[bp].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if as == 0 {
		dW = 1
		goto aa
	}
	fl = m.T0[bp].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	fm = Fn1761(m, fl)
	a = m.M
	if !(0 <= fm) {
		d1 = as
		d2 = q
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		c = as
		f = E
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		c = as
		f = E
		goto i
	}
	cN = as
	cO = q
	cP = E
	goto R
E:
	u = bt
	s = n
l:
	if aR != 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fD = m.G20
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fC != fD {
		goto bj
	}
	if de <= u {
		goto m
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fE+u<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bu)))
	if df < 1073741824 {
		dh = df
		bw = bu
		goto ai
	}
	bx = bu
aj:
	av = u + 1
	F = bx
bk:
	if s == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	dt = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	by = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[43])))
	fR = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, by, fR)
	a = m.M
	if aw == 0 {
		goto bl
	}
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		L = aw
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
	L = aw
ak:
	dx = m.Env.PyObject_IsInstance(m, F, L)
	a = m.M
	if dx != -1 {
		goto bm
	}
	bA = L
	bB = 596
	goto D
aP:
	c1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34])))
	br = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[43])))
	ft = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fs, br, ft)
	a = m.M
	if at == 0 {
		goto bn
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c2 {
		K = at
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c2 + 1
	K = at
al:
	c5 = m.Env.PyObject_IsInstance(m, c, K)
	a = m.M
	if c5 != -1 {
		goto bo
	}
	v = 0
	r = K
	w = 605
	x = f
	y = c
	z = d
	A = l
	B = n
	C = e
	goto a
aQ:
	if l == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = m.G20
	if cW == fp {
		goto bp
	}
	fq = m.G21
	if cW != fq {
		goto bq
	}
bp:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		k = c
		bt = cX
		aR = cX
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
	cZ = 0
	k = c
	bt = cZ
	aR = cZ
	goto E
bq:
	aQ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aQ == 0 {
		O = c
		P = bq
		Q = 595
		R = d
		S = n
		T = e
		U = f
		V = 0
		W = j
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fr)+112))
	if c0 != 0 {
		k = aQ
		bt = -1
		aR = c0
		goto E
	}
	dR = aQ
	dS = n
	goto ad
am:
	ay = c
	az = 0
	aA = 605
	aB = e
	aC = f
	goto j
bn:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto br
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, c3, fv)
	a = m.M
	if fw == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	c4 = Fn1646(m, br)
	a = m.M
	if c4 == 0 {
		goto am
	}
	K = c4
	goto al
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	if c5 == 0 {
		h = c
		t = ao
		i = f
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c8 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	au = m.Env.PyObject_VectorcallMethod(m, fy, b+120, int32(-2147483646), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	bs = 0
	if au == 0 {
		ay = c
		az = bs
		aA = 606
		aB = e
		aC = f
		goto j
	}
	if e == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	fz = m.G5
	if au != fz {
		goto bt
	}
	fA = m.Env.PyObject_DelAttr(m, J, f)
	a = m.M
	dd = m.G5
	if fA != -1 {
		h = c
		t = ao
		e = dd
		i = f
		goto g
	}
	ay = c
	az = bs
	aA = 608
	aB = dd
	aC = f
	goto j
bt:
	fB = m.Env.PyObject_SetAttr(m, J, f, au)
	a = m.M
	if fB != -1 {
		h = c
		t = ao
		e = au
		i = f
		goto g
	}
	O = c
	P = bs
	Q = 610
	R = d
	S = n
	T = au
	U = f
	V = 0
	W = l
	goto k
m:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	if dn == 0 {
		goto bu
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if do != 0 {
		goto bv
	}
bu:
	fI = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = m.G1
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+11081, b)
	a = m.M
	dq = 0
bw:
	bD = c
	bE = dq
	bF = 604
	bG = d
	bH = s
	bI = e
	bJ = f
	bK = j
	goto V
bi:
	di = m.T0[aR].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if di != 0 {
		av = u
		F = di
		goto bk
	}
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto m
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = Fn1661(m, dj, fG)
	a = m.M
	if fH == 0 {
		dR = k
		dS = s
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(bw))) = dh + 1
	bx = bw
	goto aj
bj:
	if de <= u {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+16+u<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dg {
		bx = bv
		goto aj
	}
	dh = dg
	bw = bv
	goto ai
bv:
	dp = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[45])))
	fP = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, fO, j)
	a = m.M
	if dp <= fP {
		h = c
		t = ao
		l = j
		n = s
		i = f
		goto g
	}
	dq = dp
	goto bw
bl:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto bx
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dv, fT)
	a = m.M
	if fU == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dw = Fn1646(m, by)
	a = m.M
	if dw == 0 {
		goto ae
	}
	L = dw
	goto ak
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dy {
		goto aq
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dz
	if dz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	if dx != 0 {
		goto by
	}
	H = F
bz:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dP <= aS {
		goto ar
	}
	if aS <= dP>>1 {
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aS + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(f3+aS<<2))) = H
	u = av
	s = H
	goto l
by:
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dA + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	G = m.Env.PyObject_VectorcallMethod(m, fW, b+120, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dD = 0
	if G == 0 {
		bA = dD
		bB = 597
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	dG = m.G5
	if G == dG {
		u = av
		s = dG
		goto l
	}
	dH = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[43])))
	fY = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bz, fY)
	a = m.M
	if ax == 0 {
		goto bC
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		N = ax
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI + 1
	N = ax
au:
	dL = m.Env.PyObject_IsInstance(m, G, N)
	a = m.M
	if dL != -1 {
		goto bD
	}
	v = N
	r = k
	w = 600
	x = f
	y = c
	z = d
	A = j
	B = G
	C = e
	goto a
av:
	v = dD
	r = k
	w = dO
	x = f
	y = c
	z = d
	A = j
	B = G
	C = e
	goto a
aw:
	dO = 600
	goto av
bC:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bE
	}
	fZ = m.G11
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dJ, f0)
	a = m.M
	if f1 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dK = Fn1646(m, bz)
	a = m.M
	if dK == 0 {
		goto aw
	}
	N = dK
	goto au
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto ax
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	if dL != 0 {
		H = G
		goto bz
	}
	f2 = m.Env.PyList_Extend(m, j, G)
	a = m.M
	if f2 != -1 {
		u = av
		s = G
		goto l
	}
	dO = 601
	goto av
ar:
	f4 = m.Env.PyList_Append(m, j, H)
	a = m.M
	if f4 != -1 {
		u = av
		s = H
		goto l
	}
	goto a9
a7:
	d0 = 98896
	goto a8
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, du, b, c, dv, dw, aY, dx, dy, dz, dA, dB, dC, dD, F, aZ int32
	var dE, dF, dG, ad, a0, a1, a2, a3, K, dH, dI, dJ, dK, a4, a5, a6 int32
	var a7, dL, ae, dM, o, a8, a9, dN, dO, dP, ba, bb, bc, dQ, dR, dS int32
	var bd, p, dT, be, dU, bf, dV, dW, L, af, bg, at, bh, t, dX, bi int32
	var dY, bj, dZ, d0, f, bk, bl, au, bm, d1, j, bn, bo, d2, bp, bq int32
	var ag, av, br, k, bs, bt, N, bu, bv, A, bw, d3, bx, d4, aw, by int32
	var d5, d6, bz, ax, bA, ah, O, d7, d8, d9, ea, bB, bC, bD, ay, bE int32
	var eb, q, bF, ec, ed, r, bG, bH, bI, ee, bJ, bK, az, ai, bL, w int32
	var bM, bN, P, aA, bO, bP, ef, bQ, eg, eh, bR, ei, aB, bS, ej, B int32
	var bT, aC, bU, ek, l, el, em, en, bV, bW, bX, bY, eo, Q, aD, bZ int32
	var b0, G, ep, aj, b1, b2, ak, b3, b4, b5, al, b6, b7, C, b8, eq int32
	var b9, aE, er, ca, es, et, H, aF, eu, ev, ew, ex, R, cb, cc, cd int32
	var ce, aG, cf, cg, ch, ci, ey, am, cj, ck, ez, S, eA, eB, eC, eD int32
	var cl, cm, cn, x, co, aH, cp, eE, n, eF, eG, eH, cq, cr, cs, ct int32
	var eI, T, aI, cu, cv, I, eJ, an, cw, cx, aJ, cy, eK, U, eL, eM int32
	var eN, V, cz, cA, cB, cC, aK, cD, cE, cF, cG, aL, cH, cI, eO, eP int32
	var cJ, ao, cK, cL, aM, cM, cN, y, z, cO, cP, aN, cQ, eQ, cR, eR int32
	var eS, cS, cT, eT, cU, eU, eV, eW, eX, W, cV, eY, eZ, X, e0, e1 int32
	var ap, cW, cX, cY, cZ, aO, aP, aQ, g, u, h, i, s, aq, c0, c1 int32
	var c2, c3, c4, c5, c6, v, aR, e2, c7, c8, aS, c9, Y, da, aT, db int32
	var aU, aV, aW, e3, aX, dc, e4, e5, dd, e6, e7, e8, e9, Z, de, df int32
	var fa, fb, dg, aa, fc, fd, ar, dh, di, D, E, fe, ff, fg, dj, dk int32
	var fh, fi, fj, dl, dm, as, dn, do, dp, ab, ac, dq, dr, d, e, fk int32
	var ds, fl, dt int32
	J = 0
	du = m.G0
	b = du - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		dt = J
	}
al:
	m.G0 = b + 32
	return dt
k:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dt = fl
	goto al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto k
a:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if fk == 0 {
		goto l
	}
	ds = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, ds+49560, e, ds+1003)
	a = m.M
	goto l
m:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		d = l1
		e = ab
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		d = l1
		e = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = l1
	e = ab
	goto a
C:
	dn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dn {
		goto D
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = do
	if do != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	dp = 974
	if f == 0 {
		d = l1
		e = dp
		goto a
	}
	ab = dp
	ac = f
	goto m
b:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	if g == aq {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c4 {
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	if c5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	v = *(*int32)(unsafe.Add(a, uint32(c6)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = aR
	if v == aR {
		goto am
	}
	e2 = m.G5
	if v != e2 {
		goto an
	}
am:
	if v == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	db = 0
	aU = db
	aV = db
	aW = aR
ao:
	Fn1959(m, s, b+24, b+20, b+16)
	a = m.M
	e3 = m.G1
	aX = 0
	dc = 993
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[46])))
	dd = Fn2279(m, e4, e5)
	a = m.M
	if dd < aX {
		D = aX
		E = dc
		goto r
	}
	if dd == 0 {
		goto e
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[47])))
	e9 = m.Env.PyObject_HasAttrWithError(m, e7, e8)
	a = m.M
	switch e9 + 1 {
	case 0:
		D = aX
		E = dc
		goto r
	case 1:
		goto e
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = de + 1
ap:
	df = 994
	fa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dg = 0
	aa = Fn2378(m, fa, fb, dg)
	a = m.M
	if aa == dg {
		D = Z
		E = df
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ar = m.Env.PyObject_VectorcallMethod(m, fd, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1910(m, Z)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	if ar != 0 {
		goto aq
	}
	D = 0
	E = df
r:
	Fn1960(m, s, aU, aW, aV)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1910(m, fe)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1910(m, ff)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1910(m, fg)
	a = m.M
	if D != 0 {
		goto ar
	}
	d = s
	e = E
	goto a
s:
	g = aO
	u = aP
	h = aQ
	i = 0
	goto b
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cQ {
		cR = aN
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cQ + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = eQ
as:
	Fn1910(m, cP)
	a = m.M
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[46])))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	cT = 993
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cU = Fn2279(m, eT, eS)
	a = m.M
	if cU < cS {
		d = l1
		e = cT
		goto a
	}
	if cU == 0 {
		goto f
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[47])))
	eX = m.Env.PyObject_HasAttrWithError(m, eV, eW)
	a = m.M
	switch eX + 1 {
	case 0:
		d = l1
		e = cT
		goto a
	case 1:
		goto f
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cV + 1
at:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = Fn2378(m, eY, eZ, 0)
	a = m.M
	if X != 0 {
		goto au
	}
	ab = 994
	ac = W
	goto m
c:
	cO = 0
	g = cO
	u = y
	h = z
	i = cO
	goto b
t:
	bA = l2
	ah = ax
u:
	switch ah {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = Fn2378(m, eO, eP, 1)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	y = 990
	z = 0
	goto c
G:
	a7 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[49])))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, dL, ae, dM)
	a = m.M
	if a6 == 0 {
		goto ay
	}
	if o == 0 {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		t = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	t = o
H:
	dX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[50])))
	dY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bj == 0 {
		goto aA
	}
	dZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	f = dZ
aB:
	if f != 0 {
		goto aC
	}
	as = t
	goto C
ak:
	if l2 != 0 {
		goto aD
	}
	y = 989
	z = 0
	goto c
aj:
	if l2 != 0 {
		goto aE
	}
	y = 986
	z = 0
	goto c
ai:
	dw = m.G5
	if l2 == dw {
		goto aF
	}
	aY = 970
	if l2 == 0 {
		d = l1
		e = aY
		goto a
	}
	dx = m.G1
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+64609)
	a = m.M
	d = l1
	e = aY
	goto a
aF:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[47])))
	dD = m.Env.PyObject_HasAttrWithError(m, dB, dC)
	a = m.M
	switch dD + 1 {
	case 0:
		d = l1
		e = 971
		goto a
	case 1:
		goto g
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	ad = m.Env.PyObject_VectorcallMethod(m, dG, b, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if ad != 0 {
		goto aH
	}
	d = l1
	e = 972
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = m.G31
	if K == dH {
		goto J
	}
	dI = m.G30
	if K == dI {
		goto J
	}
	dJ = m.G5
	if K != dJ {
		goto aI
	}
J:
	dK = m.G31
	a6 = base.B2i32(K == dK)
	goto G
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
aI:
	a4 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= a4 {
		a6 = a4
		goto G
	}
	d = l1
	e = 975
	goto a
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5 + 1
aJ:
	ax = 1
	goto t
aD:
	ax = 2
	goto t
aK:
	if j != 0 {
		as = j
		goto C
	}
	ab = 974
	ac = f
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	d3 = m.G38
	bx = Fn1968(m, d3, b+4, -2147483647, bw)
	a = m.M
	if bx != 0 {
		goto aL
	}
	d = l1
	e = 977
	goto a
K:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	A = bv
	goto d
ay:
	if o == 0 {
		goto aM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		p = o
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	p = o
L:
	dT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[50])))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bf == 0 {
		goto aN
	}
	dV = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, p, be)
	a = m.M
	L = dV
aO:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if L == 0 {
		goto aP
	}
	if 1073741823 < af {
		A = L
		goto d
	}
	bg = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		A = L
		goto d
	}
	bu = p
	bv = L
	goto K
az:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto M
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, a9, dO)
	a = m.M
	if dP != 0 {
		goto aQ
	}
	d = l1
	e = 974
	goto a
M:
	ba = Fn1978(m, ae)
	a = m.M
	if ba != 0 {
		t = ba
		goto H
	}
	d = l1
	e = 974
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aM:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto N
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bc, dR)
	a = m.M
	if dS != 0 {
		goto aR
	}
	d = l1
	e = 975
	goto a
N:
	bd = Fn1978(m, ae)
	a = m.M
	if bd != 0 {
		p = bd
		goto L
	}
	d = l1
	e = 975
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aN:
	dW = m.Env.PyObject_GetAttr(m, p, be)
	a = m.M
	L = dW
	goto aO
aP:
	at = 975
	if 1073741823 < af {
		d = l1
		e = at
		goto a
	}
	bh = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		d = l1
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = l1
	e = at
	goto a
aA:
	d0 = m.Env.PyObject_GetAttr(m, t, bi)
	a = m.M
	f = d0
	goto aB
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		j = au
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = d1
aS:
	bn = Fn2407(m, f, j)
	a = m.M
	if bn < 0 {
		goto aK
	}
	if bn == 0 {
		goto aT
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = f
	av = d2
aV:
	if 1073741823 < av {
		k = ag
		goto v
	}
	br = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		k = ag
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ag
v:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N <= 1073741823 {
		goto aW
	}
	A = k
	goto d
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bp <= 1073741823) {
		k = j
		goto v
	}
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	ag = j
	av = bq
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	if N == 1073741823 {
		A = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		A = k
		goto d
	}
	bu = k
	bv = k
	goto K
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	d4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[46])))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		bz = aw
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[46])))
	bz = d6
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	ax = 0
	goto t
aY:
	bA = ey
	ah = 1
	goto u
ax:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cJ
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Q:
	ah = 0
	goto u
aZ:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	Fn1910(m, ez)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eA = m.G31
	if S == eA {
		goto R
	}
	eB = m.G30
	if S == eB {
		goto R
	}
	eC = m.G5
	if S != eC {
		goto a0
	}
R:
	eD = m.G31
	cn = base.B2i32(S == eD)
a1:
	if cn != 0 {
		goto a2
	}
	cP = 0
	goto F
av:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d7 = m.G31
	if O == d7 {
		goto S
	}
	d8 = m.G30
	if O == d8 {
		goto S
	}
	d9 = m.G5
	if O != d9 {
		goto a3
	}
S:
	ea = m.G31
	bD = base.B2i32(O == ea)
a4:
	if bD == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bE {
		q = ay
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bE + 1
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = eb
a5:
	bF = 982
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = Fn2389(m, ec, ed)
	a = m.M
	if r != 0 {
		goto a6
	}
	aO = q
	aP = bF
	aQ = 0
	goto s
T:
	aB = 985
	bS = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = m.Env.PyMemoryView_FromObject(m, ej)
	a = m.M
	if B != 0 {
		goto a7
	}
	bT = 0
	g = bT
	u = aB
	h = bT
	i = bS
	goto b
a6:
	bG = 0
	bH = Fn2407(m, q, r)
	a = m.M
	if bH < bG {
		g = q
		u = bF
		h = bG
		i = r
		goto b
	}
	if bH == 0 {
		goto a8
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bI + 1
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	az = ee
	ai = q
ba:
	if 1073741823 < az {
		w = ai
		goto x
	}
	bL = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		w = ai
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = ai
x:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	if P == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	ef = m.G1
	bQ = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[46])))
	bR = Fn2408(m, eg, eh)
	a = m.M
	if bQ <= bR {
		goto bb
	}
	y = 983
	z = bQ
	goto c
bc:
	y = 981
	z = bB
	goto c
a3:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if bC < bB {
		goto bc
	}
	bD = bC
	goto a4
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(bJ <= 1073741823) {
		w = r
		goto x
	}
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	az = bK
	ai = r
	goto ba
bb:
	if bR == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cP = ei
	goto F
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		l = aC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ek
bd:
	el = m.G5
	if l == el {
		aj = 2147483647
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en&1 == 0 {
		goto be
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bW = int32(uint32(bV) >> 3)
	switch bW {
	case 0:
		aj = bW
		goto z
	case 1:
		goto bf
	default:
	}
	eo = m.Env.PyLong_AsSsize_t(m, l)
	a = m.M
	G = eo
h:
	if G != -1 {
		aj = G
		goto z
	}
bg:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		g = B
		u = aB
		h = l
		i = bS
		goto b
	}
	aj = -1
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto W
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ak = 0
	b3 = m.Env.PySequence_GetSlice(m, B, ak, aj)
	a = m.M
	if b3 == ak {
		aO = B
		aP = aB
		aQ = ak
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b3
	if al == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
bh:
	eq = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[51])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if ca == 0 {
		goto bi
	}
	es = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aE, b9)
	a = m.M
	H = es
bj:
	aF = 986
	if H == 0 {
		aO = C
		aP = aF
		aQ = ak
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	R = m.Env.PyObject_VectorcallMethod(m, ex, b, int32(-2147483644), int32(0))
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	aG = 0
	if R == aG {
		y = aF
		z = aG
		goto c
	}
	cf = Fn2298(m, l0, R, b+28)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if cf == 1 {
		goto bk
	}
	ci = 0
	if cf != 0 {
		g = ci
		u = aF
		h = aG
		i = ci
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aY
be:
	Q = m.Env.PyNumber_Index(m, l)
	a = m.M
	if Q == 0 {
		goto bg
	}
	aD = Fn2289(m, Q)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		G = aD
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		G = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = aD
	goto h
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bV&2 != 0 {
		goto bl
	}
	bY = bX
bm:
	G = bY
	goto h
bl:
	bY = 0 - bX
	goto bm
bi:
	et = m.Env.PyObject_GetAttr(m, aE, b9)
	a = m.M
	H = et
	goto bj
bk:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
a2:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = co + 1
bn:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		n = aH
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = eE
bo:
	eF = m.G5
	if n == eF {
		an = 2147483647
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+87)))
	if eH&1 == 0 {
		goto bp
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cr = int32(uint32(cq) >> 3)
	switch cr {
	case 0:
		an = cr
		goto i
	case 1:
		goto bq
	default:
	}
	eI = m.Env.PyLong_AsSsize_t(m, n)
	a = m.M
	I = eI
j:
	if I != -1 {
		an = I
		goto i
	}
br:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		an = -1
		goto i
	}
	g = n
	u = 989
	h = 0
	i = x
	goto b
bs:
	y = 987
	z = cl
	goto c
a0:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if cm < cl {
		goto bs
	}
	cn = cm
	goto a1
i:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	aJ = 989
	cy = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = m.Env.PySequence_GetSlice(m, eK, cy, an)
	a = m.M
	if U != 0 {
		goto bt
	}
	g = 0
	u = aJ
	h = cy
	i = x
	goto b
bp:
	T = m.Env.PyNumber_Index(m, n)
	a = m.M
	if T == 0 {
		goto br
	}
	aI = Fn2289(m, T)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		I = aI
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		I = aI
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	I = aI
	goto j
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cq&2 != 0 {
		goto bu
	}
	ct = cs
bv:
	I = ct
	goto j
bu:
	ct = 0 - cs
	goto bv
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	V = m.Env.PyObject_VectorcallMethod(m, eN, b, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	aK = 0
	if V == aK {
		y = aJ
		z = aK
		goto c
	}
	cD = Fn2298(m, l0, V, b+28)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if cD == 1 {
		goto aZ
	}
	cG = 0
	if cD != 0 {
		g = cG
		u = aJ
		h = aK
		i = cG
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = 2
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	ap = m.Env.PyObject_VectorcallMethod(m, e1, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1910(m, W)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if ap == 0 {
		d = l1
		e = 994
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cY {
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cZ
	if cZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
an:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
bw:
	Y = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Y != 0 {
		goto bx
	}
	aT = 0
ah:
	aU = aS
	aV = aT
	aW = v
	goto ao
bx:
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		aT = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = da + 1
	aT = Y
	goto ah
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if dl <= 1073741823 {
		goto by
	}
	d = s
	e = E
	goto a
e:
	Fn1960(m, s, aU, aW, aV)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2003(m, s, fh, fi, fj)
	a = m.M
	d = s
	e = u
	goto a
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dj {
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dk
	if dk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
by:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	if dm != 0 {
		d = s
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = s
	e = E
	goto a
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dC, b, dD, aB, aC, a3, dE, dF, w, ad, dG, dH, dI, ae, a4 int32
	var d, a5, dJ, aD, dK, K, a6, af, dL, dM, dN, a7, a8, a9, dO, dP int32
	var dQ, ba, k, dR, bb, dS, bc, dT, dU, l, bd, be, dV, dW, aE, aF int32
	var bf, bg, bh, bi, L, y, bj, bk, c, bl, bm, bn, bo, bp, bq, dX int32
	var dY, h, br, bs, bt, dZ, d0, d1, d2, bu, bv, bw, bx, by, bz, aG int32
	var d3, d4, i, bA, bB, d5, d6, d7, d8, bC, bD, bE, bF, bG, z, d9 int32
	var ea, r, eb, bH, bI, aH, bJ, bK, ec, ed, ee, ef, aI, N, aJ, bL int32
	var bM, eg, bN, bO, bP, aK, O, aL, bQ, bR, bS, bT, eh, bU, bV, ei int32
	var aM, P, aN, bW, bX, f, bY, ag, bZ, b0, aO, ej, ek, s, b1, b2 int32
	var el, aP, em, b3, en, eo, ep, eq, A, b4, b5, b6, er, es, ah, b7 int32
	var b8, b9, ca, aQ, cb, cc, et, cd, eu, ce, ev, ew, B, cf, cg, ex int32
	var ch, ey, ci, ez, cj, eA, eB, x, ck, eC, ai, eD, eE, eF, cl, C int32
	var cm, cn, eG, eH, Q, co, cp, cq, eI, eJ, aj, cr, cs, ct, cu, cv int32
	var cw, eK, cx, eL, cy, eM, eN, g, eO, eP, eQ, eR, cz, cA, cB, cC int32
	var cD, eS, aR, eT, R, cE, cF, eU, eV, eW, cG, n, eX, cH, eY, cI int32
	var eZ, e0, j, cJ, cK, cL, cM, cN, cO, e1, cP, e2, cQ, e3, e4, D int32
	var cR, e5, e6, aS, aT, cS, cT, cU, cV, cW, E, S, cX, e, cY, cZ int32
	var c0, c1, c2, c3, c4, aU, e7, c5, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, ak, c6, o, c7, fj, fk, fl, c8, c9, T, da, db, dc int32
	var fm, fn, al, dd, de, df, dg, dh, di, U, dj, dk, aV, aW, aX, aY int32
	var am, an, V, ao, ap, dl, dm, F, G, H, I, J, dn, do, W, X int32
	var Y, Z, aq, ar, as, at, dp, dq, aa, ab, au, dr, av, aw, ds, dt int32
	var ax, p, q, du, dv, aZ, fo, ay, a0, az, a1, dw, t, u, dx, dy int32
	var v, aA, dz, dA, dB, ac int32
	var fp int64
	_, _ = dI, dN
	a2 = 0
	dC = m.G0
	b = dC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	dD = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	if l3 == a2 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto c
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 39743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 98896
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, af+98279, b)
	a = m.M
c:
	dB = m.G1
	Fn2786(m, dB+39724, 9, dB+1396)
	a = m.M
	ac = 0
g:
	m.G0 = b + 96
	return ac
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		ac = v
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		ac = v
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		ac = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ac = v
	goto g
f:
	if t == 0 {
		v = u
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		v = u
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	if dy != 0 {
		v = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = u
	goto e
A:
	if 1073741823 < a0 {
		t = ay
		u = az
		goto f
	}
	dw = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dw
	if dw != 0 {
		t = ay
		u = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	t = ay
	u = az
	goto f
B:
	fo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ay = dv
	a0 = fo
	az = 0
	a1 = aZ
	goto A
b:
	du = m.G1
	Fn2786(m, du+39724, q, du+1396)
	a = m.M
	dv = p
	aZ = c
	goto B
h:
	p = 0
	q = ax
	goto b
C:
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		ax = aw
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		ax = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ax = aw
	goto h
i:
	dr = m.G1
	Fn2786(m, dr+39724, au, dr+1396)
	a = m.M
	if ab != 0 {
		dv = aa
		aZ = ab
		goto B
	}
	t = aa
	u = 0
	goto f
D:
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		aa = aq
		ab = ar
		au = at
		goto i
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		aa = aq
		ab = ar
		au = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aa = aq
	ab = ar
	au = at
	goto i
j:
	if Y == 0 {
		aa = W
		ab = X
		au = Z
		goto i
	}
	aq = W
	ar = X
	as = Y
	at = Z
	goto D
k:
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		W = F
		X = H
		Y = I
		Z = J
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		W = F
		X = H
		Y = I
		Z = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	W = F
	X = H
	Y = I
	Z = J
	goto j
p:
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if an == 0 {
		W = am
		X = c
		Y = ao
		Z = ap
		goto j
	}
	F = am
	G = an
	H = c
	I = ao
	J = ap
	goto k
q:
	am = 0
	an = aV
	V = aW
	ao = aX
	ap = aY
	goto p
F:
	F = 0
	G = c
	H = c
	I = x
	J = ck
	goto k
r:
	p = 0
	q = 22
	goto b
l:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if dj <= 1073741823 {
		goto as
	}
	t = U
	u = c
	goto f
at:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	e1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[58])))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cQ == 0 {
		goto au
	}
	e3 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	D = e3
av:
	if D != 0 {
		goto aw
	}
	cR = 0
	aV = cR
	aW = j
	aX = cR
	aY = 22
	goto q
H:
	cM = 0
	F = cM
	G = cJ
	H = cK
	I = cM
	J = cL
	goto k
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
ay:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ek, b+80, int32(-2147483647), aO)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if s != 0 {
		goto az
	}
	aq = aO
	ar = c
	as = c
	at = 16
	goto D
J:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if bE != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G20
	ea = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[60])))
	if z != d9 {
		goto aA
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eb == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bH + 1
aB:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
L:
	av = bD
	aw = 12
	goto C
M:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if bw == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aC:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	i = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483647), aG)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if i == 0 {
		p = aG
		q = bt
		goto b
	}
	d5 = m.G31
	if i == d5 {
		goto P
	}
	d6 = m.G30
	if i == d6 {
		goto P
	}
	d7 = m.G5
	if i != d7 {
		goto aD
	}
P:
	d8 = m.G31
	bE = base.B2i32(i == d8)
	goto J
s:
	bv = m.G1
	Fn2786(m, bv+39724, 10, bv+1396)
	a = m.M
	v = 0
	goto e
t:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[57])))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto aE
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	l = dT
aF:
	if l != 0 {
		goto aG
	}
	cJ = k
	cK = 0
	cL = 10
	goto H
aH:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aI
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, a9, dP)
	a = m.M
	if dQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	ba = Fn2792(m, aD)
	a = m.M
	if ba == 0 {
		goto s
	}
	k = ba
	goto t
aJ:
	if w == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
u:
	a5 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	dK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aD, dK)
	a = m.M
	if K == 0 {
		goto aH
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		k = K
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	k = K
	goto t
y:
	if l2 != 1 {
		goto ar
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	d = ae
	goto u
z:
	dE = m.G1
	dF = Fn2826(m, l3, l1+l2<<2, b+80, b+64, l2, aB, dE+39743)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dF < 0 {
		goto aJ
	}
	if l2 != 0 {
		d = w
		goto u
	}
	if w != 0 {
		d = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 39743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 98896
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, ad+98279, b+32)
	a = m.M
	goto c
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	goto z
aE:
	dU = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	l = dU
	goto aF
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto Q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G43
	if dV == dW {
		goto aM
	}
	L = l
	y = 0
	bj = b + 84
	bk = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	c = Fn2785(m, L, bj, bk)
	a = m.M
	if y == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if c == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
aO:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, dY, b+80, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bt = 12
	if h == 0 {
		ax = bt
		goto h
	}
	dZ = m.G31
	if h == dZ {
		goto T
	}
	d0 = m.G30
	if h == d0 {
		goto T
	}
	d1 = m.G5
	if h != d1 {
		goto aP
	}
T:
	d2 = m.G31
	bw = base.B2i32(h == d2)
	goto M
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto U
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	L = aE
	y = aF
	bj = b + 80
	bk = 2
	goto aN
aP:
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bu {
		bw = bu
		goto M
	}
	bD = h
	goto L
aD:
	bC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bC {
		bE = bC
		goto J
	}
	bD = i
	goto L
n:
	p = ag
	q = 14
	goto b
a:
	bY = 0
	if bY <= f {
		goto d
	}
	ag = bY
	goto n
m:
	aM = 0
	P = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if P == aM {
		ag = aM
		goto n
	}
	aN = m.Env.PyObject_SetItem(m, c, P, r)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		f = aN
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		f = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = aN
	goto a
aA:
	ec = m.G9
	if z != ec {
		goto aS
	}
	ed = m.G9
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aI = 0
	N = m.Env.PyLong_FromSsize_t(m, aI)
	a = m.M
	if N == aI {
		ag = aI
		goto n
	}
	aJ = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, N, r)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		f = aJ
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		f = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = aJ
	goto a
aS:
	eg = *(*int32)(unsafe.Add(a, uint32(z)+84))
	bN = eg & 96
	if bN == 32 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bO == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if bP == 0 {
		goto w
	}
	aK = 0
	O = m.Env.PyLong_FromSsize_t(m, aK)
	a = m.M
	if O == aK {
		ag = aK
		goto n
	}
	aL = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, O, r)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		f = aL
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		f = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = aL
	goto a
w:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if bT != 0 {
		eh = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, r)
		a = m.M
		f = eh
		goto a
	}
aT:
	if bN != 32 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bU == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto m
	}
	ei = Fn2827(m, c, bV, 0, r)
	a = m.M
	f = ei
	goto a
az:
	el = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[62])))
	em = m.G5
	if aP == em {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	eo = m.G17
	if b3 == eo {
		goto V
	}
	if en&268435456 == 0 {
		goto V
	}
aU:
	ep = m.Env.PyNumber_Remainder(m, aP, s)
	a = m.M
	A = ep
aV:
	if A != 0 {
		goto aW
	}
	aV = 0
	aW = s
	aX = c
	aY = 16
	goto q
V:
	eq = m.Env.PyUnicode_Format(m, aP, s)
	a = m.M
	A = eq
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	b6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	es = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, es, b+80, int32(-2147483645), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	aQ = 0
	if ah == 0 {
		p = aQ
		q = 16
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	et = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[65])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if ce == 0 {
		goto aX
	}
	ev = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	B = ev
aY:
	if B != 0 {
		goto aZ
	}
	p = aQ
	q = 18
	goto b
aX:
	ew = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	B = ew
	goto aY
aZ:
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto aa
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	ex = m.G5
	if B == ex {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a0:
	ey = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[65])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cj == 0 {
		goto a1
	}
	eA = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	x = eA
a2:
	ck = 19
	if x != 0 {
		goto a3
	}
	F = 0
	G = c
	H = c
	I = 0
	J = ck
	goto k
o:
	eK = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[58])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cy == 0 {
		goto a4
	}
	eM = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	g = eM
a5:
	if g != 0 {
		goto a6
	}
	p = aQ
	q = 21
	goto b
a1:
	eB = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	x = eB
	goto a2
a3:
	eC = m.G1
	ai = m.Env.PyObject_Repr(m, x)
	a = m.M
	if ai == 0 {
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[66])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eF = m.G17
	if eE == eF {
		C = ai
		goto a7
	}
	cl = Fn2828(m, ai, eD)
	a = m.M
	if cl == 0 {
		goto F
	}
	C = cl
a7:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[67])))
	Q = m.Env.PyUnicode_Concat(m, eH, C)
	a = m.M
	if Q == 0 {
		aV = c
		aW = C
		aX = 0
		aY = 19
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	cq = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, eJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if aj == 0 {
		p = 0
		q = 19
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto o
a4:
	eN = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	g = eN
	goto a5
a6:
	eO = m.G31
	if g == eO {
		goto af
	}
	eP = m.G30
	if g == eP {
		goto af
	}
	eQ = m.G5
	if g != eQ {
		goto a8
	}
af:
	eR = m.G31
	cA = base.B2i32(g == eR)
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if cA != 0 {
		goto ba
	}
	U = 0
	goto l
a8:
	cz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cz {
		cA = cz
		goto a9
	}
	av = g
	aw = 21
	goto C
ba:
	cD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[55])))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[69])))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aR, eT)
	a = m.M
	if R == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		n = R
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
	n = R
ah:
	eX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[70])))
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cI == 0 {
		goto bc
	}
	eZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, n, cH)
	a = m.M
	j = eZ
bd:
	if j != 0 {
		goto at
	}
	cJ = n
	cK = c
	cL = 22
	goto H
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto be
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cF, eV)
	a = m.M
	if eW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cG = Fn2792(m, aR)
	a = m.M
	if cG == 0 {
		goto r
	}
	n = cG
	goto ah
bc:
	e0 = m.Env.PyObject_GetAttr(m, n, cH)
	a = m.M
	j = e0
	goto bd
au:
	e4 = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	D = e4
	goto av
aw:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e6 = m.G43
	if e5 == e6 {
		goto bf
	}
	cW = b + 84
	E = 0
	S = j
	cX = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	e = Fn2785(m, S, cW, cX)
	a = m.M
	if E == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	if e == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bh:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G17
	if aU != e7 {
		goto bi
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		o = e
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
	o = e
ak:
	c7 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	fl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c8 = 7
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	T = Fn2829(m, b+80, 3, fl+c8, c9<<25>>31+int32(uint32(c9)>>2)&c8)
	a = m.M
	if T != 0 {
		goto bj
	}
	am = e
	an = o
	V = c
	ao = 0
	ap = 23
	goto p
bf:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cT {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cT + 1
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto al
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	cW = b + 80
	E = aT
	S = aS
	cX = 2
	goto bg
bi:
	e8 = m.G36
	if aU != e8 {
		goto bm
	}
	e9 = m.G36
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+44))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ak = fb
am:
	if ak != 0 {
		o = ak
		goto ak
	}
	c6 = 0
	am = e
	an = c6
	V = c
	ao = c6
	ap = 23
	goto p
bm:
	fc = m.G35
	if aU == fc {
		fd = m.G35
		fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
		ff = m.T0[fe].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ak = ff
		goto am
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[66])))
	fi = m.Env.PyObject_Format(m, e, fh)
	a = m.M
	ak = fi
	goto am
bj:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	dc = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	al = m.Env.PyObject_VectorcallMethod(m, fn, b+68, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ao
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto ap
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	if al == 0 {
		p = e
		q = 23
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dh {
		U = e
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = di
	if di != 0 {
		U = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = e
	goto l
as:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	ay = U
	a0 = dk
	az = c
	a1 = c
	goto A
}
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, aV, dF, ab, aW, ax, aX, ay, aY, dG, dH, az, aZ, aA, a0 int32
	var ac, dI, dJ, dK, dL, dM, a1, aB, aC, a2, dN, a3, a4, aD, u, v int32
	var dO, dP, dQ, dR, a5, dS, a6, J, d, dT, a7, dU, dV, p, a8, dW int32
	var aE, dX, K, a9, ba, dY, dZ, d0, bb, j, d1, bc, d2, bd, d3, d4 int32
	var w, be, bf, bg, bh, bi, bj, bk, d5, bl, bm, d6, d7, q, bn, d8 int32
	var aF, d9, L, bo, bp, ea, eb, ec, bq, k, ed, br, ee, bs, ef, eg int32
	var x, bt, bu, bv, bw, bx, by, aG, eh, ei, bz, ej, ek, N, ad, bA int32
	var bB, aH, bC, el, bD, em, bE, en, eo, l, ep, bF, eq, bG, er, es int32
	var g, bH, aI, bI, bJ, aJ, et, bK, bL, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, ae, eF, aK, af, bM, i, bN, eG, eH, eI, bO, bP int32
	var O, bQ, bR, bS, eJ, eK, P, bT, bU, bV, ag, bW, bX, aL, bY, eL int32
	var bZ, b0, eM, eN, b1, b2, eO, b3, eP, b4, eQ, eR, y, b5, b6, eS int32
	var eT, b7, eU, b8, eV, eW, h, b9, ca, aM, eX, eY, ah, cb, aN, cc int32
	var cd, ce, cf, cg, eZ, e0, ch, e1, ci, e2, e3, e4, e5, cj, aO, ck int32
	var e6, aP, e7, Q, cl, cm, e8, e9, fa, cn, n, fb, co, fc, cp, fd int32
	var fe, o, ai, aj, cq, cr, cs, ff, fg, aQ, aR, ct, cu, cv, cw, z int32
	var R, cx, cy, cz, c, cA, cB, cC, cD, cE, cF, fh, fi, A, cG, cH int32
	var cI, cJ, cK, cL, ak, fj, cM, fk, cN, fl, fm, B, cO, fn, fo, r int32
	var cP, cQ, cR, cS, fp, cT, fq, cU, fr, fs, cV, cW, cX, cY, ft, cZ int32
	var fu, c0, fv, fw, C, fx, fy, s, c1, c2, c3, c4, fz, c5, fA, c6 int32
	var fB, fC, c7, c8, c9, da, db, t, dc, dd, de, df, dg, aS, aT, aU int32
	var dh, di, dj, dk, dl, al, S, am, an, ao, dm, dn, D, E, F, G int32
	var do, dp, T, U, V, W, X, Y, dq, dr, ap, aq, ar, e, f, ds int32
	var H, I, dt, du, as, dv, dw, at, dx, dy, Z, au, fD, fE, fF, av int32
	var dz, dA, aw, dB, dC, dD, aa int32
	var fG int64
	_, _ = dK, fF
	dE = m.G0
	b = dE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	fG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fG
	if l3 == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto r
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto s
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 66098
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 24710
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+98279, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
h:
	dD = m.G1
	Fn5106(m, dD+66073, 49, dD+883)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 66098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 24710
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, au+98279, b+32)
	a = m.M
	goto d
ag:
	Z = u + 2
	goto c
ah:
	Z = u + 3
	goto c
g:
	dS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[75])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if a7 == 0 {
		goto ai
	}
	dU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	p = dU
aj:
	if p != 0 {
		goto ak
	}
	e = 0
	f = 51
a:
	ds = m.G1
	Fn5106(m, ds+66073, f, ds+883)
	a = m.M
	H = e
	I = 0
t:
	if H == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dv {
		goto j
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dw
	if dw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		aa = I
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		aa = I
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		aa = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = I
	goto f
u:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		aD = l2
		goto al
	}
	aB = l2
	aC = b + 64 + l2<<2
	a2 = a1
am:
	dN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dN == 0 {
		Z = aB
		goto c
	}
	a3 = aB + 1
	a4 = a2 + -1
	if a4 != 0 {
		aB = a3
		aC = aC + 4
		a2 = a4
		goto am
	}
	aD = a3
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	u = aD
	v = b + 64 + aD<<2
an:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if dO == 0 {
		Z = u
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dP != 0 {
		goto ao
	}
	Z = u + 1
	goto c
ad:
	dL = m.G1
	dM = Fn5200(m, l3, aW, b+80, b+64, l2, ab, dL+66098)
	a = m.M
	if dM < 0 {
		goto d
	}
	goto u
r:
	if l2 != 2 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto g
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dG = m.G1
	dH = Fn5200(m, l3, aW, b+80, b+64, l2, ab, dG+66098)
	a = m.M
	if dH < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto s
ao:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ == 0 {
		goto ag
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dR == 0 {
		goto ah
	}
	a5 = u + 4
	if a5 != 2 {
		u = a5
		v = v + 16
		goto an
	}
	goto g
ai:
	dV = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	p = dV
	goto aj
ak:
	a8 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[76])))
	aE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
	dX = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aE, dX)
	a = m.M
	if K == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		j = K
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
	j = K
v:
	d1 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[78])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bd == 0 {
		goto au
	}
	d3 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, j, bc)
	a = m.M
	w = d3
av:
	if w != 0 {
		goto aw
	}
	aS = p
	aT = j
	aU = 51
w:
	dh = 0
	al = dh
	S = aS
	am = aT
	an = dh
	ao = aU
x:
	dm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if am == 0 {
		T = al
		U = an
		V = ao
		goto k
	}
	D = al
	E = am
	F = an
	G = ao
l:
	do = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < do {
		T = D
		U = F
		V = G
		goto k
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dp
	if dp != 0 {
		T = D
		U = F
		V = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = D
	U = F
	V = G
k:
	if T == 0 {
		e = U
		f = V
		goto a
	}
	W = T
	X = U
	Y = V
z:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		e = X
		f = Y
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		e = X
		f = Y
		goto a
	}
	ap = W
	aq = X
	ar = Y
m:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	f = ar
	goto a
A:
	dl = 0
	al = di
	S = dj
	am = dl
	an = dl
	ao = dk
	goto x
B:
	di = 0
	dj = p
	dk = 51
	goto A
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto ax
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ba, dZ)
	a = m.M
	if d0 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bb = Fn5109(m, aE)
	a = m.M
	if bb == 0 {
		goto B
	}
	j = bb
	goto v
au:
	d4 = m.Env.PyObject_GetAttr(m, j, bc)
	a = m.M
	w = d4
	goto av
C:
	W = q
	X = 0
	Y = 52
	goto z
aw:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == w {
		goto ay
	}
	d5 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[75])))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if bm == 0 {
		goto az
	}
	d6 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	q = d6
aA:
	if q != 0 {
		goto aB
	}
	e = 0
	f = 52
	goto a
G:
	e = 0
	f = 66
	goto a
aC:
	df = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = df
	dg = 0
	if df != 0 {
		e = dg
		f = aj
		goto a
	}
	ap = ai
	aq = dg
	ar = aj
	goto m
b:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		H = t
		I = dc
		goto t
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	H = t
	I = de
	goto t
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ff = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fg = m.G43
	if ff == fg {
		goto aE
	}
	z = 0
	R = o
	cx = b + 84
	cy = -2147483648
aF:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	c = Fn5105(m, R, cx, cy)
	a = m.M
	if z == cz {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	if cD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if c != 0 {
		goto aG
	}
	e = 0
	f = 66
	goto a
J:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cq <= 1073741823 {
		goto aC
	}
	e = 0
	f = aj
	goto a
ay:
	eL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[79])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if b0 == 0 {
		goto aH
	}
	eM = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, d, bZ, J)
	a = m.M
	b1 = eM
aI:
	b2 = 0
	if b2 <= b1 {
		goto aJ
	}
	e = 0
	f = 58
	goto a
az:
	d7 = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	q = d7
	goto aA
aB:
	bn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[76])))
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[77])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aF, d9)
	a = m.M
	if L == 0 {
		goto aK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		k = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
	k = L
K:
	ed = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[80])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bs == 0 {
		goto aL
	}
	ef = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	x = ef
aM:
	if x != 0 {
		goto aN
	}
	di = q
	dj = k
	dk = 52
	goto A
aK:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aO
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bp, eb)
	a = m.M
	if ec == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bq = Fn5109(m, aF)
	a = m.M
	if bq == 0 {
		goto C
	}
	k = bq
	goto K
aL:
	eg = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	x = eg
	goto aM
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if q != x {
		goto aP
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	bz = 53
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = Fn5105(m, ek, b+84, -2147483647)
	a = m.M
	if N == aG {
		e = aG
		f = bz
		goto a
	}
	ad = 0
	Fn5137(m, N, ad, ad, ad)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		e = ad
		f = bz
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	aH = 0
	bC = 53
	if bB == aH {
		ap = N
		aq = aH
		ar = bC
		goto m
	}
	e = aH
	f = bC
	goto a
aP:
	el = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bE == 0 {
		goto aQ
	}
	en = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	l = en
aR:
	if l != 0 {
		goto aS
	}
	e = 0
	f = 55
	goto a
aQ:
	eo = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	l = eo
	goto aR
aS:
	ep = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[82])))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bG == 0 {
		goto aT
	}
	er = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l, bF)
	a = m.M
	g = er
aU:
	bH = 55
	aI = 0
	if g == aI {
		aS = l
		aT = aI
		aU = bH
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = m.G17
	if aJ != et {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK <= 1073741823 {
		goto aW
	}
	i = g
o:
	bN = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = 31
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = Fn5207(m, b+80, 3, eI+bO, bP<<25>>(uint(bO)%32)+int32(uint32(bP)>>2)&7)
	a = m.M
	if O == 0 {
		aS = i
		aT = aI
		aU = bH
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	eJ = m.G6
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	P = Fn5105(m, eK, b+76, -2147483647)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bV = 54
	if P == 0 {
		e = bS
		f = bV
		goto a
	}
	ag = 0
	Fn5137(m, P, ag, ag, ag)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		e = ag
		f = bV
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	aL = 0
	bY = 54
	if bX == aL {
		ap = P
		aq = aL
		ar = bY
		goto m
	}
	e = aL
	f = bY
	goto a
aT:
	es = m.Env.PyObject_GetAttr(m, l, bF)
	a = m.M
	g = es
	goto aU
R:
	if 1073741823 < aK {
		i = af
		goto o
	}
	bM = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		i = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = af
	goto o
aV:
	eu = m.G36
	if aJ != eu {
		goto aX
	}
	ev = m.G36
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ae = ex
S:
	if ae != 0 {
		goto aY
	}
	ai = g
	aj = 55
	goto J
aW:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	aK = bL
	af = g
	goto R
aX:
	ey = m.G35
	if aJ == ey {
		ez = m.G35
		eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
		eB = m.T0[eA].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ae = eB
		goto S
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[85])))
	eE = m.Env.PyObject_Format(m, g, eD)
	a = m.M
	ae = eE
	goto S
aY:
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = eF
	af = ae
	goto R
aH:
	eN = m.Env.PyObject_SetAttr(m, d, bZ, J)
	a = m.M
	b1 = eN
	goto aI
aJ:
	eO = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[86])))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b4 == 0 {
		goto aZ
	}
	eQ = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	y = eQ
a0:
	if y != 0 {
		goto a1
	}
	e = 0
	f = 60
	goto a
aZ:
	eR = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	y = eR
	goto a0
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	eS = m.G5
	if y == eS {
		goto p
	}
	eT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[86])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if b8 == 0 {
		goto a2
	}
	eV = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, d, b7)
	a = m.M
	h = eV
a3:
	b9 = 61
	if h == 0 {
		e = b2
		f = b9
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ca + 1
a4:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, eY, b+80, int32(-2147483647), aM)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto q
	}
	aN = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		cd = aN
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc
a5:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ah == 0 {
		e = aM
		f = b9
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	eZ = m.G5
	if J != eZ {
		goto a6
	}
	e0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[86])))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if ci == 0 {
		goto a7
	}
	e2 = m.G5
	e3 = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, e2)
	a = m.M
	cj = e3
a8:
	aO = 0
	if aO <= cj {
		t = aO
		goto b
	}
	e = aO
	f = 64
	goto a
a2:
	eW = m.Env.PyObject_GetAttr(m, d, b7)
	a = m.M
	h = eW
	goto a3
a6:
	ck = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[76])))
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[88])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aP, e7)
	a = m.M
	if Q == 0 {
		goto a9
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		n = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl + 1
	n = Q
U:
	fb = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[89])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if cp == 0 {
		goto ba
	}
	fd = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	o = fd
bb:
	if o != 0 {
		goto aD
	}
	ai = n
	aj = 66
	goto J
a7:
	e4 = m.G5
	e5 = m.Env.PyObject_SetAttr(m, d, ch, e4)
	a = m.M
	cj = e5
	goto a8
a9:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bc
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cm, e9)
	a = m.M
	if fa == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cn = Fn5109(m, aP)
	a = m.M
	if cn == 0 {
		goto G
	}
	n = cn
	goto U
ba:
	fe = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	o = fe
	goto bb
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ct + 1
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu + 1
be:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	z = aR
	R = aQ
	cx = b + 80
	cy = 1
	goto aF
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
bf:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	A = m.Env.PyObject_VectorcallMethod(m, fi, b+80, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto W
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if A == 0 {
		e = c
		f = 67
		goto a
	}
	cI = 0
	cJ = Fn5208(m, J, A)
	a = m.M
	if !(cI <= cJ) {
		D = cI
		E = A
		F = c
		G = 67
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ == 0 {
		goto bg
	}
	if 1073741823 < ak {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
bh:
	fj = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[91])))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cN == 0 {
		goto bi
	}
	fl = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	B = fl
bj:
	if B != 0 {
		goto bk
	}
	cO = 0
	al = cO
	S = c
	am = cO
	an = c
	ao = 68
	goto x
Y:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	t = c
	goto b
bg:
	if 1073741823 < ak {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
bl:
	ft = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[91])))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if c0 == 0 {
		goto bm
	}
	fv = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, d, cZ)
	a = m.M
	C = fv
bn:
	if C != 0 {
		goto bo
	}
	W = c
	X = c
	Y = 70
	goto z
bi:
	fm = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	B = fm
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, fo, b+80, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	if r == 0 {
		e = c
		f = 68
		goto a
	}
	fp = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[86])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cU == 0 {
		goto bp
	}
	fr = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, d, cT, r)
	a = m.M
	cV = fr
bq:
	cW = 0
	if cW <= cV {
		goto br
	}
	D = cW
	E = r
	F = c
	G = 68
	goto l
bp:
	fs = m.Env.PyObject_SetAttr(m, d, cT, r)
	a = m.M
	cV = fs
	goto bq
br:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		t = c
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY == 0 {
		db = r
		goto Y
	}
	t = c
	goto b
bm:
	fw = m.Env.PyObject_GetAttr(m, d, cZ)
	a = m.M
	C = fw
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fy, b+80, int32(-2147483645), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	if s == 0 {
		e = c
		f = 70
		goto a
	}
	fz = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[86])))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+76))
	if c6 == 0 {
		goto bs
	}
	fB = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, d, c5, s)
	a = m.M
	c7 = fB
bt:
	c8 = 0
	if c8 <= c7 {
		goto bu
	}
	D = c8
	E = s
	F = c
	G = 70
	goto l
bs:
	fC = m.Env.PyObject_SetAttr(m, d, c5, s)
	a = m.M
	c7 = fC
	goto bt
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		t = c
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		t = c
		goto b
	}
	db = s
	goto Y
}
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, ew, b, j, aT, aU, aV, bH, aW, bI, aX, bJ, aY, bK, aZ, bL int32
	var ex, ey, bM, ez, an, bN, O, eA, a0, eB, a1, eC, a2, eD, ao, bO int32
	var a3, a4, bP, a5, bQ, a6, bR, a7, bS, eE, ap, bT, U, eF, bU, bV int32
	var eG, eH, eI, g, eJ, eK, eL, p, bW, eM, bX, eN, bY, eO, eP, D int32
	var h, bZ, b0, b1, b2, eQ, eR, aq, eS, b3, eT, b4, b5, P, V, eU int32
	var eV, b6, eW, a8, eX, W, b7, b8, eY, eZ, e0, b9, E, Q, ar, ca int32
	var cb, q, cc, cd, ce, cf, cg, e1, a9, e2, X, ch, ci, e3, e4, e5 int32
	var cj, F, R, as, ck, cl, at, cm, cn, co, cp, d, e6, cq, cr, au int32
	var ba, e7, e8, e9, cs, ct, fa, fb, c, cu, fc, bb, fd, Y, cv, cw int32
	var fe, ff, fg, cx, G, cy, l, cz, cA, cB, fh, fi, fj, fk, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, fl, bc, fm, Z, cK, cL, fn, fo, fp, cM int32
	var i, cN, fq, fr, cO, cP, cQ, cR, cS, av, fs, cT, ft, bd, aw, ax int32
	var ay, cU, e, az, aa, k, n, fu, fv, cV, fw, be, cW, bf, cX, cY int32
	var bg, bh, cZ, c0, fx, fy, fz, c1, c2, c3, c4, c5, f, ab, c6, c7 int32
	var fA, c8, fB, c9, fC, fD, z, fE, da, fF, db, fG, fH, H, dc, dd int32
	var o, de, df, dg, dh, fI, fJ, fK, fL, di, dj, dk, dl, dm, fM, dn int32
	var fN, do, fO, fP, I, fQ, dp, fR, dq, fS, fT, J, K, dr, ds, dt int32
	var du, fU, dv, fV, dw, fW, fX, dx, dy, dz, dA, dB, dC, dD, bi, bj int32
	var bk, dE, dF, bl, dG, dH, dI, dJ, dK, dL, dM, dN, bm, bn, bo, bp int32
	var bq, dO, ac, br, bs, bt, bu, bv, bw, dP, dQ, bx, by, bz, bA, bB int32
	var bC, bD, r, s, t, u, v, w, x, dR, dS, L, N, ad, ae, aA int32
	var af, dT, dU, dV, dW, dX, dY, dZ, bE, fY, bF, aB, aC, aD, bG, d0 int32
	var A, B, C, d1, d2, ag, ah, ai, aj, S, T, d3, y, aE, aF, aG int32
	var d4, d5, aH, d6, d7, aI, d8, d9, aJ, ea, eb, aK, ec, ed, aL, ee int32
	var ef, eg, eh, aM, aN, fZ, f0, f1, aO, ei, ej, aP, ek, el, aQ, em int32
	var en, aR, eo, ep, aS, eq, er, es, et, eu, ak, al int32
	var ev, f2, f3, f4 int64
	_, _, _ = eF, eI, f1
	am = 0
	ew = m.G0
	b = ew - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == am {
		ak = b
		al = am
		goto e
	}
	aT = m.G1
	f2 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
	if l3 == 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto l
	}
	if aU == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24710
	eF = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aA
	}
	bU = U + 5792
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	if l2 < 4 {
		goto aC
	}
	bV = 5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, U+98279, b)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto m
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto n
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eo {
		goto o
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ep
	if ep != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eq {
		goto p
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = er
	if er != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	eu = m.G1
	Fn5925(m, eu+88608, 112, eu+1863)
	a = m.M
	ak = b
	al = am
e:
	m.G0 = ak + 128
	return al
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ei {
		goto f
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ej
	if ej != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 24710
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aN+98279, b+32)
	a = m.M
	goto l
a:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
aE:
	eM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[97])))
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bY == 0 {
		goto aF
	}
	eO = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, p, bX)
	a = m.M
	D = eO
aG:
	if D != 0 {
		goto aH
	}
	S = 113
	T = g
d:
	d3 = m.G1
	Fn5925(m, d3+88608, S, d3+1863)
	a = m.M
	y = b
	aE = 0
	aF = j
	aG = T
aI:
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aH = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aH == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aI == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if aJ == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if aK == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if aL == 0 {
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto u
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	eg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= eg {
		ak = y
		al = aE
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eh
	if eh != 0 {
		ak = y
		al = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ak = y
	al = aE
	goto e
D:
	switch l2 + -4 {
	case 0:
		a3 = 0
		goto L
	case 1:
		goto aJ
	default:
		goto az
	}
E:
	ex = m.G1
	ey = Fn5967(m, l3, l1+l2<<2, b+96, j, b+64, l2, aU, ex+88623, 1)
	a = m.M
	if ey < 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bM != 0 {
		O = bM
		goto aK
	}
	ez = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[98])))
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bN + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	O = an
aK:
	if 3 < uint32(l2) {
		g = O
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eA != 0 {
		goto aM
	}
	aM = l2
	goto g
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bL + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	goto E
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bK + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	goto F
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto G
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	goto H
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	goto I
aM:
	a0 = l2 + 1
	if a0 == 4 {
		g = O
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+64+a0<<2)))
	if eB == 0 {
		aM = a0
		goto g
	}
	a1 = l2 + 2
	if a1 == 4 {
		g = O
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+64+a1<<2)))
	if eC == 0 {
		aM = a1
		goto g
	}
	a2 = l2 + 3
	if a2 == 4 {
		g = O
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+64+a2<<2)))
	if eD == 0 {
		aM = a2
		goto g
	}
	g = O
	goto a
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bR + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bS + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	if a3 != 0 {
		g = a3
		goto a
	}
	eE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[98])))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	g = ap
	goto a
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	a3 = ao
	goto L
aA:
	bU = U + 6863
	goto aB
aC:
	bV = 4
	goto aD
aF:
	eP = m.Env.PyObject_GetAttr(m, p, bX)
	a = m.M
	D = eP
	goto aG
aH:
	h = Fn5983(m, g, D, 1)
	a = m.M
	if h != 0 {
		goto aY
	}
	dH = D
	dI = g
	dJ = 113
aZ:
	dK = dH
	dL = dI
	dM = dJ
	dN = 0
a0:
	bm = dK
	bn = 0
	bo = dL
	bp = dM
	bq = dN
M:
	dO = 0
	ac = bm
	br = bn
	bs = dO
	bt = dO
	bu = bo
	bv = bp
	bw = bq
N:
	dP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dP {
		goto O
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dQ
	if dQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	bx = 0
	by = bs
	bz = bt
	bA = br
	bB = bu
	bC = bv
	bD = bw
a1:
	if by == 0 {
		L = bx
		N = bz
		ad = bA
		ae = bB
		aA = bC
		af = bD
		goto v
	}
	r = bx
	s = by
	t = bz
	u = bA
	v = bB
	w = bC
	x = bD
c:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		L = r
		N = t
		ad = u
		ae = v
		aA = w
		af = x
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		L = r
		N = t
		ad = u
		ae = v
		aA = w
		af = x
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	L = r
	N = t
	ad = u
	ae = v
	aA = w
	af = x
v:
	if N == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dT {
		goto w
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dV {
		goto x
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dW
	if dW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	dX = m.G1
	Fn5925(m, dX+88608, aA, dX+1863)
	a = m.M
	if af != 0 {
		dY = ad
		dZ = ae
		bE = af
		goto P
	}
	A = 0
	B = ad
	C = ae
h:
	if B == 0 {
		ag = b
		ah = A
		ai = j
		aj = C
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		ag = b
		ah = A
		ai = j
		aj = C
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		ag = b
		ah = A
		ai = j
		aj = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = b
	ah = A
	ai = j
	aj = C
i:
	y = ag
	aE = ah
	aF = ai
	aG = aj
	goto aI
Q:
	if 1073741823 < bF {
		A = aB
		B = aC
		C = aD
		goto h
	}
	d0 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d0
	if d0 != 0 {
		A = aB
		B = aC
		C = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	A = aB
	B = aC
	C = aD
	goto h
P:
	fY = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = fY
	aB = 0
	aC = dY
	aD = dZ
	bG = bE
	goto Q
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[99])))
	aq = m.Env.PyDict_GetItemWithError(m, j, eR)
	a = m.M
	if aq != 0 {
		goto a2
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto a3
	}
	S = 114
	T = h
	goto d
T:
	S = 115
	T = h
	goto d
b:
	e6 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cq = b + 96 | 4
	cr = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[101])))
	if ba != e7 {
		goto a4
	}
	cs = 24
a5:
	ct = *(*int32)(unsafe.Add(a, uint32(au+cs)))
	if ct == 0 {
		goto U
	}
	fa = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, cq, -2147483643, 0)
	a = m.M
	c = fa
a6:
	if c != 0 {
		goto a7
	}
	S = 117
	T = d
	goto d
y:
	b6 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[103])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a8, eX)
	a = m.M
	if W == 0 {
		goto a8
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		E = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b7 + 1
	E = W
V:
	Q = m.Env.PyNumber_Invert(m, E)
	a = m.M
	if Q != 0 {
		goto a9
	}
	ar = 0
	r = ar
	s = E
	t = ar
	u = ar
	v = h
	w = 115
	x = ar
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(P))) = V + 1
	if 1073741822 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = V
	if V != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	eU = m.G30
	if P == eU {
		goto y
	}
	d = h
	goto b
a3:
	b4 = m.G31
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= b5 {
		d = h
		goto b
	}
	P = b4
	V = b5
	goto W
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if b3 < 1073741824 {
		P = aq
		V = b3
		goto W
	}
	eT = m.G30
	if aq == eT {
		goto y
	}
	d = h
	goto b
X:
	eV = m.G30
	if P != eV {
		d = h
		goto b
	}
	goto y
a8:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto ba
	}
	eY = m.G11
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, b8, eZ)
	a = m.M
	if e0 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b9 = Fn5924(m, a8)
	a = m.M
	if b9 == 0 {
		goto T
	}
	E = b9
	goto V
a9:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	q = Fn5987(m, h, Q, 1)
	a = m.M
	if q == 0 {
		dK = Q
		dL = h
		dM = 115
		dN = 0
		goto a0
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cg = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[104])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a9, e2)
	a = m.M
	if X == 0 {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		F = X
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ch + 1
	F = X
ab:
	R = m.Env.PyNumber_Invert(m, F)
	a = m.M
	if R != 0 {
		goto bc
	}
	as = 0
	r = as
	s = F
	t = as
	u = as
	v = q
	w = 116
	x = as
	goto c
bb:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto ac
	}
	e3 = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, ci, e4)
	a = m.M
	if e5 != 0 {
		goto bd
	}
	S = 116
	T = q
	goto d
ac:
	cj = Fn5924(m, a9)
	a = m.M
	if cj != 0 {
		F = cj
		goto ab
	}
	S = 116
	T = q
	goto d
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bc:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	at = Fn5987(m, q, R, 1)
	a = m.M
	if at == 0 {
		dH = R
		dI = q
		dJ = 116
		goto aZ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		d = at
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		d = at
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = at
	goto b
U:
	fb = m.Env.PyObject_VectorcallDict(m, au, cq, int32(-2147483643), int32(0))
	a = m.M
	c = fb
	goto a6
a4:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+85)))
	if e8&8 == 0 {
		goto U
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	cs = e9
	goto a5
a7:
	cu = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[105])))
	fd = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bb, fd)
	a = m.M
	if Y == 0 {
		goto be
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		G = Y
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv + 1
	G = Y
af:
	cy = 0
	l = Fn5987(m, d, G, cy)
	a = m.M
	if l != 0 {
		goto bf
	}
	cz = 0
	r = cz
	s = G
	t = cy
	u = cz
	v = d
	w = 118
	x = c
	goto c
z:
	dG = m.G1
	Fn5925(m, dG+88608, bl, dG+1863)
	a = m.M
	dY = 0
	dZ = d
	bE = c
	goto P
be:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bg
	}
	fe = m.G11
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cw, ff)
	a = m.M
	if fg == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cx = Fn5924(m, bb)
	a = m.M
	if cx != 0 {
		G = cx
		goto af
	}
bh:
	bl = 118
	goto z
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	fh = m.G31
	if l == fh {
		goto ah
	}
	fi = m.G30
	if l == fi {
		goto ah
	}
	fj = m.G5
	if l != fj {
		goto bi
	}
ah:
	fk = m.G31
	cE = base.B2i32(l == fk)
bj:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	if cE == 0 {
		goto bk
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if cH <= 1073741823 {
		goto bl
	}
	ag = b
	ah = c
	ai = j
	aj = d
	goto i
bi:
	cC = 0
	cD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cC <= cD {
		cE = cD
		goto bj
	}
	bm = l
	bn = cC
	bo = d
	bp = 118
	bq = c
	goto M
aj:
	dF = 0
	r = dF
	s = e
	t = dF
	u = f
	v = d
	w = dE
	x = c
	goto c
A:
	ac = bi
	br = f
	bs = e
	bt = bj
	bu = d
	bv = bk
	bw = c
	goto N
ak:
	bx = I
	by = e
	bz = dD
	bA = f
	bB = d
	bC = 122
	bD = c
	goto a1
al:
	bF = dB
	aB = c
	aC = dC
	aD = d
	bG = c
	goto Q
bk:
	cJ = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[102])))
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[106])))
	fm = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bc, fm)
	a = m.M
	if Z == 0 {
		goto bm
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		i = Z
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK + 1
	i = Z
am:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = m.G20
	if cN == fq {
		goto bn
	}
	fr = m.G21
	if cN != fr {
		goto bo
	}
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if cO <= 1073741823 {
		goto bp
	}
	e = i
	az = 0
	aa = 0
B:
	k = 0
	n = az
j:
	if aa != 0 {
		goto bq
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fv = m.G20
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fu != fv {
		goto br
	}
	if cV <= n {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(fw+n<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(be)))
	if cW < 1073741824 {
		cY = cW
		bg = be
		goto an
	}
	bh = be
ao:
	f = bh
	ab = n + 1
bs:
	if k == 0 {
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto C
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	fA = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[107])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if c9 == 0 {
		goto bt
	}
	fC = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	z = fC
bu:
	if z != 0 {
		goto bv
	}
	dE = 121
	goto aj
bl:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	dB = cI
	dC = 0
	goto al
bm:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ap
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cL, fo)
	a = m.M
	if fp != 0 {
		goto bw
	}
	bl = 120
	goto z
ap:
	cM = Fn5924(m, bc)
	a = m.M
	if cM != 0 {
		i = cM
		goto am
	}
	bl = 120
	goto z
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aq:
	if 1073741823 < bd {
		e = aw
		az = ax
		aa = ay
		goto B
	}
	cU = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		e = aw
		az = ax
		aa = ay
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aw
	az = ax
	aa = ay
	goto B
bo:
	cR = 120
	cS = 0
	av = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if av != 0 {
		goto bx
	}
	bm = i
	bn = cS
	bo = d
	bp = cR
	bq = c
	goto M
bp:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	cQ = 0
	bd = cP
	aw = i
	ax = cQ
	ay = cQ
	goto aq
bx:
	fs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fs)+112))
	if cT == 0 {
		ac = i
		br = cS
		bs = av
		bt = 0
		bu = d
		bv = cR
		bw = c
		goto N
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = ft
	aw = av
	ax = -1
	ay = cT
	goto aq
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4 <= 1073741823 {
		goto by
	}
	A = c
	B = k
	C = d
	goto h
bq:
	cZ = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cZ != 0 {
		f = cZ
		ab = n
		goto bs
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto k
	}
	fx = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn5919(m, c0, fy)
	a = m.M
	if fz != 0 {
		goto bz
	}
	c1 = 0
	r = c1
	s = e
	t = c1
	u = k
	v = d
	w = 120
	x = c
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cY + 1
	bh = bg
	goto ao
br:
	if cV <= n {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cX {
		bh = bf
		goto ao
	}
	cY = cX
	bg = bf
	goto an
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
by:
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	dB = c5
	dC = k
	goto al
bt:
	fD = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	z = fD
	goto bu
bv:
	fE = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[108])))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if db == 0 {
		goto bA
	}
	fG = m.T0[db].(func(*base.Module, int32, int32) int32)(m, f, da)
	a = m.M
	H = fG
bB:
	dc = 121
	if H != 0 {
		goto bC
	}
	bi = z
	bj = 0
	bk = dc
	goto A
bA:
	fH = m.Env.PyObject_GetAttr(m, f, da)
	a = m.M
	H = fH
	goto bB
bC:
	dd = 0
	o = Fn5987(m, z, H, dd)
	a = m.M
	if o == dd {
		bi = z
		bj = H
		bk = dc
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto as
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto at
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	fI = m.G31
	if o == fI {
		goto au
	}
	fJ = m.G30
	if o == fJ {
		goto au
	}
	fK = m.G5
	if o != fK {
		goto bD
	}
au:
	fL = m.G31
	dk = base.B2i32(o == fL)
bE:
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
av:
	if dk == 0 {
		k = f
		n = ab
		goto j
	}
	fM = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[97])))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if do == 0 {
		goto bF
	}
	fO = m.T0[do].(func(*base.Module, int32, int32) int32)(m, p, dn)
	a = m.M
	I = fO
bG:
	if I != 0 {
		goto bH
	}
	dE = 122
	goto aj
bD:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if di <= dj {
		dk = dj
		goto bE
	}
	r = o
	s = e
	t = di
	u = f
	v = d
	w = 121
	x = c
	goto c
bF:
	fP = m.Env.PyObject_GetAttr(m, p, dn)
	a = m.M
	I = fP
	goto bG
bH:
	fQ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[108])))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dq == 0 {
		goto bI
	}
	fS = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, f, dp)
	a = m.M
	J = fS
bJ:
	if J != 0 {
		goto bK
	}
	dD = 0
	goto ak
bI:
	fT = m.Env.PyObject_GetAttr(m, f, dp)
	a = m.M
	J = fT
	goto bJ
bK:
	K = Fn5983(m, I, J, 1)
	a = m.M
	if K == 0 {
		dD = J
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto aw
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	dt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dt {
		goto ax
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = du
	if du != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fU = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[97])))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if dw == 0 {
		goto bL
	}
	fW = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, p, dv, K)
	a = m.M
	dx = fW
bM:
	dy = 0
	if dy <= dx {
		goto bN
	}
	bi = K
	bj = dy
	bk = 122
	goto A
bL:
	fX = m.Env.PyObject_SetAttr(m, p, dv, K)
	a = m.M
	dx = fX
	goto bM
bN:
	dz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dz {
		k = f
		n = ab
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dA
	if dA != 0 {
		k = f
		n = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = f
	n = ab
	goto j
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, ev, b, bw, au, bx, a2, by, a3, bz, a4, bA, ew, ex, a5, bB int32
	var a6, bC, a7, bD, av, ey, ez, eA, eB, eC, bE, bF, a8, a9, eD, ba int32
	var bb, Q, R, eE, eF, eG, eH, bG, f, e, bH, d, bI, bJ, bc, bK int32
	var V, bL, eI, bM, bN, bd, s, bO, W, k, bP, bQ, aw, bR, bS, bT int32
	var bU, bV, bW, X, bX, eJ, bY, bZ, ax, be, b0, c, b1, b2, b3, b4 int32
	var Y, b5, b6, b7, b8, b9, ay, ca, eK, cb, cc, bf, t, cd, Z, l int32
	var ce, cf, az, cg, ch, ci, cj, ck, cl, aA, cm, eL, cn, co, bg, aB int32
	var cp, n, cq, cr, cs, ct, aa, v, q, cu, ab, cv, ac, eM, bh, cw int32
	var eN, eO, cx, eP, bi, cy, eQ, eR, cz, r, cA, i, cB, S, g, bj int32
	var cC, cD, cE, T, h, cF, cG, cH, cI, U, o, cJ, cK, ad, cL, cM int32
	var aC, cN, cO, eS, eT, eU, eV, bk, eW, eX, eY, cP, eZ, e0, e1, e2 int32
	var bl, e3, e4, e5, e6, w, cQ, aD, cR, cS, e7, x, cT, ae, aE, cU int32
	var cV, cW, cX, j, cY, e8, e9, fa, fb, bm, fc, fd, fe, ff, p, cZ int32
	var c0, c1, fg, fh, fi, fj, bn, fk, fl, fm, fn, u, c2, c3, c4, c5 int32
	var af, c6, c7, c8, c9, da, db, dc, dd, de, df, aF, bo, bp, bq, br int32
	var bs, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bt, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, y, z, A int32
	var B, C, D, E, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, ag, ah int32
	var aG, aH, ai, aj, aI, ak, al, am, an, aJ, aK, ao, dR, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, dS, dT, F, G, H, I, J, K, L int32
	var N, O, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, aV, ea, eb, aW, ec, ed, aX, ee, ef, ap, aY, fo, fp, fq int32
	var aZ, eg, eh, a0, ei, ej, a1, ek, el, em, aq int32
	var fr, fs int64
	var ft, en, fu, eo, ar, as, fv, ep, at, fw, eq, P, bu, er, es, et float64
	var eu float64
	_, _ = eA, fq
	bv = 0
	ev = m.G0
	b = ev - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bw = m.G1
	fr = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	if l3 == bv {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto d
	}
	if au == 0 {
		goto H
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 4005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 24710
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, av+98279, b)
	a = m.M
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	em = m.G1
	Fn5999(m, em+3996, 125, em+864)
	a = m.M
	aq = 0
f:
	m.G0 = b + 96
	return aq
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ == 0 {
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eg {
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eh
	if eh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 4005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 24710
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aY+98279, b+32)
	a = m.M
	goto d
ag:
	ap = R + 2
	goto c
ah:
	ap = R + 3
	goto c
ai:
	ap = l2 + a9
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bH + 1
aj:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
al:
	bc = 0
	bK = Fn6053(m, e, d)
	a = m.M
	if bc <= bK {
		goto am
	}
	V = 0
	bR = d
	bS = V
	bT = V
	bU = V
	bV = V
	bW = V
an:
	X = 0
	ag = X
	ah = X
	aG = X
	aH = bR
	ai = X
	aj = bS
	aI = 126
	ak = bT
	al = bU
	am = bV
	an = bW
	aJ = e
	aK = f
	ao = X
q:
	Fn5992(m, aJ)
	a = m.M
	Fn5992(m, aK)
	a = m.M
	Fn5992(m, aH)
	a = m.M
	Fn5992(m, aG)
	a = m.M
	dR = m.G1
	Fn5999(m, dR+3996, aI, dR+864)
	a = m.M
	if ag == 0 {
		F = ah
		G = ai
		H = aj
		I = bc
		J = ak
		K = al
		L = am
		N = an
		O = ao
		goto r
	}
	aL = ag
	aM = ah
	aN = ai
	aO = aj
	aP = bc
	aQ = ak
	aR = al
	aS = am
	aT = an
	aU = ao
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dS {
		F = aM
		G = aN
		H = aO
		I = aP
		J = aQ
		K = aR
		L = aS
		N = aT
		O = aU
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	if dT != 0 {
		F = aM
		G = aN
		H = aO
		I = aP
		J = aQ
		K = aR
		L = aS
		N = aT
		O = aU
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	F = aM
	G = aN
	H = aO
	I = aP
	J = aQ
	K = aR
	L = aS
	N = aT
	O = aU
r:
	if G == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto w
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d4 {
		goto x
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d5
	if d5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto A
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto A
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		aq = I
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ee {
		aq = I
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ef
	if ef != 0 {
		aq = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = I
	goto f
K:
	bE = 3
	bF = l2 & bE
	if bF == bE {
		bb = l2
		goto ap
	}
	a8 = b + 80 + l2<<2
	a9 = 0
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eD == 0 {
		goto ai
	}
	ba = a9 + 1
	if bF^ba != 3 {
		a8 = a8 + 4
		a9 = ba
		goto aq
	}
	bb = l2 + ba
ap:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 80 + bb<<2
	R = bb
ar:
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eE == 0 {
		ap = R
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if eF != 0 {
		goto as
	}
	ap = R + 1
	goto c
ad:
	eB = m.G1
	eC = Fn6039(m, l3, bx, b+64, b+80, l2, au, eB+4005)
	a = m.M
	if eC < 0 {
		goto d
	}
	goto K
H:
	if l2 != 3 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto g
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bA + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	ew = m.G1
	ex = Fn6039(m, l3, bx, b+64, b+80, l2, au, ew+4005)
	a = m.M
	if ex < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto K
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	goto I
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = by + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	goto J
as:
	eG = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if eG == 0 {
		goto ag
	}
	eH = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if eH == 0 {
		goto ah
	}
	bG = R + 4
	if bG != 3 {
		Q = Q + 16
		R = bG
		goto ar
	}
	goto g
az:
	if bQ == 0 {
		goto aA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bX + 1
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = f
	be = eJ
aC:
	if 1073741823 < be {
		c = ax
		goto C
	}
	b0 = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		c = ax
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = ax
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b6 + 1
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
aF:
	b8 = 0
	b9 = Fn6054(m, e, d)
	a = m.M
	if b8 <= b9 {
		goto aG
	}
	ay = 0
	cg = b8
	ch = ay
	ci = ay
	cj = ay
	ck = ay
	cl = d
aH:
	aA = 0
	ag = c
	ah = aA
	aG = f
	aH = aA
	ai = aA
	aj = cg
	aI = 127
	ak = ch
	al = ci
	am = cj
	an = ck
	aJ = e
	aK = cl
	ao = aA
	goto q
am:
	if bK == 0 {
		goto aI
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = eI
	s = e
aK:
	if 1073741823 < bd {
		goto N
	}
	bO = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		k = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	if W == 1073741823 {
		k = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		k = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = s
h:
	bP = 0
	bQ = Fn6053(m, f, k)
	a = m.M
	if bP <= bQ {
		goto az
	}
	aw = 0
	bR = k
	bS = bP
	bT = aw
	bU = aw
	bV = aw
	bW = aw
	goto an
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		k = d
		goto h
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	bd = bN
	s = d
	goto aK
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(bY <= 1073741823) {
		c = k
		goto C
	}
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	ax = k
	be = bZ
	goto aC
aL:
	if cf == 0 {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
aN:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = eL
	aB = f
aO:
	if 1073741823 < bg {
		n = aB
		goto E
	}
	cp = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		n = aB
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = aB
E:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto P
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	if aa == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	v = Fn6042(m, c, n)
	a = m.M
	if v != 0 {
		goto aP
	}
	q = 0
	ag = c
	ah = q
	aG = q
	aH = q
	ai = n
	aj = q
	aI = 128
	ak = q
	al = q
	am = q
	an = q
	aJ = q
	aK = q
	ao = q
	goto q
aG:
	if b9 == 0 {
		goto aQ
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ca + 1
aR:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = eK
	t = e
aS:
	if 1073741823 < bf {
		goto Q
	}
	cd = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		l = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
	if Z == 1073741823 {
		l = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		l = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = t
i:
	ce = 0
	cf = Fn6054(m, f, l)
	a = m.M
	if ce <= cf {
		goto aL
	}
	az = 0
	cg = ce
	ch = az
	ci = az
	cj = az
	ck = az
	cl = l
	goto aH
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		l = d
		goto i
	}
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	bf = cc
	t = d
	goto aS
aM:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cn <= 1073741823) {
		n = l
		goto E
	}
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	bg = co
	aB = l
	goto aO
aP:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
aT:
	ab = 0
	cv = Fn6055(m, n, c)
	a = m.M
	if ab <= cv {
		goto aU
	}
	bt = 130
R:
	ds = 0
	dt = bt
aV:
	du = ds
	dv = dt
	dw = 0
aW:
	dx = du
	dy = dv
	dz = dw
	dA = 0
aX:
	dB = dx
	dC = dy
	dD = dz
	dE = dA
	dF = ab
	dG = 0
aY:
	y = dB
	z = dC
	A = dD
	B = dE
	C = dF
	D = dG
	E = 0
a:
	dH = 0
	dI = dH
	dJ = y
	dK = z
	dL = A
	dM = B
	dN = C
	dO = D
	dP = E
	dQ = dH
aZ:
	ag = c
	ah = c
	aG = 0
	aH = dI
	ai = n
	aj = dJ
	aI = dK
	ak = dL
	al = dM
	am = dN
	an = dO
	aJ = dP
	aK = dQ
	ao = v
	goto q
aU:
	if cv == 0 {
		goto a0
	}
	ac = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ac != 0 {
		goto a1
	}
	bt = 131
	goto R
S:
	dI = dm
	dJ = i
	dK = dn
	dL = g
	dM = do
	dN = dp
	dO = dq
	dP = dr
	dQ = 0
	goto aZ
T:
	dm = dh
	dn = di
	do = dj
	dp = dk
	dq = dl
	dr = 0
	goto S
U:
	y = i
	z = dg
	A = g
	B = h
	C = o
	D = 0
	E = ad
	goto a
V:
	dm = p
	dn = cZ
	do = h
	dp = o
	dq = j
	dr = ad
	goto S
G:
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = c
	aL = c
	aM = c
	aN = n
	aO = bo
	aP = aF
	aQ = bp
	aR = bq
	aS = br
	aT = bs
	aU = v
	goto ao
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	aF = da
	bo = dc
	bp = df
	bq = de
	br = dd
	bs = db
	goto G
a0:
	i = m.Env.PyNumber_TrueDivide(m, v, c)
	a = m.M
	if i != 0 {
		goto a2
	}
	bt = 132
	goto R
a1:
	eM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[111])))
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cw {
		cx = bh
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cw + 1
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[111])))
	cx = eO
a3:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cx
	eP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[111])))
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		cz = bi
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy + 1
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[111])))
	cz = eR
a4:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cz
	r = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA < 1073741824 {
		c9 = cA
		da = ac
		db = r
		dc = r
		dd = r
		de = r
		df = r
		goto W
	}
	aF = ac
	bo = r
	bp = r
	bq = r
	br = r
	bs = r
	goto G
a2:
	cB = 133
	S = Fn6042(m, c, d)
	a = m.M
	if S == 0 {
		ds = i
		dt = cB
		goto aV
	}
	g = m.Env.PyNumber_TrueDivide(m, S, v)
	a = m.M
	if g == 0 {
		bj = 0
		y = i
		z = cB
		A = bj
		B = bj
		C = ab
		D = bj
		E = S
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	cE = 134
	T = Fn6042(m, c, e)
	a = m.M
	if T == 0 {
		du = i
		dv = cE
		dw = g
		goto aW
	}
	h = m.Env.PyNumber_TrueDivide(m, T, v)
	a = m.M
	if h == 0 {
		cF = 0
		dh = T
		di = cE
		dj = cF
		dk = ab
		dl = cF
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	cI = 135
	U = Fn6042(m, c, f)
	a = m.M
	if U == 0 {
		dx = i
		dy = cI
		dz = g
		dA = h
		goto aX
	}
	o = m.Env.PyNumber_TrueDivide(m, U, v)
	a = m.M
	if o == 0 {
		y = i
		z = cI
		A = g
		B = h
		C = ab
		D = 0
		E = U
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	ad = 0
	cL = Fn6055(m, d, c)
	a = m.M
	if !(ad <= cL) {
		dg = 136
		goto U
	}
	if cL == 0 {
		goto a5
	}
	cM = Fn6042(m, o, h)
	a = m.M
	if cM != 0 {
		j = cM
		goto b
	}
	dg = 137
	goto U
b:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G35
	e9 = m.G1
	if cY != e8 {
		goto a6
	}
	fv = *(*float64)(unsafe.Add(a, uint32(j)+8))
	at = fv
j:
	ff = m.Env.PyFloat_FromDouble(m, base.F64_div(at, float64(6)))
	a = m.M
	p = ff
a7:
	cZ = 142
	if p != 0 {
		goto a8
	}
	c0 = cZ
a9:
	y = i
	z = c0
	A = g
	B = h
	C = o
	D = j
	E = ad
	goto a
a5:
	aC = 0
	cN = Fn6055(m, e, c)
	a = m.M
	if aC <= cN {
		goto ba
	}
	ae = 138
k:
	dB = i
	dC = ae
	dD = g
	dE = h
	dF = o
	dG = aC
	goto aY
aa:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	j = cW
	goto b
bb:
	aE = Fn6042(m, x, o)
	a = m.M
	if aE != 0 {
		goto bc
	}
	dh = x
	di = cT
	dj = h
	dk = o
	dl = aC
	goto T
ba:
	if cN == 0 {
		goto bd
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G35
	eT = m.G1
	if cO != eS {
		goto be
	}
	ft = *(*float64)(unsafe.Add(a, uint32(g)+8))
	as = ft
l:
	e7 = m.Env.PyFloat_FromDouble(m, base.F64_add(as, float64(2)))
	a = m.M
	x = e7
bf:
	cT = 139
	if x != 0 {
		goto bb
	}
	ae = cT
	goto k
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = m.G35
	e0 = m.G1
	if cP != eZ {
		goto bg
	}
	fu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ar = fu
m:
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_add(ar, float64(4)))
	a = m.M
	w = e6
bh:
	cQ = 141
	if w == 0 {
		ae = cQ
		goto k
	}
	aD = Fn6042(m, w, g)
	a = m.M
	if aD != 0 {
		goto bi
	}
	y = i
	z = cQ
	A = g
	B = h
	C = o
	D = aC
	E = w
	goto a
be:
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[112])))
	eV = m.G36
	if cO != eV {
		goto bj
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bk&1 != 0 {
		as = float64(0)
		goto l
	}
	if 15 < uint32(bk) {
		goto bk
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = base.F64_convert_i32_s(eW * (1 - bk&2))
	goto l
bj:
	eY = m.Env.PyNumber_Add(m, eU, g)
	a = m.M
	x = eY
	goto bf
bk:
	en = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(en, float64(-1)) != 0 {
		as = en
		goto l
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		as = float64(-1)
		goto l
	}
	ae = 139
	goto k
bg:
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[113])))
	e2 = m.G36
	if cP != e2 {
		goto bl
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bl&1 != 0 {
		ar = float64(0)
		goto m
	}
	if 15 < uint32(bl) {
		goto bm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = base.F64_convert_i32_s(e3 * (1 - bl&2))
	goto m
bl:
	e5 = m.Env.PyNumber_Add(m, e1, h)
	a = m.M
	w = e5
	goto bh
bm:
	eo = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(eo, float64(-1)) != 0 {
		ar = eo
		goto m
	}
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		ar = float64(-1)
		goto m
	}
	ae = 141
	goto k
bi:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		j = aD
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		j = aD
		goto b
	}
	cW = aD
	cX = w
	goto aa
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		j = aE
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		j = aE
		goto b
	}
	cW = aE
	cX = x
	goto aa
a8:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fg = m.G35
	fh = m.G1
	if c1 != fg {
		goto bn
	}
	fw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	P = fw
n:
	bu = base.F64_copysign(base.F64_sub(P, base.F64_trunc(P)), P)
	er = float64(0)
	if base.F64_lt(bu, er) != 0 {
		goto bo
	}
	es = er
bp:
	et = float64(0)
	if base.F64_ne(bu, et) != 0 {
		goto bq
	}
	eu = et
br:
	fn = m.Env.PyFloat_FromDouble(m, eu)
	a = m.M
	u = fn
bs:
	if u == 0 {
		goto V
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af != 0 {
		goto bt
	}
	y = i
	z = 143
	A = g
	B = h
	C = o
	D = u
	E = ad
	goto a
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[114])))
	fb = m.G36
	if cY != fb {
		goto bu
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bm&1 != 0 {
		at = float64(0)
		goto j
	}
	if 15 < uint32(bm) {
		goto bv
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = base.F64_convert_i32_s(fc * (1 - bm&2))
	goto j
bu:
	fe = m.Env.PyNumber_TrueDivide(m, j, fa)
	a = m.M
	p = fe
	goto a7
bv:
	ep = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(ep, float64(-1)) != 0 {
		at = ep
		goto j
	}
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		at = float64(-1)
		goto j
	}
	c0 = 142
	goto a9
bn:
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[115])))
	fj = m.G36
	if c1 != fj {
		goto bw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bn&1 != 0 {
		P = float64(0)
		goto n
	}
	if 15 < uint32(bn) {
		goto bx
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = base.F64_convert_i32_s(fk * (1 - bn&2))
	goto n
bw:
	fm = m.Env.PyNumber_Remainder(m, p, fi)
	a = m.M
	u = fm
	goto bs
bx:
	eq = m.Env.PyLong_AsDouble(m, p)
	a = m.M
	if base.F64_ne(eq, float64(-1)) != 0 {
		P = eq
		goto n
	}
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		P = float64(-1)
		goto n
	}
	goto V
bo:
	es = float64(1)
	goto bp
bq:
	eu = base.F64_add(bu, es)
	goto br
bt:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = u
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c8 {
		aF = af
		bo = i
		bp = g
		bq = h
		br = o
		bs = u
		goto G
	}
	c9 = c8
	da = af
	db = u
	dc = i
	dd = o
	de = h
	df = g
	goto W
}
func Fn7717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, v, dx, ao, ap, aJ, aq, aK, ar, dy, dz, aL, dA, aM, dB int32
	var aN, N, aO, dC, aP, dD, aQ, O, aR, dE, aS, dF, aT, P, aU, dG int32
	var aV, dH, aW, Q, aX, dI, aY, dJ, aZ, R, a0, dK, a1, dL, a2, S int32
	var dM, as, dN, at, a3, au, a4, dO, T, dP, a5, dQ, dR, dS, s, dT int32
	var a6, a7, dU, a8, dV, dW, a9, av, dX, dY, w, ba, U, dZ, d0, d1 int32
	var x, k, y, z, A, B, bb, aw, c, d2, ax, d3, C, bc, bd, d4 int32
	var d5, d6, be, f, d7, d8, ay, az, bf, bg, bh, bi, bj, t, D, bk int32
	var bl, d, bm, bn, bo, bp, d9, bq, ea, br, eb, ec, bs, E, ed, ee int32
	var bt, ef, bu, eg, eh, h, ei, bv, ej, bw, ek, el, bx, by, bz, bA int32
	var bB, bC, em, bD, en, eo, bE, ep, bF, eq, bG, er, es, bH, et, bI int32
	var eu, bJ, ev, ew, l, n, bK, bL, ex, bM, ey, bN, ez, eA, bO, bP int32
	var bQ, bR, eB, aA, eC, F, bS, bT, eD, eE, eF, bU, bV, g, eG, eH int32
	var aB, aC, bW, bX, bY, bZ, u, G, b0, b1, b2, H, b3, b4, b5, b6 int32
	var b7, b8, eI, o, b9, ca, eJ, cb, eK, cc, eL, eM, cd, ce, cf, eN int32
	var cg, eO, ch, eP, eQ, ci, eR, cj, eS, ck, eT, eU, cl, cm, eV, eW int32
	var i, eX, eY, aD, aE, cn, co, cp, cq, cr, I, cs, aF, p, ct, cu int32
	var eZ, cv, e0, cw, e1, e2, cx, cy, cz, e3, cA, e4, cB, e5, e6, cC int32
	var e7, cD, e8, cE, e9, fa, cF, fb, cG, fc, cH, fd, fe, cI, ff, cJ int32
	var fg, cK, fh, fi, cL, cM, cN, cO, J, aG, cP, cQ, cR, e, cS, V int32
	var aH, K, cT, cU, cV, aI, q, r, cW, cX, j, W, cY, cZ, X, c0 int32
	var c1, Y, c2, c3, Z, c4, c5, aa, c6, c7, ab, c8, c9, ac, da, db int32
	var ad, dc, dd, de, ae, fj, fk, fl, af, df, dg, ag, dh, di, ah, dj int32
	var dk, ai, dl, dm, aj, dn, do, ak, dp, dq, al, dr, ds, am, dt, du int32
	var dv, L int32
	var an, fm, fn, fo, fp int64
	_, _ = d1, fl
	dw = m.G0
	b = dw - 144
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	v = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	fm = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto h
	}
	if ao == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24710
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, U+98279, b)
	a = m.M
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		goto i
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = di
	if di != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == 0 {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if al == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if am == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto o
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	dv = m.G1
	Fn7465(m, dv+81771, 1057, dv+1473)
	a = m.M
	L = 0
c:
	m.G0 = b + 144
	return L
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = de
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 24710
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, ae+98279, b+32)
	a = m.M
	goto h
d:
	bb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[121])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, d2, ax, d3)
	a = m.M
	if C == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		f = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
	f = C
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G43
	if d7 == d8 {
		goto ab
	}
	bj = b + 68
	t = 0
	D = f
	bk = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bl = 0
	d = Fn7449(m, D, bj, bk, bl)
	a = m.M
	if t == bl {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if d == 0 {
		goto q
	}
	d9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[123])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if br == 0 {
		goto ad
	}
	eb = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, d)
	a = m.M
	bs = eb
ae:
	if 0 <= bs {
		goto af
	}
	V = 0
	aH = 1058
	K = d
I:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	cV = m.G1
	Fn7465(m, cV+81771, aH, cV+1473)
	a = m.M
	aI = 0
	if V == aI {
		j = aI
		goto e
	}
	q = V
	r = aI
f:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		j = r
		goto e
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		j = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aa == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ab == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ac == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ad == 0 {
		L = j
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		L = j
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		L = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = j
	goto c
C:
	if l2 != 2 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	dO = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(dO)))
	if T < 1073741824 {
		goto ai
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dP
K:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	dS = m.G30
	s = *(*int32)(unsafe.Add(a, uint32(dS)))
	if s < 1073741824 {
		goto aj
	}
	dT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
ak:
	a7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	dU = *(*int32)(unsafe.Add(a, uint32(a7)))
	av = dU
al:
	dX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	if 1073741823 < av {
		goto L
	}
	dY = m.G30
	*(*int32)(unsafe.Add(a, uint32(dY))) = av + 1
L:
	w = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	ba = m.G5
	x = w
	k = ba
	y = ba
	z = w
	A = w
	B = w
	goto d
D:
	ar = 0
	dy = m.G1
	dz = Fn7598(m, l3, l1+l2<<2, b+64, ar, b+112, l2, ao, dy+81865, ar)
	a = m.M
	if dz < ar {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		N = aL
		goto am
	}
	dA = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < aM {
		goto an
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = aM + 1
an:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	N = aN
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		O = aO
		goto ao
	}
	dC = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aP {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	O = aQ
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		P = aR
		goto aq
	}
	dE = m.G30
	aS = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aS {
		goto ar
	}
	dF = m.G30
	*(*int32)(unsafe.Add(a, uint32(dF))) = aS + 1
ar:
	aT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	P = aT
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		Q = aU
		goto as
	}
	dG = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aV {
		goto at
	}
	dH = m.G30
	*(*int32)(unsafe.Add(a, uint32(dH))) = aV + 1
at:
	aW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	Q = aW
as:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		R = aX
		goto au
	}
	dI = m.G30
	aY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < aY {
		goto av
	}
	dJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aY + 1
av:
	aZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	R = aZ
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		S = a0
		goto aw
	}
	dK = m.G30
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < a1 {
		goto ax
	}
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(dL))) = a1 + 1
ax:
	a2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	S = a2
aw:
	if 1 < uint32(l2) {
		x = S
		k = N
		y = O
		z = P
		A = Q
		B = R
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dM == 0 {
		de = l2
		goto F
	}
	as = l2 + 1
	if as == 2 {
		x = S
		k = N
		y = O
		z = P
		A = Q
		B = R
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+112+as<<2)))
	if dN == 0 {
		de = as
		goto F
	}
	x = S
	k = N
	y = O
	z = P
	A = Q
	B = R
	goto d
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	goto D
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	goto E
ai:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if T == 1073741823 {
		goto K
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = T + 2
	goto K
aA:
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if s < 1073741822 {
		goto aB
	}
	dV = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	goto L
aj:
	a6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a6))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	if s != 1073741823 {
		goto aA
	}
	goto ak
aB:
	dW = m.G30
	a9 = s + 3
	*(*int32)(unsafe.Add(a, uint32(dW))) = a9
	av = a9
	goto al
a:
	cS = m.G1
	Fn7465(m, cS+81771, e, cS+1473)
	a = m.M
	q = d
	r = 0
	goto f
y:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	cR = m.G1
	Fn7465(m, cR+81771, aG, cR+1473)
	a = m.M
	q = d
	r = 0
	goto f
z:
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = m.G43
	if eG == eH {
		goto aC
	}
	u = 0
	G = g
	b0 = -2147483647
	b1 = b + 68
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	b2 = 0
	H = Fn7449(m, G, b1, b0, b2)
	a = m.M
	if u == b2 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	b7 = 1065
	if H == 0 {
		e = b7
		goto a
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	eI = m.G9
	o = Fn7449(m, eI, b+68, -2147483647, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if o == 0 {
		e = b7
		goto a
	}
	eJ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[124])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if cc == 0 {
		goto aE
	}
	eL = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, o)
	a = m.M
	cd = eL
aF:
	if 0 <= cd {
		goto aG
	}
	J = o
	aG = 1065
	goto y
q:
	bV = m.G1
	Fn7465(m, bV+81771, 1058, bV+1473)
	a = m.M
	j = 0
	goto e
aa:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aH
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bd, d5)
	a = m.M
	if d6 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	be = Fn7466(m, ax)
	a = m.M
	if be == 0 {
		goto q
	}
	f = be
	goto G
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bj = b + 64
	t = az
	D = ay
	bk = 2
	goto ac
ad:
	ec = m.Env.PyObject_SetAttr(m, c, bq, d)
	a = m.M
	bs = ec
	goto ae
af:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	if E == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	ed = m.G5
	if k != ed {
		goto aK
	}
	ee = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[125])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bu == 0 {
		goto aL
	}
	eg = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	h = eg
aM:
	if h != 0 {
		goto aN
	}
	e = 1060
	goto a
g:
	bR = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	eC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aA, eC)
	a = m.M
	if F == 0 {
		goto aO
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		g = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bS + 1
	g = F
	goto z
aK:
	ep = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[127])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if bG == 0 {
		goto aP
	}
	er = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, k)
	a = m.M
	bH = er
aQ:
	if 0 <= bH {
		goto aR
	}
	e = 1063
	goto a
aL:
	eh = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	h = eh
	goto aM
aN:
	ei = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[127])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bw == 0 {
		goto aS
	}
	ek = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, h)
	a = m.M
	bx = ek
aT:
	if 0 <= bx {
		goto aU
	}
	V = d
	aH = 1060
	K = h
	goto I
aS:
	el = m.Env.PyObject_SetAttr(m, c, bv, h)
	a = m.M
	bx = el
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[129])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if bD == 0 {
		goto aV
	}
	en = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, bB)
	a = m.M
	bE = en
aW:
	if 0 <= bE {
		goto g
	}
	e = 1061
	goto a
aV:
	eo = m.Env.PyObject_SetAttr(m, c, bC, bB)
	a = m.M
	bE = eo
	goto aW
aP:
	es = m.Env.PyObject_SetAttr(m, c, bF, k)
	a = m.M
	bH = es
	goto aQ
aR:
	et = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[125])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bJ == 0 {
		goto aX
	}
	ev = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	l = ev
aY:
	if l != 0 {
		goto aZ
	}
	e = 1064
	goto a
aX:
	ew = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	l = ew
	goto aY
aZ:
	n = Fn7659(m, k, l, 0)
	a = m.M
	if n == 0 {
		V = d
		aH = 1064
		K = l
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	ex = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[129])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if bN == 0 {
		goto a0
	}
	ez = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, n)
	a = m.M
	bO = ez
a1:
	if 0 <= bO {
		goto a2
	}
	J = n
	aG = 1064
	goto y
a0:
	eA = m.Env.PyObject_SetAttr(m, c, bM, n)
	a = m.M
	bO = eA
	goto a1
a2:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
aO:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bT, eE)
	a = m.M
	if eF != 0 {
		goto a3
	}
	e = 1065
	goto a
S:
	bU = Fn7466(m, aA)
	a = m.M
	if bU != 0 {
		g = bU
		goto z
	}
	e = 1065
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	u = aC
	G = aB
	b0 = 2
	b1 = b + 64
	goto aD
aE:
	eM = m.Env.PyObject_SetAttr(m, c, cb, o)
	a = m.M
	cd = eM
	goto aF
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	eN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[130])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eO)+76))
	if ch == 0 {
		goto a6
	}
	eP = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, aw)
	a = m.M
	ci = eP
a7:
	if 0 <= ci {
		goto a8
	}
	e = 1066
	goto a
a6:
	eQ = m.Env.PyObject_SetAttr(m, c, cg, aw)
	a = m.M
	ci = eQ
	goto a7
a8:
	eR = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[131])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if ck == 0 {
		goto a9
	}
	eT = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, cj, y)
	a = m.M
	cl = eT
ba:
	if 0 <= cl {
		goto bb
	}
	e = 1067
	goto a
a9:
	eU = m.Env.PyObject_SetAttr(m, c, cj, y)
	a = m.M
	cl = eU
	goto ba
bb:
	cm = 1068
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[132])))
	i = Fn7447(m, eW)
	a = m.M
	if i == 0 {
		e = cm
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G43
	if eX == eY {
		goto bc
	}
	cr = b + 68
	I = i
	cs = -2147483647
	aF = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	p = Fn7449(m, I, cr, cs, 0)
	a = m.M
	Fn7424(m, aF)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if p == 0 {
		e = cm
		goto a
	}
	eZ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[133])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cw == 0 {
		goto be
	}
	e1 = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, p)
	a = m.M
	cx = e1
bf:
	if 0 <= cx {
		goto bg
	}
	J = p
	aG = 1068
	goto y
bc:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn + 1
bh:
	co = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = co + 1
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cr = b + 64
	I = aD
	cs = 2
	aF = aE
	goto bd
be:
	e2 = m.Env.PyObject_SetAttr(m, c, cv, p)
	a = m.M
	cx = e2
	goto bf
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	e3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[134])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cB == 0 {
		goto bj
	}
	e5 = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, z)
	a = m.M
	cC = e5
bk:
	if 0 <= cC {
		goto bl
	}
	e = 1069
	goto a
bj:
	e6 = m.Env.PyObject_SetAttr(m, c, cA, z)
	a = m.M
	cC = e6
	goto bk
bl:
	e7 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[135])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cE == 0 {
		goto bm
	}
	e9 = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, A)
	a = m.M
	cF = e9
bn:
	if 0 <= cF {
		goto bo
	}
	e = 1070
	goto a
bm:
	fa = m.Env.PyObject_SetAttr(m, c, cD, A)
	a = m.M
	cF = fa
	goto bn
bo:
	fb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[136])))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cH == 0 {
		goto bp
	}
	fd = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, B)
	a = m.M
	cI = fd
bq:
	if 0 <= cI {
		goto br
	}
	e = 1071
	goto a
bp:
	fe = m.Env.PyObject_SetAttr(m, c, cG, B)
	a = m.M
	cI = fe
	goto bq
br:
	ff = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[137])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cK == 0 {
		goto bs
	}
	fh = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, x)
	a = m.M
	cL = fh
bt:
	if 0 <= cL {
		goto bu
	}
	e = 1072
	goto a
bs:
	fi = m.Env.PyObject_SetAttr(m, c, cJ, x)
	a = m.M
	cL = fi
	goto bt
bu:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		q = d
		r = cM
		goto f
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN + 1
	q = d
	r = cO
	goto f
}
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dB, b, dC, ar, as, bb, at, dD, dE, r, aa, dF, dG, dH, ab int32
	var bc, h, bd, be, dI, au, dJ, B, bf, ac, dK, dL, dM, bg, bh, bi int32
	var dN, dO, dP, bj, k, dQ, dR, av, aw, bk, bl, bm, bn, C, bo, v int32
	var bp, dS, dT, c, bq, br, bs, bt, bu, dU, dV, bv, bw, ad, bx, dW int32
	var ax, ae, by, dX, bz, ay, bA, bB, D, dY, dZ, d0, d1, az, bC, bD int32
	var bE, d2, d3, d4, af, bF, ag, bG, aA, bH, bI, bJ, aB, bK, E, F int32
	var G, bL, bM, f, bN, bO, d5, bP, d6, ah, w, d7, x, d8, H, bQ int32
	var d9, ea, bR, bS, bT, bU, bV, bW, l, g, i, bX, bY, bZ, eb, aC int32
	var ec, I, b0, b1, ed, ee, ef, b2, n, eg, eh, aD, aE, b3, b4, b5 int32
	var b6, y, J, b7, b8, ei, ej, d, b9, ca, cb, cc, cd, ce, ek, el int32
	var em, en, cf, cg, ch, eo, ci, ep, cj, eq, er, e, ck, es, aF, et int32
	var K, cl, cm, eu, ev, ew, cn, o, ex, co, ey, cp, ez, eA, p, cq int32
	var cr, cs, eB, eC, aG, aH, ct, cu, cv, cw, z, L, cx, cy, eD, eE int32
	var j, cz, cA, cB, cC, eF, eG, cD, ai, cE, eH, cF, eI, eJ, eK, aI int32
	var aj, cG, cH, cI, cJ, cK, cL, cM, eL, aJ, eM, N, cN, cO, eN, eO int32
	var eP, cP, q, eQ, eR, aK, aL, cQ, cR, cS, cT, cU, A, O, cV, ak int32
	var cW, cX, cY, cZ, c0, c1, al, c2, c3, aM, aN, c4, c5, s, t, c6 int32
	var aO, aP, aQ, c7, c8, eS, eT, eU, eV, eW, aR, aS, aT, aU, P, aV int32
	var aW, aX, aY, aZ, c9, da, a0, a1, a2, a3, a4, a5, Q, db, dc, dd int32
	var de, df, am, dg, dh, di, dj, R, S, a6, a7, a8, dk, T, dl, dm int32
	var dn, do, dp, dq, dr, a9, U, V, W, X, ds, dt, an, u, ao, du int32
	var dv, Y, ap, dw, dx, aq, dy, dz, dA, Z int32
	var eX int64
	_, _, _, _, _ = dH, dM, d1, d4, eW
	ba = 0
	dB = m.G0
	b = dB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	dC = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	if l3 == ba {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto b
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 4890
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 98896
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ac+98279, b+48)
	a = m.M
b:
	dA = m.G1
	Fn7966(m, dA+4863, 1581, dA+1698)
	a = m.M
	Z = 0
c:
	m.G0 = b + 128
	return Z
A:
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		Z = Y
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		Z = Y
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		Z = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Z = Y
	goto c
d:
	if u == 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	Y = an
	ap = ao
	goto A
i:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		an = U
		u = W
		ao = X
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dt
	if dt != 0 {
		an = U
		u = W
		ao = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	an = U
	u = W
	ao = X
	goto d
C:
	if R == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if S == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if T == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	dr = m.G1
	Fn7966(m, dr+4863, dk, dr+1698)
	a = m.M
	a9 = 0
	if a6 == a9 {
		an = a9
		u = a7
		ao = a8
		goto d
	}
	U = a9
	V = a6
	W = a7
	X = a8
	goto i
D:
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	R = db
	S = dc
	a6 = dd
	a7 = de
	a8 = df
	dk = dg
	T = dh
	goto C
F:
	Q = 0
	if a4 == Q {
		R = a0
		S = Q
		a6 = a1
		a7 = a2
		a8 = a3
		dk = a5
		T = Q
		goto C
	}
	db = a0
	dc = Q
	dd = a1
	de = a2
	df = a3
	am = a4
	dg = a5
	dh = Q
	goto D
m:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	a0 = aU
	a1 = aW
	a2 = aX
	a3 = aV
	a4 = aY
	a5 = aZ
	goto F
n:
	aT = 0
	aU = aT
	P = c
	aV = h
	aW = aR
	aX = aT
	aY = aT
	aZ = aS
	goto m
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	eS = Fn8220(m)
	a = m.M
	if eS != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	eT = m.G1
	eU = m.G25
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+49421, b+32)
	a = m.M
am:
	a0 = w
	a1 = 0
	a2 = 0
	a3 = h
	a4 = aP
	a5 = 1593
	goto F
a:
	c6 = m.G1
	Fn7966(m, c6+4863, s, c6+1698)
	a = m.M
	U = 0
	V = t
	W = g
	X = i
	goto i
p:
	s = 1594
	t = l
	goto a
I:
	if ch == 0 {
		goto e
	}
	eo = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[142])))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cj == 0 {
		goto an
	}
	eq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	e = eq
ao:
	if e != 0 {
		goto ap
	}
	s = 1596
	t = d
	goto a
q:
	cg = m.G1
	Fn7966(m, cg+4863, 1593, cg+1698)
	a = m.M
	Y = 0
	ap = h
	goto A
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dR = m.G43
	if dQ == dR {
		goto aq
	}
	C = k
	bo = b + 116
	v = 0
	bp = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dT
	c = Fn7958(m, C, bo, bp)
	a = m.M
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G21
	if bu == dU {
		goto as
	}
	dV = m.G20
	if bu != dV {
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 3 {
		D = bv
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		ax = bw
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = dW
au:
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		bz = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = dX
av:
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bA <= 1073741823 {
		bI = ad
		bJ = bA
		aB = ay
		bK = ae
		goto L
	}
	E = ad
	F = ay
	G = ae
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		l = E
		g = F
		i = G
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM == 0 {
		bT = E
		bU = c
		bV = F
		bW = G
		goto N
	}
	l = E
	g = F
	i = G
f:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[139])))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[143])))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aC, ec)
	a = m.M
	if I == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		n = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	n = I
P:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = m.G43
	if eg == eh {
		goto ax
	}
	y = 0
	J = n
	b7 = b + 116
	b8 = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	d = Fn7958(m, J, b7, b8)
	a = m.M
	if y == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if d == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	ek = m.G31
	if g == ek {
		goto S
	}
	el = m.G30
	if g == el {
		goto S
	}
	em = m.G5
	if g != em {
		goto az
	}
S:
	en = m.G31
	ch = base.B2i32(g == en)
	goto I
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aB
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bi, dO)
	a = m.M
	if dP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bj = Fn7969(m, au)
	a = m.M
	if bj == 0 {
		goto q
	}
	k = bj
	goto r
aC:
	if r == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
aD:
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[139])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dI, au, dJ)
	a = m.M
	if B == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		k = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	k = B
	goto r
y:
	if l2 != 1 {
		goto al
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	h = ab
	goto u
z:
	at = 0
	dD = m.G1
	dE = Fn8112(m, l3, l1+l2<<2, b+112, at, b+108, l2, ar, dD+4890, at)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dE < at {
		goto aC
	}
	if l2 != 0 {
		h = r
		goto u
	}
	if r != 0 {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa + 4890
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 98896
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+98279, b+80)
	a = m.M
	goto b
ak:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto z
aq:
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	C = av
	bo = b + 112
	v = aw
	bp = 3
	goto ar
N:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	l = bT
	g = bV
	i = bW
	goto f
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	d5 = m.G1
	bP = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	w = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w != 0 {
		goto aJ
	}
	aO = d5 + 24710
	aP = bP
	aQ = 0
	goto o
V:
	aR = 0
	aS = 1593
	goto n
at:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aI
	}
	goto V
L:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
	E = bI
	F = aB
	G = bK
	goto M
aK:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bF + 1
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG + 1
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bH {
		E = af
		F = aA
		G = ag
		goto M
	}
	bI = af
	bJ = bH
	aB = aA
	bK = ag
	goto L
K:
	if D < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dY = m.G1
	dZ = m.G25
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, dY+98363, b)
	a = m.M
	goto V
as:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == 3 {
		goto aK
	}
	D = bB
	goto K
aN:
	az = 0
	bC = 1593
	if D < az {
		aR = az
		aS = bC
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	bD = m.G1
	if D == 1 {
		goto aO
	}
	bE = 24710
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + bE
	d2 = m.G25
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bD+49421, b+16)
	a = m.M
	aR = az
	aS = bC
	goto n
aO:
	bE = 98896
	goto aP
aJ:
	d7 = m.G1
	x = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aO = d7 + 98896
		aP = bP
		aQ = 1
		goto o
	}
	d8 = m.G1
	H = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		aO = d8 + 24710
		aP = x
		aQ = 2
		goto o
	}
	bQ = 0
	d9 = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ea = Fn8223(m, d9, 3)
	a = m.M
	if !(bQ <= ea) {
		db = w
		dc = H
		dd = bQ
		de = 0
		df = h
		am = x
		dg = 1593
		dh = f
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		l = w
		g = H
		i = x
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		l = w
		g = H
		i = x
		goto f
	}
	bT = w
	bU = f
	bV = H
	bW = x
	goto N
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aQ
	}
	ed = m.G11
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b1, ee)
	a = m.M
	if ef == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b2 = Fn7969(m, aC)
	a = m.M
	if b2 == 0 {
		goto p
	}
	n = b2
	goto P
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	y = aE
	J = aD
	b7 = b + 112
	b8 = 3
	goto ay
az:
	cf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cf {
		ch = cf
		goto I
	}
	s = 1595
	t = d
	goto a
X:
	c5 = 0
	aU = c5
	P = e
	aV = i
	aW = d
	aX = g
	aY = c5
	aZ = c4
	goto m
Y:
	c4 = 1596
	goto X
v:
	aU = aM
	P = e
	aV = i
	aW = d
	aX = g
	aY = aN
	aZ = cq
	goto m
e:
	cM = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[139])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[145])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aJ, eM)
	a = m.M
	if N == 0 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		q = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	q = N
Z:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eR = m.G43
	if eQ == eR {
		goto aU
	}
	cU = b + 116
	A = 0
	O = q
	cV = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	ak = Fn7958(m, O, cU, cV)
	a = m.M
	if A == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if ak != 0 {
		goto aW
	}
	s = 1598
	t = d
	goto a
an:
	er = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	e = er
	goto ao
ap:
	ck = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[139])))
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[146])))
	et = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aF, et)
	a = m.M
	if K == 0 {
		goto aX
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		o = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl + 1
	o = K
ab:
	ex = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[147])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cp == 0 {
		goto aY
	}
	ez = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, o, co)
	a = m.M
	p = ez
aZ:
	cq = 1596
	if p != 0 {
		goto a0
	}
	aM = o
	aN = 0
	goto v
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a1
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cm, ev)
	a = m.M
	if ew == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cn = Fn7969(m, aF)
	a = m.M
	if cn == 0 {
		goto Y
	}
	o = cn
	goto ab
aY:
	eA = m.Env.PyObject_GetAttr(m, o, co)
	a = m.M
	p = eA
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G43
	if eB == eC {
		goto a2
	}
	z = 0
	L = p
	cx = b + 116
	cy = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eE
	j = Fn7958(m, L, cx, cy)
	a = m.M
	if z == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	if j == 0 {
		c4 = cq
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G20
	if eF != eG {
		goto a4
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cD <= ai {
		goto ae
	}
	if ai <= cD>>1 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eH+ai<<2))) = j
g:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cu + 1
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	z = aH
	L = aG
	cx = b + 112
	cy = 2
	goto a3
a4:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aI = 0
	aj = m.Env.PyObject_VectorcallMethod(m, eK, b+112, int32(-2147483646), aI)
	a = m.M
	if aj == aI {
		aM = aI
		aN = j
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto g
ae:
	cF = 0
	eI = m.Env.PyList_Append(m, e, j)
	a = m.M
	if eI < cF {
		aM = cF
		aN = j
		goto v
	}
	goto g
aT:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ah
	}
	eN = m.G11
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cO, eO)
	a = m.M
	if eP != 0 {
		goto a8
	}
	s = 1598
	t = d
	goto a
ah:
	cP = Fn7969(m, aJ)
	a = m.M
	if cP != 0 {
		q = cP
		goto Z
	}
	s = 1598
	t = d
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cQ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cQ + 1
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR + 1
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cU = b + 112
	A = aL
	O = aK
	cV = 2
	goto aV
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	al = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if al == 0 {
		s = 1599
		t = d
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = d
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = i
	U = al
	V = d
	W = g
	X = i
	goto i
}
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bu, eh, aS, aT, bv, aU, bw, aV, ei, ej, bx, ek, by, el int32
	var bz, aW, em, aw, en, eo, ep, ax, bA, bB, ay, bC, aX, aY, bD, eq int32
	var bE, er, bF, p, E, aZ, bG, es, z, bH, Y, et, bI, bJ, bK, eu int32
	var ev, ew, az, bL, bM, bN, bO, bP, ex, ey, d, bQ, bR, ez, bS, a0 int32
	var bT, bU, bV, eA, eB, a1, a2, e, eC, bW, eD, eE, eF, eG, eH, bX int32
	var bY, bZ, F, b0, eI, a3, b1, eJ, eK, a4, h, ac, ad, ae, eL, a5 int32
	var G, eM, b2, a6, b3, a7, b4, eN, H, t, q, b5, w, b6, b7, eO int32
	var eP, I, b8, a8, b9, ca, cb, cc, cd, eQ, eR, eS, a9, eT, eU, ce int32
	var eV, cf, eW, eX, eY, eZ, Z, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var x, A, aA, cp, e0, i, e1, J, e2, v, e3, e4, e5, af, ba, bb int32
	var cq, cr, bc, bd, cs, be, e6, bf, ct, e7, cu, bg, cv, bh, bi, cw int32
	var cx, bj, cy, e8, u, aB, e9, fa, cz, cA, ag, ah, cB, aC, cC, cD int32
	var cE, cF, fb, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF, cO, cP int32
	var cQ, aG, cR, cS, cT, cU, cV, fc, fd, cW, cX, fe, cY, ff, cZ, c0 int32
	var fg, c1, c2, c3, c4, c5, f, g, B, C, c, K, fh, bk, L, fi int32
	var c6, bl, c7, bm, c8, fj, N, r, s, c9, fk, aa, da, fl, fm, db int32
	var O, dc, dd, fn, de, df, dg, dh, di, dj, dk, dl, dm, dn, fo, ab int32
	var bn, fp, fq, bo, do, dp, fr, aH, dq, dr, ds, aI, dt, du, bp, ai int32
	var fs, P, D, ft, dv, fu, fv, fw, fx, fy, bq, dw, br, dx, fz, dy int32
	var bs, dz, fA, fB, bt, fC, aJ, dA, aK, dB, dC, dD, dE, aL, dF, dG int32
	var dH, dI, dJ, dK, dL, aM, dM, dN, dO, dP, aj, ak, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j, k, l, n, o, aN, dY, dZ, aO, d0, d1, al int32
	var am, an, ao, ap, aP, d2, d3, fD, Q, R, S, T, aq, ar, as, at int32
	var d4, d5, U, y, V, W, X, d6, d7, d8, d9, ea, eb, aQ, ec, ed int32
	var aR, ee, ef, au, av int32
	var fE int64
	_, _, _ = ep, et, ew
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	fE = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	if l3 == 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 13784
	et = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto am
	}
	bI = Y + 5792
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto ao
	}
	bJ = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto aq
	}
	bK = Y + 24710
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, Y+98279, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bN = m.G1
	Fn9771(m, bN+13762, 925, bN+2156)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 96
	return av
h:
	if U == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto o
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aQ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aR == 0 {
		au = y
		av = V
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		au = y
		av = V
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		au = y
		av = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	au = y
	av = V
	goto g
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = aq
	y = b
	V = ar
	W = as
	X = at
	goto h
d:
	if z == 0 {
		U = Q
		y = b
		V = R
		W = S
		X = T
		goto h
	}
	aq = Q
	ar = R
	as = S
	at = T
	goto s
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	fD = m.G1
	Fn9771(m, fD+13762, ap, al)
	a = m.M
	Q = am
	R = 0
	S = an
	T = ao
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bP = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	d = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ez = m.G1
	bS = ez + 2156
	if d != 0 {
		goto au
	}
	a0 = 0
	j = bS
	k = a0
	l = a0
	n = a0
	o = 933
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	al = j
	am = k
	an = l
	ao = n
	ap = o
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[154])))
	z = Fn9763(m, es, b+76, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto as
	}
	bH = 0
	al = bG + 2156
	am = bH
	an = aZ
	ao = bH
	ap = 932
	goto e
T:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto X
	case 1:
		goto av
	default:
		goto al
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
U:
	aV = 0
	ei = m.G1
	ej = Fn9873(m, l3, l1+l2<<2, b+72, aV, b+64, l2, aS, ei+13784, aV)
	a = m.M
	if ej < aV {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx != 0 {
		aW = bx
		goto aw
	}
	ek = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < by {
		goto ax
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	aW = bz
aw:
	if l2 != 0 {
		p = aW
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if em != 0 {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 13784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 98896
	en = m.G10
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aw+98279, b+32)
	a = m.M
	goto m
V:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto U
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bv + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aX != 0 {
		p = aX
		goto i
	}
	eq = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto aB
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
aB:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	p = bF
	goto i
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	aX = ay
	goto X
am:
	bI = Y + 6863
	goto an
ao:
	bJ = 1
	goto ap
aq:
	bK = Y + 98896
	goto ar
au:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if d != z {
		goto aD
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if bV <= 1073741823 {
		goto aE
	}
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&4 != 0 {
		goto aF
	}
	a1 = 0
	f = a1
	g = a1
	B = bT
	C = a1
	c = d
c:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bk = fh
aG:
	L = *(*int32)(unsafe.Add(a, uint32(bk)))
	if L == 0 {
		goto aH
	}
	fi = m.G5
	if L != fi {
		goto aI
	}
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c6 != 0 {
		bk = c6
		goto aG
	}
	bl = 0
	N = bl
	r = bl
	s = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		aa = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = fk
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	da = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[156])))
	db = 0
	O = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if aa == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	fn = m.G1
	if O == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if r == dg {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		ab = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = fo
aM:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[157])))
	bo = m.Env.PyObject_VectorcallMethod(m, fq, b+72, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if ab == bn {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fr = m.G1
	if bo != 0 {
		goto aN
	}
	j = fr + 2156
	k = c
	l = f
	n = g
	o = 953
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = bV + 1
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
Z:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	j = dS
	k = dT
	l = dU
	n = dV
	o = dW
	goto b
aF:
	a2 = 0
	e = Fn9887(m, d, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	eC = m.G1
	bW = 938
	if e == 0 {
		j = eC + 2156
		k = d
		l = a2
		n = 0
		o = bW
		goto b
	}
	eD = m.G31
	if e == eD {
		goto aa
	}
	eE = m.G30
	if e == eE {
		goto aa
	}
	eF = m.G5
	if e != eF {
		goto aO
	}
aa:
	eG = m.G31
	bZ = base.B2i32(e == eG)
aP:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != 0 {
		goto aQ
	}
	if 1073741823 < F {
		goto ab
	}
	b0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[155])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		a4 = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[155])))
	a4 = eK
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	h = a4
j:
	if d != 0 {
		goto aS
	}
	ac = 933
aT:
	if d != 0 {
		goto aU
	}
	ad = bS
aV:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	a5 = eL
aW:
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	if G == 0 {
		goto aX
	}
	eM = m.G5
	if G != eM {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b2 != 0 {
		a5 = b2
		goto aW
	}
	a6 = 0
	H = a6
	t = a6
	q = a6
aZ:
	b5 = 0
	w = Fn9887(m, d, 2, b5)
	a = m.M
	if w != 0 {
		goto a0
	}
	x = 0
	A = 943
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cp == aA {
		i = b5
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	i = e0
a1:
	e1 = m.G48
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = m.G89
	if i == J {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i == v {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+84))
	if -1 < e4 {
		goto ad
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e5&64 == 0 {
		goto ad
	}
	if J == 0 {
		goto a2
	}
	af = 1
	if i == J {
		u = af
		goto a
	}
	if i == v {
		u = af
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto a3
	}
	bb = i
a4:
	if bb == 0 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cq != J {
		bb = cq
		goto a4
	}
	u = af
a:
	aB = u
B:
	cz = aB
a6:
	if cz == 0 {
		ah = A
		goto a7
	}
A:
	cA = m.G1
	Fn9771(m, cA+13762, A, cA+2156)
	a = m.M
	Fn9884(m, ae, b+92, b+84, b+88)
	a = m.M
	ag = Fn9887(m, d, 2, 0)
	a = m.M
	if ag != 0 {
		goto a8
	}
	ah = 946
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	if aC == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fb = m.G1
	if t != 0 {
		goto a9
	}
	j = fb + 2156
	k = d
	l = x
	n = h
	o = ah
	goto b
aO:
	eH = m.G1
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aP
	}
	j = eH + 2156
	k = d
	l = bX
	n = 0
	o = bW
	goto b
aQ:
	if !(F < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if F == 1073741823 {
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		h = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto j
aS:
	ac = 0
	goto aT
aU:
	ad = 0
	goto aV
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b3 + 1
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
bb:
	eN = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	t = eN
	q = a7
	goto aZ
ae:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = c2
	g = h
	B = c3
	C = c4
	c = c5
	goto c
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 + 1
bc:
	b7 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	I = m.Env.PyObject_VectorcallMethod(m, eP, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b8 < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
E:
	if I != 0 {
		goto be
	}
	x = 0
	A = 943
	goto ac
bd:
	a8 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = a8
bg:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto E
bf:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9
	goto bg
be:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = b + 76
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[159])))
	eS = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eR != a9 {
		goto bh
	}
	ce = 24
bi:
	eV = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(eV+ce)))
	if cf == 0 {
		goto af
	}
	eW = m.G17
	eX = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, eW, cd, -2147483646, 0)
	a = m.M
	Z = eX
bj:
	if Z != 0 {
		goto bk
	}
	x = I
	A = 944
	goto ac
af:
	eY = m.G17
	eZ = m.Env.PyObject_VectorcallDict(m, eY, cd, int32(-2147483646), int32(0))
	a = m.M
	Z = eZ
	goto bj
bh:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+85)))
	if eT&8 == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ce = eU
	goto bi
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if q == ci {
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if t == 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	c2 = I
	c3 = ac
	c4 = ad
	c5 = Z
	goto ae
a9:
	ff = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cZ <= 1073741823 {
		goto bl
	}
	j = ff + 2156
	k = d
	l = x
	n = h
	o = ah
	goto b
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = H
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aG == cR {
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if q == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	fc = m.G1
	if t != 0 {
		goto bm
	}
	f = x
	g = h
	B = A
	C = fc + 2156
	c = ag
	goto c
ad:
	e9 = m.Env.PyErr_GivenExceptionMatches(m, i, J)
	a = m.M
	if e9 != 0 {
		goto A
	}
	fa = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	cz = fa
	goto a6
a2:
	cu = 1
	if i == v {
		u = cu
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cv {
		goto bo
	}
	aB = 0
	goto B
a5:
	e6 = m.G14
	if J == e6 {
		u = af
		goto a
	}
	bf = i
bp:
	if bf == 0 {
		goto bq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if ct != v {
		bf = ct
		goto bp
	}
	u = af
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cr) {
		aB = 0
		goto B
	}
	bc = ba + 16
	bd = cr + -1
br:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cs == J) | base.B2i32(cs == v)
	if be != 0 {
		u = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto br
	}
	u = be
	goto a
bq:
	e7 = m.G14
	aB = base.B2i32(v == e7)
	goto B
bn:
	bj = i
bs:
	if bj == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cy != v {
		bj = cy
		goto bs
	}
	u = cu
	goto a
bo:
	bh = bg + 16
	bi = cv + -1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	cx = base.B2i32(cw == v)
	if cw == v {
		u = cx
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bu
	}
	u = cx
	goto a
bt:
	e8 = m.G14
	u = base.B2i32(v == e8)
	goto a
bm:
	fd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(cW <= 1073741823) {
		f = x
		g = h
		B = A
		C = fd + 2156
		c = ag
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	fe = m.G1
	cY = fe + 2156
	if cX == 0 {
		c2 = x
		c3 = A
		c4 = cY
		c5 = ag
		goto ae
	}
	f = x
	g = h
	B = A
	C = cY
	c = ag
	goto c
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	fg = m.G1
	c1 = fg + 2156
	if c0 != 0 {
		j = c1
		k = d
		l = x
		n = h
		o = ah
		goto b
	}
	dS = c1
	dT = d
	dU = x
	dV = h
	dW = ah
	dX = t
	goto Z
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 + 1
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bw:
	fj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	r = bm
	s = fj
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Q = c
	R = bo
	S = f
	T = g
	goto d
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	ai = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fs = m.G89
	if ai == bp {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	if P != D {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	aK = ai
by:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = N
	if aL == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if r == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if s != 0 {
		goto bA
	}
	Q = c
	R = p
	S = f
	T = g
	goto d
k:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	if aM == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if O != 0 {
		goto bB
	}
	aj = 949
bC:
	if O != 0 {
		goto bD
	}
	ak = fn + 2156
bE:
	if s != 0 {
		goto bF
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if dv&67108864 == 0 {
		goto bG
	}
	fu = Fn9883(m, P, D)
	a = m.M
	bt = fu
ai:
	if bt == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aJ = fC
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = dA
	if aJ == dA {
		goto O
	}
	aK = aJ
	goto by
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto l
	}
	if -1 < dv {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fx&1073741824 == 0 {
		goto l
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fy&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bq == 0 {
		goto bH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dw < 1 {
		goto k
	}
	br = bq + 16
	dx = dw
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if fz == D {
		aJ = ai
		goto aj
	}
	dy = dx + -1
	if dy == 0 {
		goto k
	}
	br = br + 4
	dx = dy
	goto bI
l:
	fB = m.Env.PyErr_GivenExceptionMatches(m, P, D)
	a = m.M
	bt = fB
	goto ai
bH:
	bs = P
bJ:
	if bs == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dz != D {
		bs = dz
		goto bJ
	}
	aJ = ai
	goto aj
bK:
	fA = m.G14
	bt = base.B2i32(D == fA)
	goto ai
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dJ <= 1073741823) {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = c
	R = p
	S = f
	T = g
	goto d
bB:
	aj = B
	goto bC
bD:
	ak = C
	goto bE
bF:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dQ <= 1073741823) {
		j = ak
		k = c
		l = f
		n = g
		o = aj
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR == 0 {
		dS = ak
		dT = c
		dU = f
		dV = g
		dW = aj
		dX = s
		goto Z
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
}
