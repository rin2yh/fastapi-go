//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p62"
	"unsafe"
)

func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eD = Fn524(m, l3, l1+l2<<2, b+80, 0, b+64, bH, aQ, eC+80408, bI)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 30144
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aL+122397, b+32)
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
	Fn388(m, eA+80179, 284, eA+2351)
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
	bW = Fn392(m, d, s)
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
	b4 = Fn392(m, d, t)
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
	cc = Fn392(m, d, u)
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
	ck = Fn392(m, d, v)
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
	cp = Fn546(m, i, fb, ae)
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
	Fn368(m, T)
	a = m.M
	Fn368(m, S)
	a = m.M
	Fn368(m, V)
	a = m.M
	Fn368(m, X)
	a = m.M
	Fn368(m, Z)
	a = m.M
	Fn368(m, Y)
	a = m.M
	Fn368(m, U)
	a = m.M
	ej = m.G1
	Fn388(m, ej+80179, W, ej+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30144
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ar+122397, b)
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
	bU = Fn410(m, a1)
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
	F = Fn382(m, fq)
	a = m.M
	if F == 0 {
		d6 = n
		d7 = ae
		d8 = a6
		goto M
	}
	cF = 0
	cG = Fn392(m, n, F)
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
	G = Fn382(m, fs)
	a = m.M
	if G == a7 {
		A = a7
		B = cL
		goto b
	}
	at = Fn536(m, G, i)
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
	b2 = Fn410(m, a2)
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
	ca = Fn410(m, a3)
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
	ci = Fn410(m, a4)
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
	cw = Fn410(m, a5)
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
		fj = Fn534(m, h, i)
		a = m.M
		E = fj
		goto R
	}
aY:
	fk = Fn535(m, h, i)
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
	dj = Fn546(m, i, fO, 1)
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
	f = Fn382(m, fu)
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
	I = Fn394(m, o, x, cX)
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
	ag = Fn547(m, I, fK, 1, c3)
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
	dc = Fn399(m, ah, da, db)
	a = m.M
	Fn368(m, ba)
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
	J = Fn382(m, fU)
	a = m.M
	if J == 0 {
		d6 = p
		d7 = av
		d8 = bb
		goto M
	}
	dn = 0
	do = Fn392(m, p, J)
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
	K = Fn382(m, fW)
	a = m.M
	if K == bc {
		A = bc
		B = dt
		goto b
	}
	ax = Fn536(m, K, i)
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
	g = Fn382(m, fY)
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
	N = Fn394(m, q, z, dE)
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
	ai = Fn547(m, N, ge, 1, dJ)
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
	dS = Fn399(m, aj, dQ, dR)
	a = m.M
	Fn368(m, bf)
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
func Fn557(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn558(m, l1, dx)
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
	aQ = Fn559(m, l1, y)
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
	X = Fn399(m, gl, h+8, -2147483647)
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
	Fn401(m, X, dc, dc)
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
	Fn388(m, dg+5279, c, dg+2351)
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
	Fn388(m, di+5279, 434, di+2351)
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
	Fn388(m, c4+5279, x, c4+2351)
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
	b = Fn399(m, Q, bg, bh)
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
	aN = Fn410(m, ak)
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
	a7 = Fn410(m, am)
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
	bb = Fn410(m, an)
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
	Fn388(m, c0+5279, p, c0+2351)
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
	cA = Fn410(m, ay)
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
	V = Fn382(m, fU)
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
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, dS, b, a5, aH, aI, a6, aJ, a7, aK, a8, aL, dT, dU, a9, dV int32
	var ba, dW, bb, al, dX, aM, dY, am, bc, aN, aO, bd, aP, be, dZ, bf int32
	var d0, bg, S, d1, bh, bi, d2, d3, d4, l, w, bj, f, bk, bl, d5 int32
	var aQ, d6, T, bm, bn, d7, d8, d9, bo, s, ea, eb, aR, aS, bp, bq int32
	var br, bs, bt, U, G, bu, c, bv, bw, bx, by, an, bz, bA, ec, ed int32
	var bB, bC, ee, bD, ef, aT, eg, V, bE, bF, eh, ei, ej, ek, el, bG int32
	var t, em, en, aU, aV, bH, bI, bJ, bK, bL, W, H, bM, bN, bO, bP int32
	var bQ, bR, bS, eo, ep, bT, eq, bU, er, d, bV, es, et, e, bW, bX int32
	var eu, ev, ew, ex, bY, bZ, b0, b1, b2, b3, ey, ez, q, b4, b5, eA int32
	var eB, eC, eD, b6, b7, b8, b9, ca, cb, cc, eE, eF, r, cd, ce, eG int32
	var eH, eI, eJ, cf, cg, eK, eL, eM, eN, ch, ci, eO, eP, eQ, eR, cj int32
	var ck, eS, eT, I, cl, cm, aW, ao, cn, co, cp, cq, ap, eU, eV, x int32
	var eW, cr, eX, cs, eY, eZ, u, ct, cu, e0, cv, e1, cw, e2, e3, y int32
	var cx, X, cy, cz, cA, cB, cC, e4, e5, cD, cE, cF, cG, cH, cI, cJ int32
	var e6, e7, Y, cK, e8, e9, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, fa, fb, Z, aX, cX, fc, fd, cY, cZ, c0, c1, c2, fe, ff int32
	var z, fg, c3, fh, c4, fi, fj, v, c5, c6, c7, fk, c8, fl, c9, fm int32
	var fn, A, J, da, db, dc, dd, aq, de, df, dg, dh, di, aY, aZ, dj int32
	var dk, dl, a0, K, B, L, N, O, P, dm, dn, aa, ab, ac, ad, ae int32
	var do, dp, C, af, ag, ah, dq, dr, ar, as, at, ds, dt, D, E, du int32
	var dv, dw, dx, dy, g, h, i, j, dz, n, k, o, p, fo, au, a1 int32
	var av, aw, a2, dA, Q, ai, aj, fp, a3, a4, ax, ay, dB, F, R, dC int32
	var dD, az, dE, dF, aA, dG, dH, aB, dI, dJ, dK, aC, fq, fr, fs, aD int32
	var dL, dM, aE, dN, dO, aF, dP, dQ, dR, ak int32
	var ft, fu int64
	_, _, _ = d1, d4, fs
	aG = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	ft = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fu
	if l3 == aG {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 94133
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 30144
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto at
	}
	bh = S + 6181
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 2 {
		goto av
	}
	bi = 3
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, S+122397, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	dR = m.G1
	Fn388(m, dR+94114, 1627, dR+2351)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 94133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 30144
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aC+122397, b+32)
	a = m.M
	goto j
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ax:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bk + 1
ay:
	bl = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		s = T
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
	s = T
y:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G43
	if ea == eb {
		goto aA
	}
	bt = b + 84
	U = s
	G = 0
	bu = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	c = Fn399(m, U, bt, bu)
	a = m.M
	if G == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	an = 0
	if c == an {
		dy = an
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[34])))
	if c != ed {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB <= 1073741823 {
		goto aD
	}
	F = c
	R = l
n:
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		ak = F
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		ak = F
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		ak = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ak = F
	goto g
t:
	switch l2 + -2 {
	case 0:
		aN = aG
		goto D
	case 1:
		goto aE
	default:
		goto as
	}
u:
	aL = 0
	dT = m.G1
	dU = Fn524(m, l3, l1+l2<<2, b+80, aL, b+64, l2, aH, dT+94133, aL)
	a = m.M
	if dU < aL {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto aF
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aG
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aG:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
aF:
	if 1 < uint32(l2) {
		l = al
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dX == 0 {
		dK = l2
		goto x
	}
	aM = l2 + 1
	if aM == 2 {
		l = al
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+64+aM<<2)))
	if dY == 0 {
		dK = aM
		goto x
	}
	l = al
	goto c
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto v
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto w
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < be {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = be + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	if aN != 0 {
		l = aN
		goto c
	}
	dZ = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bf {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bf + 1
aM:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	l = bg
	goto c
aE:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bc + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = am
	goto D
at:
	bh = S + 7131
	goto au
av:
	bi = 2
	goto aw
E:
	if 1073741823 < a4 {
		F = ax
		R = ay
		goto n
	}
	dB = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB
	if dB != 0 {
		F = ax
		R = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = ax
	R = ay
	goto n
d:
	fp = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = Q
	a4 = fp
	ax = ai
	ay = aj
	goto E
F:
	if 1073741823 < a2 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	dA = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dA
	if dA != 0 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Q = au
	ai = av
	aj = aw
	goto d
b:
	if k == 0 {
		Q = n
		ai = o
		aj = p
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	au = n
	a1 = k
	av = o
	aw = p
	a2 = fo
	goto F
a:
	dz = m.G1
	Fn388(m, dz+94114, j, dz+2351)
	a = m.M
	n = g
	k = h
	o = 0
	p = i
	goto b
A:
	g = w
	h = dy
	i = l
	j = 1629
	goto a
G:
	dy = 0
	goto A
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aO
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bn, d8)
	a = m.M
	if d9 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bo = Fn410(m, aQ)
	a = m.M
	if bo == 0 {
		goto G
	}
	s = bo
	goto y
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bt = b + 80
	U = aR
	G = aS
	bu = 2
	goto aB
aC:
	ee = m.G5
	if l != ee {
		d = l
		goto I
	}
	bD = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[35])))
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aT, eg)
	a = m.M
	if V == 0 {
		goto aR
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		t = V
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	t = V
J:
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	en = m.G43
	if em == en {
		goto aS
	}
	bL = b + 84
	W = t
	H = 0
	bM = -2147483648
aT:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bO = Fn399(m, W, bL, bM)
	a = m.M
	if H == bN {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	eo = m.G5
	if bO != 0 {
		goto aU
	}
	g = c
	h = 0
	i = eo
	j = 1634
	goto a
aD:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	a3 = c
	a4 = bC
	ax = c
	ay = l
	goto E
I:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	e = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483645), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if e != 0 {
		goto aW
	}
	g = c
	h = 0
	i = d
	j = 1636
	goto a
aR:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto M
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.G5
	ek = m.Env.PyErr_GivenExceptionMatches(m, bF, ei)
	a = m.M
	if ek != 0 {
		goto aX
	}
	g = c
	h = an
	i = ej
	j = 1634
	goto a
M:
	el = m.G5
	bG = Fn410(m, aT)
	a = m.M
	if bG != 0 {
		t = bG
		goto J
	}
	g = c
	h = an
	i = el
	j = 1634
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bI + 1
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bL = b + 80
	W = aU
	H = aV
	bM = 1
	goto aT
aU:
	ep = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bT {
		goto O
	}
	eq = m.G5
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = bU
	if bU != 0 {
		goto O
	}
	er = m.G5
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
O:
	d = bO
	goto I
aW:
	eu = m.G31
	if e == eu {
		goto P
	}
	ev = m.G30
	if e == ev {
		goto P
	}
	ew = m.G5
	if e != ew {
		goto a0
	}
P:
	ex = m.G31
	bZ = base.B2i32(e == ex)
a1:
	if bZ == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b0 <= 1073741823 {
		goto a3
	}
	Q = c
	ai = e
	aj = d
	goto d
a0:
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bY {
		bZ = bY
		goto a1
	}
	g = c
	h = e
	i = d
	j = 1637
	goto a
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
a4:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	q = m.Env.PyObject_VectorcallMethod(m, ez, b+80, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if q != 0 {
		goto a5
	}
	g = c
	h = e
	i = d
	j = 1640
	goto a
a3:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	au = c
	a1 = e
	av = e
	aw = d
	a2 = b1
	goto F
a5:
	eA = m.G31
	if q == eA {
		goto R
	}
	eB = m.G30
	if q == eB {
		goto R
	}
	eC = m.G5
	if q != eC {
		goto a6
	}
R:
	eD = m.G31
	b8 = base.B2i32(q == eD)
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if b8 == 0 {
		goto a8
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a9:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eF, b+80, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if r != 0 {
		goto ba
	}
	g = c
	h = e
	i = d
	j = 1641
	goto a
U:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	g = c
	h = e
	i = d
	j = dw
	goto a
h:
	if E == 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dw = D
	dx = E
	goto U
V:
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		D = ar
		E = as
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		D = ar
		E = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	D = ar
	E = as
	goto h
i:
	if C == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if ah == 0 {
		D = af
		E = ag
		goto h
	}
	ar = af
	as = ag
	at = ah
	goto V
s:
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < do {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = aa
	af = ab
	ag = ad
	ah = ae
	goto i
e:
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if N == 0 {
		C = K
		af = L
		ag = O
		ah = P
		goto i
	}
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
	goto s
X:
	a0 = 0
	K = a0
	B = dj
	L = dk
	N = dl
	O = a0
	P = a0
	goto e
a6:
	b6 = 0
	b7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b6 <= b7 {
		b8 = b7
		goto a7
	}
	dj = q
	dk = 1640
	dl = b6
	goto X
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if cT == 0 {
		goto bb
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bc:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[38])))
	Z = Fn382(m, fb)
	a = m.M
	if Z != 0 {
		goto bd
	}
	aX = 0
	aa = aX
	ab = 1642
	ac = d
	ad = aX
	ae = aX
	goto s
a8:
	eK = m.G31
	if c == eK {
		goto aa
	}
	eL = m.G30
	if c == eL {
		goto aa
	}
	eM = m.G5
	if c != eM {
		goto be
	}
aa:
	eN = m.G31
	ci = base.B2i32(c == eN)
bf:
	if ci != 0 {
		goto bg
	}
	eO = m.G31
	if f == eO {
		goto ab
	}
	eP = m.G30
	if f == eP {
		goto ab
	}
	eQ = m.G5
	if f != eQ {
		goto bh
	}
ab:
	eR = m.G31
	cq = base.B2i32(f == eR)
bi:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq == 0 {
		goto bj
	}
	if 1073741823 < ap {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bk:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[39])))
	x = Fn382(m, eV)
	a = m.M
	if x != 0 {
		goto bl
	}
	ar = 1648
	as = 0
	at = d
	goto V
ba:
	eG = m.G31
	if r == eG {
		goto ac
	}
	eH = m.G30
	if r == eH {
		goto ac
	}
	eI = m.G5
	if r != eI {
		goto bm
	}
ac:
	eJ = m.G31
	cT = base.B2i32(r == eJ)
	goto Y
bm:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cf <= cg {
		cT = cg
		goto Y
	}
	dj = r
	dk = 1641
	dl = cf
	goto X
be:
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bf
	}
	g = c
	h = e
	i = d
	j = 1646
	goto a
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ck + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	I = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if I != 0 {
		goto bo
	}
	g = c
	h = e
	i = d
	j = 1653
	goto a
bh:
	cj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cj {
		cq = cj
		goto bi
	}
	g = c
	h = e
	i = d
	j = 1647
	goto a
bo:
	aW = 0
	ao = Fn538(m, I, aW, aW)
	a = m.M
	if ao == 0 {
		cn = 0
		aa = cn
		ab = 1653
		ac = I
		ad = aW
		ae = cn
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = c
	k = e
	o = ao
	p = d
	goto b
bj:
	if 1073741823 < ap {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bp:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[41])))
	Y = Fn382(m, e7)
	a = m.M
	if Y == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cK = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cL = m.Env.PyObject_VectorcallMethod(m, e9, b+80, int32(-2147483645), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if cL != 0 {
		n = c
		k = e
		o = cL
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1651
	goto a
bl:
	eW = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[44])))
	eX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cs == 0 {
		goto br
	}
	eY = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	u = eY
bs:
	ct = 1649
	cu = 0
	if u != 0 {
		goto bt
	}
	cx = 0
bu:
	K = cx
	B = x
	L = ct
	N = cu
	O = 0
	P = d
	goto e
br:
	eZ = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	u = eZ
	goto bs
bv:
	X = Fn642(m, u, y)
	a = m.M
	if X != 0 {
		goto bw
	}
	K = u
	B = x
	L = ct
	N = cu
	O = y
	P = d
	goto e
bt:
	e0 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[44])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cw == 0 {
		goto bx
	}
	e2 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	y = e2
by:
	if y != 0 {
		goto bv
	}
	cx = u
	goto bu
bx:
	e3 = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	y = e3
	goto by
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ag
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	cC = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cD = m.Env.PyObject_VectorcallMethod(m, e5, b+80, int32(-2147483644), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto ak
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	if cD != 0 {
		n = c
		k = e
		o = cD
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1648
	goto a
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cQ <= 1073741823) {
		g = c
		h = e
		i = d
		j = 1651
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	cS = 1651
	if cR != 0 {
		g = c
		h = e
		i = d
		j = cS
		goto a
	}
	dw = cS
	dx = d
	goto U
bb:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[10])))
	z = Fn382(m, ff)
	a = m.M
	if z != 0 {
		goto bz
	}
	g = c
	h = e
	i = d
	j = 1644
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	cX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cY = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto al
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		goto am
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c2
	if c2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	if cY != 0 {
		n = c
		k = e
		o = cY
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1642
	goto a
bz:
	fg = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[44])))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if c4 == 0 {
		goto bA
	}
	fi = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, f, c3)
	a = m.M
	v = fi
bB:
	c5 = 1644
	c6 = 0
	if v != 0 {
		goto bC
	}
	c7 = 0
	aY = c7
	aZ = c7
an:
	K = aY
	B = z
	L = c5
	N = aZ
	O = c6
	P = 0
	goto e
bA:
	fj = m.Env.PyObject_GetAttr(m, f, c3)
	a = m.M
	v = fj
	goto bB
bC:
	fk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[44])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if c9 == 0 {
		goto bD
	}
	fm = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	A = fm
bE:
	if A != 0 {
		goto bF
	}
	aY = v
	aZ = 0
	goto an
bD:
	fn = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	A = fn
	goto bE
bF:
	J = Fn642(m, v, A)
	a = m.M
	if J == 0 {
		aY = v
		aZ = A
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto ap
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	aq = Fn536(m, z, J)
	a = m.M
	if aq == 0 {
		de = 0
		K = de
		B = z
		L = c5
		N = de
		O = c6
		P = J
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = c
	k = e
	o = aq
	p = d
	goto b
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, aF, c0, ai, a8, aG, a9, aH, ba, aI, bb, aJ, bc, aK, c1 int32
	var c2, aL, bd, aM, be, aN, bf, aO, bg, aj, c3, c4, c5, aP, c6, c7 int32
	var bh, bi, aQ, bj, aR, c8, bk, bl, aS, y, z, c9, da, db, dc, bm int32
	var bn, e, d, bo, h, bp, dd, bq, de, br, df, dg, l, bs, bt, bu int32
	var A, bv, g, bw, bx, by, bz, bA, dh, di, bB, dj, dk, B, ak, bC int32
	var bD, bE, bF, dl, dm, bG, dn, bH, do, bI, dp, dq, p, n, bJ, bK int32
	var bL, bM, aT, dr, bN, bO, N, ds, al, bP, bQ, bR, bS, bT, bU, bV int32
	var c, dt, bW, du, bX, dv, dw, j, O, P, aU, bY, bZ, C, f, b0 int32
	var b1, b2, b3, b4, b5, dx, dy, b6, dz, dA, D, b7, am, b8, b9, ca int32
	var cb, dB, dC, cc, dD, cd, dE, ce, dF, dG, q, k, cf, cg, ch, aV int32
	var aW, aX, dH, ci, aY, cj, Q, dI, an, ck, cl, cm, cn, co, cp, cq int32
	var i, ao, cr, cs, E, F, G, H, ct, aZ, a0, a1, ap, aq, ar, as int32
	var at, dJ, dK, dL, dM, dN, R, S, T, U, V, a2, a3, au, a4, a5 int32
	var a6, cu, cv, r, s, t, u, v, cw, cx, I, J, K, L, W, X int32
	var Y, Z, cy, cz, aa, ab, av, cA, a7, ac, ad, ae, af, cB, cC, w int32
	var o, x, cD, cE, cF, cG, aw, cH, cI, ax, cJ, cK, ay, cL, cM, az int32
	var cN, cO, ag, aA, dO, dP, dQ, aB, cP, cQ, aC, cR, cS, aD, cT, cU int32
	var aE, cV, cW, cX, ah int32
	var cY, dR, dS int64
	_, _, _ = c5, dN, dQ
	cZ = m.G0
	b = cZ - 128
	m.G0 = b
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	aF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	dR = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dS
	if l3 == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto e
	}
	if ai == 0 {
		goto w
	}
	a8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 57074
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 30144
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aj+122397, b+16)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	cX = m.G1
	Fn388(m, cX+57055, 3432, cX+2351)
	a = m.M
	ah = 0
g:
	m.G0 = b + 128
	return ah
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cQ
	if cQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA + 57074
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA + 30144
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aA+122397, b+48)
	a = m.M
	goto e
aa:
	ag = z + 2
	goto c
ab:
	ag = z + 3
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ad:
	dd = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[13])))
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if br == 0 {
		goto ae
	}
	df = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	l = df
af:
	if l != 0 {
		goto ag
	}
	bs = m.G1
	Fn388(m, bs+57055, 3433, bs+2351)
	a = m.M
	w = e
	o = 0
	x = d
i:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto B
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		ah = o
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cN {
		ah = o
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cO
	if cO != 0 {
		ah = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ah = o
	goto g
C:
	bh = 0
	bi = (bh - l2) & 3
	if bi == bh {
		aS = l2
		goto ah
	}
	aQ = b + 112 + l2<<2
	bj = bi
	aR = l2
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c8 == 0 {
		ag = aR
		goto c
	}
	bk = aR + 1
	bl = bj + -1
	if bl != 0 {
		aQ = aQ + 4
		bj = bl
		aR = bk
		goto ai
	}
	aS = bk
ah:
	if uint32(l2+-1) < 3 {
		goto h
	}
	y = b + 112 + aS<<2
	z = aS
aj:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c9 == 0 {
		ag = z
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if da != 0 {
		goto ak
	}
	ag = z + 1
	goto c
X:
	aP = 0
	c6 = m.G1
	c7 = Fn524(m, l3, a8, b+80, aP, b+112, l2, ai, c6+57074, aP)
	a = m.M
	if c7 < aP {
		goto e
	}
	goto C
w:
	if l2 != 4 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < be {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = be + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bg + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	goto h
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = 0
	c1 = m.G1
	c2 = Fn524(m, l3, a8, b+80, aK, b+112, l2, ai, c1+57074, aK)
	a = m.M
	if c2 < aK {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto C
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	goto x
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	goto y
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a9 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	goto z
ak:
	db = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if db == 0 {
		goto aa
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dc == 0 {
		goto ab
	}
	bm = 4
	bn = z + bm
	if bn != bm {
		y = y + 16
		z = bn
		goto aj
	}
	goto h
ae:
	dg = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	l = dg
	goto af
ag:
	bt = 3433
	bu = m.Env.PyObject_Size(m, d)
	a = m.M
	if bu == -1 {
		goto D
	}
	A = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if A == 0 {
		goto D
	}
	bv = 0
	g = Fn626(m, l, A, bv)
	a = m.M
	if g != 0 {
		goto at
	}
	R = A
	S = bv
	T = l
	U = d
	V = bt
j:
	a2 = R
	a3 = S
	au = T
	a4 = 0
	a5 = U
	a6 = V
au:
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if a2 == 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		goto k
	}
	r = a2
	s = a3
	t = a4
	u = a5
	v = a6
l:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		I = s
		J = t
		K = u
		L = v
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		I = s
		J = t
		K = u
		L = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	L = v
k:
	if J == 0 {
		aa = I
		ab = K
		av = L
		goto t
	}
	W = I
	X = J
	Y = K
	Z = L
F:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		aa = W
		ab = Y
		av = Z
		goto t
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		aa = W
		ab = Y
		av = Z
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aa = W
	ab = Y
	av = Z
t:
	cA = m.G1
	Fn388(m, cA+57055, av, cA+2351)
	a = m.M
	a7 = 0
	if aa == a7 {
		w = e
		o = a7
		x = ab
		goto i
	}
	ac = aa
	ad = e
	ae = a7
	af = ab
G:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		w = ad
		o = ae
		x = af
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		w = ad
		o = ae
		x = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	w = ad
	o = ae
	x = af
	goto i
D:
	R = 0
	S = 0
	T = l
	U = d
	V = bt
	goto j
at:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	bA = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[8])))
	bB = Fn402(m, g, di)
	a = m.M
	if bA <= bB {
		goto av
	}
	O = 3434
	P = d
m:
	E = O
	F = g
	G = e
	H = P
d:
	ct = m.G1
	Fn388(m, ct+57055, E, ct+2351)
	a = m.M
	ac = F
	ad = G
	ae = bA
	af = H
	goto G
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	dK = m.G1
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+81188, b)
	a = m.M
	if aq == 0 {
		I = ap
		J = ar
		K = as
		L = at
		goto k
	}
	a2 = 0
	a3 = ap
	au = aq
	a4 = ar
	a5 = as
	a6 = at
	goto au
J:
	a1 = bM
	ap = g
	aq = bL
	ar = n
	as = d
	at = 3437
	goto u
v:
	W = g
	X = aZ
	Y = d
	Z = a0
	goto F
aw:
	aU = 3438
	bY = 0
	bZ = m.Env.PyObject_Size(m, e)
	a = m.M
	if bZ != -1 {
		goto ax
	}
	r = j
	s = g
	t = bY
	u = c
	v = aU
	goto l
av:
	if bB == 0 {
		goto ay
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[50])))
	B = m.Env.PyNumber_Multiply(m, dk, g)
	a = m.M
	if B != 0 {
		goto az
	}
	O = 3435
	P = d
	goto m
a:
	dt = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[13])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bX == 0 {
		goto aA
	}
	dv = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, h, bW)
	a = m.M
	j = dv
aB:
	if j != 0 {
		goto aw
	}
	O = 3438
	P = c
	goto m
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = bV
	goto a
ay:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[8])))
	bG = Fn400(m, g, dm)
	a = m.M
	if 0 <= bG {
		goto aC
	}
	O = 3436
	P = d
	goto m
az:
	ak = Fn590(m, B, d, 0)
	a = m.M
	if ak == 0 {
		aZ = B
		a0 = 3435
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		c = ak
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF == 0 {
		bV = ak
		goto K
	}
	c = ak
	goto a
aC:
	if bG == 0 {
		c = d
		goto a
	}
	dn = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[13])))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bI == 0 {
		goto aD
	}
	dp = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, h, bH)
	a = m.M
	p = dp
aE:
	if p != 0 {
		goto aF
	}
	O = 3437
	P = d
	goto m
aD:
	dq = m.Env.PyObject_GetAttr(m, h, bH)
	a = m.M
	p = dq
	goto aE
aF:
	n = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if n == 0 {
		r = p
		s = g
		t = 0
		u = d
		v = 3437
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bM)+56))
	if aT == bL {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if dr == 0 {
		goto J
	}
	bN = 3437
	bO = m.G5
	N = m.Env.PySlice_New(m, n, bO, bO)
	a = m.M
	if N == 0 {
		aZ = n
		a0 = bN
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	al = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if al == 0 {
		aZ = n
		a0 = bN
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		c = al
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		c = al
		goto a
	}
	bV = al
	goto K
aA:
	dw = m.Env.PyObject_GetAttr(m, h, bW)
	a = m.M
	j = dw
	goto aB
ax:
	C = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	if C == 0 {
		r = j
		s = g
		t = bY
		u = c
		v = aU
		goto l
	}
	f = Fn626(m, j, C, 0)
	a = m.M
	if f == 0 {
		r = j
		s = g
		t = C
		u = c
		v = aU
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[8])))
	b6 = Fn402(m, f, dy)
	a = m.M
	if !(0 <= b6) {
		E = 3439
		F = f
		G = e
		H = c
		goto d
	}
	if b6 == 0 {
		goto aG
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[50])))
	D = m.Env.PyNumber_Multiply(m, dA, f)
	a = m.M
	if D != 0 {
		goto aH
	}
	E = 3440
	F = f
	G = e
	H = c
	goto d
b:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao != 0 {
		goto aI
	}
	E = 3443
	F = f
	G = i
	H = c
	goto d
S:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = cq
	goto b
aG:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[8])))
	cc = Fn400(m, f, dC)
	a = m.M
	if 0 <= cc {
		goto aJ
	}
	E = 3441
	F = f
	G = e
	H = c
	goto d
aH:
	b7 = 0
	am = Fn590(m, D, e, b7)
	a = m.M
	if am == 0 {
		R = b7
		S = f
		T = D
		U = c
		V = 3440
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto T
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		i = am
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb == 0 {
		cq = am
		goto S
	}
	i = am
	goto b
aJ:
	if cc == 0 {
		i = e
		goto b
	}
	dD = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[13])))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if ce == 0 {
		goto aK
	}
	dF = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, h, cd)
	a = m.M
	q = dF
aL:
	if q != 0 {
		goto aM
	}
	E = 3442
	F = f
	G = e
	H = c
	goto d
aK:
	dG = m.Env.PyObject_GetAttr(m, h, cd)
	a = m.M
	q = dG
	goto aL
aM:
	k = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if k == 0 {
		W = f
		X = q
		Y = c
		Z = 3442
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	ch = 3442
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if aX == aV {
		a1 = aW
		ap = f
		aq = k
		ar = aV
		as = c
		at = ch
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if dH == 0 {
		a1 = aW
		ap = f
		aq = k
		ar = aV
		as = c
		at = ch
		goto u
	}
	ci = 3442
	aY = 0
	cj = m.G5
	Q = m.Env.PySlice_New(m, k, cj, cj)
	a = m.M
	if Q == aY {
		R = aY
		S = f
		T = k
		U = c
		V = ci
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	an = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if an == 0 {
		R = aY
		S = f
		T = k
		U = c
		V = ci
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		i = an
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		i = an
		goto b
	}
	cq = an
	goto S
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = c
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = i
	ac = f
	ad = i
	ae = ao
	af = c
	goto G
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, dN, b, k, dO, dP, aV, dQ, dR, dS, aW, dT, au, dU, O, aX int32
	var aY, dV, dW, dX, av, aZ, a0, a1, a2, v, dY, dZ, aa, aw, a3, a4 int32
	var a5, a6, a7, P, a8, E, a9, r, ba, bb, bc, bd, be, F, d0, bf int32
	var bg, y, d1, bh, bi, bj, i, d2, bk, bl, z, bm, bn, bo, ab, d3 int32
	var bp, A, d4, ac, ax, bq, br, bs, bt, Q, G, bu, bv, bw, q, bx int32
	var by, bz, bA, bB, bC, bD, d5, ay, B, d6, bE, az, bF, aA, bG, d7 int32
	var s, t, u, bH, bI, d8, d9, R, bJ, bK, bL, bM, C, bN, bO, ea int32
	var eb, c, bP, bQ, bR, S, ec, aB, ed, ee, ef, eg, eh, ei, bS, bT int32
	var ej, bU, bV, bW, bX, ek, el, em, en, bY, eo, ep, ad, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, bZ, b0, eF, eG int32
	var j, eH, aC, eI, eJ, eK, eL, eM, aD, b1, b2, eN, eO, eP, eQ, eR int32
	var eS, aE, b3, b4, d, eT, b5, eU, eV, eW, eX, eY, eZ, b6, b7, e0 int32
	var b8, b9, T, ca, cb, e1, cc, e2, cd, ce, e3, e4, ae, cf, cg, ch int32
	var H, e, aF, ci, cj, aG, ck, cl, U, V, W, w, cm, cn, co, cp int32
	var cq, cr, af, cs, ct, ag, cu, cv, g, D, x, h, l, ah, cw, cx int32
	var cy, e5, e6, e7, I, e8, cz, e9, fa, fb, cA, fc, fd, fe, ff, p int32
	var cB, cC, cD, cE, fg, fh, fi, fj, fk, aH, cF, cG, fl, fm, fn, fo int32
	var aI, cH, ai, cI, cJ, cK, cL, aj, cM, cN, ak, cO, cP, cQ, al, cR int32
	var cS, cT, am, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, c3, fp, c4 int32
	var fq, c5, fr, fs, ft, c6, fu, fv, fw, fx, J, c7, c8, c9, da, db int32
	var f, ao, dc, dd, ap, de, df, aq, dg, dh, fy, di, dj, fz, n, fA int32
	var o, fB, fC, fD, fE, dk, fF, dl, aJ, dm, aK, aL, dn, do, aM, dp int32
	var fG, X, dq, aN, aO, dr, fH, ds, aP, K, fI, fJ, fK, ar, aQ, dt int32
	var aR, du, fL, dv, aS, dw, fM, dx, Y, aT, fN, aU, as, dy, dz, at int32
	var dA, dB, dC, fO, fP, L, Z, dD, dE, fQ, fR, dF, dG, dH, dI, dJ int32
	var dK, fS, fT, dL int32
	var dM int64
	_, _ = eC, eM
	N = 0
	dN = m.G0
	b = dN - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dO {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		dL = N
	}
as:
	m.G0 = b + 80
	return dL
I:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dL = fT
	goto as
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3255(m, l0)
	a = m.M
	goto I
c:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < dK {
		goto j
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = dK + 1
	goto j
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fy == 0 {
		goto j
	}
	di = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(di)+88))
	if dj != 0 {
		goto at
	}
	n = 0
au:
	fA = m.G22
	o = *(*int32)(unsafe.Add(a, uint32(fA)))
	if n == o {
		goto av
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+84))
	if -1 < fC {
		goto o
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if fD&64 == 0 {
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < dk {
		goto J
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fF&64 == 0 {
		goto J
	}
	dl = 1
	if n == o {
		X = dl
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aJ == 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if 1 <= dm {
		goto ax
	}
	dq = 0
ay:
	aU = dq
K:
	if aU == 0 {
		goto e
	}
av:
	Fn3339(m, di, b+44, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if as == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 50327
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	L = m.Env.PyObject_CallFunction(m, fP, dC+30144, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		goto az
	}
	if Z == 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE == 0 {
		dH = Z
		goto L
	}
e:
	dI = m.G1
	Fn3247(m, dI+3263, f, dI+1919)
	a = m.M
	goto j
M:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto c
aA:
	fp = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[51])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fq)+64))
	if c5 != 0 {
		goto aB
	}
	fr = m.Env.PyObject_Call(m, w, c4, int32(0))
	a = m.M
	J = fr
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto O
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if J != 0 {
		goto aC
	}
	f = 16
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cy = m.G1
	Fn3247(m, cy+3240, D, cy+1919)
	a = m.M
	Fn3339(m, l1, b+56, b+64, b+60)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	I = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	if I == 0 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if cz != 0 {
		goto aD
	}
	e9 = m.Env.PyObject_Call(m, l, I, int32(0))
	a = m.M
	p = e9
P:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p == 0 {
		goto s
	}
	fg = m.G31
	if p == fg {
		goto S
	}
	fh = m.G30
	if p == fh {
		goto S
	}
	fi = m.G5
	if p != fi {
		goto aE
	}
S:
	fj = m.G31
	aH = base.B2i32(p == fj)
aF:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if aH < 0 {
		goto s
	}
	if aH != 0 {
		goto aG
	}
	fl = m.Env.PyThreadState_Get(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3272(m, fl, fm, fn, fo)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = x
	if ai == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aj = 16
	if g == 0 {
		f = aj
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		f = aj
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		f = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = aj
	goto b
aH:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = s
	D = S
	x = t
	h = u
	l = i
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto I
U:
	if W == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if w != 0 {
		goto aA
	}
	goto c
V:
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = m.G43
	if dY == dZ {
		goto aJ
	}
	a7 = -2147483648
	P = v
	a8 = b + 48
	E = 0
aK:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	r = Fn3271(m, P, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	if E == a9 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	F = 16
	if r == be {
		f = F
		goto b
	}
	d0 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[52])))
	y = m.Env.X_PyType_Lookup(m, bf, bg)
	a = m.M
	if y == 0 {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if bh != 0 {
		goto aM
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		i = y
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi + 1
	i = y
X:
	d2 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[53])))
	z = m.Env.X_PyType_Lookup(m, bk, bl)
	a = m.M
	if z == 0 {
		goto aN
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+136))
	if bn != 0 {
		goto aO
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	bp = bm
	A = z
aQ:
	d4 = m.G43
	if bp == d4 {
		goto aR
	}
	Q = A
	G = 0
	bu = b + 48
	bv = -2147483648
aS:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	q = Fn3271(m, Q, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if G == bw {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto Y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	if q == bB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto Z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ay = d5
aT:
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if B == 0 {
		goto aU
	}
	d6 = m.G5
	if B != d6 {
		goto aV
	}
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bE != 0 {
		ay = bE
		goto aT
	}
	az = 0
	s = az
	t = az
	u = az
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
aX:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	R = m.Env.PyObject_VectorcallMethod(m, d9, b+44, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto aa
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if R != 0 {
		goto aY
	}
	g = s
	D = 17
	x = t
	h = u
	l = i
	goto d
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dM
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dM
	if l2 != 0 {
		U = a1
		V = a2
		W = aZ
		w = a0
		goto U
	}
	g = a1
	D = 18
	x = a2
	h = aZ
	l = a0
	goto d
aq:
	dP = m.G5
	if l2 == dP {
		goto aZ
	}
	aV = 7
	if l2 == 0 {
		f = aV
		goto b
	}
	dQ = m.G1
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+77816)
	a = m.M
	f = aV
	goto b
aZ:
	aW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[56])))
	dU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dT, au, dU)
	a = m.M
	if O == 0 {
		goto a0
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	v = O
	goto V
a0:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ab
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, aY, dW)
	a = m.M
	if dX != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = 16
	goto b
ab:
	av = Fn3286(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if av != 0 {
		v = av
		goto V
	}
	f = 16
	goto b
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aJ:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
a3:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto ac
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	a7 = 1
	P = aa
	a8 = b + 44
	E = aw
	goto aK
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if e == 1 {
		goto aI
	}
	if e != 0 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ck = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = s
	V = t
	W = u
	w = i
	goto U
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	e = 1
	goto a
C:
	eT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[57])))
	if b5 != eU {
		goto a5
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eV == 0 {
		goto a6
	}
	eW = m.G1
	eX = m.G6
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+3531)
	a = m.M
	T = -1
af:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		e = T
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb == 0 {
		ch = T
		goto ag
	}
	e = T
	goto a
k:
	if j != 0 {
		goto a7
	}
	Fn3338(m, c)
	a = m.M
	e = -1
	goto a
aL:
	eF = m.G4
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetObject(m, eG, bg)
	a = m.M
	f = F
	goto b
aM:
	bj = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, y, r, bf)
	a = m.M
	if bj == 0 {
		f = F
		goto b
	}
	i = bj
	goto X
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		f = F
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		f = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = F
	goto b
aN:
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetObject(m, eE, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto B
aO:
	ab = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, z, r, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bp = d3
	A = ab
	goto aQ
aR:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
a8:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto ah
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	Q = ac
	G = ax
	bu = b + 44
	bv = 1
	goto aS
aV:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
ba:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bG + 1
bb:
	d7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	s = d7
	t = B
	u = aA
	goto aW
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto ai
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bN + 1
bc:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	c = m.Env.PyObject_VectorcallMethod(m, eb, b+44, int32(-2147483647), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto aj
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	S = 18
	if c == bR {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	ec = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	if aB != ed {
		goto bd
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ee == 0 {
		goto be
	}
	ef = m.G1
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+3531)
	a = m.M
	e = -1
	goto a
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if bW == 0 {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 0 {
		goto ak
	}
	ek = m.T0[bX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = ek
	goto k
be:
	ei = m.G5
	bS = Fn3260(m, c, ei, b+68)
	a = m.M
	if bS != 1 {
		e = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ej)+40))
	if bU == 0 {
		H = c
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bV == 0 {
		H = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	H = c
	goto f
ak:
	el = m.G64
	if aB != el {
		goto al
	}
	em = m.Env.PyGen_GetCode(m, c)
	a = m.M
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+25)))
	if en&1 == 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bY {
		d = c
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	d = c
	goto C
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[59])))
	ad = m.Env.PyObject_VectorcallMethod(m, ep, b+44, int32(-2147483647), int32(0))
	a = m.M
	if ad != 0 {
		j = ad
		goto k
	}
	eq = m.G4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_ExceptionMatches(m, er)
	a = m.M
	if es == 0 {
		j = ad
		goto k
	}
	et = m.G1
	eu = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[59])))
	ew = m.Env.PyObject_HasAttr(m, c, ev)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, eu)
	a = m.M
	if ew != 0 {
		j = ad
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = m.G1
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+50473, b+32)
	a = m.M
	e = -1
	goto a
a7:
	eH = m.Env.PyIter_Check(m, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eH != 0 {
		goto bg
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = m.G1
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, eJ+122707, b+16)
	a = m.M
	aD = -1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		e = aD
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aD
	goto a
bg:
	eN = m.G65
	eO = m.G1
	if aC == eN {
		goto bh
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[57])))
	if aC != eP {
		d = j
		goto C
	}
bh:
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetString(m, eS, eQ+77943)
	a = m.M
	aE = -1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		e = aE
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aE
	goto a
ag:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ch
	goto a
a5:
	e1 = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	cc = m.T0[e1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	if cc == 0 {
		goto bi
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+40))
	if cd == 0 {
		H = d
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ce == 0 {
		H = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ce
	H = d
	goto f
a6:
	eZ = m.G5
	b6 = Fn3260(m, d, eZ, b+68)
	a = m.M
	if b6 != 1 {
		T = b6
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e0)+40))
	if b8 == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b9
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	T = 1
	goto af
bi:
	e3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = Fn3276(m, e3, b+68)
	a = m.M
	if e4 != 0 {
		goto bk
	}
	ae = 0
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		e = ae
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		e = ae
		goto a
	}
	ch = ae
	goto ag
bk:
	ae = -1
	goto bl
aG:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == cQ {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == cT {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = x
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	if an == cX {
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if g == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto c
	}
	db = g
	goto M
aD:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19140)
	a = m.M
	if fb != 0 {
		goto an
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, l, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		p = cA
		goto P
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto an
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+55227)
	a = m.M
an:
	p = 0
	goto P
aE:
	fk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aH = fk
	goto aF
aB:
	fs = m.G1
	ft = m.Env.Py_EnterRecursiveCall(m, fs+19140)
	a = m.M
	if ft != 0 {
		goto ao
	}
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, w, c4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		J = c6
		goto N
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto ao
	}
	fv = m.G1
	fw = m.G12
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+55227)
	a = m.M
ao:
	J = 0
	goto N
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto c
	}
	db = J
	goto M
at:
	fz = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	n = fz
	goto au
o:
	fN = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	aU = fN
	goto K
J:
	if dk&67108864 == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= aN {
		goto bm
	}
	aT = 0
ap:
	aU = aT
	goto K
g:
	dq = X
	goto ay
aw:
	aM = n
bn:
	if aM == 0 {
		goto bo
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if dp != o {
		aM = dp
		goto bn
	}
	X = dl
	goto g
ax:
	aK = aJ + 16
	aL = dm + -1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(aK)))
	do = base.B2i32(dn == o)
	if dn == o {
		X = do
		goto g
	}
	if aL != 0 {
		aK = aK + 4
		aL = aL + -1
		goto bp
	}
	X = do
	goto g
bo:
	fG = m.G14
	X = base.B2i32(o == fG)
	goto g
bm:
	aO = o + 16
	dr = aN
bq:
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if n == fH {
		goto br
	}
	ds = dr + -1
	if ds != 0 {
		aO = aO + 4
		dr = ds
		goto bq
	}
	aP = 0
bs:
	K = *(*int32)(unsafe.Add(a, uint32(o+16+aP<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if -1 < fJ {
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fK&64 == 0 {
		goto h
	}
	ar = 1
	if n == K {
		Y = ar
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aQ == 0 {
		goto bt
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if dt < 1 {
		goto h
	}
	aR = aQ + 16
	du = dt
bu:
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fL == K {
		Y = ar
		goto i
	}
	dv = du + -1
	if dv == 0 {
		goto h
	}
	aR = aR + 4
	du = dv
	goto bu
br:
	aT = 1
	goto ap
i:
	aT = Y
	goto ap
bv:
	Y = 0
	goto i
h:
	dx = aP + 1
	if dx != aN {
		aP = dx
		goto bs
	}
	goto bv
bt:
	aS = n
bw:
	if aS == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if dw != K {
		aS = dw
		goto bw
	}
	Y = ar
	goto i
bx:
	fM = m.G14
	if K == fM {
		Y = ar
		goto i
	}
	goto h
L:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	goto e
az:
	m.Env.PyException_SetCause(m, L, Z)
	a = m.M
	fQ = m.G6
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.Env.PyErr_SetObject(m, fR, L)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dG
	if dG != 0 {
		goto e
	}
	dH = L
	goto L
}
func Fn3718(m *base.Module, l0 int32) int32 {
	a := m.M
	var dH, d, dI, ba, dJ, dK, dL, bb, bc, aj, aE, bd, be, bf, bg, bh int32
	var bi, aF, dM, dN, dO, dP, aG, bj, aH, bk, dQ, bl, aI, dR, bm, dS int32
	var bn, bo, bp, bq, br, bs, bt, aJ, p, aa, bu, bv, aK, dT, dU, L int32
	var ak, z, dV, dW, bw, bx, dX, by, bz, aL, ab, dY, dZ, aM, al, aN int32
	var aO, am, an, aP, ao, aQ, aR, d0, d1, bA, bB, ap, d2, aq, bC, bD int32
	var d3, bE, bF, d4, bG, ar, aS, aT, bH, bI, aU, aV, d5, d6, d7, bJ int32
	var as, d8, bK, d9, bL, ea, eb, bM, ac, bN, bO, bP, bQ, ec, ed, bR int32
	var ee, ef, eg, eh, aW, ei, ej, ek, el, aX, em, en, bS, eo, ep, w int32
	var aY, eq, er, es, ad, et, eu, at, N, bT, bU, ev, ew, ex, bV, bW int32
	var bX, ey, aZ, ez, A, bY, eA, bZ, O, b0, eB, eC, eD, b1, b2, b3 int32
	var b4, b5, eE, a0, eF, B, b6, eG, b7, P, b8, eH, eI, eJ, b9, ca int32
	var cb, cc, au, eK, eL, eM, q, a1, cd, ce, av, cf, Q, cg, eN, eO int32
	var eP, ch, ci, R, cj, eQ, eR, eS, ck, cl, S, cm, eT, eU, eV, cn int32
	var co, cp, cq, cr, eW, eX, ae, eY, eZ, T, cs, ct, aw, cu, e0, e1 int32
	var e2, cv, cw, e3, e4, C, cx, e5, e6, U, y, cy, cz, cA, cB, cC int32
	var a2, e7, e8, D, e9, fa, V, W, cD, cE, cF, cG, X, cH, cI, cJ int32
	var cK, fb, Y, cL, cM, g, cN, cO, cP, ax, e, cQ, cR, cS, l, cT int32
	var a3, cU, fc, fd, n, fe, ff, cV, cW, o, ay, cX, fg, fh, fi, cY int32
	var fj, fk, fl, cZ, fm, fn, fo, az, fp, fq, fr, fs, x, ft, fu, a4 int32
	var c0, af, fv, fw, fx, c1, c2, c3, fy, fz, E, fA, c4, fB, fC, fD int32
	var c5, c6, c7, c8, c9, da, db, dc, Z, dd, de, fE, fF, fG, df, dg int32
	var dh, di, dj, dk, F, G, H, dl, h, f, i, j, k, dm, dn, a5 int32
	var r, s, t, u, v, do, dp, ag, ah, I, ai, dq, dr, aA, aB, aC int32
	var ds, dt, J, K, du, dv, dw, fH, fI, fJ, a6, a7, dx, dy, dz, dA int32
	var dB, b, c, fK, dC, fL, fM, a8, dD, aD, fN, dE, dF, fO, fP, fQ int32
	var fR, fS, fT, dG, a9 int32
	var fU int64
	_, _, _ = dQ, ft, fA
	dH = m.G0
	d = dH - 256
	m.G0 = d
	dI = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[60])))
	if ba == 0 {
		goto U
	}
	if ba != l0 {
		goto V
	}
	a9 = 0
l:
	m.G0 = d + 256
	return a9
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bb {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
W:
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[61]))) = aj
	aE = 0
	if aj != 0 {
		goto X
	}
	b = aE
	c = 1
a:
	fK = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[60])))
	if dC == 0 {
		goto Y
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[61])))
	if b^1|base.B2i32(fM == 0) != 0 {
		aD = dC
		goto Z
	}
	a8 = m.G1
	Fn3734(m, a8+25161, c, a8+1347)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[60])))
	if dD == 0 {
		goto d
	}
	aD = dD
Z:
	fN = m.G1
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[60]))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dE {
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dF
	if dF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
d:
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[60])))
	if fT != 0 {
		goto aa
	}
	dG = -1
ab:
	a9 = dG
	goto l
V:
	dJ = m.G1
	dK = m.G6
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.Env.PyErr_SetString(m, dL, dJ+118410)
	a = m.M
	a9 = -1
	goto l
X:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd + 1
ac:
	be = m.G1
	bf = m.Env.PyImport_AddModuleRef(m, be+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62]))) = bf
	if bf == 0 {
		b = aE
		c = 1
		goto a
	}
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[63]))) = bh
	if bh == 0 {
		b = aE
		c = 1
		goto a
	}
	bi = 0
	aF = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	dN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	dO = m.Env.PyObject_SetAttrString(m, dM, aF+104043, dN)
	a = m.M
	if !(bi <= dO) {
		b = bi
		c = 1
		goto a
	}
	dP = m.G7
	aG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if aG&-65536 == 51314688 {
		goto ad
	}
	bj = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aG)>>(uint(bj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH + 25166
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH + 60639
	bk = d + 48
	dQ = m.Env.PyOS_snprintf(m, bk, int32(200), aH+90976, d+bj)
	a = m.M
	bl = 1
	aI = 0
	dR = m.Env.PyErr_WarnEx(m, aI, bk, bl)
	a = m.M
	if dR < aI {
		b = aI
		c = bl
		goto a
	}
ad:
	bm = 0
	dS = m.G1
	bn = m.Env.PyTuple_New(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[64]))) = bn
	if bn == 0 {
		b = bm
		c = 1
		goto a
	}
	bo = 0
	bp = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, bp+122975, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65]))) = bq
	if bq == 0 {
		b = bo
		c = 1
		goto a
	}
	br = 0
	bs = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, bs+122975, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66]))) = bt
	if bt == 0 {
		b = br
		c = 1
		goto a
	}
	aJ = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aJ, int32(1480))
	a = m.M
	if p == aJ {
		b = aJ
		c = 1
		goto a
	}
	aa = p + 16
	bu = 0
	bv = bu
	aK = bu
ae:
	dT = m.G1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+323920+aK))))
	L = bv
	ak = dU | 65280
	z = aK + 1
af:
	if ak&1 == 0 {
		goto ag
	}
	dV = m.G1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+323920+z))))
	*(*uint8)(unsafe.Add(a, uint32(aa+L))) = uint8(dW)
	bw = 1
	am = L + bw
	an = z + bw
ah:
	if 1480 <= uint32(am) {
		goto ai
	}
	if ak&512 == 0 {
		bv = am
		aK = an
		goto ae
	}
	L = am
	ak = int32(uint32(ak) >> 1)
	z = an
	goto af
ai:
	if an != 998 {
		goto aj
	}
	aP = 0
	ao = aP
	aQ = aP
	aR = aP
ak:
	d0 = m.G1
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(d0+323712+ao))))
	bA = d1 & 1023
	bB = 0
	ap = m.Env.PyUnicode_DecodeUTF8(m, aa+aQ, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ap
	if ap == bB {
		aq = ap
		goto m
	}
	if uint32(aR) < 9 {
		aq = ap
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aq = d2
m:
	if aq != 0 {
		goto al
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	dB = 1
am:
	b = 0
	c = dB
	goto a
ag:
	bx = z + 2
	dX = m.G1
	by = dX + 323920 + z
	bz = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	aL = bz & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	if bz <= -1 {
		goto an
	}
	aM = bx
	al = ab
	aN = aL
o:
	aO = al + 3
	if aO == 0 {
		goto ao
	}
	base.MemoryCopy(m, aa+L, aa+(L-(aN+al))+-3, aO)
ao:
	am = aO + L
	an = aM
	goto ah
an:
	if !(base.I32_extend8_s(ab) < 0) {
		aM = bx
		al = ab & 31
		aN = ab<<2&384 + aL
		goto o
	}
	dY = m.G1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+323920+z+2))))
	aM = z + 3
	al = dZ
	aN = ab<<7&16256 + aL
	goto o
p:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = dz
	c = dA
	goto a
aj:
	fH = m.G1
	fI = m.G6
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+89267)
	a = m.M
	a6 = 1
	a7 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		b = a7
		c = a6
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		b = a7
		c = a6
		goto a
	}
	dz = a7
	dA = a6
	goto p
ap:
	d4 = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, aa+bE, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[67]))) = bG
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if bG != 0 {
		goto aq
	}
	aS = 1
	aT = 0
	if 1073741823 < ar {
		b = aT
		c = aS
		goto a
	}
	bH = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH == 0 {
		dz = aT
		dA = aS
		goto p
	}
	b = aT
	c = aS
	goto a
al:
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d3+916724+ao+96))) = aq
	bE = aQ + bA
	bF = aR + 1
	if bF != 52 {
		ao = ao + 4
		aQ = bE
		aR = bF
		goto ak
	}
	goto ap
aq:
	if 1073741823 < ar {
		goto q
	}
	bI = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aU = 96
ar:
	aV = 1
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+916724+aU)))
	d7 = m.Env.PyObject_Hash(m, d6)
	a = m.M
	if d7 == -1 {
		dB = aV
		goto am
	}
	bJ = aU + 4
	if bJ != 308 {
		aU = bJ
		goto ar
	}
	as = 0
	d8 = m.G1
	bK = m.Env.PyLong_FromLong(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[68]))) = bK
	if bK == as {
		b = as
		c = aV
		goto a
	}
	d9 = m.G1
	bL = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[69]))) = bL
	if bL == 0 {
		b = as
		c = aV
		goto a
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		goto c
	}
	eb = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	bM = 1
	ac = m.Env.PyTuple_Pack(m, bM, d)
	a = m.M
	if ac == 0 {
		goto as
	}
	bN = m.G1
	bO = Fn3719(m, 0, bN+700240, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[70]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		bR = bO
		goto at
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bQ
	if bQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[70])))
	bR = ed
at:
	if bR != 0 {
		goto r
	}
as:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto r
	}
	b = bM
	c = 1
	goto a
c:
	dw = 1
	b = dw
	c = dw
	goto a
r:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		goto c
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[71])))
	if eh == 0 {
		goto av
	}
	aW = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[60])))
	ej = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	ek = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	el = m.Env.PyObject_SetAttr(m, ei, ej, ek)
	a = m.M
	if el < 0 {
		goto c
	}
av:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto c
	}
	em = m.G1
	en = m.Env.PyDict_GetItemString(m, aX, em+25166)
	a = m.M
	if en != 0 {
		goto aw
	}
	bS = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	ep = m.Env.PyDict_SetItemString(m, aX, bS+25166, eo)
	a = m.M
	if ep < 0 {
		goto c
	}
aw:
	w = m.G1
	aY = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74]))) = aY
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75]))) = aY
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76]))) = aY
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77]))) = w + 917016
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78]))) = w + 916988
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79]))) = w + 916972
	eq = Fn3720(m)
	a = m.M
	if eq < 0 {
		goto c
	}
	er = Fn3721(m)
	a = m.M
	if er < 0 {
		goto c
	}
	es = Fn3722(m)
	a = m.M
	if es < 0 {
		goto c
	}
	ad = 1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[80])))
	at = 0
	N = Fn3723(m, eu, at, at, at, at)
	a = m.M
	if N == 0 {
		b = ad
		c = 3
		goto a
	}
	bT = 0
	bU = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61])))
	ew = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[80])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, N)
	a = m.M
	if bT <= ex {
		goto ax
	}
	F = 3
	G = N
	H = bT
f:
	dl = 0
	h = F
	f = G
	i = dl
	j = H
	k = dl
b:
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		goto s
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	a5 = 0
	if i == a5 {
		ag = h
		ah = j
		I = k
		ai = a5
		goto g
	}
	r = h
	s = i
	t = j
	u = k
	v = a5
e:
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		ag = r
		ah = t
		I = u
		ai = v
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		ag = r
		ah = t
		I = u
		ai = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ag = r
	ah = t
	I = u
	ai = v
g:
	if I == 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dq {
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dr
	if dr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	if ah == 0 {
		J = ag
		K = ai
		goto i
	}
	aA = ag
	aB = ah
	aC = ai
ay:
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		J = aA
		K = aC
		goto i
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		J = aA
		K = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	J = aA
	K = aC
i:
	if K == 0 {
		b = ad
		c = J
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		b = ad
		c = J
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		b = ad
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	b = ad
	c = J
	goto a
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto t
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	bX = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ey
	aZ = 0
	ez = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[82])))
	A = Fn3723(m, ez, d+48, 1, aZ, aZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 4
		goto a
	}
	bY = 4
	eA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81])))
	O = Fn3724(m, A, bZ)
	a = m.M
	if O == 0 {
		F = bY
		G = A
		H = aZ
		goto f
	}
	b0 = 0
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[61])))
	eD = m.Env.PyDict_SetItem(m, eC, bZ, O)
	a = m.M
	if !(b0 <= eD) {
		h = bY
		f = A
		i = O
		j = b0
		k = 0
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	b5 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eE
	a0 = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[84])))
	B = Fn3723(m, eF, d+48, 1, a0, a0)
	a = m.M
	if B == 0 {
		b = 1
		c = 5
		goto a
	}
	b6 = 5
	eG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[83])))
	P = Fn3724(m, B, b7)
	a = m.M
	if P == 0 {
		F = b6
		G = B
		H = a0
		goto f
	}
	b8 = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[61])))
	eJ = m.Env.PyDict_SetItem(m, eI, b7, P)
	a = m.M
	if !(b8 <= eJ) {
		h = b6
		f = B
		i = P
		j = b8
		k = 0
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	au = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fU
	eK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[87])))
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[88])))
	q = Fn3723(m, eL, d+48, 3, eM, 2)
	a = m.M
	if q == 0 {
		b = 1
		c = 7
		goto a
	}
	a1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[86])))
	ce = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	av = 7
	cf = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
	Q = Fn3724(m, q, cf)
	a = m.M
	if Q == 0 {
		goto j
	}
	cg = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[61])))
	eP = m.Env.PyDict_SetItem(m, eO, cf, Q)
	a = m.M
	if cg <= eP {
		goto az
	}
	h = av
	f = q
	i = Q
	j = cg
	k = 0
	goto b
j:
	F = av
	G = q
	H = 0
	goto f
az:
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	R = Fn3724(m, q, ce)
	a = m.M
	if R == 0 {
		goto j
	}
	cj = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[61])))
	eS = m.Env.PyDict_SetItem(m, eR, ce, R)
	a = m.M
	if !(cj <= eS) {
		h = av
		f = q
		i = R
		j = cj
		k = 0
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	S = Fn3724(m, q, cd)
	a = m.M
	if S == 0 {
		goto j
	}
	cm = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	eV = m.Env.PyDict_SetItem(m, eU, cd, S)
	a = m.M
	if !(cm <= eV) {
		h = av
		f = q
		i = S
		j = cm
		k = 0
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto B
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	cr = 13
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[81])))
	ae = Fn3725(m, eX)
	a = m.M
	if ae == 0 {
		b = 1
		c = cr
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eZ
	T = Fn3726(m, ae, d+52, -2147483647)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if T == 0 {
		b = 1
		c = cr
		goto a
	}
	aw = 0
	cu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[61])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	e2 = m.Env.PyDict_SetItem(m, e0, e1, T)
	a = m.M
	if !(aw <= e2) {
		F = 13
		G = T
		H = aw
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[89])))
	C = Fn3725(m, e4)
	a = m.M
	if C == 0 {
		b = 1
		c = 17
		goto a
	}
	cx = 17
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[90])))
	U = Fn3725(m, e6)
	a = m.M
	if U == 0 {
		F = cx
		G = C
		H = aw
		goto f
	}
	y = Fn3727(m, C, U)
	a = m.M
	if y == 0 {
		h = cx
		f = C
		i = 0
		j = aw
		k = U
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto F
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	cC = 17
	a2 = 0
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[85])))
	D = Fn3725(m, e8)
	a = m.M
	if D == a2 {
		di = cC
		dj = a2
		goto G
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[90])))
	V = Fn3725(m, fa)
	a = m.M
	if V != 0 {
		goto aA
	}
	r = cC
	s = y
	t = a2
	u = D
	v = 0
	goto e
G:
	dk = 0
	r = di
	s = y
	t = dj
	u = dk
	v = dk
	goto e
aA:
	W = Fn3727(m, D, V)
	a = m.M
	if W == 0 {
		h = 17
		f = V
		i = y
		j = 0
		k = D
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y
	X = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if X == 0 {
		di = 17
		dj = W
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	fb = m.G21
	Y = Fn3727(m, fb, X)
	a = m.M
	if Y == 0 {
		F = 17
		G = X
		H = 0
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Y
	g = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if g == 0 {
		aA = 16
		aB = Y
		aC = 0
		goto ay
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cP + 1
aB:
	ax = 16
	e = Fn3728(m, g)
	a = m.M
	if e == 0 {
		cQ = 0
		h = ax
		f = g
		i = cQ
		j = g
		k = cQ
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto N
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	l = Fn3729(m, e)
	a = m.M
	if l == 0 {
		cT = 0
		h = ax
		f = g
		i = e
		j = cT
		k = cT
		goto b
	}
	a3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	fc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[92])))
	fd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93])))
	n = Fn3730(m, l, e, cU, cU, fc, fd)
	a = m.M
	if n == 0 {
		h = ax
		f = g
		i = e
		j = l
		k = 0
		goto b
	}
	if e == g {
		goto aC
	}
	fe = m.G1
	ff = m.Env.PyDict_SetItemString(m, n, fe+104136, g)
	a = m.M
	if ff < 0 {
		h = ax
		f = g
		i = e
		j = l
		k = n
		goto b
	}
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		r = 36
		s = e
		t = l
		u = n
		v = 0
		goto e
	}
	ay = 36
	cX = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94])))
	fh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[95])))
	fi = m.Env.PyDict_SetItem(m, o, fg, fh)
	a = m.M
	if fi < 0 {
		h = ay
		f = o
		i = e
		j = l
		k = n
		goto b
	}
	cY = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[96])))
	fk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[97])))
	fl = m.Env.PyDict_SetItem(m, o, fj, fk)
	a = m.M
	if fl < 0 {
		h = ay
		f = o
		i = e
		j = l
		k = n
		goto b
	}
	cZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[98])))
	fn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[99])))
	fo = m.Env.PyDict_SetItem(m, o, fm, fn)
	a = m.M
	if fo < 0 {
		h = ay
		f = o
		i = e
		j = l
		k = n
		goto b
	}
	az = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
	fq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	fr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	fs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	x = Fn3731(m, fp, fq, fr, fs)
	a = m.M
	if x == 0 {
		h = ay
		f = o
		i = e
		j = l
		k = n
		goto b
	}
	ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	fu = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = a4
	c0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c0 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = o
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	if af == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[103])))
	fx = Fn3732(m, n, fw, x)
	a = m.M
	if !(0 <= fx) {
		r = 36
		s = e
		t = l
		u = n
		v = x
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	c3 = 16
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[91])))
	E = Fn3733(m, l, fz, e, n)
	a = m.M
	if E == 0 {
		r = c3
		s = e
		t = l
		u = n
		v = 0
		goto e
	}
	fA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	c4 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[61])))
	fC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	fD = m.Env.PyDict_SetItem(m, fB, fC, E)
	a = m.M
	if fD < 0 {
		r = c3
		s = e
		t = l
		u = n
		v = E
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto Q
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		goto c
	}
	dd = 0
	de = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[61])))
	fF = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[104])))
	fG = m.Env.PyDict_SetItem(m, fE, fF, Z)
	a = m.M
	if !(dd <= fG) {
		df = 0
		r = 1
		s = Z
		t = df
		u = dd
		v = df
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
Y:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO != 0 {
		goto d
	}
	fP = m.G1
	fQ = m.G3
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.Env.PyErr_SetString(m, fR, fP+25161)
	a = m.M
	goto d
aa:
	dG = 0
	goto ab
}
func Fn4985(m *base.Module) int32 {
	a := m.M
	var a6, b, ae, c, N, a7, a8, a9, ba, bb, af, O, bc, bd, be, bf int32
	var bg, ag, P, bh, bi, bj, bk, bl, ah, u, bm, bn, bo, bp, bq, br int32
	var ai, f, bs, bt, bu, bv, bw, bx, by, bz, bA, aj, d, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ak int32
	var i, bT, bU, bV, bW, bX, bY, bZ, b0, al, o, b1, b2, b3, b4, b5 int32
	var b6, b7, am, g, b8, b9, ca, cb, cc, cd, ce, cf, cg, an, p, ch int32
	var ci, cj, ck, cl, cm, cn, ao, q, co, cp, cq, cr, cs, ct, cu, ap int32
	var r, cv, cw, cx, cy, cz, cA, cB, aq, e, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, ar, s, cN, cO, cP, cQ, cR, cS, cT, as, v int32
	var cU, cV, cW, cX, cY, cZ, at, w, c0, c1, c2, c3, c4, c5, au, x int32
	var c6, c7, c8, c9, da, db, av, y, dc, dd, de, df, dg, dh, aw, z int32
	var di, dj, dk, dl, dm, dn, ax, A, do, dp, dq, dr, ds, dt, ay, B int32
	var du, dv, dw, dx, dy, dz, az, C, dA, dB, dC, dD, dE, dF, aA, D int32
	var dG, dH, dI, dJ, dK, dL, aB, Q, dM, dN, dO, dP, dQ, aC, h, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, aD, R, d0, d1, d2, d3, d4, aE int32
	var S, d5, d6, d7, d8, d9, aF, T, ea, eb, ec, ed, ee, aG, t, ef int32
	var eg, eh, ei, ej, ek, el, aH, U, em, en, eo, ep, eq, aI, V, er int32
	var es, et, eu, ev, aJ, W, ew, ex, ey, ez, eA, aK, E, eB, eC, eD int32
	var eE, eF, eG, aL, j, eH, eI, eJ, eK, eL, eM, eN, eO, aM, F, eP int32
	var eQ, eR, eS, eT, eU, aN, X, eV, eW, eX, eY, eZ, aO, k, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, aP, l, e8, e9, fa, fb, fc, fd, fe, ff int32
	var aQ, n, fg, fh, fi, fj, fk, fl, fm, fn, aR, G, fo, fp, fq, fr int32
	var fs, ft, aS, H, fu, fv, fw, fx, fy, fz, aT, I, fA, fB, fC, fD int32
	var fE, fF, aU, J, fG, fH, fI, fJ, fK, fL, aV, Y, fM, fN, fO, fP int32
	var fQ, aW, K, fR, fS, fT, fU, fV, fW, aX, Z, fX, fY, fZ, f0, f1 int32
	var aY, aa, f2, f3, f4, f5, f6, aZ, L, f7, f8, f9, ga, gb, gc, a0 int32
	var a1, a2, ac, a3, ad, a4, a5, ab int32
	var gd int64
	a6 = m.G0
	b = a6 - 256
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ab = ae
		goto b
	}
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	af = Fn5025(m, b+188, b+192, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110]))) = af
	if af == 0 {
		goto a
	}
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113])))
	ag = Fn5025(m, b+184, b+192, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114]))) = ag
	if ag == 0 {
		goto a
	}
	P = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	bk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	bl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	ah = Fn5025(m, b+180, b+192, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[118]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	ai = Fn5025(m, b+176, b+192, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123]))) = ai
	if ai == 0 {
		goto a
	}
	f = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	aj = Fn5025(m, b+172, b+192, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = aj
	if aj == 0 {
		goto a
	}
	d = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	gd = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gd
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	ak = Fn5025(m, b+168, b+192, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = ak
	if ak == 0 {
		goto a
	}
	i = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	al = Fn5025(m, b+164, b+192, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	am = Fn5025(m, b+160, b+192, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))) = am
	if am == 0 {
		goto a
	}
	g = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	an = Fn5025(m, b+156, b+192, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	ao = Fn5025(m, b+152, b+192, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	ap = Fn5025(m, b+148, b+192, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	aq = Fn5025(m, b+144, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	ar = Fn5025(m, b+140, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	as = Fn5025(m, b+136, b+192, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191]))) = as
	if as == 0 {
		goto a
	}
	v = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	at = Fn5025(m, b+132, b+192, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196]))) = at
	if at == 0 {
		goto a
	}
	w = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	au = Fn5025(m, b+128, b+192, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199]))) = au
	if au == 0 {
		goto a
	}
	x = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	da = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	db = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	av = Fn5025(m, b+124, b+192, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204]))) = av
	if av == 0 {
		goto a
	}
	y = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	aw = Fn5025(m, b+120, b+192, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208]))) = aw
	if aw == 0 {
		goto a
	}
	z = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	ax = Fn5025(m, b+116, b+192, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212]))) = ax
	if ax == 0 {
		goto a
	}
	A = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	ay = Fn5025(m, b+112, b+192, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216]))) = ay
	if ay == 0 {
		goto a
	}
	B = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[107])))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[218])))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	az = Fn5025(m, b+108, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220]))) = az
	if az == 0 {
		goto a
	}
	C = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
	aA = Fn5025(m, b+104, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223]))) = aA
	if aA == 0 {
		goto a
	}
	D = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	aB = Fn5025(m, b+100, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[229])))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[230])))
	aC = Fn5025(m, b+96, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[231]))) = aC
	if aC == 0 {
		goto a
	}
	h = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	aD = Fn5025(m, b+92, b+192, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236]))) = aD
	if aD == 0 {
		goto a
	}
	R = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[238])))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	aE = Fn5025(m, b+88, b+192, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[240]))) = aE
	if aE == 0 {
		goto a
	}
	S = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107])))
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[242])))
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[243])))
	aF = Fn5025(m, b+84, b+192, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[244]))) = aF
	if aF == 0 {
		goto a
	}
	T = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[107])))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246])))
	ee = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247])))
	aG = Fn5025(m, b+80, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[248]))) = aG
	if aG == 0 {
		goto a
	}
	t = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252])))
	el = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	aH = Fn5025(m, b+76, b+192, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254]))) = aH
	if aH == 0 {
		goto a
	}
	U = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	ep = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[256])))
	eq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[257])))
	aI = Fn5025(m, b+72, b+192, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[258]))) = aI
	if aI == 0 {
		goto a
	}
	V = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = er
	es = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	et = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	eu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[260])))
	ev = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[261])))
	aJ = Fn5025(m, b+68, b+192, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262]))) = aJ
	if aJ == 0 {
		goto a
	}
	W = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[107])))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[264])))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[243])))
	aK = Fn5025(m, b+64, b+192, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[265]))) = aK
	if aK == 0 {
		goto a
	}
	E = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	eF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	aL = Fn5025(m, b+60, b+192, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270]))) = aL
	if aL == 0 {
		goto a
	}
	j = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	eO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	aM = Fn5025(m, b+56, b+192, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276]))) = aM
	if aM == 0 {
		goto a
	}
	F = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	eT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[279])))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	aN = Fn5025(m, b+52, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[281]))) = aN
	if aN == 0 {
		goto a
	}
	X = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[107])))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[283])))
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[284])))
	aO = Fn5025(m, b+48, b+192, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[285]))) = aO
	if aO == 0 {
		goto a
	}
	k = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	aP = Fn5025(m, b+44, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290]))) = aP
	if aP == 0 {
		goto a
	}
	l = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	fe = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	ff = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	aQ = Fn5025(m, b+40, b+192, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293]))) = aQ
	if aQ == 0 {
		goto a
	}
	n = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	aR = Fn5025(m, b+36, b+192, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	fs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[299])))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300])))
	aS = Fn5025(m, b+32, b+192, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301]))) = aS
	if aS == 0 {
		goto a
	}
	H = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	fy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[303])))
	fz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[304])))
	aT = Fn5025(m, b+28, b+192, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[305]))) = aT
	if aT == 0 {
		goto a
	}
	I = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[307])))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[308])))
	aU = Fn5025(m, b+24, b+192, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[309]))) = aU
	if aU == 0 {
		goto a
	}
	J = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	fK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[311])))
	fL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[312])))
	aV = Fn5025(m, b+20, b+192, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[313]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[316])))
	aW = Fn5025(m, b+16, b+192, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317]))) = aW
	if aW == 0 {
		goto a
	}
	K = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	fV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[320])))
	fW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[321])))
	aX = Fn5025(m, b+12, b+192, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[322]))) = aX
	if aX == 0 {
		goto a
	}
	Z = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[324])))
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	aY = Fn5025(m, b+8, b+192, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[325]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[327])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[261])))
	aZ = Fn5025(m, b+4, b+192, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[328]))) = aZ
	if aZ == 0 {
		goto a
	}
	L = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	gb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[330])))
	gc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[331])))
	a0 = Fn5025(m, b, b+192, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[332]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		ab = 0
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	ac = 0
	if a2 == ac {
		a5 = ac
		goto c
	}
	ab = ac
b:
	m.G0 = b + 256
	return ab
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = a5
	goto b
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		ab = ae
		goto b
	}
	ad = -1
	a4 = a3 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		ab = ad
		goto b
	}
	a5 = ad
	goto c
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, dM, b, dN, az, aA, aV, dO, dP, C, ag, dQ, dR, dS, ah, aW int32
	var c, aB, dT, aX, dU, aY, dV, ai, dW, dX, dY, aZ, a0, dZ, q, a1 int32
	var d0, a2, a3, D, d1, a4, a5, d2, d3, a6, d, d4, a7, a8, E, a9 int32
	var ba, bb, aj, d5, F, bc, d6, ak, aC, bd, be, bf, bg, Y, N, bh int32
	var bi, bj, al, bk, bl, bm, bn, bo, bp, bq, br, bs, Z, d7, aD, G int32
	var d8, bt, aE, bu, aF, bv, d9, am, f, g, ea, bw, eb, bx, ec, ed int32
	var O, aG, by, bz, aH, ee, bA, ef, aI, eg, aa, bB, bC, eh, ei, ej int32
	var bD, aJ, bE, bF, ek, el, aK, bG, bH, ab, bI, B, em, bJ, en, bK int32
	var eo, ep, H, bL, aL, bM, eq, bN, er, bO, es, et, I, eu, ev, an int32
	var aM, bP, bQ, bR, bS, P, ac, bT, bU, h, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, ao, b4, aN, ew, ex, J, b5, b6, b7, ey, b8, ez, b9 int32
	var eA, eB, ca, cb, eC, cc, eD, cd, eE, eF, ce, cf, r, s, eG, cg int32
	var eH, ch, eI, eJ, e, ci, eK, eL, Q, aO, cj, ck, cl, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, cm, cn, eU, K, aP, aQ, aR, R, co, cp, cq int32
	var eV, cr, eW, cs, eX, eY, ct, aS, cu, cv, eZ, cw, e0, cx, e1, e2 int32
	var S, cy, ap, cz, cA, cB, cC, cD, cE, cF, e3, cG, e4, cH, e5, i int32
	var j, k, l, aq, cI, cJ, n, o, t, T, cK, ar, cL, cM, cN, cO int32
	var cP, as, cQ, cR, cS, u, U, V, W, e6, cT, e7, e8, e9, cU, fa int32
	var fb, fc, fd, p, cV, cW, cX, cY, fe, ff, fg, fh, fi, aT, cZ, c0 int32
	var fj, at, L, c1, au, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, av, dh, di, dj, dk, dl, dm, dn, do, dp, dq, fk int32
	var fl, dr, fm, fn, fo, fp, X, ds, dt, du, dv, v, w, x, aw, dw int32
	var dx, dy, dz, ad, ae, ax, dA, dB, dC, y, z, A, dD, dE, dF, dG int32
	var ay, dH, dI, dJ, af int32
	var fq, fr, fs, dK, dL int64
	var ft float64
	_, _ = dS, dY
	aU = 0
	dM = m.G0
	b = dM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	dN = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	if l3 == aU {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 122975
	dW = m.G10
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, ai+122397, b)
	a = m.M
b:
	dJ = m.G1
	Fn6319(m, dJ+108834, 575, dJ+2662)
	a = m.M
	af = 0
h:
	m.G0 = b + 80
	return af
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q != 0 {
		goto am
	}
	a1 = 0
	ad = a1
	ae = a1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	dC = m.G1
	Fn6319(m, dC+108834, 576, dC+2662)
	a = m.M
	y = 0
	z = ad
	A = ae
c:
	if A == 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dF {
		goto l
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dG
	if dG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == 0 {
		af = y
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		af = y
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		af = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	af = y
	goto h
an:
	dZ = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	q = dZ
	goto K
ao:
	if C == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
m:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dT = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[334])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if aY == aB {
		goto an
	}
	dV = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	q = dV
	goto K
I:
	if l2 != 1 {
		goto al
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	c = ah
	goto m
J:
	dO = m.G1
	dP = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, az, dO+109232)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dP < 0 {
		goto ao
	}
	if l2 != 0 {
		c = C
		goto m
	}
	if C != 0 {
		c = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 122975
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ag+122397, b+32)
	a = m.M
	goto b
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	goto J
am:
	d0 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[335])))
	D = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if D == 0 {
		goto ar
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if a4 != 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		d = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	d = D
L:
	d4 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[336])))
	E = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if E == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto au
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
	bc = a9
aw:
	d6 = m.G43
	if bc == d6 {
		goto ax
	}
	Y = F
	N = 0
	bh = b + 60
	bi = -2147483648
ay:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	al = Fn6312(m, Y, bh, bi)
	a = m.M
	if N == bj {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if al == bo {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aD = d7
az:
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	if G == 0 {
		goto aA
	}
	d8 = m.G5
	if G != d8 {
		goto aB
	}
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bt != 0 {
		aD = bt
		goto az
	}
	aE = 0
	am = aE
	f = aE
	g = aE
aC:
	ea = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[337])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bx == 0 {
		goto aD
	}
	ec = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	O = ec
aE:
	if O != 0 {
		goto aF
	}
	aG = 0
	n = aG
	o = aG
	t = aG
	T = 577
d:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == cK {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	if t == cN {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	cS = m.G1
	Fn6319(m, cS+108834, T, cS+2662)
	a = m.M
	Fn6478(m, Z, b+72, b+76, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if W == 0 {
		L = u
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	if cT != 0 {
		goto aG
	}
	e7 = m.Env.PyObject_Call(m, d, W, int32(0))
	a = m.M
	p = e7
P:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if p == 0 {
		L = u
		goto s
	}
	fe = m.G31
	if p == fe {
		goto S
	}
	ff = m.G30
	if p == ff {
		goto S
	}
	fg = m.G5
	if p != fg {
		goto aH
	}
S:
	fh = m.G31
	aT = base.B2i32(p == fh)
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto T
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if aT < 0 {
		L = u
		goto s
	}
	if aT != 0 {
		goto aJ
	}
	fj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6349(m, fj, u, U, V)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	L = at
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = am
	if au == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		v = L
		w = n
		x = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		v = L
		w = n
		x = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		v = L
		w = n
		x = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = L
	w = n
	x = o
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	if v == 0 {
		ad = w
		ae = x
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		ad = w
		ae = x
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		ad = w
		ae = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ad = w
	ae = x
	goto i
w:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto U
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if X != 0 {
		goto aK
	}
	v = 0
	w = r
	x = s
	goto e
aL:
	fk = m.G1
	fl = m.Env.Py_EnterRecursiveCall(m, fk+19140)
	a = m.M
	if fl != 0 {
		goto V
	}
	dr = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, d, cG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dr != 0 {
		X = dr
		goto w
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm != 0 {
		goto V
	}
	fn = m.G1
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+55227)
	a = m.M
V:
	X = 0
	goto w
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		n = i
		o = j
		t = k
		T = l
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		n = i
		o = j
		t = k
		T = l
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ
	if cJ != 0 {
		n = i
		o = j
		t = k
		T = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = i
	o = j
	t = k
	T = l
	goto d
W:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	eV = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[338])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eW)+76))
	if cs == cq {
		goto aM
	}
	eX = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, R)
	a = m.M
	ct = eX
aN:
	aS = 0
	if aS <= ct {
		goto aO
	}
	i = r
	j = s
	k = aS
	l = 583
	goto a
x:
	i = aP
	j = h
	k = aQ
	l = aR
	goto a
aP:
	aP = J
	aQ = cf
	aR = 581
	goto x
Y:
	eG = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[338])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ch == 0 {
		goto aQ
	}
	eI = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	e = eI
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e != 0 {
		goto aS
	}
	n = r
	o = s
	t = 0
	T = 583
	goto d
Z:
	em = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[339])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bK == 0 {
		goto aT
	}
	eo = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	H = eo
aU:
	bL = 0
	aL = 578
	if H != 0 {
		goto aV
	}
	bM = 0
	i = bL
	j = bM
	k = bM
	l = aL
	goto a
f:
	bI = 0
	v = ab
	w = bI
	x = bI
	goto e
as:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, D, q, a2)
	a = m.M
	if a6 != 0 {
		d = a6
		goto L
	}
	ab = 0
	goto f
ar:
	d2 = m.G4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetObject(m, d3, a3)
	a = m.M
	ab = 0
	goto f
o:
	aK = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		ab = aK
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		ab = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ab = aK
	goto f
at:
	ek = m.G4
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	m.Env.PyErr_SetObject(m, el, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto o
au:
	aj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, E, q, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if aj == 0 {
		goto o
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F = aj
	bc = d5
	goto aw
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aW:
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aa
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	Y = ak
	N = aC
	bh = b + 56
	bi = 1
	goto ay
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bu + 1
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bv + 1
aZ:
	d9 = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	am = G
	f = aF
	g = d9
	goto aC
aD:
	ed = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	O = ed
	goto aE
aF:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto ab
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	ee = m.G5
	if O != ee {
		r = aH
		s = aH
		goto Y
	}
	bA = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[340])))
	aI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[341])))
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aI, eg)
	a = m.M
	if aa == 0 {
		goto a0
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	B = aa
	goto Z
a0:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto ac
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bC, ei)
	a = m.M
	if ej != 0 {
		goto a2
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = bD
a3:
	bF = 0
	i = bF
	j = bF
	k = bE
	l = 578
	goto a
ac:
	aJ = Fn6322(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ != 0 {
		B = aJ
		goto Z
	}
	bE = 0
	goto a3
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aT:
	ep = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	H = ep
	goto aU
aV:
	eq = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[342])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bO == 0 {
		goto a4
	}
	es = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	I = es
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I != 0 {
		goto a6
	}
	i = bL
	j = 0
	k = H
	l = aL
	goto a
a4:
	et = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	I = et
	goto a5
a6:
	eu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ev = m.G43
	if eu == ev {
		goto a7
	}
	P = 0
	ac = B
	bT = b + 60
	bU = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	h = Fn6312(m, ac, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if P == 0 {
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto ae
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto af
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if h == ao {
		i = ao
		j = ao
		k = b1
		l = aL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b4 + 1
a9:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	J = m.Env.PyObject_VectorcallMethod(m, ex, b+56, int32(-2147483647), aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto ag
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if J != 0 {
		goto ba
	}
	aP = 0
	aQ = aN
	aR = 579
	goto x
a7:
	an = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
bb:
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bQ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bQ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto ah
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	P = aM
	ac = an
	bT = b + 56
	bU = 3
	goto a8
ba:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	ey = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[337])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if b9 == b7 {
		goto bd
	}
	eA = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, h)
	a = m.M
	ca = eA
be:
	cb = 0
	if cb <= ca {
		goto bf
	}
	aP = J
	aQ = cb
	aR = 580
	goto x
bd:
	eB = m.Env.PyObject_SetAttr(m, c, b8, h)
	a = m.M
	ca = eB
	goto be
bf:
	eC = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[343])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if cd == 0 {
		goto bg
	}
	eE = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, c, cc, J)
	a = m.M
	ce = eE
bh:
	cf = 0
	if ce < cf {
		goto aP
	}
	r = J
	s = h
	goto Y
bg:
	eF = m.Env.PyObject_SetAttr(m, c, cc, J)
	a = m.M
	ce = eF
	goto bh
aQ:
	eJ = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	e = eJ
	goto aR
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = m.G36
	eL = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[344])))
	if ci != eK {
		goto bi
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aO&1 == 0 {
		goto bj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K != 0 {
		R = K
		goto W
	}
	i = r
	j = s
	k = 0
	l = 583
	goto a
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck != 0 {
		goto bm
	}
	cn = cm
bn:
	eU = m.Env.PyLong_FromLong(m, cn+1)
	a = m.M
	K = eU
	goto g
bi:
	eR = m.G35
	if ci != eR {
		goto bo
	}
	ft = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eS = m.Env.PyFloat_FromDouble(m, base.F64_add(ft, float64(1)))
	a = m.M
	K = eS
	goto g
bj:
	ck = aO & 2
	cl = int32(uint32(aO) >> 3)
	if cl == 1 {
		goto bl
	}
	if cl != 2 {
		goto bp
	}
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dK = fr<<30 | fs
	if ck != 0 {
		goto bq
	}
	dL = dK
br:
	eM = m.Env.PyLong_FromLongLong(m, dL+1)
	a = m.M
	K = eM
	goto g
bp:
	eN = m.G36
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+48))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	K = eQ
	goto g
bq:
	dL = 0 - dK
	goto br
bo:
	eT = m.Env.PyNumber_InPlaceAdd(m, e, Q)
	a = m.M
	K = eT
	goto g
bm:
	cn = 0 - cm
	goto bn
aM:
	eY = m.Env.PyObject_SetAttr(m, c, cr, R)
	a = m.M
	ct = eY
	goto aN
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	eZ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[343])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cx == 0 {
		goto bs
	}
	e1 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	S = e1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if S != 0 {
		goto bu
	}
	i = r
	j = s
	k = aS
	l = 584
	goto a
bs:
	e2 = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	S = e2
	goto bt
bu:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = am
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	if ap == cz {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	e3 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[345])))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e4)+64))
	if cH != 0 {
		goto aL
	}
	e5 = m.Env.PyObject_Call(m, d, cG, int32(0))
	a = m.M
	X = e5
	goto w
aJ:
	if u == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	if U == da {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	if V == dd {
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = am
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	if av == dh {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto H
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		y = do
		z = n
		A = o
		goto c
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	y = dq
	z = n
	A = o
	goto c
aG:
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+19140)
	a = m.M
	if e9 != 0 {
		goto aj
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, d, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		p = cU
		goto P
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto aj
	}
	fb = m.G1
	fc = m.G12
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+55227)
	a = m.M
aj:
	p = 0
	goto P
aH:
	fi = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aT = fi
	goto aI
aK:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		y = S
		z = r
		A = s
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		y = S
		z = r
		A = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	y = S
	z = r
	A = s
	goto c
}
func Fn8828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eG
	gc = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[347])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 11931
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 30144
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aI+122397, b+64)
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
	Fn8628(m, eE+11911, 591, eE+726)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1 + 11931
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 30144
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, a1+122397, b+96)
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
	eT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[348])))
	bd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[349])))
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
	p = Fn8626(m, ak, b6, b5, b7)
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
	Fn8628(m, el+11911, ef, el+726)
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
	eN = Fn8746(m, l3, bN, b+120, a9, b+136, l2, aH, eM+11931, a9)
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
	eI = Fn8746(m, l3, bN, b+120, a6, b+136, l2, aH, eH+11931, a6)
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
	b0 = Fn8635(m, bd)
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
	f5 = Fn8751(m)
	a = m.M
	if f5 != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	dZ = m.G1
	if E != 0 {
		goto a7
	}
	d0 = 30144
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ + d0
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, dZ+59132, b+48)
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
	e9 = Fn8650(m, cp, e8)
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
	fg = m.Env.PyErr_Format(m, ff, fd+122481, b+16)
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
	cC = 30144
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB + cC
	fh = m.G25
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, cB+59132, b+32)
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
	cC = 122975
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
	fm = Fn8750(m, fl)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[348])))
	by = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[350])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[348])))
	br = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[350])))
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
	c4 = Fn8635(m, br)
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
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[351])))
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
	fM = m.Env.PyErr_Format(m, fL, fJ+11047, b)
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
	fH = Fn8650(m, dj, fG)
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
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[352])))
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
	dw = Fn8635(m, by)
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[351])))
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
	fX = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[348])))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[350])))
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
	dK = Fn8635(m, bz)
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
	d0 = 122975
	goto a8
}
func Fn9354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, aQ, dC, S, aR, as, aS, at, aT, au, dD, dE, av, aU, aw int32
	var aV, T, dF, dG, dH, ax, dI, dJ, aW, ay, az, aX, dK, aY, aZ, aA int32
	var C, D, dL, dM, dN, dO, a0, i, c, U, H, dP, aB, w, dQ, a1 int32
	var aC, a2, aD, a3, dR, x, e, f, dS, a4, dT, a5, dU, dV, d, a6 int32
	var dW, dX, y, a7, dY, dZ, I, a8, a9, ba, bb, bc, bd, aE, be, bf int32
	var bg, bh, d0, d1, g, bi, bj, bk, V, d2, d3, d4, d5, bl, bm, bn int32
	var bo, bp, bq, d6, aF, d7, J, br, bs, d8, d9, ea, bt, bu, bv, z int32
	var bw, W, aG, bx, by, l, eb, bz, ec, bA, ed, ee, A, bB, bC, ef int32
	var eg, eh, K, bD, bE, bF, bG, aH, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, p, q, bQ, X, bR, bS, bT, bU, bV, n, bW, ei, B, r, ej int32
	var bX, ek, el, em, en, eo, aI, bY, bZ, aJ, ep, b0, aK, b1, eq, er int32
	var aL, b2, h, b3, b4, aM, es, et, j, b5, b6, Y, eu, ev, ew, ex int32
	var b7, b8, b9, ca, cb, cc, Z, ey, ez, k, cd, ce, eA, eB, eC, eD int32
	var cf, cg, ch, ci, cj, ck, eE, cl, eF, cm, eG, eH, E, cn, eI, eJ int32
	var aa, co, cp, cq, cr, cs, ct, s, t, u, L, ab, cu, cv, cw, cx int32
	var cy, o, aN, eK, cz, cA, cB, cC, ac, cD, cE, cF, cG, ad, cH, cI int32
	var cJ, ae, cK, cL, cM, cN, cO, cP, cQ, cR, aO, cS, N, cT, aP, cU int32
	var O, P, cV, cW, cX, cY, af, cZ, c0, c1, c2, c3, c4, F, ag, ah int32
	var eL, eM, ai, c5, c6, c7, c8, c9, da, v, db, aj, dc, dd, de, df int32
	var dg, dh, ak, di, dj, al, dk, dl, am, dm, dn, do, dp, dq, dr, G int32
	var an, ds, dt, ao, du, dv, Q, ap, eN, eO, eP, aq, dw, dx, ar, dy int32
	var dz, dA, R int32
	var eQ int64
	_, _, _ = dH, eM, eP
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	eQ = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	if l3 == 0 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto N
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto O
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 48259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 30144
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, T+122397, b)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	dA = m.G1
	Fn8947(m, dA+48183, 624, dA+918)
	a = m.M
	R = 0
h:
	m.G0 = b + 112
	return R
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 48259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 30144
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ap+122397, b+32)
	a = m.M
	goto f
aw:
	Q = C + 2
	goto d
ax:
	Q = C + 3
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aB = dP
ay:
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	if w == 0 {
		goto az
	}
	dQ = m.G5
	if w != dQ {
		goto aA
	}
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if a1 != 0 {
		aB = a1
		goto ay
	}
	aC = 0
	x = aC
	e = aC
	f = aC
aB:
	dS = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[355])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if a5 == 0 {
		goto aC
	}
	dU = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	d = dU
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	if d != 0 {
		goto aE
	}
	z = 626
c:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	p = bw
	q = z
j:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == bQ {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if p == bT {
		n = q
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		n = q
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		n = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = q
k:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+88))
	ei = m.G11
	if bW == 0 {
		v = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ei)))
	if B == r {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if bX&67108864 == 0 {
		goto aF
	}
	ek = Fn8965(m, B, r)
	a = m.M
	aL = ek
P:
	if aL == 0 {
		v = n
		goto a
	}
q:
	b2 = m.G1
	Fn8947(m, b2+48183, n, b2+918)
	a = m.M
	Fn8948(m, H, b+108, b+104, b+100)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b3 + 1
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aH:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), aM)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	Y = 631
	if j != 0 {
		goto aI
	}
	s = 0
	t = aM
	u = Y
l:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if t == ab {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(L)+92))
	o = *(*int32)(unsafe.Add(a, uint32(cy)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = aN
	if o == aN {
		goto aJ
	}
	eK = m.G5
	if o != eK {
		goto aK
	}
aJ:
	if o != 0 {
		goto aL
	}
t:
	cU = 0
	O = cU
	P = cU
	cV = aN
aM:
	Fn8948(m, L, b+96, b+92, b+88)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cV
	if af == 0 {
		goto u
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto u
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if eL == F {
		goto S
	}
	eM = m.Env.PyException_SetTraceback(m, ah, F)
	a = m.M
S:
	ai = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = ah
	if ai == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto y
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if F == 0 {
		v = u
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		v = u
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = da
	if da != 0 {
		v = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = u
a:
	db = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = x
	if aj == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto B
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	do = m.G1
	Fn8947(m, do+48183, v, do+918)
	a = m.M
	G = 0
T:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		R = G
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		R = G
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		R = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	R = G
	goto h
U:
	aW = (2 - l2) & 3
	if aW == 0 {
		aA = l2
		goto aN
	}
	ay = l2
	az = b + 56 + l2<<2
	aX = aW
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if dK == 0 {
		Q = ay
		goto d
	}
	aY = ay + 1
	aZ = aX + -1
	if aZ != 0 {
		ay = aY
		az = az + 4
		aX = aZ
		goto aO
	}
	aA = aY
aN:
	if uint32(l2+1) < 3 {
		goto i
	}
	C = aA
	D = b + 56 + aA<<2
aP:
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if dL == 0 {
		Q = C
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dM != 0 {
		goto aQ
	}
	Q = C + 1
	goto d
at:
	ax = 0
	dI = m.G1
	dJ = Fn9245(m, l3, aR, b+64, ax, b+56, l2, S, dI+48259, ax)
	a = m.M
	if dJ < ax {
		goto f
	}
	goto U
N:
	if l2 != 2 {
		goto av
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto i
O:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = 0
	dD = m.G1
	dE = Fn9245(m, l3, aR, b+64, au, b+56, l2, S, dD+48259, au)
	a = m.M
	if dE < au {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto U
au:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto O
aQ:
	dN = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dN == 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dO == 0 {
		goto ax
	}
	a0 = C + 4
	if a0 != 2 {
		C = a0
		D = D + 16
		goto aP
	}
	goto i
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
aW:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	e = aD
	f = dR
	goto aB
aC:
	dV = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	d = dV
	goto aD
b:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		G = dp
		goto T
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	G = dr
	goto T
V:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	p = bP
	q = 628
	goto j
m:
	if e == 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if x == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if f == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto b
	}
	goto V
I:
	eb = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[357])))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bA == 0 {
		goto aX
	}
	ed = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	A = ed
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A == 0 {
		bP = l
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto X
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto Y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto Z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if K == aH {
		bP = aH
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto m
aZ:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aG = 626
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		p = W
		q = aG
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		p = W
		q = aG
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = W
	q = aG
	goto j
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
a0:
	dW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[359])))
	if y == 0 {
		goto aZ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
a1:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[360])))
	I = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto aa
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto ab
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto ac
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if I == 0 {
		aE = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
		n = 626
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto ad
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
a2:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto ae
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	V = 627
	if g == bk {
		z = V
		goto c
	}
	d2 = m.G31
	if g == d2 {
		goto af
	}
	d3 = m.G30
	if g == d3 {
		goto af
	}
	d4 = m.G5
	if g != d4 {
		goto a3
	}
af:
	d5 = m.G31
	bm = base.B2i32(g == d5)
a4:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto ag
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bm != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
a5:
	bq = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[361])))
	aF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[362])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aF, d7)
	a = m.M
	if J == 0 {
		goto a6
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
	l = J
	goto I
a7:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		z = V
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		z = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = V
	goto c
a3:
	bl = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bl < 0 {
		goto a7
	}
	bm = bl
	goto a4
a6:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto ah
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bs, d9)
	a = m.M
	if ea != 0 {
		goto a8
	}
	z = 628
	goto c
ah:
	bt = Fn8967(m, aF)
	a = m.M
	if bt != 0 {
		l = bt
		goto I
	}
	z = 628
	goto c
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aX:
	ee = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	A = ee
	goto aY
aF:
	el = *(*int32)(unsafe.Add(a, uint32(B)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto n
	}
	if -1 < bX {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if en&1073741824 == 0 {
		goto n
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if eo&64 == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aI == 0 {
		goto a9
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bY < 1 {
		v = n
		goto a
	}
	bZ = bY
	aJ = aI + 16
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ep == r {
		goto q
	}
	b0 = bZ + -1
	if b0 == 0 {
		v = n
		goto a
	}
	bZ = b0
	aJ = aJ + 4
	goto ba
n:
	er = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	aL = er
	goto P
a9:
	aK = B
bb:
	if aK == 0 {
		goto bc
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if b1 != r {
		aK = b1
		goto bb
	}
	goto q
bc:
	eq = m.G14
	aL = base.B2i32(r == eq)
	goto P
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cS + 1
bd:
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != 0 {
		goto be
	}
	aP = 0
ai:
	O = aP
	P = aO
	cV = o
	goto aM
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto t
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto t
e:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		goto J
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = x
	if ae == 0 {
		goto L
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto M
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP == 0 {
		goto V
	}
	goto b
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
aI:
	eu = m.G31
	if j == eu {
		goto al
	}
	ev = m.G30
	if j == ev {
		goto al
	}
	ew = m.G5
	if j != ew {
		goto bg
	}
al:
	ex = m.G31
	b9 = base.B2i32(j == ex)
bh:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto am
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if b9 != 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cc + 1
bi:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	k = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483647), Z)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if k == 0 {
		cs = Z
		ct = Y
		goto ao
	}
	eA = m.G31
	if k == eA {
		goto ap
	}
	eB = m.G30
	if k == eB {
		goto ap
	}
	eC = m.G5
	if k != eC {
		goto bj
	}
ap:
	eD = m.G31
	ch = base.B2i32(k == eD)
bk:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto aq
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if ch != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck + 1
bl:
	eE = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[364])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cm == 0 {
		goto bm
	}
	eG = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, i, cl)
	a = m.M
	E = eG
bn:
	cn = 632
	if E != 0 {
		goto bo
	}
	s = Z
	t = c
	u = cn
	goto l
bg:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b8 < b7 {
		s = j
		t = b7
		u = Y
		goto l
	}
	b9 = b8
	goto bh
ao:
	s = cs
	t = 0
	u = ct
	goto l
bj:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cf <= cg {
		ch = cg
		goto bk
	}
	s = k
	t = cf
	u = Y
	goto l
bm:
	eH = m.Env.PyObject_GetAttr(m, i, cl)
	a = m.M
	E = eH
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto ar
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto as
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if aa != 0 {
		goto bf
	}
	cs = 0
	ct = cn
	goto ao
be:
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cT {
		aP = N
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cT + 1
	aP = N
	goto ai
}
func Fn12975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f2 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[367])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 30144
	eF = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aA
	}
	bU = U + 6181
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
	eI = m.Env.PyErr_Format(m, eH, U+122397, b)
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
	Fn12914(m, eu+111004, 112, eu+2184)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30144
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aN+122397, b+32)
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
	bX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[368])))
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
	Fn12914(m, d3+111004, S, d3+2184)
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
	ey = Fn12956(m, l3, l1+l2<<2, b+96, j, b+64, l2, aU, ex+111019, 1)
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
	an = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[369])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[369])))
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
	bU = U + 7131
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
	h = Fn12972(m, g, D, 1)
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
	Fn12914(m, dX+111004, aA, dX+2184)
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[370])))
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
	au = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[371])))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[372])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[373])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[374])))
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
	b9 = Fn12913(m, a8)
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
	q = Fn12976(m, h, Q, 1)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[373])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[375])))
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
	cj = Fn12913(m, a9)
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
	at = Fn12976(m, q, R, 1)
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
	fc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[373])))
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[376])))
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
	l = Fn12976(m, d, G, cy)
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
	Fn12914(m, dG+111004, bl, dG+2184)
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
	cx = Fn12913(m, bb)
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
	fl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[373])))
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[377])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[378])))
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
	cM = Fn12913(m, bc)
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
	fz = Fn12908(m, c0, fy)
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
	da = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[379])))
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
	o = Fn12976(m, z, H, dd)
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
	dn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[368])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[379])))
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
	K = Fn12972(m, I, J, 1)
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
	dv = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[368])))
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
func Fn14094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bn, eb, an, bo, aK, bp, aL, bq, aM, ec, ed, aN, br, aO int32
	var bs, ao, ee, ef, eg, aP, eh, ei, bt, aQ, aR, bu, ej, bv, bw, aS int32
	var D, E, ek, el, em, en, bx, by, ap, aT, aU, bz, eo, bA, bB, J int32
	var ep, eq, bC, bD, bE, bF, bG, d, bH, bI, bJ, er, aV, es, K, bK int32
	var bL, et, eu, ev, bM, l, ew, ex, aW, aX, bN, bO, bP, bQ, L, F int32
	var bR, bS, ey, c, bT, bU, bV, bW, bX, ez, aY, eA, N, bY, bZ, eB int32
	var eC, eD, b0, n, eE, eF, aZ, a0, b1, b2, b3, b4, b5, O, G, b6 int32
	var eG, e, b7, b8, b9, ca, P, cb, eH, eI, eJ, eK, cc, cd, ce, cf int32
	var Q, eL, eM, eN, eO, aq, cg, ch, eP, eQ, R, S, ci, cj, a1, a2 int32
	var ck, cl, ar, q, t, as, cm, cn, co, cp, cq, a3, cr, eR, a4, eS int32
	var T, cs, ct, eT, eU, eV, cu, o, eW, eX, a5, a6, cv, cw, cx, cy int32
	var cz, U, H, cA, eY, f, cB, cC, cD, cE, at, eZ, e0, e1, e2, cF int32
	var cG, cH, cI, V, e3, e4, e5, e6, au, cJ, e7, e8, W, X, cK, cL int32
	var a7, a8, cM, cN, av, r, u, aw, cO, cP, cQ, cR, cS, a9, cT, e9 int32
	var ba, fa, Y, cU, cV, fb, fc, fd, cW, p, fe, ff, bb, bc, cX, cY int32
	var cZ, c0, c1, I, Z, c2, fg, g, c3, c4, c5, c6, ax, fh, fi, fj int32
	var fk, c7, c8, c9, da, db, dc, dd, bd, fl, fm, ay, de, fn, fo, aa int32
	var ab, df, dg, be, bf, dh, di, az, v, ac, aA, dj, dk, dl, bg, dm int32
	var bh, fp, fq, aB, dn, fr, fs, ad, ae, do, dp, bi, bj, dq, dr, aC int32
	var w, af, aD, ds, dt, du, bk, dv, dw, bl, ag, ah, dx, dy, dz, dA int32
	var dB, dC, ai, aE, dD, dE, dF, dG, bm, h, i, j, k, dH, dI, dJ int32
	var dK, dL, dM, x, y, z, A, B, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, aj, ak, dX, s, C, dY, dZ, aF, d0, d1, aG, d2, d3, al int32
	var aH, ft, fu, fv, aI, d4, d5, aJ, d6, d7, d8, am int32
	var fw, d9 int64
	_, _, _ = eg, ep, fv
	ea = m.G0
	b = ea - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bn = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	fw = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	if l3 == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto B
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 30144
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ao+122397, b)
	a = m.M
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d6 {
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7
	if d7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j:
	d8 = m.G1
	Fn13806(m, d8+110695, 129, d8+2690)
	a = m.M
	am = 0
e:
	m.G0 = b + 80
	return am
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5
	if d5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30144
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aH+122397, b+32)
	a = m.M
	goto c
al:
	al = D + 2
	goto b
am:
	al = D + 3
	goto b
f:
	by = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[382])))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[383])))
	if bz < 1 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if eo != 16 {
		goto D
	}
	bA = m.G1
	bB = bz + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[383]))) = bB
	J = *(*int32)(unsafe.Add(a, uint32(bA+989924+bB<<2)+2140))
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(J))) = d9
	ep = m.Env.PyObject_Init(m, J, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	d = J
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	bH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
ap:
	bJ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[384])))
	aV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[385])))
	es = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, er, aV, es)
	a = m.M
	if K == 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		l = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bK + 1
	l = K
E:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ex = m.G43
	if ew == ex {
		goto ar
	}
	L = l
	F = 0
	bR = b + 60
	bS = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ey = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	c = Fn13804(m, L, bR, bS)
	a = m.M
	if F == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if c != 0 {
		goto at
	}
	aj = 130
	ak = d
g:
	dX = m.G1
	Fn13806(m, dX+110695, aj, dX+2690)
	a = m.M
	s = 0
	C = ak
h:
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		am = s
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		am = s
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		am = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = s
	goto e
H:
	bt = (2 - l2) & 3
	if bt == 0 {
		aS = l2
		goto au
	}
	aQ = l2
	aR = b + 72 + l2<<2
	bu = bt
av:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ej == 0 {
		al = aQ
		goto b
	}
	bv = aQ + 1
	bw = bu + -1
	if bw != 0 {
		aQ = bv
		aR = aR + 4
		bu = bw
		goto av
	}
	aS = bv
au:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = aS
	E = b + 72 + aS<<2
aw:
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	if ek == 0 {
		al = D
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if el != 0 {
		goto ax
	}
	al = D + 1
	goto b
ai:
	aP = 0
	eh = m.G1
	ei = Fn14062(m, l3, bo, b+56, aP, b+72, l2, an, eh+111019, aP)
	a = m.M
	if ei < aP {
		goto c
	}
	goto H
B:
	if l2 != 2 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	goto f
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = 0
	ec = m.G1
	ed = Fn14062(m, l3, bo, b+56, aM, b+72, l2, an, ec+111019, aM)
	a = m.M
	if ed < aM {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto H
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
ax:
	em = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if em == 0 {
		goto al
	}
	en = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if en == 0 {
		goto am
	}
	bx = D + 4
	if bx != 2 {
		D = bx
		E = E + 16
		goto aw
	}
	goto f
D:
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	bC = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if bC != 0 {
		d = bC
		goto an
	}
	bD = 129
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		aj = bD
		ak = bE
		goto g
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	aj = bD
	ak = bG
	goto g
aq:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto I
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bL, eu)
	a = m.M
	if ev != 0 {
		goto aC
	}
	aj = 130
	ak = d
	goto g
I:
	bM = Fn13809(m, aV)
	a = m.M
	if bM != 0 {
		l = bM
		goto E
	}
	aj = 130
	ak = d
	goto g
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto J
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	L = aW
	F = aX
	bR = b + 56
	bS = 2
	goto as
at:
	bX = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[384])))
	aY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[386])))
	eA = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aY, eA)
	a = m.M
	if N == 0 {
		goto aF
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		n = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
	n = N
K:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = m.G43
	if eE == eF {
		goto aG
	}
	b5 = b + 60
	O = n
	G = 0
	b6 = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eG
	e = Fn13804(m, O, b5, b6)
	a = m.M
	if G == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	P = 0
	if e != 0 {
		goto aI
	}
	cb = 0
	h = P
	i = cb
	j = cb
	k = 131
a:
	dH = h
	dI = i
	dJ = j
	dK = 0
	dL = k
aJ:
	dM = m.G1
	Fn13806(m, dM+110695, dL, dM+2690)
	a = m.M
	x = 0
	y = dH
	z = dI
	A = dJ
	B = dK
n:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if y == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		s = x
		C = d
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		s = x
		C = d
		goto h
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		s = x
		C = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = x
	C = d
	goto h
N:
	bm = 0
	h = bm
	i = bm
	j = bm
	k = 131
	goto a
aF:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aK
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bZ, eC)
	a = m.M
	if eD == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	b0 = Fn13809(m, aY)
	a = m.M
	if b0 == 0 {
		goto N
	}
	n = b0
	goto K
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b1 + 1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b2 + 1
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	b5 = b + 56
	O = aZ
	G = a0
	b6 = 2
	goto aH
aI:
	eH = m.G31
	if e == eH {
		goto P
	}
	eI = m.G30
	if e == eI {
		goto P
	}
	eJ = m.G5
	if e != eJ {
		goto aN
	}
P:
	eK = m.G31
	cd = base.B2i32(e == eK)
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if cd == 0 {
		goto aP
	}
	Q = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387])))
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[388])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[384])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[389])))
	aq = Fn13803(m, Q+883724, 8, eL, d, eM, eN, eO)
	a = m.M
	if aq != 0 {
		goto aQ
	}
	cg = 0
	h = P
	i = cg
	j = cg
	k = 133
	goto a
r:
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	dF = 0
	h = P
	i = dF
	j = dF
	k = aE
	goto a
aN:
	cc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aO
	}
	ai = e
	aE = 131
	goto r
S:
	dC = 0
	x = dz
	y = dA
	z = dB
	A = dC
	B = dC
	goto n
aP:
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[384])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[390])))
	eS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a4, eS)
	a = m.M
	if T == 0 {
		goto aR
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		o = T
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs + 1
	o = T
T:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G43
	if eW == eX {
		goto aS
	}
	cz = b + 60
	U = o
	H = 0
	cA = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	eY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eY
	f = Fn13804(m, U, cz, cA)
	a = m.M
	if H == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	at = 0
	if f != 0 {
		goto aU
	}
	ag = at
	ah = 142
i:
	dx = 0
	h = dx
	i = ag
	j = dx
	k = ah
	goto a
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = m.G43
	if eP == eQ {
		goto aW
	}
	ar = b + 60
	q = 0
	t = c
	as = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	cm = Fn13804(m, t, ar, as)
	a = m.M
	if q == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	a3 = 0
	if cm == a3 {
		goto aX
	}
	dz = cm
	dA = aq
	dB = a3
	goto S
aW:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
aZ:
	a1 = 2
	a2 = b + 56
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		ar = a2
		q = S
		t = R
		as = a1
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		ar = a2
		q = S
		t = R
		as = a1
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = a2
	q = S
	t = R
	as = a1
	goto t
aX:
	h = aq
	i = a3
	j = 0
	k = 141
	goto a
W:
	dy = 0
	h = P
	i = dy
	j = dy
	k = 142
	goto a
aR:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto a0
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cu = Fn13809(m, a4)
	a = m.M
	if cu == 0 {
		goto W
	}
	o = cu
	goto T
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cv + 1
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cw + 1
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	cz = b + 56
	U = a5
	H = a6
	cA = 2
	goto aT
aU:
	eZ = m.G31
	if f == eZ {
		goto Y
	}
	e0 = m.G30
	if f == e0 {
		goto Y
	}
	e1 = m.G5
	if f != e1 {
		goto a3
	}
Y:
	e2 = m.G31
	cG = base.B2i32(f == e2)
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	if cG == 0 {
		goto a5
	}
	V = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[391])))
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[388])))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[384])))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[392])))
	au = Fn13803(m, V+883740, 8, e3, d, e4, e5, e6)
	a = m.M
	if au != 0 {
		goto a6
	}
	ag = at
	ah = 144
	goto i
a3:
	cF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cF {
		cG = cF
		goto a4
	}
	ai = f
	aE = 142
	goto r
a5:
	cT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[384])))
	ba = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[393])))
	fa = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e9, ba, fa)
	a = m.M
	if Y == 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		p = Y
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU + 1
	p = Y
aa:
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ff = m.G43
	if fe == ff {
		goto a8
	}
	c1 = b + 60
	I = 0
	Z = p
	c2 = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	g = Fn13804(m, Z, c1, c2)
	a = m.M
	if I == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c5 {
		goto ab
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6
	if c6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	ax = 0
	if g == ax {
		bl = ax
		goto w
	}
	fh = m.G31
	if g == fh {
		goto ac
	}
	fi = m.G30
	if g == fi {
		goto ac
	}
	fj = m.G5
	if g != fj {
		goto ba
	}
ac:
	fk = m.G31
	c8 = base.B2i32(g == fk)
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[384])))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[388])))
	if c8 == 0 {
		goto bc
	}
	bd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[394])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[395])))
	ay = Fn13803(m, bd+883756, 8, fl, d, dd, dc, fm)
	a = m.M
	if ay != 0 {
		goto bd
	}
	ag = ax
	ah = 151
	goto i
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
be:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = m.G43
	if e7 == e8 {
		goto bf
	}
	av = b + 60
	r = 0
	u = c
	aw = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cO = Fn13804(m, u, av, aw)
	a = m.M
	if r == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	a9 = 0
	if cO == a9 {
		goto bg
	}
	dz = cO
	dA = a9
	dB = au
	goto S
bf:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cK + 1
bh:
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cL + 1
bi:
	a7 = 2
	a8 = b + 56
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		av = a8
		r = X
		u = W
		aw = a7
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		av = a8
		r = X
		u = W
		aw = a7
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = a8
	r = X
	u = W
	aw = a7
	goto x
bg:
	h = a9
	i = au
	j = 0
	k = 148
	goto a
w:
	ag = bl
	ah = 149
	goto i
a7:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bj
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cV, fc)
	a = m.M
	if fd == 0 {
		bl = at
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cW = Fn13809(m, ba)
	a = m.M
	if cW == 0 {
		bl = at
		goto w
	}
	p = cW
	goto aa
a8:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cX + 1
bk:
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cY {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cY + 1
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 56
	I = bc
	Z = bb
	c2 = 2
	goto a9
ba:
	c7 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bb
	}
	ai = g
	aE = 149
	goto r
bm:
	h = bg
	i = 0
	j = ay
	k = 157
	goto a
bc:
	bh = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[396])))
	fq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[397])))
	aB = Fn13803(m, bh+883772, 8, fp, d, dd, dc, fq)
	a = m.M
	if aB != 0 {
		goto bn
	}
	ag = ax
	ah = 160
	goto i
bd:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G43
	if fn == fo {
		goto bp
	}
	az = b + 60
	v = c
	ac = 0
	aA = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	dj = Fn13804(m, v, az, aA)
	a = m.M
	Fn13761(m, ac)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	bg = 0
	if dj == bg {
		goto bm
	}
	dm = 0
	x = dj
	y = bg
	z = dm
	A = ay
	B = dm
	goto n
bp:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg + 1
br:
	be = 2
	bf = b + 56
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		az = bf
		v = aa
		ac = ab
		aA = be
		goto z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		az = bf
		v = aa
		ac = ab
		aA = be
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bf
	v = aa
	ac = ab
	aA = be
	goto z
bn:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bs:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G43
	if fr == fs {
		goto bt
	}
	aC = b + 60
	w = c
	af = 0
	aD = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ds = Fn13804(m, w, aC, aD)
	a = m.M
	Fn13761(m, af)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bk = 0
	if ds == bk {
		goto bu
	}
	dv = 0
	x = ds
	y = bk
	z = dv
	A = dv
	B = aB
	goto n
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dp + 1
bw:
	bi = 2
	bj = b + 56
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		aC = bj
		w = ad
		af = ae
		aD = bi
		goto A
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		aC = bj
		w = ad
		af = ae
		aD = bi
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = bj
	w = ad
	af = ae
	aD = bi
	goto A
bu:
	dw = 0
	dH = bk
	dI = dw
	dJ = dw
	dK = aB
	dL = 164
	goto aJ
R:
	dG = 0
	h = P
	i = dG
	j = dG
	k = aE
	goto a
}
