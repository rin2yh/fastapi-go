//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p64"
	"unsafe"
)

func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, c, b0, ff, aJ, b1, bB, b2, bC, b3, bD, fg, fh, bE, b4, bF int32
	var b5, aK, fi, fj, fk, bG, fl, fm, b6, bH, bI, b7, fn, b8, b9, bJ int32
	var X, Y, fo, fp, fq, fr, ca, fs, cb, d, b, ft, cc, fu, fv, p int32
	var cd, fw, fx, fy, fz, ce, cf, cg, ch, ci, fA, cj, fB, ck, fC, fD int32
	var q, fE, fF, fG, fH, cl, cm, cn, co, cp, cq, cr, fI, fJ, Z, cs int32
	var ct, cu, cv, fK, fL, H, cw, cx, cy, fM, bK, cz, fN, fO, cA, fP int32
	var bL, cB, fQ, fR, fS, bM, cC, fT, fU, fV, fW, fX, fY, cD, cE, fZ int32
	var f0, f1, cF, f2, cG, f3, cH, cI, f4, aL, f5, cJ, f6, f7, I, f8 int32
	var f9, ga, aM, cK, cL, gb, cM, gc, gd, D, ge, cN, gf, cO, gg, gh int32
	var J, cP, cQ, cR, cS, cT, cU, gi, bN, cV, gj, gk, gl, cW, gm, cX int32
	var gn, gp, E, gq, cY, gr, cZ, gs, gt, K, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, gu, bO, c8, gv, gw, c9, da, gx, gy, e, db, dc, dd, bP int32
	var gz, gA, f, de, df, bQ, dg, gB, dh, gC, di, gD, gE, r, gF, dj int32
	var gG, dk, gH, gI, F, gJ, dl, gK, dm, gL, gM, L, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, aa, dA, dB, dC, dD, dE, dF int32
	var gN, gO, ab, dG, dH, dI, g, dJ, dK, dL, dM, dN, gP, dO, gQ, dP int32
	var gR, gS, s, gT, dQ, gU, dR, gV, gW, G, gX, dS, gY, dT, gZ, g0 int32
	var N, dU, ac, dV, dW, dX, dY, g1, g2, ad, bR, dZ, d0, d1, i, d2 int32
	var d3, d4, d5, d6, g3, bS, d7, g4, g5, d8, g6, aN, g7, aO, g8, g9 int32
	var O, ha, hb, hc, ae, d9, ea, aP, eb, ec, ed, hd, he, P, hf, hg int32
	var hh, aQ, ee, ef, aR, eg, hi, aS, hj, aT, hk, hl, Q, hm, hn, ho int32
	var aU, bT, eh, ei, hp, hq, R, hr, hs, ht, af, ej, ek, aV, bU, el int32
	var em, en, eo, ep, an, ao, aW, aX, aY, bV, ag, ah, ai, aj, ak, eq int32
	var er, hu, bW, es, hv, hw, hx, et, hy, eu, hz, hA, S, hB, hC, hD int32
	var al, ev, ew, aZ, ex, ey, am, ez, eA, bX, eB, u, eC, eD, eE, eF int32
	var t, eG, eH, eI, a0, a1, a2, eJ, eK, eL, eM, bY, a3, a4, a5, a6 int32
	var a7, a8, a9, eN, ba, ap, bb, bc, bd, be, bf, bg, bh, eO, eP, v int32
	var w, x, y, z, A, B, C, eQ, eR, aq, ar, as, at, au, av, aw int32
	var bi, bj, bk, bl, bm, bn, bo, eS, eT, ax, ay, az, aA, aB, aC, bp int32
	var bq, br, bs, bt, bu, eU, eV, aD, aE, bv, aF, aG, eW, bZ, j, k int32
	var l, n, o, eX, eY, T, U, V, W, eZ, e0, e1, e2, e3, e4, h int32
	var bw, e5, e6, bx, e7, e8, aH, by, hE, hF, hG, bz, e9, fa, bA, fb int32
	var fc, fd, aI int32
	var hH int64
	_, _ = fk, hG
	fe = m.G0
	c = fe - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	b0 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ff
	hH = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hH
	if l3 == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto j
	}
	if aJ == 0 {
		goto A
	}
	b1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto B
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 37984
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 24710
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aK+98279, c)
	a = m.M
k:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bA == 0 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fb {
		goto u
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc
	if fc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
u:
	fd = m.G1
	Fn393(m, fd+37965, 862, fd+1936)
	a = m.M
	aI = 0
l:
	m.G0 = c + 80
	return aI
j:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bz == 0 {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e9 {
		goto k
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fa
	if fa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by + 37984
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = by + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by + 24710
	hE = m.G10
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, by+98279, c+32)
	a = m.M
	goto j
ao:
	aH = X + 2
	goto h
ap:
	aH = X + 3
	goto h
m:
	fs = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cc == 0 {
		goto aq
	}
	fu = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, b, cb)
	a = m.M
	p = fu
ar:
	cd = 868
	if p == 0 {
		t = cd
		goto c
	}
	fw = m.G31
	if p == fw {
		goto C
	}
	fx = m.G30
	if p == fx {
		goto C
	}
	fy = m.G5
	if p != fy {
		goto as
	}
C:
	fz = m.G31
	cg = base.B2i32(p == fz)
at:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto D
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if cg != 0 {
		goto au
	}
	fA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[2])))
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ck == 0 {
		goto av
	}
	fC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, d, cj)
	a = m.M
	q = fC
aw:
	if q == 0 {
		t = cd
		goto c
	}
	fE = m.G31
	if q == fE {
		goto E
	}
	fF = m.G30
	if q == fF {
		goto E
	}
	fG = m.G5
	if q != fG {
		goto ax
	}
E:
	fH = m.G31
	cn = base.B2i32(q == fH)
ay:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if cn == 0 {
		goto az
	}
au:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cq + 1
aA:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cr
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Z = m.Env.PyObject_VectorcallMethod(m, fJ, c+56, int32(-2147483647), cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	if Z != 0 {
		goto aB
	}
	t = 869
c:
	eG = m.G1
	Fn393(m, eG+37965, t, eG+1936)
	a = m.M
	h = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bw == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bx == 0 {
		aI = h
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		aI = h
		goto l
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = e8
	if e8 != 0 {
		aI = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aI = h
	goto l
H:
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bJ = l2
		goto aC
	}
	bH = l2
	bI = c + 72 + l2<<2
	b7 = b6
aD:
	fn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fn == 0 {
		aH = bH
		goto h
	}
	b8 = bH + 1
	b9 = b7 + -1
	if b9 != 0 {
		bH = b8
		bI = bI + 4
		b7 = b9
		goto aD
	}
	bJ = b8
aC:
	if uint32(l2+1) < 3 {
		goto m
	}
	X = bJ
	Y = c + 72 + bJ<<2
aE:
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fo == 0 {
		aH = X
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fp != 0 {
		goto aF
	}
	aH = X + 1
	goto h
al:
	bG = 0
	fl = m.G1
	fm = Fn529(m, l3, b1, c+56, bG, c+72, l2, aJ, fl+37984, bG)
	a = m.M
	if fm < bG {
		goto j
	}
	goto H
A:
	if l2 != 2 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = b4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bF
	goto m
B:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bC
	bD = 0
	fg = m.G1
	fh = Fn529(m, l3, b1, c+56, bD, c+72, l2, aJ, fg+37984, bD)
	a = m.M
	if fh < bD {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto H
am:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bB
	goto B
aF:
	fq = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if fq == 0 {
		goto ao
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if fr == 0 {
		goto ap
	}
	ca = X + 4
	if ca != 2 {
		X = ca
		Y = Y + 16
		goto aE
	}
	goto m
aq:
	fv = m.Env.PyObject_GetAttr(m, b, cb)
	a = m.M
	p = fv
	goto ar
n:
	if V == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if W == 0 {
		h = T
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		h = T
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = T
	goto a
b:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		T = j
		U = k
		V = n
		W = o
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		T = j
		U = k
		V = n
		W = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	T = j
	U = k
	V = n
	W = o
	goto n
o:
	eW = m.G1
	Fn393(m, eW+37965, bv, eW+1936)
	a = m.M
	bZ = 0
	if aE == bZ {
		T = bZ
		U = aD
		V = aF
		W = aG
		goto n
	}
	j = bZ
	k = aD
	l = aE
	n = aF
	o = aG
	goto b
I:
	eU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eU {
		aD = bp
		aE = bq
		bv = br
		aF = bs
		aG = bu
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eV
	if eV != 0 {
		aD = bp
		aE = bq
		bv = br
		aF = bs
		aG = bu
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aD = bp
	aE = bq
	bv = br
	aF = bs
	aG = bu
	goto o
p:
	if aB == 0 {
		aD = ax
		aE = ay
		bv = az
		aF = aA
		aG = aC
		goto o
	}
	bp = ax
	bq = ay
	br = az
	bs = aA
	bt = aB
	bu = aC
	goto I
J:
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		ax = bi
		ay = bj
		az = bl
		aA = bm
		aB = bn
		aC = bo
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		ax = bi
		ay = bj
		az = bl
		aA = bm
		aB = bn
		aC = bo
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ax = bi
	ay = bj
	az = bl
	aA = bm
	aB = bn
	aC = bo
	goto p
q:
	if as == 0 {
		ax = aq
		ay = ar
		az = at
		aA = au
		aB = av
		aC = aw
		goto p
	}
	bi = aq
	bj = ar
	bk = as
	bl = at
	bm = au
	bn = av
	bo = aw
	goto J
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		aq = w
		ar = x
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		aq = w
		ar = x
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aq = w
	ar = x
	as = y
	at = z
	au = A
	av = B
	aw = C
	goto q
y:
	eO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	if ba == 0 {
		aq = bb
		ar = bc
		as = bd
		at = be
		au = bf
		av = bg
		aw = bh
		goto q
	}
	v = ba
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
	goto d
r:
	eN = 0
	ba = a3
	ap = a4
	bb = a5
	bc = a6
	bd = eN
	be = a7
	bf = a8
	bg = eN
	bh = a9
	goto y
L:
	bY = 0
	a3 = bY
	a4 = eJ
	a5 = bY
	a6 = eK
	a7 = eL
	a8 = eM
	a9 = bY
	goto r
s:
	eJ = a0
	eK = a1
	eL = a2
	eM = 0
	goto L
M:
	a0 = eH
	a1 = eI
	a2 = 868
	goto s
as:
	ce = 0
	cf = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cf < ce {
		eH = p
		eI = ce
		goto M
	}
	cg = cf
	goto at
e:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eC {
		goto N
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eD
	if eD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	if H == 0 {
		h = u
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eE {
		h = u
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eF
	if eF != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = u
	goto a
z:
	eB = m.G1
	Fn393(m, eB+37965, bX, eB+1936)
	a = m.M
	u = 0
	goto e
az:
	fV = m.G31
	if b == fV {
		goto O
	}
	fW = m.G30
	if b == fW {
		goto O
	}
	fX = m.G5
	if b != fX {
		goto aK
	}
O:
	fY = m.G31
	cE = base.B2i32(b == fY)
aL:
	fZ = m.G5
	f0 = m.G30
	f1 = m.G31
	cF = base.B2i32(d == f1) | (base.B2i32(d == f0) | base.B2i32(d == fZ))
	if cE != 0 {
		goto aM
	}
	if cF == 0 {
		goto aN
	}
	f2 = m.G31
	er = base.B2i32(d == f2)
aO:
	if er != 0 {
		goto aP
	}
	hu = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[4])))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		h = bW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[4])))
	h = hw
	goto a
av:
	fD = m.Env.PyObject_GetAttr(m, d, cj)
	a = m.M
	q = fD
	goto aw
ax:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cm < cl {
		eH = q
		eI = cl
		goto M
	}
	cn = cm
	goto ay
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
aQ:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cv
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	H = m.Env.PyObject_VectorcallMethod(m, fL, c+56, int32(-2147483647), cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto P
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if H == 0 {
		bX = 870
		goto z
	}
	cy = Fn397(m, Z, H)
	a = m.M
	if !(0 <= cy) {
		bX = 871
		goto z
	}
	if cy == 0 {
		goto aR
	}
	fM = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cz {
		u = bK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cz + 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[4])))
	u = fO
	goto e
aR:
	cA = Fn578(m, Z, H)
	a = m.M
	if !(0 <= cA) {
		bX = 873
		goto z
	}
	if cA == 0 {
		goto aS
	}
	fP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[5])))
	cB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cB {
		u = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cB + 1
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[5])))
	u = fR
	goto e
aS:
	fS = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[6])))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		u = bM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[6])))
	u = fU
	goto e
aK:
	cD = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cD {
		cE = cD
		goto aL
	}
	t = 879
	goto c
aT:
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ez {
		h = aZ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eA
	if eA != 0 {
		h = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	h = aZ
	goto a
Q:
	am = 0
	v = ex
	w = am
	x = am
	y = am
	z = ey
	A = am
	B = am
	C = am
	goto d
aM:
	if cF == 0 {
		goto aU
	}
	f3 = m.G31
	cI = base.B2i32(d == f3)
aV:
	f4 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[7])))
	if cI != 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cJ == 0 {
		goto aX
	}
	f6 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	I = f6
aY:
	if I != 0 {
		goto aZ
	}
	t = 885
	goto c
aN:
	cG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cG {
		er = cG
		goto aO
	}
	t = 880
	goto c
aU:
	cH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cH {
		cI = cH
		goto aV
	}
	t = 884
	goto c
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cM == 0 {
		goto a0
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	D = gc
a1:
	if D != 0 {
		goto a2
	}
	t = 888
	goto c
aX:
	f7 = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	I = f7
	goto aY
aZ:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[5])))
	ga = m.G5
	aM = m.Env.PyNumber_Power(m, f9, I, ga)
	a = m.M
	if aM == 0 {
		a0 = I
		a1 = 0
		a2 = 885
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		h = aM
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		h = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = aM
	goto a
a0:
	gd = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	D = gd
	goto a1
a2:
	ge = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[7])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cO == 0 {
		goto a3
	}
	gg = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, b, cN)
	a = m.M
	J = gg
a4:
	if J != 0 {
		goto a5
	}
	ex = D
	ey = 888
	goto Q
a3:
	gh = m.Env.PyObject_GetAttr(m, b, cN)
	a = m.M
	J = gh
	goto a4
a5:
	cP = 0
	cQ = Fn578(m, D, J)
	a = m.M
	if cP <= cQ {
		goto a6
	}
	do = D
	dp = J
	dq = cP
	dr = 888
	ds = 0
a7:
	dt = do
	du = dp
	dv = 0
	dw = dq
	dx = dr
	dy = ds
a8:
	a3 = dt
	a4 = du
	a5 = dv
	a6 = dw
	a7 = dx
	a8 = dy
	a9 = 0
	goto r
f:
	eq = m.G1
	Fn393(m, eq+37965, ai, eq+1936)
	a = m.M
	j = 0
	k = aj
	l = e
	n = f
	o = ak
	goto b
g:
	ai = ag
	aj = ah
	ak = 0
	goto f
t:
	bV = 0
	v = aW
	w = bV
	x = e
	y = bV
	z = aX
	A = f
	B = aY
	C = bV
	goto d
a9:
	aR = 0
	eg = Fn564(m, e, f)
	a = m.M
	if aR <= eg {
		goto ba
	}
	ag = 904
	ah = aR
	goto g
bb:
	dz = 0
	aa = Fn399(m, F, L, dz)
	a = m.M
	if aa != 0 {
		goto bc
	}
	dA = 0
	ba = r
	ap = F
	bb = dz
	bc = e
	bd = L
	be = dn
	bf = f
	bg = dA
	bh = dA
	goto y
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if cQ == 0 {
		goto bd
	}
	gi = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[5])))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		h = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[5])))
	h = gk
	goto a
bd:
	gl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[7])))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cX == 0 {
		goto be
	}
	gn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, b, cW)
	a = m.M
	E = gn
bf:
	if E != 0 {
		goto bg
	}
	t = 890
	goto c
be:
	gp = m.Env.PyObject_GetAttr(m, b, cW)
	a = m.M
	E = gp
	goto bf
bg:
	gq = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[7])))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cZ == 0 {
		goto bh
	}
	gs = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	K = gs
bi:
	c0 = 890
	if K != 0 {
		goto bj
	}
	a0 = E
	a1 = 0
	a2 = c0
	goto s
bh:
	gt = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	K = gt
	goto bi
bj:
	c1 = 0
	c2 = Fn578(m, E, K)
	a = m.M
	if !(c1 <= c2) {
		c3 = 0
		dt = K
		du = E
		dv = c1
		dw = c3
		dx = c0
		dy = c3
		goto a8
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if c2 == 0 {
		goto bk
	}
	gu = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[6])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c8 {
		h = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c8 + 1
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[6])))
	h = gw
	goto a
bk:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
bl:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = da
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	e = m.Env.PyObject_VectorcallMethod(m, gy, c+56, int32(-2147483647), da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	if e == 0 {
		t = 893
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bm:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bP
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, gA, c+56, int32(-2147483647), bP)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto W
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if f == 0 {
		ag = 894
		ah = bP
		goto g
	}
	bQ = 0
	dg = Fn397(m, e, f)
	a = m.M
	if !(bQ <= dg) {
		ag = 895
		ah = bQ
		goto g
	}
	if dg == 0 {
		goto a9
	}
	gB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[9])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if di == 0 {
		goto bn
	}
	gD = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	r = gD
bo:
	if r != 0 {
		goto bp
	}
	ag = 896
	ah = bQ
	goto g
bn:
	gE = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	r = gE
	goto bo
bp:
	gF = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dk == 0 {
		goto bq
	}
	gH = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, b, dj)
	a = m.M
	F = gH
br:
	if F != 0 {
		goto bs
	}
	aW = r
	aX = 896
	aY = 0
	goto t
bq:
	gI = m.Env.PyObject_GetAttr(m, b, dj)
	a = m.M
	F = gI
	goto br
bs:
	gJ = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[10])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dm == 0 {
		goto bt
	}
	gL = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, d, dl)
	a = m.M
	L = gL
bu:
	dn = 896
	if L != 0 {
		goto bb
	}
	do = r
	dp = F
	dq = e
	dr = dn
	ds = f
	goto a7
bt:
	gM = m.Env.PyObject_GetAttr(m, d, dl)
	a = m.M
	L = gM
	goto bu
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	dF = 896
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[11])))
	ab = m.Env.PyNumber_Multiply(m, gO, aa)
	a = m.M
	if ab == 0 {
		aW = r
		aX = dF
		aY = aa
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Z:
	dI = 0
	g = Fn595(m, r, ab, dI)
	a = m.M
	if g == 0 {
		dJ = 0
		v = r
		w = dJ
		x = e
		y = ab
		z = dF
		A = f
		B = dJ
		C = dI
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dK {
		goto aa
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dL
	if dL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto ab
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN
	if dN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	gP = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[9])))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dP == 0 {
		goto bv
	}
	gR = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, d, dO)
	a = m.M
	s = gR
bw:
	if s != 0 {
		goto bx
	}
	ai = 897
	aj = g
	ak = 0
	goto f
bv:
	gS = m.Env.PyObject_GetAttr(m, d, dO)
	a = m.M
	s = gS
	goto bw
bx:
	gT = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[10])))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dR == 0 {
		goto by
	}
	gV = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	G = gV
bz:
	if G != 0 {
		goto bA
	}
	bp = g
	bq = e
	br = 897
	bs = f
	bt = s
	bu = 0
	goto I
by:
	gW = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	G = gW
	goto bz
bA:
	gX = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[10])))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dT == 0 {
		goto bB
	}
	gZ = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, b, dS)
	a = m.M
	N = gZ
bC:
	if N != 0 {
		goto bD
	}
	bi = g
	bj = e
	bk = G
	bl = 897
	bm = f
	bn = s
	bo = 0
	goto J
bB:
	g0 = m.Env.PyObject_GetAttr(m, b, dS)
	a = m.M
	N = g0
	goto bC
bD:
	dU = 0
	ac = Fn399(m, G, N, dU)
	a = m.M
	if ac == 0 {
		v = N
		w = g
		x = e
		y = G
		z = 897
		A = f
		B = s
		C = dU
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto ac
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[11])))
	ad = m.Env.PyNumber_Multiply(m, g2, ac)
	a = m.M
	if ad == 0 {
		bR = 0
		ba = bR
		ap = ac
		bb = g
		bc = e
		bd = bR
		be = 897
		bf = f
		bg = s
		bh = bR
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	d1 = 0
	i = Fn595(m, s, ad, d1)
	a = m.M
	if i == 0 {
		v = ad
		w = g
		x = e
		y = d1
		z = 897
		A = f
		B = s
		C = 0
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto af
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	d6 = Fn397(m, g, i)
	a = m.M
	if !(0 <= d6) {
		ai = 898
		aj = g
		ak = i
		goto f
	}
	if d6 == 0 {
		goto bE
	}
	g3 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[4])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d7 {
		j = bS
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d7 + 1
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[4])))
	j = g5
	k = g
	l = e
	n = f
	o = i
	goto b
bE:
	d8 = Fn578(m, g, i)
	a = m.M
	if !(0 <= d8) {
		ai = 900
		aj = g
		ak = i
		goto f
	}
	g6 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[7])))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if d8 == 0 {
		goto bF
	}
	if aO == 0 {
		goto bG
	}
	g8 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	O = g8
bH:
	if O != 0 {
		goto bI
	}
	ai = 901
	aj = g
	ak = i
	goto f
bF:
	if aO == 0 {
		goto bJ
	}
	hd = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	P = hd
bK:
	if P != 0 {
		goto bL
	}
	ai = 903
	aj = g
	ak = i
	goto f
bG:
	g9 = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	O = g9
	goto bH
bI:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[5])))
	hc = m.G5
	ae = m.Env.PyNumber_Power(m, hb, O, hc)
	a = m.M
	if ae == 0 {
		a3 = 0
		a4 = O
		a5 = g
		a6 = e
		a7 = 901
		a8 = f
		a9 = i
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	aP = m.Env.PyNumber_Negative(m, ae)
	a = m.M
	if aP == 0 {
		eb = 0
		v = ae
		w = g
		x = e
		y = eb
		z = 901
		A = f
		B = eb
		C = i
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ec {
		j = aP
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ed
	if ed != 0 {
		j = aP
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	j = aP
	k = g
	l = e
	n = f
	o = i
	goto b
bJ:
	he = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	P = he
	goto bK
bL:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[5])))
	hh = m.G5
	aQ = m.Env.PyNumber_Power(m, hg, P, hh)
	a = m.M
	if aQ == 0 {
		a3 = 0
		a4 = P
		a5 = g
		a6 = e
		a7 = 903
		a8 = f
		a9 = i
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		j = aQ
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		j = aQ
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = aQ
	k = g
	l = e
	n = f
	o = i
	goto b
ba:
	hi = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[7])))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if eg == 0 {
		goto bM
	}
	if aT == 0 {
		goto bN
	}
	hk = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	Q = hk
bO:
	if Q != 0 {
		goto bP
	}
	ag = 905
	ah = aR
	goto g
i:
	j = an
	k = ao
	l = e
	n = f
	o = 0
	goto b
ai:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	an = en
	ao = ep
	goto i
bM:
	if aT == 0 {
		goto bQ
	}
	hp = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	R = hp
bR:
	if R != 0 {
		goto bS
	}
	ag = 907
	ah = aR
	goto g
bN:
	hl = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	Q = hl
	goto bO
bP:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[5])))
	ho = m.G5
	aU = m.Env.PyNumber_Power(m, hn, Q, ho)
	a = m.M
	if aU == 0 {
		aW = Q
		aX = 905
		aY = 0
		goto t
	}
	bT = 0
	eh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eh {
		an = aU
		ao = bT
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ei
	if ei == 0 {
		en = aU
		eo = Q
		ep = bT
		goto ai
	}
	an = aU
	ao = bT
	goto i
bQ:
	hq = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	R = hq
	goto bR
bS:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[5])))
	ht = m.G5
	af = m.Env.PyNumber_Power(m, hs, R, ht)
	a = m.M
	if af == 0 {
		eJ = R
		eK = e
		eL = 907
		eM = f
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	aV = m.Env.PyNumber_Negative(m, af)
	a = m.M
	if aV == 0 {
		aW = af
		aX = 907
		aY = 0
		goto t
	}
	bU = 0
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		an = aV
		ao = bU
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		an = aV
		ao = bU
		goto i
	}
	en = aV
	eo = af
	ep = bU
	goto ai
aP:
	hx = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if eu == 0 {
		goto bT
	}
	hz = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, d, et)
	a = m.M
	S = hz
bU:
	if S != 0 {
		goto bV
	}
	t = 883
	goto c
bT:
	hA = m.Env.PyObject_GetAttr(m, d, et)
	a = m.M
	S = hA
	goto bU
bV:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[5])))
	hD = m.G5
	al = m.Env.PyNumber_Power(m, hC, S, hD)
	a = m.M
	if al == 0 {
		a0 = S
		a1 = 0
		a2 = 883
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ev {
		goto ak
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ew
	if ew != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	aZ = m.Env.PyNumber_Negative(m, al)
	a = m.M
	if aZ != 0 {
		goto aT
	}
	ex = al
	ey = 883
	goto Q
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, fK, c, fL, bm, bn, bW, bo, fM, fN, C, aH, fO, fP, fQ, aI int32
	var bX, d, fR, bY, fS, bZ, fT, aJ, fU, fV, fW, b0, b1, fX, n, fY int32
	var fZ, f0, f1, b2, b3, b4, b5, b6, b7, b8, f2, f3, u, b9, ca, f4 int32
	var f5, f6, f7, cb, cc, f8, f9, ga, gb, cd, ce, gc, bp, cf, gd, ge int32
	var gf, cg, gg, ch, gh, gi, k, gj, gk, ci, cj, ck, gl, bq, aK, cl int32
	var l, gm, cm, gn, cn, gp, gq, D, co, gr, gs, cp, cq, cr, gt, aL int32
	var gu, aM, gv, gw, E, gx, gy, gz, T, cs, ct, aN, cu, cv, gA, W int32
	var cw, cx, cy, cz, F, gB, gC, G, aO, cA, cB, cC, br, gD, gE, cD int32
	var cE, b, e, gF, gG, gH, cF, bs, cG, cH, cI, gI, gJ, gK, gL, gM int32
	var gN, cJ, cK, cL, cM, gO, X, o, gP, cN, cO, gQ, gR, gS, cP, gT int32
	var cQ, aP, cR, cS, gU, gV, gW, cT, bt, cU, cV, cW, cX, gX, gY, gZ int32
	var g0, g1, g2, g3, cY, g4, cZ, g5, g6, H, f, c0, c1, c2, aQ, bu int32
	var h, g7, c3, g8, c4, g9, c5, c6, c7, ha, c8, c9, hb, hc, da, hd int32
	var db, dc, he, dd, de, hf, df, hg, dg, hh, dh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, I, ht, di, bv, dj, dk, hu, bw, bx, Y int32
	var dl, dm, v, aR, hv, hw, j, dn, by, do, dp, dq, dr, hx, hy, ds int32
	var bz, hz, dt, du, hA, hB, hC, hD, hE, hF, hG, hH, dv, dw, hI, i int32
	var dx, dy, dz, dA, dB, dC, hJ, dD, dE, bA, aS, dF, g, dG, dH, Z int32
	var hK, hL, hM, hN, dI, dJ, bB, dK, dL, dM, dN, dO, J, U, hO, hP int32
	var hQ, V, aT, dP, dQ, dR, dS, aa, hR, bC, dT, dU, aU, dV, hS, hT int32
	var dW, bD, hU, dX, dY, hV, hW, hX, hY, hZ, h0, h1, h2, dZ, d0, h3 int32
	var x, d1, d2, d3, h4, h5, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, p, y, q, z, A, h6, eg, h7, eh, h8, h9, r, ia, ib int32
	var ic, id, ei, ej, ek, el, em, aV, en, eo, B, aW, ep, eq, ab, ac int32
	var ad, ae, af, ag, er, es, et, aX, aY, aZ, a0, eu, ev, ew, ex, ey int32
	var ah, bE, bF, ez, ai, aj, ak, al, am, eA, eB, eC, eD, eE, ie, ig int32
	var eF, ih, ii, an, eG, eH, eI, eJ, eK, ij, ik, eL, il, im, ao, eM int32
	var eN, eO, eP, eQ, eR, s, eS, bG, bH, bI, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, a1, a2, a3, a4, a5, a6, a7, a8, e5, a9 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, ap, aq, ar, as, at, au, av, aw, ax, ff, fg, ba, K, bb int32
	var bc, bd, L, be, bf, fh, fi, fj, fk, bg, bS, bh, bi, bj, bk, fl int32
	var bT, ay, az, aA, aB, aC, aD, aE, fm, fn, N, O, P, Q, R, S int32
	var fo, fp, fq, fr, fs, ft, fu, fv, w, t, bl, fw, fx, fy, aF, aG int32
	var in, io, ip, fz, fA, fB, fC, iq, ir, fD, bU, fE, fF, is, it, fG int64
	var fH, iu, iv, fI, fJ int64
	var iw, ix, iy float64
	_, _, _ = fQ, fW, hq
	bV = 0
	fK = m.G0
	c = fK - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bV
	fL = m.G1
	in = *(*int64)(unsafe.Add(a, uint32(fL)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = in
	if l3 == bV {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto b
	}
	if bm == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + 39344
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ + 98896
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aJ+98279, c+16)
	a = m.M
b:
	fy = m.G1
	Fn393(m, fy+39325, 1021, fy+1936)
	a = m.M
	aF = 0
	aG = c
h:
	m.G0 = aG + 80
	return aF
L:
	if n != 0 {
		goto aC
	}
	s = 1035
a:
	eS = m.G1
	Fn393(m, eS+39325, s, eS+1936)
	a = m.M
	w = 0
	t = c
c:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if bl == 0 {
		aF = w
		aG = t
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fw {
		aF = w
		aG = t
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fx
	if fx != 0 {
		aF = w
		aG = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aF = w
	aG = t
	goto h
aD:
	fX = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	n = fX
	goto L
aE:
	if C == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b1
	if b1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
s:
	fR = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[2])))
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if bZ == 0 {
		goto aD
	}
	fT = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	n = fT
	goto L
J:
	if l2 != 1 {
		goto aB
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	d = aI
	goto s
K:
	bo = 0
	fM = m.G1
	fN = Fn529(m, l3, l1+l2<<2, c+72, bo, c+68, l2, bm, fM+39344, bo)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fN < bo {
		goto aE
	}
	if l2 != 0 {
		d = C
		goto s
	}
	if C != 0 {
		d = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH + 39344
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH + 98896
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aH+98279, c+48)
	a = m.M
	goto b
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bn
	goto K
i:
	if Q == 0 {
		goto t
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fo {
		goto t
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fp
	if fp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if P == 0 {
		goto u
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto u
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if S == 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fs {
		goto v
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ft
	if ft != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if R == 0 {
		w = N
		t = O
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fu {
		w = N
		t = O
		goto c
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	if fv != 0 {
		w = N
		t = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	w = N
	t = O
	goto c
w:
	fm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fm {
		N = ay
		O = az
		P = aA
		Q = aC
		R = aD
		S = aE
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fn
	if fn != 0 {
		N = ay
		O = az
		P = aA
		Q = aC
		R = aD
		S = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	N = ay
	O = az
	P = aA
	Q = aC
	R = aD
	S = aE
	goto i
x:
	fl = m.G1
	Fn393(m, fl+39325, bS, fl+1936)
	a = m.M
	bT = 0
	if bh == bT {
		N = bT
		O = c
		P = bg
		Q = bi
		R = bj
		S = bk
		goto i
	}
	ay = bT
	az = c
	aA = bg
	aB = bh
	aC = bi
	aD = bj
	aE = bk
	goto w
j:
	if K == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	bg = ba
	bS = bb
	bh = bc
	bi = bd
	bj = be
	bk = bf
	goto x
A:
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ff {
		ba = aq
		K = ar
		bb = as
		bc = at
		bd = au
		L = av
		be = aw
		bf = ax
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fg
	if fg != 0 {
		ba = aq
		K = ar
		bb = as
		bc = at
		bd = au
		L = av
		be = aw
		bf = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ba = aq
	K = ar
	bb = as
	bc = at
	bd = au
	L = av
	be = aw
	bf = ax
	goto j
M:
	if bJ == 0 {
		ba = bK
		K = bL
		bb = bM
		bc = bN
		bd = bO
		L = bP
		be = bQ
		bf = bR
		goto j
	}
	ap = bJ
	aq = bK
	ar = bL
	as = bM
	at = bN
	au = bO
	av = bP
	aw = bQ
	ax = bR
	goto A
N:
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	bJ = e5
	bK = e7
	bL = e8
	bM = e9
	bN = e6
	bO = 0
	bP = fa
	bQ = fb
	bR = fc
	goto M
k:
	e5 = 0
	a9 = a1
	e6 = a2
	e7 = a3
	e8 = a4
	e9 = a5
	fa = a6
	fb = a7
	fc = a8
	goto N
P:
	e4 = 0
	a1 = eY
	a2 = eZ
	a3 = e0
	a4 = e4
	a5 = e1
	a6 = e4
	a7 = e2
	a8 = e3
	goto k
Q:
	eX = 0
	eY = eT
	eZ = eU
	e0 = eV
	e1 = eW
	e2 = eX
	e3 = eX
	goto P
B:
	eT = bG
	eU = bH
	eV = 0
	eW = bI
	goto Q
aC:
	fY = m.G31
	if n == fY {
		goto R
	}
	fZ = m.G30
	if n == fZ {
		goto R
	}
	f0 = m.G5
	if n != f0 {
		goto aH
	}
R:
	f1 = m.G31
	b4 = base.B2i32(n == f1)
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if b4 == 0 {
		goto aJ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
aK:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b8
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	u = m.Env.PyObject_VectorcallMethod(m, f3, c+72, int32(-2147483647), b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if u != 0 {
		goto aL
	}
	s = 1036
	goto a
aH:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aI
	}
	bG = n
	bH = b2
	bI = 1035
	goto B
U:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if eB == 0 {
		goto aM
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eE
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ig
	eF = 1037
	ih = m.G25
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	an = Fn404(m, ii, c+76, -2147483647)
	a = m.M
	if an == eE {
		s = eF
		goto a
	}
	eG = 0
	Fn406(m, an, eG, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eH {
		s = eF
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eI
	eJ = 1037
	if eI != 0 {
		s = eJ
		goto a
	}
	eQ = an
	eR = eJ
aN:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	s = eR
	goto a
aJ:
	f8 = m.G31
	if d == f8 {
		goto W
	}
	f9 = m.G30
	if d == f9 {
		goto W
	}
	ga = m.G5
	if d != ga {
		goto aO
	}
W:
	gb = m.G31
	ce = base.B2i32(d == gb)
aP:
	if ce != 0 {
		goto aQ
	}
	gc = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[15])))
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		w = bp
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
	w = ge
	t = c
	goto c
aL:
	f4 = m.G31
	if u == f4 {
		goto X
	}
	f5 = m.G30
	if u == f5 {
		goto X
	}
	f6 = m.G5
	if u != f6 {
		goto aR
	}
X:
	f7 = m.G31
	eB = base.B2i32(u == f7)
	goto U
aR:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cb <= cc {
		eB = cc
		goto U
	}
	bG = u
	bH = cb
	bI = 1036
	goto B
aO:
	cd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cd {
		ce = cd
		goto aP
	}
	s = 1041
	goto a
aQ:
	gf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[9])))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if ch == 0 {
		goto aS
	}
	gh = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	k = gh
aT:
	if k != 0 {
		goto aU
	}
	s = 1046
	goto a
aS:
	gi = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	k = gi
	goto aT
aU:
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gk = m.G36
	if gj != gk {
		goto aV
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if ci <= 1073741823 {
		goto aW
	}
	l = k
C:
	gm = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[10])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cn == 0 {
		goto aX
	}
	gp = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	D = gp
aY:
	if D != 0 {
		goto aZ
	}
	bE = 1047
	bF = 0
Y:
	ez = 0
	ai = ez
	aj = l
	ak = bE
	al = bF
	am = ez
l:
	eA = m.G1
	Fn393(m, eA+39325, ak, eA+1936)
	a = m.M
	ay = 0
	az = c
	aA = ai
	aB = aj
	aC = 0
	aD = al
	aE = am
	goto w
Z:
	if 1073741823 < bq {
		l = aK
		goto C
	}
	cl = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		l = aK
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = aK
	goto C
aV:
	ck = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ck != 0 {
		goto a0
	}
	bG = k
	bH = 0
	bI = 1046
	goto B
aW:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	bq = cj
	aK = k
	goto Z
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = gl
	aK = ck
	goto Z
aX:
	gq = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	D = gq
	goto aY
aZ:
	co = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[4])))
	cp = Fn600(m, D, gs)
	a = m.M
	if co <= cp {
		goto a1
	}
	ew = D
	ex = co
	ey = 1047
a2:
	ah = 0
	ap = ew
	aq = ah
	ar = ex
	as = ey
	at = l
	au = ah
	av = ah
	aw = ah
	ax = ah
	goto A
a1:
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto aa
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	gt = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[10])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cp == 0 {
		goto a3
	}
	if aM == 0 {
		goto a4
	}
	gv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	E = gv
a5:
	if E != 0 {
		goto a6
	}
	bE = 1049
	bF = 0
	goto Y
ab:
	eT = eu
	eU = l
	eV = 0
	eW = ev
	goto Q
m:
	ai = e
	aj = aY
	ak = aZ
	al = a0
	am = 0
	goto l
ac:
	aX = 0
	ap = er
	aq = e
	ar = es
	as = et
	at = b
	au = aX
	av = aX
	aw = aX
	ax = aX
	goto A
d:
	bg = ac
	bS = ad
	bh = ab
	bi = ae
	bj = af
	bk = ag
	goto x
n:
	h6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[7])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if eh == 0 {
		goto a7
	}
	h8 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, d, eg)
	a = m.M
	r = h8
a8:
	if r != 0 {
		goto a9
	}
	ab = p
	ac = y
	ad = 1067
	ae = q
	af = z
	ag = A
	goto d
ad:
	p = ec
	y = ed
	q = ee
	z = ef
	A = eb
	goto n
ae:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	eb = d5
	ec = d6
	ed = d7
	ee = d9
	ef = ea
	goto ad
a3:
	if aM == 0 {
		goto ba
	}
	gB = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	G = gB
bb:
	if G != 0 {
		goto bc
	}
	bE = 1052
	bF = 0
	goto Y
a4:
	gw = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	E = gw
	goto a5
a6:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16])))
	gz = m.G5
	T = m.Env.PyNumber_Power(m, gy, E, gz)
	a = m.M
	if T == 0 {
		ew = E
		ex = 0
		ey = 1049
		goto a2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	aN = Fn625(m, l, T)
	a = m.M
	if aN == 0 {
		eu = T
		ev = 1049
		goto ab
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	gA = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cw + 1
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cx <= 1073741823) {
		cy = 0
		p = aN
		y = cy
		q = W
		z = 0
		A = cy
		goto n
	}
	cz = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	F = 0
	if cz == F {
		d5 = F
		d6 = aN
		d7 = F
		d8 = l
		d9 = W
		ea = F
		goto ae
	}
	p = aN
	y = F
	q = W
	z = F
	A = F
	goto n
ba:
	gC = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	G = gC
	goto bb
bc:
	aO = m.Env.PyNumber_Negative(m, G)
	a = m.M
	if aO == 0 {
		eu = G
		ev = 1052
		goto ab
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cC = 0
	br = 1053
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[4])))
	cD = Fn407(m, aO, gE)
	a = m.M
	if !(cC <= cD) {
		ai = aO
		aj = l
		ak = br
		al = cC
		am = 0
		goto l
	}
	cE = cD
	b = l
	e = aO
be:
	if cE == 0 {
		goto ai
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = m.G36
	gH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[17])))
	if gF != gG {
		goto bf
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs&1 == 0 {
		goto bg
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		o = b
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
	o = b
aj:
	gP = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[4])))
	if o != cN {
		goto bh
	}
	aP = 1
D:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if aP == 0 {
		goto ai
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gV = m.G36
	gW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[17])))
	if gU != gV {
		goto bi
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt&1 == 0 {
		goto bj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cU {
		aU = b
		goto bk
	}
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	bC = cV
	dT = b
bl:
	if 1073741823 < bC {
		goto al
	}
	dU = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	if dU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
al:
	aU = dT
bk:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hS = m.G36
	hT = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[6])))
	if dV != hS {
		goto bm
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&1 == 0 {
		goto bn
	}
	hU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hU
e:
	if x != 0 {
		goto bo
	}
	aY = aU
	aZ = 1055
	a0 = 0
	goto m
bp:
	ai = x
	aj = aU
	ak = br
	al = d3
	am = 0
	goto l
o:
	if aa != 0 {
		goto bq
	}
	aY = b
	aZ = 1054
	a0 = 0
	goto m
am:
	eY = f
	eZ = b
	e0 = e
	e1 = aQ
	e2 = dS
	e3 = f
	goto P
p:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = v
	j = m.Env.PyObject_VectorcallMethod(m, hw, c+72, int32(-2147483647), aR)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto E
	}
	by = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		dp = by
		goto br
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto E
	}
	dp = do
br:
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if j == 0 {
		dS = aR
		goto am
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G36
	hy = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[6])))
	if dr != hx {
		goto bs
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz&1 == 0 {
		goto bt
	}
	hz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = hz
f:
	if i != 0 {
		goto bu
	}
	dx = 0
	e5 = j
	a9 = f
	e6 = b
	e7 = e
	e8 = dx
	e9 = aQ
	fa = dx
	fb = aR
	fc = f
	goto N
an:
	if 1073741823 < bx {
		goto ao
	}
	dl = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		v = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dm + 1
	v = Y
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	bx = bw
	Y = h
	goto an
bv:
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cW != 0 {
		goto bw
	}
	bv = di
bx:
	dj = 5
	dk = base.I32_div_s(bv, dj)
	hu = m.Env.PyLong_FromLong(m, dk-base.B2i32(bv < dk*dj))
	a = m.M
	aa = hu
	goto o
ai:
	g3 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[10])))
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if cZ == 0 {
		goto by
	}
	g5 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	H = g5
bz:
	if H != 0 {
		goto bA
	}
	aY = b
	aZ = 1059
	a0 = 0
	goto m
q:
	if X != 0 {
		o = X
		goto aj
	}
	aY = b
	aZ = br
	a0 = 0
	goto m
bB:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH != 0 {
		goto bC
	}
	cK = cJ
bD:
	cL = 5
	cM = base.I32_rem_s(cK, cL)
	gO = m.Env.PyLong_FromLong(m, cM>>31&cL+cM)
	a = m.M
	X = gO
	goto q
bf:
	gN = m.Env.PyNumber_Remainder(m, b, cF)
	a = m.M
	X = gN
	goto q
bg:
	cH = bs & 2
	cI = int32(uint32(bs) >> 3)
	if cI == 1 {
		goto bB
	}
	if cI != 2 {
		goto bE
	}
	io = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fz = io<<30 | ip
	if cH != 0 {
		goto bF
	}
	fA = fz
bG:
	fB = 5
	fC = base.I64_rem_s(fA, fB)
	gI = m.Env.PyLong_FromLongLong(m, fC>>63&fB+fC)
	a = m.M
	X = gI
	goto q
bE:
	gJ = m.G36
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+48))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	gM = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	X = gM
	goto q
bF:
	fA = 0 - fz
	goto bG
bC:
	cK = 0 - cJ
	goto bD
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gQ = m.G36
	if cO == gQ {
		gR = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aP = gR & 1
		goto D
	}
	gS = m.G35
	if cO == gS {
		iw = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aP = base.F64_eq(iw, float64(0))
		goto D
	}
	cP = 0
	gT = m.Env.PyObject_RichCompare(m, o, cN, int32(2))
	a = m.M
	cQ = Fn428(m, gT)
	a = m.M
	if cP <= cQ {
		aP = cQ
		goto D
	}
	er = o
	es = cP
	et = 1053
	goto ac
bi:
	g2 = m.Env.PyNumber_InPlaceFloorDivide(m, b, cT)
	a = m.M
	aa = g2
	goto o
bj:
	cW = bt & 2
	cX = int32(uint32(bt) >> 3)
	if cX == 1 {
		goto bv
	}
	if cX != 2 {
		goto bH
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fD = iq<<30 | ir
	if cW != 0 {
		goto bI
	}
	bU = fD
bJ:
	fE = 5
	fF = base.I64_div_s(bU, fE)
	gX = m.Env.PyLong_FromLongLong(m, fF-base.I64_extend_i32_u(base.B2i32(bU < fF*fE)))
	a = m.M
	aa = gX
	goto o
bH:
	gY = m.G36
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+116))
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	aa = g1
	goto o
bI:
	bU = 0 - fD
	goto bJ
by:
	g6 = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	H = g6
	goto bz
bA:
	f = m.Env.PyNumber_Negative(m, H)
	a = m.M
	if f == 0 {
		er = H
		es = 0
		et = 1059
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c2 + 1
bK:
	aQ = 1060
	bu = 0
	h = m.Env.PyNumber_Negative(m, b)
	a = m.M
	if h == bu {
		dS = bu
		goto am
	}
	g7 = m.G5
	if b == g7 {
		goto bL
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G36
	if c3 != g8 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(c4) {
		goto bM
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c5 = g9 * (1 - c4&3)
	if c5 != 0 {
		goto bN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c6 {
		I = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 + 1
	I = b
g:
	if I != 0 {
		goto bO
	}
bP:
	a1 = f
	a2 = b
	a3 = e
	a4 = h
	a5 = aQ
	a6 = 0
	a7 = bu
	a8 = f
	goto k
bO:
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = ht
	Y = I
	goto an
bL:
	hr = m.G5
	hs = m.Env.PyNumber_And(m, hr, h)
	a = m.M
	I = hs
	goto g
F:
	dd = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	if dd == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+52))
	if de == 0 {
		goto r
	}
	hf = m.G41
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	if hf != df {
		I = df
		goto g
	}
	hg = m.G41
	dg = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < dg {
		goto r
	}
	hh = m.G41
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = dh
	if dh != 0 {
		goto r
	}
	hi = m.G41
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 38
	hj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hk
	hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 72
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+98679, c)
	a = m.M
	goto bP
ar:
	hd = m.G36
	db = *(*int32)(unsafe.Add(a, uint32(hd)+48))
	if db == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	if dc == 0 {
		goto F
	}
	he = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	I = he
	goto g
bM:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hc&1 == 0 {
		goto ar
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if da <= 1073741823 {
		goto bQ
	}
	v = h
	goto p
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(c7) {
		goto ar
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = ha * (1 - c7&3)
	if c8 != 0 {
		goto bR
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c9 <= 1073741823 {
		goto bS
	}
	v = h
	goto p
bR:
	hb = m.Env.PyLong_FromSsize_t(m, c8&c5)
	a = m.M
	I = hb
	goto g
bS:
	bw = c9 + 1
	goto ap
bQ:
	bw = da + 1
	goto ap
bw:
	bv = 0 - di
	goto bx
bT:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dt != 0 {
		goto bU
	}
	dw = dv
bV:
	hI = m.Env.PyLong_FromLong(m, dw+-1)
	a = m.M
	i = hI
	goto f
bs:
	hF = m.G35
	if dr != hF {
		goto bW
	}
	ix = *(*float64)(unsafe.Add(a, uint32(j)+8))
	hG = m.Env.PyFloat_FromDouble(m, base.F64_add(ix, float64(-1)))
	a = m.M
	i = hG
	goto f
bt:
	dt = bz & 2
	du = int32(uint32(bz) >> 3)
	if du == 1 {
		goto bT
	}
	if du != 2 {
		goto bX
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	fG = is<<30 | it
	if dt != 0 {
		goto bY
	}
	fH = fG
bZ:
	hA = m.Env.PyLong_FromLongLong(m, fH+-1)
	a = m.M
	i = hA
	goto f
bX:
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+48))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hE = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, j, ds)
	a = m.M
	i = hE
	goto f
bY:
	fH = 0 - fG
	goto bZ
bW:
	hH = m.Env.PyNumber_Subtract(m, j, ds)
	a = m.M
	i = hH
	goto f
bU:
	dw = 0 - dv
	goto bV
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dA = 0
	dB = Fn578(m, f, i)
	a = m.M
	if !(dA <= dB) {
		a1 = f
		a2 = b
		a3 = e
		a4 = 0
		a5 = aQ
		a6 = i
		a7 = dA
		a8 = f
		goto k
	}
	if dB == 0 {
		goto b0
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dC + 1
b1:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = hJ
	aS = f
b2:
	if 1073741823 < bA {
		g = aS
		goto G
	}
	dF = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		g = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aS
G:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	if Z == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	hK = m.G31
	if g == hK {
		goto au
	}
	hL = m.G30
	if g == hL {
		goto au
	}
	hM = m.G5
	if g != hM {
		goto b3
	}
au:
	hN = m.G31
	dJ = base.B2i32(g == hN)
b4:
	if dJ != 0 {
		goto b5
	}
	J = f
	U = b
b6:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[17])))
	hQ = m.G5
	V = m.Env.PyNumber_Power(m, hP, e, hQ)
	a = m.M
	if V != 0 {
		goto b7
	}
	ab = U
	ac = e
	ad = 1065
	ae = 0
	af = g
	ag = J
	goto d
b0:
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dD <= 1073741823) {
		g = i
		goto G
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	bA = dE
	aS = i
	goto b2
b3:
	dI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto b4
	}
	ab = b
	ac = e
	ad = 1061
	ae = 0
	af = g
	ag = f
	goto d
b5:
	bB = m.Env.PyNumber_InPlaceRshift(m, b, g)
	a = m.M
	if bB == 0 {
		ab = b
		ac = e
		ad = 1062
		ae = 0
		af = g
		ag = f
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	dM = Fn399(m, f, g, 1)
	a = m.M
	if dM == 0 {
		ai = e
		aj = bB
		ak = 1063
		al = g
		am = f
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	J = dM
	U = bB
	goto b6
b7:
	aT = m.Env.PyNumber_Lshift(m, V, J)
	a = m.M
	if aT == 0 {
		dP = 0
		a1 = V
		a2 = U
		a3 = e
		a4 = dP
		a5 = 1065
		a6 = dP
		a7 = g
		a8 = J
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		eb = J
		ec = U
		ed = e
		ee = aT
		ef = g
		goto ad
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		p = U
		y = e
		q = aT
		z = g
		A = J
		goto n
	}
	d5 = J
	d6 = U
	d7 = e
	d8 = V
	d9 = aT
	ea = g
	goto ae
bq:
	hR = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = hR
	dT = aa
	goto bl
b8:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dX != 0 {
		goto b9
	}
	d0 = dZ
ca:
	h3 = m.Env.PyLong_FromLong(m, d0+-1)
	a = m.M
	x = h3
	goto e
bm:
	h0 = m.G35
	if dV != h0 {
		goto cb
	}
	iy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h1 = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(-1)))
	a = m.M
	x = h1
	goto e
bn:
	dX = bD & 2
	dY = int32(uint32(bD) >> 3)
	if dY == 1 {
		goto b8
	}
	if dY != 2 {
		goto cc
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fI = iu<<30 | iv
	if dX != 0 {
		goto cd
	}
	fJ = fI
ce:
	hV = m.Env.PyLong_FromLongLong(m, fJ+-1)
	a = m.M
	x = hV
	goto e
cc:
	hW = m.G36
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	hZ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, e, dW)
	a = m.M
	x = hZ
	goto e
cd:
	fJ = 0 - fI
	goto ce
cb:
	h2 = m.Env.PyNumber_InPlaceSubtract(m, e, dW)
	a = m.M
	x = h2
	goto e
b9:
	d0 = 0 - dZ
	goto ca
bo:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	d3 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[4])))
	d4 = Fn407(m, x, h5)
	a = m.M
	if d3 <= d4 {
		cE = d4
		b = aU
		e = x
		goto be
	}
	goto bp
a7:
	h9 = m.Env.PyObject_GetAttr(m, d, eg)
	a = m.M
	r = h9
	goto a8
a9:
	ia = m.G31
	if r == ia {
		goto ay
	}
	ib = m.G30
	if r == ib {
		goto ay
	}
	ic = m.G5
	if r != ic {
		goto cf
	}
ay:
	id = m.G31
	ek = base.B2i32(r == id)
cg:
	el = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	if ek != 0 {
		goto ch
	}
	B = p
I:
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aW != 0 {
		goto ci
	}
	bg = y
	bS = 1069
	bh = B
	bi = q
	bj = z
	bk = A
	goto x
cf:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ei <= ej {
		ek = ej
		goto cg
	}
	bJ = r
	bK = y
	bL = 0
	bM = 1067
	bN = p
	bO = q
	bP = ei
	bQ = z
	bR = A
	goto M
ch:
	aV = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if aV == 0 {
		ab = p
		ac = y
		ad = 1068
		ae = q
		af = z
		ag = A
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < en {
		B = aV
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eo
	if eo != 0 {
		B = aV
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = aV
	goto I
ci:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ep + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = B
	eq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eq {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eq + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = q
	ay = aW
	az = c
	aA = y
	aB = B
	aC = q
	aD = z
	aE = A
	goto w
aM:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eK
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ik
	eL = 1039
	il = m.G44
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	ao = Fn404(m, im, c+76, -2147483647)
	a = m.M
	if ao == eK {
		s = eL
		goto a
	}
	eM = 0
	Fn406(m, ao, eM, eM)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		s = eL
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	eP = 1039
	if eO != 0 {
		s = eP
		goto a
	}
	eQ = ao
	eR = eP
	goto aN
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fM, b, cl, fN, bE, bF, cm, bG, cn, bH, fO, fP, co, fQ, bl, cp int32
	var bI, fR, bm, fS, fT, fU, bn, cq, cr, bo, cs, bJ, bK, ct, fV, bp int32
	var cu, h, cv, aE, fW, bL, fX, aF, cw, ak, fY, cx, cy, cz, fZ, f0 int32
	var f1, bq, cA, cB, cC, cD, f2, f3, f4, cE, x, f5, cF, f6, cG, f7 int32
	var f8, y, L, cH, cI, f9, ga, bM, bN, cJ, cK, cL, cM, cN, aG, al int32
	var cO, bO, g, cP, cQ, cR, cS, cT, gb, gc, cU, cV, br, bP, gd, cW int32
	var cX, cY, cZ, j, bQ, c0, c, d, z, ge, gf, c1, gg, bR, c2, bS int32
	var c3, c4, bT, bU, c5, c6, gh, gi, gj, c7, c8, c9, bV, gk, gl, q int32
	var da, db, gm, gn, gp, dc, dd, de, gq, bW, bs, df, e, f, gr, gs int32
	var dg, gt, gu, bt, dh, di, r, dj, gv, gw, dk, bX, gx, dl, dm, gy int32
	var gz, gA, gB, gC, gD, gE, gF, dn, do, gG, n, dp, bY, gH, dq, dr int32
	var aH, gI, am, ds, dt, du, dv, dw, dx, gJ, dy, dz, gK, gL, bu, dA int32
	var dB, gM, gN, gO, gP, gQ, s, dC, gR, gS, dD, bZ, gT, dE, dF, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, dG, dH, g2, o, dI, b0, g3, dJ, dK int32
	var aI, dL, g4, g5, dM, dN, dO, dP, dQ, dR, dS, g6, b1, g7, aJ, dT int32
	var dU, g8, g9, ha, dV, hb, hc, hd, he, hf, A, hg, dW, hh, dX, hi int32
	var hj, i, dY, dZ, d0, d1, hk, b2, hl, aK, d2, d3, hm, hn, ho, d4 int32
	var B, hp, d5, hq, d6, hr, hs, t, b3, d7, d8, N, ht, d9, hu, hv int32
	var ea, hw, hx, hy, hz, eb, ec, aL, ed, ee, ef, eg, hA, hB, u, eh int32
	var ei, ej, ek, el, em, en, bv, eo, hC, ep, eq, O, hD, hE, er, es int32
	var et, eu, P, ev, hF, aM, hG, hH, hI, hJ, hK, an, ew, ex, ey, ez int32
	var hL, eA, aN, bw, eB, b4, eC, eD, eE, eF, eG, eH, eI, eJ, eK, k int32
	var bx, eL, eM, b5, p, eN, eO, eP, eQ, eR, eS, ao, eT, hM, eU, eV int32
	var eW, eX, eY, eZ, hN, hO, hP, hQ, l, e0, e1, hR, hS, e2, by, e3 int32
	var hT, e4, hU, hV, hW, e5, bz, e6, e7, e8, e9, fa, aO, aP, aQ, aR int32
	var aS, aT, aU, b6, b7, b8, b9, ca, cb, cc, cd, ce, fb, fc, fd, fe int32
	var ff, fg, fh, C, D, v, E, F, G, H, I, fi, fj, bA, J, Q int32
	var R, S, T, U, V, W, X, fk, fl, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, fm, fn, ap, aq, ar, as, at, au, av, aw, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, fo, fp, bd, Y, be, bB, bf, bg, bh, bi, fq int32
	var fr, fs, cf, cg, ch, ci, cj, Z, aa, ab, ac, ad, ft, ax, ay, az int32
	var aA, aB, aC, aD, fu, fv, ae, af, ag, ah, ai, aj, fw, fx, fy, fz int32
	var fA, fB, fC, fD, K, w, bC, fE, fF, bD, fG, fH, bj, bk int32
	var hX, hY, hZ, fI, fJ, h0, h1, fK, fL, ck int64
	var h2, h3 float64
	_, _, _, _, _, _ = fU, fY, f1, gQ, hf, hD
	fM = m.G0
	b = fM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cl = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fN
	hX = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hX
	if l3 == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto s
	}
	if bE == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 20184
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	cx = ak + 5792
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto aN
	}
	cy = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto aP
	}
	cz = ak + 24710
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ak+98279, b)
	a = m.M
j:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	cC = m.G1
	Fn1958(m, cC+20164, 161, cC+1003)
	a = m.M
	bj = 0
	bk = b
k:
	m.G0 = bk + 112
	return bj
d:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if bC == 0 {
		goto u
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fE {
		goto u
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fF
	if fF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bD == 0 {
		bj = K
		bk = w
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fG {
		bj = K
		bk = w
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fH
	if fH != 0 {
		bj = K
		bk = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bj = K
	bk = w
	goto k
l:
	if ag == 0 {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto v
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fy {
		goto w
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fz
	if fz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto x
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if aj == 0 {
		K = ae
		w = af
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fC {
		K = ae
		w = af
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fD
	if fD != 0 {
		K = ae
		w = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	K = ae
	w = af
	goto d
m:
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		ae = ax
		af = ay
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fv
	if fv != 0 {
		ae = ax
		af = ay
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ae = ax
	af = ay
	ag = aA
	ah = aB
	ai = aC
	aj = aD
	goto l
b:
	ft = m.G1
	Fn1958(m, ft+20164, Z, ft+1003)
	a = m.M
	ax = 0
	ay = b
	az = g
	aA = aa
	aB = ab
	aC = ac
	aD = ad
	goto m
y:
	Z = cg
	aa = ch
	ab = ci
	ac = cj
	ad = 0
	goto b
n:
	if Y == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	fs = m.G1
	Fn1958(m, fs+20164, bB, fs+1003)
	a = m.M
	cf = 0
	if be == cf {
		ae = cf
		af = bd
		ag = bf
		ah = bg
		ai = bh
		aj = bi
		goto l
	}
	ax = cf
	ay = bd
	az = be
	aA = bf
	aB = bg
	aC = bh
	aD = bi
	goto m
A:
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		bd = a5
		Y = a6
		be = a7
		bB = a8
		bf = a9
		bg = ba
		bh = bb
		bi = bc
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		bd = a5
		Y = a6
		be = a7
		bB = a8
		bf = a9
		bg = ba
		bh = bb
		bi = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bd = a5
	Y = a6
	be = a7
	bB = a8
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	goto n
e:
	if ap == 0 {
		bd = b
		Y = aq
		be = ar
		bB = as
		bf = at
		bg = au
		bh = av
		bi = aw
		goto n
	}
	a4 = ap
	a5 = b
	a6 = aq
	a7 = ar
	a8 = as
	a9 = at
	ba = au
	bb = av
	bc = aw
	goto A
B:
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		ap = aV
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		av = a2
		aw = a3
		goto e
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		ap = aV
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		av = a2
		aw = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ap = aV
	aq = aX
	ar = aY
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	goto e
c:
	fk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if R == 0 {
		ap = Q
		aq = S
		ar = g
		as = T
		at = U
		au = V
		av = W
		aw = X
		goto e
	}
	aV = Q
	aW = R
	aX = S
	aY = g
	aZ = T
	a0 = U
	a1 = V
	a2 = W
	a3 = X
	goto B
a:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	bA = 0
	if C == bA {
		ap = D
		aq = bA
		ar = g
		as = E
		at = F
		au = G
		av = H
		aw = I
		goto e
	}
	J = C
	Q = D
	R = bA
	S = bA
	T = E
	U = F
	V = G
	W = H
	X = I
	goto c
U:
	fh = 0
	C = fh
	D = fh
	v = fb
	E = fc
	F = fd
	G = fe
	H = ff
	I = fg
	goto a
C:
	fb = ca
	fc = cb
	fd = cc
	fe = cd
	ff = ce
	fg = 0
	goto U
D:
	ca = b6
	cb = b7
	cc = b8
	cd = b9
	ce = 0
	goto C
V:
	c0 = 0
	c = c0
	d = c0
	z = cZ
E:
	if bQ != 0 {
		goto aR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ge != gf {
		goto aS
	}
	if c1 <= z {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(gg+z<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c2 < 1073741824 {
		c4 = c2
		bT = bR
		goto W
	}
	bU = bR
X:
	k = bU
	bx = z + 1
aT:
	if d == 0 {
		goto F
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto F
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	b5 = 0
	p = Fn2283(m, k, b5, b5)
	a = m.M
	if p != 0 {
		goto aU
	}
	ca = j
	cb = 166
	cc = k
	cd = c
	ce = b5
	goto C
G:
	cY = m.G1
	Fn1958(m, cY+20164, 164, cY+1003)
	a = m.M
	K = 0
	w = b
	goto d
H:
	f5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[22])))
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cG == 0 {
		goto aV
	}
	f7 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, x, cF)
	a = m.M
	y = f7
aW:
	if y != 0 {
		goto aX
	}
	L = 0
	aV = L
	aW = x
	aX = L
	aY = L
	aZ = 164
	a0 = L
	a1 = L
	a2 = L
	a3 = L
	goto B
aY:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto aZ
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cD, f3)
	a = m.M
	if f4 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cE = Fn1978(m, bL)
	a = m.M
	if cE == 0 {
		goto G
	}
	x = cE
	goto H
p:
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[23])))
	bL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bL, fX)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cw {
		x = aF
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cw + 1
	x = aF
	goto H
P:
	switch l2 + -1 {
	case 0:
		bJ = 0
		goto Y
	case 1:
		goto a0
	default:
		goto aK
	}
s:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bn == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cr
	if cr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
Q:
	bH = 0
	fO = m.G1
	fP = Fn2256(m, l3, l1+l2<<2, b+88, bH, b+104, l2, bE, fO+20184, bH)
	a = m.M
	if fP < bH {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if co != 0 {
		bI = co
		goto a1
	}
	fQ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[25])))
	cp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cp + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bI = bl
a1:
	if l2 != 0 {
		h = bI
		goto p
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fR != 0 {
		h = bI
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 20184
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm + 98896
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, bm+98279, b+64)
	a = m.M
	goto s
R:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cn + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	goto Q
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto R
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ct {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ct + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bJ != 0 {
		h = bJ
		goto p
	}
	fV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[25])))
	cu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cu + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	h = bp
	goto p
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	bJ = bo
	goto Y
aL:
	cx = ak + 6863
	goto aM
aN:
	cy = 1
	goto aO
aP:
	cz = ak + 98896
	goto aQ
aV:
	f8 = m.Env.PyObject_GetAttr(m, x, cF)
	a = m.M
	y = f8
	goto aW
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ga = m.G43
	if f9 == ga {
		goto a8
	}
	cN = b + 92
	aG = y
	al = 0
	cO = -2147483648
a9:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	g = Fn1968(m, aG, cN, cO, bO)
	a = m.M
	if al == bO {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	if g == 0 {
		goto G
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gb = m.G20
	if cT == gb {
		goto ba
	}
	gc = m.G21
	if cT != gc {
		goto bb
	}
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cU {
		cV = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cU + 1
	cV = 0
bc:
	cZ = cV
	j = aE
	bQ = 0
	goto V
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cJ + 1
bd:
	cK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cK + 1
be:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cN = b + 88
	aG = bM
	al = bN
	cO = 1
	goto a9
bb:
	br = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	if br == 0 {
		bP = 0
		cg = 165
		ch = bP
		ci = bP
		cj = bP
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	if cW != 0 {
		cZ = -1
		j = br
		bQ = cW
		goto V
	}
	cX = 0
	b6 = br
	b7 = 165
	b8 = cX
	b9 = cX
	goto D
f:
	C = 0
	D = aO
	v = aP
	E = aQ
	F = aR
	G = aS
	H = aT
	I = aU
	goto a
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto ac
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c9 + 1
bf:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	q = m.Env.PyObject_VectorcallMethod(m, gl, b+88, int32(-2147483647), bV)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	if q != 0 {
		goto bg
	}
	cg = 170
	ch = d
	ci = c
	cj = bV
	goto y
aR:
	c5 = m.T0[bQ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if c5 != 0 {
		k = c5
		bx = z
		goto aT
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto o
	}
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = Fn2008(m, c6, gi)
	a = m.M
	if gj != 0 {
		goto bh
	}
	b6 = j
	b7 = 165
	b8 = d
	b9 = c
	goto D
W:
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4 + 1
	bU = bT
	goto X
aS:
	if c1 <= z {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+16+z<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c3 {
		bU = bS
		goto X
	}
	c4 = c3
	bT = bS
	goto W
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bg:
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = m.G20
	if gm != gn {
		goto ae
	}
	gp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if gp == 0 {
		goto ae
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if dc <= 1073741823 {
		goto bi
	}
	e = q
J:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto bj
	}
	cg = 172
	ch = d
	ci = c
	cj = e
	goto y
af:
	if 1073741823 < bW {
		e = bs
		goto J
	}
	df = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		e = bs
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = bs
	goto J
ae:
	de = m.Env.PySequence_List(m, q)
	a = m.M
	if de != 0 {
		goto bk
	}
	b6 = q
	b7 = 170
	b8 = d
	b9 = c
	goto D
bi:
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	bW = dd
	bs = q
	goto af
bk:
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	bW = gq
	bs = de
	goto af
bj:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[25])))
	dg = Fn2279(m, h, gs)
	a = m.M
	if !(0 <= dg) {
		Z = 173
		aa = d
		ab = c
		ac = e
		ad = f
		goto b
	}
	if dg == 0 {
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gt == 0 {
		goto bl
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(gu)))
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		r = bt
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
	r = bt
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = m.G36
	gw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[25])))
	if dj != gv {
		goto bm
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bX&1 == 0 {
		goto bn
	}
	gx = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = gx
g:
	if n != 0 {
		goto bo
	}
	a4 = r
	a5 = b
	a6 = 0
	a7 = g
	a8 = 174
	a9 = d
	ba = c
	bb = e
	bc = f
	goto A
ah:
	eK = 0
	J = eI
	Q = 0
	R = eK
	S = eK
	T = eJ
	U = d
	V = c
	W = e
	X = f
	goto c
K:
	hg = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[27])))
	hh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dX == 0 {
		goto bp
	}
	hi = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, A, dW)
	a = m.M
	i = hi
bq:
	if i != 0 {
		goto br
	}
	a4 = A
	a5 = b
	a6 = 0
	a7 = g
	a8 = 177
	a9 = d
	ba = c
	bb = e
	bc = f
	goto A
ai:
	hb = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hb
	hc = m.G1
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, hc+41347, b+48)
	a = m.M
	C = s
	D = 0
	v = o
	E = 175
	F = d
	G = c
	H = e
	I = f
	goto a
q:
	dS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[23])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[28])))
	g7 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, g6, b1, g7)
	a = m.M
	if aJ == 0 {
		goto bs
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		A = aJ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dT + 1
	A = aJ
	goto K
bl:
	di = Fn2280(m, e, 0)
	a = m.M
	if di != 0 {
		r = di
		goto ag
	}
	Z = 174
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dl != 0 {
		goto bu
	}
	do = dn
bv:
	gG = m.Env.PyLong_FromLong(m, do+-1)
	a = m.M
	n = gG
	goto g
bm:
	gD = m.G35
	if dj != gD {
		goto bw
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	gE = m.Env.PyFloat_FromDouble(m, base.F64_add(h2, float64(-1)))
	a = m.M
	n = gE
	goto g
bn:
	dl = bX & 2
	dm = int32(uint32(bX) >> 3)
	if dm == 1 {
		goto bt
	}
	if dm != 2 {
		goto bx
	}
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hZ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fI = hY<<30 | hZ
	if dl != 0 {
		goto by
	}
	fJ = fI
bz:
	gy = m.Env.PyLong_FromLongLong(m, fJ+-1)
	a = m.M
	n = gy
	goto g
bx:
	gz = m.G36
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+48))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gC = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, h, dk)
	a = m.M
	n = gC
	goto g
by:
	fJ = 0 - fI
	goto bz
bw:
	gF = m.Env.PyNumber_Subtract(m, h, dk)
	a = m.M
	n = gF
	goto g
bu:
	do = 0 - dn
	goto bv
bo:
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dp)+56))
	if bY == 0 {
		goto aj
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gH == 0 {
		goto aj
	}
	dq = 174
	dr = m.G5
	aH = m.Env.PySlice_New(m, dr, n, dr)
	a = m.M
	if aH == 0 {
		aO = r
		aP = n
		aQ = dq
		aR = d
		aS = c
		aT = e
		aU = f
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	am = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, r, aH)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	if am == 0 {
		aO = r
		aP = n
		aQ = dq
		aR = d
		aS = c
		aT = e
		aU = f
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	gJ = m.Env.PyList_Extend(m, f, am)
	a = m.M
	if gJ != -1 {
		goto bA
	}
	eI = am
	eJ = 174
	goto ah
L:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gR = m.G36
	gS = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	if dC != gR {
		goto bB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bZ&1 == 0 {
		goto bC
	}
	gT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = gT
h:
	if o != 0 {
		goto bD
	}
	eI = s
	eJ = 175
	goto ah
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gM
	gN = m.G1
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, gN+67404, b+32)
	a = m.M
	aO = r
	aP = n
	aQ = 174
	aR = d
	aS = c
	aT = e
	aU = f
	goto f
bA:
	dy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gK == 0 {
		goto bE
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(gL)))
	dA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dA {
		s = bu
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dA + 1
	s = bu
	goto L
bE:
	dB = Fn2280(m, e, 0)
	a = m.M
	if dB != 0 {
		s = dB
		goto L
	}
	Z = 175
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dE != 0 {
		goto bG
	}
	dH = dG
bH:
	g2 = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	o = g2
	goto h
bB:
	gZ = m.G35
	if dC != gZ {
		goto bI
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	g0 = m.Env.PyFloat_FromDouble(m, base.F64_add(h3, float64(-1)))
	a = m.M
	o = g0
	goto h
bC:
	dE = bZ & 2
	dF = int32(uint32(bZ) >> 3)
	if dF == 1 {
		goto bF
	}
	if dF != 2 {
		goto bJ
	}
	h0 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	h1 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fK = h0<<30 | h1
	if dE != 0 {
		goto bK
	}
	fL = fK
bL:
	gU = m.Env.PyLong_FromLongLong(m, fL+-1)
	a = m.M
	o = gU
	goto h
bJ:
	gV = m.G36
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+48))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, h, dD)
	a = m.M
	o = gY
	goto h
bK:
	fL = 0 - fK
	goto bL
bI:
	g1 = m.Env.PyNumber_Subtract(m, h, dD)
	a = m.M
	o = g1
	goto h
bG:
	dH = 0 - dG
	goto bH
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+56))
	if b0 == 0 {
		goto ai
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if g3 == 0 {
		goto ai
	}
	dJ = 175
	dK = m.G5
	aI = m.Env.PySlice_New(m, dK, o, dK)
	a = m.M
	if aI == 0 {
		C = s
		D = 0
		v = o
		E = dJ
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	dL = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	g5 = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, s, aI, dL)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ao:
	if g5 < 0 {
		C = s
		D = dL
		v = o
		E = dJ
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto ap
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
bs:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto aq
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dU, g9)
	a = m.M
	if ha != 0 {
		goto bM
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
aq:
	dV = Fn1978(m, b1)
	a = m.M
	if dV != 0 {
		A = dV
		goto K
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bp:
	hj = m.Env.PyObject_GetAttr(m, A, dW)
	a = m.M
	i = hj
	goto bq
br:
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dY {
		goto ar
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dZ
	if dZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
bN:
	d1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[28])))
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hk, b2, hl)
	a = m.M
	if aK == 0 {
		goto bO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		B = aK
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d2 + 1
	B = aK
as:
	hp = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[29])))
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if d6 == 0 {
		goto bP
	}
	hr = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, B, d5)
	a = m.M
	t = hr
bQ:
	b3 = 178
	if t != 0 {
		goto bR
	}
	J = i
	Q = B
	R = i
	S = 0
	T = b3
	U = d
	V = c
	W = e
	X = f
	goto c
at:
	eH = 0
	J = i
	Q = eH
	R = i
	S = eH
	T = 178
	U = d
	V = c
	W = e
	X = f
	goto c
bO:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bS
	}
	hm = m.G11
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, d3, hn)
	a = m.M
	if ho == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	d4 = Fn1978(m, b2)
	a = m.M
	if d4 == 0 {
		goto at
	}
	B = d4
	goto as
bP:
	hs = m.Env.PyObject_GetAttr(m, B, d5)
	a = m.M
	t = hs
	goto bQ
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	N = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if N == 0 {
		J = i
		Q = 0
		R = i
		S = t
		T = b3
		U = d
		V = c
		W = e
		X = f
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	if d9 == 0 {
		goto bT
	}
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+15237)
	a = m.M
	if hv != 0 {
		goto M
	}
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, t, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ea != 0 {
		aL = ea
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto M
	}
	hx = m.G1
	hy = m.G12
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+46857)
	a = m.M
M:
	J = i
	Q = N
	R = i
	S = t
	T = b3
	U = d
	V = c
	W = e
	X = f
	goto c
av:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto ax
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	u = m.Env.PyObject_VectorcallMethod(m, hB, b+88, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	if u != 0 {
		goto bU
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bT:
	eb = 0
	ec = m.Env.PyObject_Call(m, t, N, eb)
	a = m.M
	if ec == eb {
		goto M
	}
	aL = ec
	goto av
bU:
	en = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[31])))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[32])))
	if eo < 1 {
		goto aB
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if hC != 28 {
		goto aB
	}
	ep = m.G1
	eq = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[32]))) = eq
	O = *(*int32)(unsafe.Add(a, uint32(ep+787972+eq<<2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 0
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(O))) = ck
	hD = m.Env.PyObject_Init(m, O, bv)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	P = O
bV:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = u
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ev + 1
bW:
	hF = m.G2
	aM = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[34])))
	hH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	hK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[38])))
	an = Fn2282(m, hG, hF+1055, hH, P, hI, hJ, hK)
	a = m.M
	if an == 0 {
		aN = P
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	hL = m.Env.PyList_Extend(m, f, an)
	a = m.M
	if hL == -1 {
		eA = 0
		aV = eA
		aW = an
		aX = eA
		aY = g
		aZ = 176
		a0 = d
		a1 = c
		a2 = e
		a3 = f
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if eG <= 1073741823 {
		goto bX
	}
	ax = f
	ay = b
	az = g
	aA = d
	aB = c
	aC = e
	aD = f
	goto m
N:
	bw = 177
	eB = m.G1
	Fn1958(m, eB+27960, bw, eB+1003)
	a = m.M
	b4 = 0
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eC <= 1073741823 {
		goto bY
	}
	C = b4
	D = 0
	v = u
	E = bw
	F = d
	G = c
	H = e
	I = f
	goto a
aB:
	hE = *(*int32)(unsafe.Add(a, uint32(bv)+152))
	er = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, bv, 0)
	a = m.M
	if er != 0 {
		P = er
		goto bV
	}
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		aN = es
		goto N
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	aN = eu
	goto N
bY:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eD
	if eD != 0 {
		C = b4
		D = 0
		v = u
		E = bw
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	C = b4
	D = 0
	v = u
	E = bw
	F = d
	G = c
	H = e
	I = f
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
	ax = f
	ay = b
	az = g
	aA = d
	aB = c
	aC = e
	aD = f
	goto m
aU:
	if c == 0 {
		goto O
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	eP = 0
	eQ = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if eP <= eQ {
		goto bZ
	}
	e1 = 167
b0:
	ca = j
	cb = e1
	cc = k
	cd = p
	ce = eP
	goto C
b1:
	hR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hS = m.G20
	if hR != hS {
		goto b2
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e2 <= by {
		goto aF
	}
	if by <= e2>>1 {
		goto aF
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = by + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(hT+by<<2))) = k
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		c = p
		d = k
		z = bx
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		c = p
		d = k
		z = bx
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = p
	d = k
	z = bx
	goto E
bZ:
	if eQ != 0 {
		goto r
	}
	eR = 168
	eS = 0
	ao = m.Env.PyList_New(m, eS)
	a = m.M
	if ao != 0 {
		goto b4
	}
	fb = j
	fc = eR
	fd = k
	fe = p
	ff = 0
	fg = eS
	goto U
r:
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eY == 0 {
		goto aG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ == 0 {
		goto aG
	}
	hN = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, g, p)
	a = m.M
	l = hN
aH:
	e0 = 169
	if l != 0 {
		goto b1
	}
	e1 = e0
	goto b0
b4:
	eT = 0
	hM = m.Env.PyObject_SetItem(m, g, p, ao)
	a = m.M
	if !(eT <= hM) {
		aO = ao
		aP = j
		aQ = eR
		aR = k
		aS = p
		aT = 0
		aU = eT
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto r
aG:
	if eX == 0 {
		goto b5
	}
	hO = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	if hO != 0 {
		hP = Fn2284(m, g, p)
		a = m.M
		l = hP
		goto aH
	}
b5:
	hQ = Fn2285(m, g, p)
	a = m.M
	l = hQ
	goto aH
b6:
	e7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e7 {
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = e8
	if e8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto i
aI:
	aO = l
	aP = j
	aQ = e0
	aR = k
	aS = p
	aT = e6
	aU = 0
	goto f
b2:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	e5 = 0
	bz = m.Env.PyObject_VectorcallMethod(m, hW, b+88, int32(-2147483646), e5)
	a = m.M
	if bz != 0 {
		goto b6
	}
	e6 = e5
	goto aI
aF:
	e4 = 0
	hU = m.Env.PyList_Append(m, l, k)
	a = m.M
	if hU < e4 {
		e6 = e4
		goto aI
	}
	goto i
	goto i
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, fK, b, c, fL, fM, b9, fN, fO, fP, ca, fQ, bo, fR, R, cb int32
	var cc, fS, fT, fU, cd, ce, cf, l, fV, cg, fW, ch, fX, fY, n, aG int32
	var ci, cj, fZ, f0, bp, bq, ck, cl, cm, cn, S, J, co, cp, f1, aH int32
	var cq, cr, cs, ct, cu, cv, f2, cw, br, f3, cx, f4, f5, h, cy, f6 int32
	var f7, f8, f9, cz, cA, cB, cC, cD, K, cE, cF, ga, gb, j, cG, cH int32
	var gc, cI, cJ, gd, ge, gf, cK, gg, cL, aI, cM, cN, cO, gh, gi, aJ int32
	var gj, gk, T, bs, cP, cQ, gl, cR, bt, gm, cS, gn, gp, o, cT, gq int32
	var bu, gr, U, cU, cV, gs, gt, gu, cW, p, gv, cX, gw, cY, gx, gy int32
	var x, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, gz, bv, gA, V, c9 int32
	var da, gB, gC, gD, db, q, gE, dc, gF, dd, gG, gH, i, W, de, df int32
	var gI, gJ, gK, gL, dg, dh, di, dj, dk, gM, dl, bw, gN, dm, gO, gP int32
	var r, dn, gQ, bx, gR, X, do, dp, gS, gT, gU, dq, s, gV, dr, gW int32
	var ds, gX, gY, y, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, k, dD int32
	var gZ, dE, by, g0, dF, g1, g2, t, bz, aK, g3, dG, bA, g4, dH, g5 int32
	var g6, v, dI, dJ, dK, dL, g7, dM, bB, g8, dN, g9, ha, z, hb, hc int32
	var hd, A, dO, he, hf, Y, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aL, dZ, d0, d1, d2, d3, d4, d5, aM, d6, d7, hg, aN, f, d8, hh int32
	var hi, d9, ea, aO, eb, hj, bC, aP, ec, hk, bD, aQ, ed, hl, bE, aR int32
	var ee, hm, ef, bF, eg, eh, Z, hn, ho, hp, hq, bG, ei, ej, ek, hr int32
	var hs, ht, aS, el, aT, em, aU, en, aV, eo, bH, ep, bI, eq, er, es int32
	var et, eu, aa, ab, ac, ad, ae, ev, ew, g, ex, ey, hu, hv, L, N int32
	var aW, hw, bJ, w, ez, hx, B, hy, O, hz, af, eA, hA, hB, eB, eC int32
	var eD, eE, eF, eG, eH, eI, ag, ah, ai, aj, C, eJ, eK, bK, eL, eM int32
	var bL, eN, eO, bM, eP, eQ, P, eR, eS, hC, hD, bN, eT, eU, Q, eV int32
	var hE, eW, hF, hG, hH, hI, aX, eX, eY, eZ, e0, hJ, e1, hK, aY, e2 int32
	var e3, e4, hL, e5, hM, bO, hN, e6, e7, ak, D, hO, e8, hP, bP, hQ int32
	var e9, fa, hR, hS, hT, hU, hV, hW, al, am, an, ao, ap, fb, fc, hX int32
	var hY, hZ, h0, h1, bQ, bR, fd, fe, ff, fg, fh, fi, aq, ar, as, at int32
	var bS, bT, bU, bV, bW, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var bX, bY, bZ, b0, b1, E, au, b2, b3, b4, b5, b6, b7, b8, fu, fv int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, fw, fx int32
	var av, aw, ax, ay, az, aA, bd, be, bf, bg, bh, bi, fy, fz, aB, aC int32
	var aD, aE, aF, bj, bk, bl, bm, bn, fA, fB, F, G, H, I, fC, fD int32
	var fE, fF, fG, fH, d, e, h2, fI, h3, fJ int32
	var h4 float64
	_, _, _ = hq, ht, h1
	u = 0
	fK = m.G0
	b = fK - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fL {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		fJ = u
	}
aF:
	m.G0 = b + 112
	return fJ
i:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = h3
	goto aF
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto i
a:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if h2 == 0 {
		goto j
	}
	fI = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, fI+15114, e, fI+969)
	a = m.M
	goto j
e:
	if H == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if I == 0 {
		d = l1
		e = G
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fG {
		d = l1
		e = G
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fH
	if fH != 0 {
		d = l1
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = l1
	e = G
	goto a
w:
	fA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fA {
		F = bj
		G = bl
		H = bm
		I = bn
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fB
	if fB != 0 {
		F = bj
		G = bl
		H = bm
		I = bn
		goto e
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	F = bj
	G = bl
	H = bm
	I = bn
	goto e
f:
	if aC == 0 {
		F = aB
		G = aD
		H = aE
		I = aF
		goto e
	}
	bj = aB
	bk = aC
	bl = aD
	bm = aE
	bn = aF
	goto w
x:
	fy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fy {
		aB = bd
		aC = be
		aD = bf
		aE = bh
		aF = bi
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fz
	if fz != 0 {
		aB = bd
		aC = be
		aD = bf
		aE = bh
		aF = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = bd
	aC = be
	aD = bf
	aE = bh
	aF = bi
	goto f
g:
	if ay == 0 {
		aB = av
		aC = aw
		aD = ax
		aE = az
		aF = aA
		goto f
	}
	bd = av
	be = aw
	bf = ax
	bg = ay
	bh = az
	bi = aA
	goto x
y:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		av = a6
		aw = a7
		ax = a8
		ay = a9
		az = ba
		aA = bb
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		av = a6
		aw = a7
		ax = a8
		ay = a9
		az = ba
		aA = bb
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	av = a6
	aw = a7
	ax = a8
	ay = a9
	az = ba
	aA = bb
	goto g
m:
	if a5 == 0 {
		av = aZ
		aw = a0
		ax = a1
		ay = a2
		az = a3
		aA = a4
		goto g
	}
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	goto y
n:
	fu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	aZ = b8
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	a4 = b7
	a5 = b6
	goto m
A:
	E = 0
	if bX == E {
		aZ = E
		a0 = E
		a1 = bY
		a2 = bZ
		a3 = b0
		a4 = E
		a5 = b1
		goto m
	}
	au = bX
	b2 = E
	b3 = bY
	b4 = bZ
	b5 = b0
	b6 = b1
	b7 = E
	b8 = E
	goto n
B:
	ft = 0
	bX = fq
	bY = fr
	bZ = ft
	b0 = fs
	b1 = ft
	goto A
C:
	fp = 0
	au = fj
	b2 = fk
	b3 = fl
	b4 = fm
	b5 = fp
	b6 = fn
	b7 = fo
	b8 = fp
	goto n
o:
	fj = bS
	fk = bT
	fl = bU
	fm = 0
	fn = bV
	fo = bW
	goto C
b:
	bS = aq
	bT = ar
	bU = as
	bV = 0
	bW = at
	goto o
D:
	fi = 0
	aq = o
	ar = fi
	as = 635
	at = fi
	goto b
E:
	aq = ff
	ar = fg
	as = fh
	at = 0
	goto b
F:
	fe = 0
	aq = r
	ar = fe
	as = 636
	at = fe
	goto b
p:
	fd = 0
	bj = fd
	bk = f
	bl = bQ
	bm = fd
	bn = bR
	goto w
c:
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	hX = Fn3973(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	hY = m.G1
	hZ = m.G25
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, hY+49421, b+32)
	a = m.M
aG:
	aZ = N
	a0 = 0
	a1 = 641
	a2 = am
	a3 = an
	a4 = 0
	a5 = al
	goto m
H:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	Fn3770(m, D)
	a = m.M
	Fn3770(m, D)
	a = m.M
	Fn3770(m, D)
	a = m.M
	Fn3770(m, D)
	a = m.M
	Fn3770(m, D)
	a = m.M
	Fn3770(m, D)
	a = m.M
	Fn3987(m, ak, b+92, b+88, b+84)
	a = m.M
	Fn3793(m, ak, b+104, b+100, b+96)
	a = m.M
	hO = m.G5
	e8 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < e8 {
		goto aH
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = e8 + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hQ
	e9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e9 {
		goto I
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fa
	if fa != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
I:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3794(m, ak, hR, hS, hT)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3838(m, ak, hU, hV, hW)
	a = m.M
	d = ak
	e = 646
	goto a
J:
	hL = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < e5 {
		goto aI
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = e5 + 1
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hN
	e6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eR + 1
aJ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	bN = m.Env.PyObject_VectorcallMethod(m, hD, b+48, int32(-2147483647), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eT {
		goto L
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eU
	if eU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if bN != 0 {
		goto aK
	}
	d = l1
	e = 643
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	f = Fn4023(m, aN)
	a = m.M
	if f != 0 {
		goto aL
	}
	d = l1
	e = 641
	goto a
r:
	fV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[42])))
	fW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if ch == 0 {
		goto aM
	}
	fX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l, cg)
	a = m.M
	n = fX
aN:
	if n != 0 {
		goto aO
	}
	aG = 0
	bd = aG
	be = aG
	bf = 631
	bg = l
	bh = aG
	bi = aG
	goto x
aE:
	if l2 == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	e4 = l2
	goto J
aD:
	if l2 != 0 {
		goto aQ
	}
	d = l1
	e = 637
	goto a
aC:
	fM = m.G5
	if l2 == fM {
		goto aR
	}
	b9 = 626
	if l2 == 0 {
		d = l1
		e = b9
		goto a
	}
	fN = m.G1
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetString(m, fP, fN+64609)
	a = m.M
	d = l1
	e = b9
	goto a
aR:
	ca = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[40])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	fR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bo, fR)
	a = m.M
	if R == 0 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		l = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cb + 1
	l = R
	goto r
aS:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto M
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cc, fT)
	a = m.M
	if fU != 0 {
		goto aT
	}
	d = l1
	e = 631
	goto a
M:
	cd = Fn3813(m, bo)
	a = m.M
	if cd != 0 {
		l = cd
		goto r
	}
	d = l1
	e = 631
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		aN = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	aN = l2
	goto q
aM:
	fY = m.Env.PyObject_GetAttr(m, l, cg)
	a = m.M
	n = fY
	goto aN
aO:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = m.G43
	if fZ == f0 {
		goto aU
	}
	S = n
	J = 0
	co = b + 52
	cp = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	aH = Fn3797(m, S, co, cp)
	a = m.M
	if J == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	if aH != 0 {
		goto aW
	}
	d = l1
	e = 631
	goto a
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ck + 1
aX:
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto P
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	S = bp
	J = bq
	co = b + 48
	cp = 2
	goto aV
aW:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	f2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[43])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cx == 0 {
		goto aZ
	}
	f4 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, br, cw)
	a = m.M
	h = f4
a0:
	cy = 632
	if h == 0 {
		d = l1
		e = cy
		goto a
	}
	f6 = m.G31
	if h == f6 {
		goto R
	}
	f7 = m.G30
	if h == f7 {
		goto R
	}
	f8 = m.G5
	if h != f8 {
		goto a1
	}
R:
	f9 = m.G31
	cB = base.B2i32(h == f9)
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto S
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if cB == 0 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cE + 1
a3:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	j = m.Env.PyObject_VectorcallMethod(m, gb, b+48, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if j == 0 {
		d = l1
		e = cy
		goto a
	}
	gc = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[48])))
	if j != cI {
		goto a4
	}
	aI = 0
t:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if aI == 0 {
		goto T
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	aJ = 633
	gj = m.G25
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	T = Fn3797(m, gk, b+52, -2147483647)
	a = m.M
	if T == cO {
		d = l1
		e = aJ
		goto a
	}
	bs = 0
	Fn3842(m, T, bs, bs, bs)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		d = l1
		e = aJ
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		d = l1
		e = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = l1
	e = aJ
	goto a
aZ:
	f5 = m.Env.PyObject_GetAttr(m, br, cw)
	a = m.M
	h = f5
	goto a0
a1:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cz <= cA {
		cB = cA
		goto a2
	}
	fq = h
	fr = 632
	fs = cz
	goto B
T:
	gl = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[44])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cS == 0 {
		goto a5
	}
	gn = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bt, cR)
	a = m.M
	o = gn
a6:
	if o != 0 {
		goto a7
	}
	d = l1
	e = 635
	goto a
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G36
	if cJ == gd {
		ge = *(*int32)(unsafe.Add(a, uint32(j)+8))
		aI = (ge ^ -1) & 1
		goto t
	}
	gf = m.G35
	if cJ == gf {
		h4 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aI = base.F64_ne(h4, float64(0))
		goto t
	}
	cK = 0
	gg = m.Env.PyObject_RichCompare(m, j, cI, int32(3))
	a = m.M
	cL = Fn3988(m, gg)
	a = m.M
	if cK <= cL {
		aI = cL
		goto t
	}
	aq = j
	ar = cK
	as = 632
	at = 0
	goto b
a5:
	gp = m.Env.PyObject_GetAttr(m, bt, cR)
	a = m.M
	o = gp
	goto a6
a7:
	cT = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[40])))
	bu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[45])))
	gr = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bu, gr)
	a = m.M
	if U == 0 {
		goto a8
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cU {
		p = U
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cU + 1
	p = U
W:
	gv = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	gw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cY == 0 {
		goto a9
	}
	gx = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, p, cX)
	a = m.M
	x = gx
ba:
	cZ = 635
	if x == 0 {
		ff = o
		fg = p
		fh = cZ
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	c2 = 0
	c3 = Fn3981(m, o, x)
	a = m.M
	if c3 < c2 {
		dI = o
		dJ = c2
		dK = cZ
		dL = x
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if c3 != 0 {
		goto ab
	}
	c8 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	gA = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bv, gA)
	a = m.M
	if V == 0 {
		goto bb
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		q = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c9 + 1
	q = V
ac:
	gE = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[51])))
	gF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dd == 0 {
		goto bc
	}
	gG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, q, dc)
	a = m.M
	i = gG
bd:
	if i != 0 {
		goto be
	}
	W = 0
	a6 = W
	a7 = W
	a8 = 636
	a9 = W
	ba = W
	bb = W
	bc = q
	goto y
a8:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bf
	}
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cV, gt)
	a = m.M
	if gu == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cW = Fn3813(m, bu)
	a = m.M
	if cW == 0 {
		goto D
	}
	p = cW
	goto W
a9:
	gy = m.Env.PyObject_GetAttr(m, p, cX)
	a = m.M
	x = gy
	goto ba
bg:
	g7 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[52])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g8 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dN == 0 {
		goto bh
	}
	g9 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, bB, dM)
	a = m.M
	z = g9
bi:
	if z != 0 {
		goto bj
	}
	fj = k
	fk = aK
	fl = bz
	fm = v
	fn = t
	fo = 0
	goto C
Y:
	bS = dI
	bT = dJ
	bU = dK
	bV = dL
	bW = 0
	goto o
ab:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bk:
	gZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[44])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dF == 0 {
		goto bl
	}
	g1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, by, dE)
	a = m.M
	t = g1
bm:
	bz = 638
	aK = 0
	if t == aK {
		ff = k
		fg = aK
		fh = bz
		goto E
	}
	g3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[53])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dH == 0 {
		goto bn
	}
	g5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bA, dG)
	a = m.M
	v = g5
bo:
	if v != 0 {
		goto bg
	}
	dI = k
	dJ = aK
	dK = bz
	dL = t
	goto Y
bb:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto ad
	}
	gB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, da, gC)
	a = m.M
	if gD != 0 {
		goto bp
	}
	d = l1
	e = 636
	goto a
ad:
	db = Fn3813(m, bv)
	a = m.M
	if db != 0 {
		q = db
		goto ac
	}
	d = l1
	e = 636
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bc:
	gH = m.Env.PyObject_GetAttr(m, q, dc)
	a = m.M
	i = gH
	goto bd
be:
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	gI = m.G31
	if i == gI {
		goto af
	}
	gJ = m.G30
	if i == gJ {
		goto af
	}
	gK = m.G5
	if i != gK {
		goto bq
	}
af:
	gL = m.G31
	di = base.B2i32(i == gL)
br:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if di == 0 {
		goto d
	}
	gM = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[44])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dm == 0 {
		goto bs
	}
	gO = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bw, dl)
	a = m.M
	r = gO
bt:
	if r != 0 {
		goto bu
	}
	d = l1
	e = 636
	goto a
bq:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dg <= dh {
		di = dh
		goto br
	}
	fq = i
	fr = 636
	fs = dg
	goto B
bs:
	gP = m.Env.PyObject_GetAttr(m, bw, dl)
	a = m.M
	r = gP
	goto bt
bu:
	dn = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[40])))
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[45])))
	gR = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bx, gR)
	a = m.M
	if X == 0 {
		goto bv
	}
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < do {
		s = X
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = do + 1
	s = X
ah:
	gV = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[54])))
	gW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ds == 0 {
		goto bw
	}
	gX = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, s, dr)
	a = m.M
	y = gX
bx:
	dt = 636
	if y != 0 {
		goto by
	}
	du = 0
	bS = r
	bT = du
	bU = dt
	bV = s
	bW = du
	goto o
bv:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bz
	}
	gS = m.G11
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dp, gT)
	a = m.M
	if gU == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dq = Fn3813(m, bx)
	a = m.M
	if dq == 0 {
		goto F
	}
	s = dq
	goto ah
bw:
	gY = m.Env.PyObject_GetAttr(m, s, dr)
	a = m.M
	y = gY
	goto bx
by:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	dx = 0
	dy = Fn3981(m, r, y)
	a = m.M
	if dy < dx {
		aq = r
		ar = y
		as = dt
		at = dx
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto ak
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if dy == 0 {
		goto d
	}
	goto ab
bl:
	g2 = m.Env.PyObject_GetAttr(m, by, dE)
	a = m.M
	t = g2
	goto bm
bn:
	g6 = m.Env.PyObject_GetAttr(m, bA, dG)
	a = m.M
	v = g6
	goto bo
bh:
	ha = m.Env.PyObject_GetAttr(m, bB, dM)
	a = m.M
	z = ha
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hd = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[55])))
	if A == 0 {
		dZ = k
		d0 = v
		d1 = z
		d2 = t
		goto bA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dO + 1
bB:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[56])))
	Y = m.Env.PyObject_VectorcallMethod(m, hf, b+48, int32(-2147483646), A)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto am
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ao
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ap
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	if Y != 0 {
		goto bC
	}
	aL = 0
	dZ = aL
	d0 = aL
	d1 = aL
	d2 = aL
bA:
	bX = dZ
	bY = 637
	bZ = d0
	b0 = d1
	b1 = d2
	goto A
bC:
	d3 = Fn3992(m, l0, Y, b+108)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	if d3 == 1 {
		goto bD
	}
	if d3 != 0 {
		d = l1
		e = 637
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aN = hg
	goto q
bD:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto u
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hh = m.G21
	if d8 == hh {
		goto bE
	}
	hi = m.G20
	if d8 != hi {
		goto bF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 != 5 {
		Z = d9
		goto ar
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		bC = ea
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
	hj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = hj
bG:
	aP = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		bD = bC
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
	hk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = hk
bH:
	aQ = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		bE = bD
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed + 1
	hl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = hl
bI:
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		ef = bE
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee + 1
	hm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = hm
bJ:
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if eg <= 1073741823 {
		bI = bF
		eq = eg
		er = aQ
		es = aP
		et = aR
		eu = aO
		goto as
	}
	aa = bF
	ab = aQ
	ac = aP
	ad = aR
	ae = aO
at:
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ev {
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		C = ae
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	if ew == 0 {
		eD = aa
		eE = f
		eF = ab
		eG = ac
		eH = ad
		eI = ae
		goto au
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	C = ae
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eL {
		goto aw
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM
	if eM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	eN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	eP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eP {
		goto d
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eQ
	if eQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto d
au:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	ag = eD
	ah = eF
	ai = eG
	aj = eH
	C = eI
	goto h
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N != 0 {
		goto bL
	}
	aW = 0
	al = aW
	am = aW
	an = aW
	ao = hu + 24710
	ap = aW
	goto c
az:
	bQ = 641
	bR = 0
	goto p
bF:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto bK
	}
	goto az
as:
	*(*int32)(unsafe.Add(a, uint32(bI))) = eq + 1
	aa = bI
	ab = er
	ac = es
	ad = et
	ae = eu
	goto at
bM:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = el + 1
bN:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < em {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = em + 1
bO:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = en + 1
bP:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eo {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo + 1
bQ:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= ep {
		aa = bH
		ab = aU
		ac = aT
		ad = aV
		ae = aS
		goto at
	}
	bI = bH
	eq = ep
	er = aU
	es = aT
	et = aV
	eu = aS
	goto as
ar:
	if Z < 6 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	hn = m.G1
	ho = m.G25
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+98363, b)
	a = m.M
	goto az
bE:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eh == 5 {
		goto bM
	}
	Z = eh
	goto ar
bR:
	bG = 0
	ei = 641
	if Z < bG {
		bQ = ei
		bR = bG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ej = m.G1
	if Z == 1 {
		goto bS
	}
	ek = 24710
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ej + ek
	hr = m.G25
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, ej+49421, b+16)
	a = m.M
	bQ = ei
	bR = bG
	goto p
bS:
	ek = 98896
	goto bT
bL:
	hw = m.G1
	bJ = 0
	w = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		ez = 0
		al = bJ
		am = ez
		an = ez
		ao = hw + 98896
		ap = 1
		goto c
	}
	hx = m.G1
	B = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if B == 0 {
		al = bJ
		am = 0
		an = w
		ao = hx + 24710
		ap = 2
		goto c
	}
	hy = m.G1
	O = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if O == 0 {
		al = bJ
		am = B
		an = w
		ao = hy + 24710
		ap = 3
		goto c
	}
	hz = m.G1
	af = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if af == 0 {
		al = O
		am = B
		an = w
		ao = hz + 24710
		ap = 4
		goto c
	}
	eA = 0
	hA = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hB = Fn3972(m, hA, 5)
	a = m.M
	if !(eA <= hB) {
		au = af
		b2 = eA
		b3 = 641
		b4 = B
		b5 = w
		b6 = O
		b7 = g
		b8 = N
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		ag = af
		ah = B
		ai = w
		aj = O
		C = N
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		ag = af
		ah = B
		ai = w
		aj = O
		C = N
		goto h
	}
	eD = af
	eE = g
	eF = B
	eG = w
	eH = O
	eI = N
	goto au
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bN
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		eW = bN
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = hE
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eW
	hF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hG
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	aX = m.Env.PyObject_VectorcallMethod(m, hI, b+48, int32(-2147483644), int32(0))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if aX == 0 {
		d = l1
		e = 644
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aB:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = Fn3992(m, l0, hJ, b+108)
	a = m.M
	if e1 == 1 {
		goto bV
	}
	if e1 != 0 {
		goto H
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e4 = hK
	goto J
bV:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto i
}
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fi, b, fj, a9, ba, bT, fk, fl, J, aC, fm, fn, fo, aD, bU int32
	var c, v, fp, bV, fq, bW, fr, aE, fs, ft, fu, bX, bY, fv, r, bZ int32
	var fw, fx, fy, fz, b0, b1, b2, b3, b4, b5, b6, b7, b8, k, fA, bb int32
	var K, fB, b9, bc, ca, bd, cb, fC, L, g, l, fD, cc, fE, cd, fF int32
	var fG, h, ce, fH, cf, fI, cg, fJ, fK, N, fL, fM, d, ch, ci, cj int32
	var ck, cl, cm, cn, co, fN, fO, cp, cq, aF, cr, fP, cs, aG, ct, cu int32
	var am, fQ, fR, fS, fT, cv, cw, fU, fV, fW, an, cx, ao, cy, be, bf int32
	var cz, cA, n, cB, cC, bg, fX, bh, S, ap, cD, cE, cF, fY, cG, cH int32
	var fZ, f0, f1, f2, f3, cI, cJ, w, x, cK, f4, cL, f5, cM, f6, f7 int32
	var o, cN, cO, f8, f9, aq, cP, bi, cQ, cR, cS, bj, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, aH, c2, c3, c4, c5, aI, c6, c7, bk, aJ, c8 int32
	var c9, da, ar, ga, f, gb, O, gc, s, gd, ge, gf, as, bl, bm, db int32
	var dc, bn, bo, dd, bp, gg, bq, de, gh, df, br, dg, bs, bt, dh, di int32
	var bu, dj, gi, p, aK, gj, gk, gl, gm, T, dk, P, dl, dm, dn, gn int32
	var bv, Q, C, gp, do, gq, gr, gs, gt, gu, bw, dp, bx, dq, gv, dr int32
	var by, ds, gw, gx, bz, gy, bA, dt, gz, e, gA, R, gB, t, gC, gD int32
	var gE, at, bB, bC, du, dv, bD, bE, dw, bF, gF, bG, dx, gG, dy, bH int32
	var dz, bI, bJ, dA, dB, bK, dC, gH, q, aL, gI, gJ, dD, dE, dF, U int32
	var aM, aN, gK, gL, aO, dG, dH, dI, dJ, aP, au, aQ, aR, aS, dK, dL int32
	var gM, gN, gO, dM, dN, i, dO, dP, dQ, gP, gQ, aT, dR, dS, dT, dU int32
	var dV, dW, gR, dX, dY, dZ, gS, aU, d0, d1, gT, gU, gV, gW, gX, gY int32
	var bL, d2, j, d3, gZ, d4, g0, d5, g1, g2, u, d6, g3, g4, aV, d7 int32
	var bM, d8, d9, ea, eb, ec, ed, ee, aW, ef, eg, eh, ei, ej, aX, ek int32
	var el, em, aY, en, eo, ep, eq, er, av, es, z, bN, g5, et, eu, bO int32
	var ev, aw, ew, bP, ex, ey, aZ, ez, eA, D, E, eB, eC, eD, eE, V int32
	var W, bQ, eF, eG, eH, a0, eI, eJ, eK, eL, eM, eN, X, a1, a2, g6 int32
	var g7, a3, eO, eP, eQ, eR, eS, eT, bR, Y, Z, aa, ab, ac, a4, eU int32
	var eV, eW, ad, ae, af, ag, eX, a5, eY, eZ, e0, e1, e2, e3, A, F int32
	var G, H, I, a6, e4, e5, e6, e7, ah, ax, ay, az, a7, e8, e9, fa int32
	var ai, aj, ak, al, fb, fc, fd, fe, B, y, a8, ff, fg, fh, aA, aB int32
	var g8 int64
	_, _, _, _, _, _, _ = fo, fu, fT, fW, f1, gL, g7
	bS = 0
	fi = m.G0
	b = fi - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	fj = m.G1
	g8 = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g8
	if l3 == bS {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto d
	}
	if a9 == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 3375
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 98896
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aE+98279, b+48)
	a = m.M
d:
	fh = m.G1
	Fn3792(m, fh+3213, 1266, fh+969)
	a = m.M
	aA = 0
	aB = b
j:
	m.G0 = aB + 160
	return aA
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	if r != 0 {
		goto aH
	}
	bZ = 0
	ah = b
	ax = bZ
	ay = bZ
	az = 1267
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+148))
	if a7 == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	fa = m.G1
	Fn3792(m, fa+3213, az, fa+969)
	a = m.M
	ai = 0
	aj = ah
	ak = ax
	al = ay
W:
	if al == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if ak == 0 {
		B = ai
		y = aj
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		B = ai
		y = aj
		goto f
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		B = ai
		y = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	B = ai
	y = aj
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if a8 == 0 {
		aA = B
		aB = y
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ff {
		aA = B
		aB = y
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fg
	if fg != 0 {
		aA = B
		aB = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aA = B
	aB = y
	goto j
aI:
	fv = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	r = fv
	goto V
aJ:
	if J == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	fp = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bW == v {
		goto aI
	}
	fr = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	r = fr
	goto V
T:
	if l2 != 1 {
		goto aG
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	c = aD
	goto s
U:
	fk = m.G1
	fl = Fn3958(m, l3, l1+l2<<2, b+112, b+108, l2, a9, fk+3375)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fl < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = J
		goto s
	}
	if J != 0 {
		c = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 3375
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 98896
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+98279, b+80)
	a = m.M
	goto d
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto U
aH:
	fw = m.G31
	if r == fw {
		goto X
	}
	fx = m.G30
	if r == fx {
		goto X
	}
	fy = m.G5
	if r != fy {
		goto aM
	}
X:
	fz = m.G31
	b3 = base.B2i32(r == fz)
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if b3 == 0 {
		goto aO
	}
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		B = b6
		y = b
		goto f
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	B = b8
	y = b
	goto f
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if a6 == 0 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e4 {
		goto t
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e5
	if e5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	if G == 0 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = A
	ax = F
	ay = H
	az = I
	goto k
aM:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto aN
	}
	b2 = 0
	A = b
	F = b2
	G = b0
	H = b2
	I = 1267
	goto g
aO:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bb = fA
aP:
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	if K == 0 {
		goto aQ
	}
	fB = m.G5
	if K != fB {
		goto aR
	}
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if b9 != 0 {
		bb = b9
		goto aP
	}
	bc = 0
	L = bc
	g = bc
	l = bc
aS:
	fD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[60])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cd == 0 {
		goto aT
	}
	fF = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	h = fF
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	if h == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + 1
aV:
	fH = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[61])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cg == 0 {
		goto aW
	}
	fJ = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	N = fJ
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	if N == 0 {
		aH = h
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	d = m.Env.PyObject_VectorcallMethod(m, fM, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	if d == cn {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G21
	if co == fN {
		goto aY
	}
	fO = m.G20
	if co != fO {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		am = cp
		goto ad
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cr {
		cs = cq
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr + 1
	fP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = fP
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ct {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ct + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	be = aG
	bf = aF
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	w = be
	x = bf
u:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	f4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[63])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cM == cK {
		goto a2
	}
	f6 = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	o = f6
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	cN = 1280
	if o != 0 {
		goto a4
	}
	ad = w
	ae = 0
	af = x
	ag = cN
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = L
	if a5 == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		goto w
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if l == 0 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e2 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e3
	if e3 != 0 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = b
	F = ad
	G = ae
	H = af
	I = ag
	goto g
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ca + 1
a5:
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
a6:
	fC = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	g = bd
	l = fC
	goto aS
aT:
	fG = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	h = fG
	goto aU
ah:
	ad = eU
	ae = eV
	af = 0
	ag = eW
	goto ag
e:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	eU = a4
	eV = Z
	eW = ab
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	Fn3793(m, av, b+144, b+140, b+136)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto aj
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	eH = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bQ
	if a0 == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	if W == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if V == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a2 == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if g6 == X {
		goto ak
	}
	g7 = m.Env.PyException_SetTraceback(m, a2, X)
	a = m.M
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a2
	if a3 == 0 {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if X == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto C
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	Y = b + 124
	Z = j
	aa = b + 128
	ab = 1274
	ac = b + 132
	goto e
m:
	eE = 0
	V = eE
	W = eE
	bQ = bN
	goto ai
c:
	eB = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < eC {
		ai = eB
		aj = b
		ak = D
		al = E
		goto W
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC + 1
	ai = eD
	aj = b
	ak = D
	al = E
	goto W
al:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = ez
	E = eA
	goto c
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aJ == bk {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ar == da {
		f = bk
		goto a7
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	f = ga
a7:
	gb = m.G77
	O = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G76
	if f == O {
		P = ar
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(gc)))
	if f == s {
		P = ar
		goto F
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto am
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gf&64 == 0 {
		goto am
	}
	if O == 0 {
		goto a8
	}
	as = 1
	if f == O {
		p = as
		goto a
	}
	if f == s {
		p = as
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bl != 0 {
		goto a9
	}
	bm = f
ba:
	if bm == 0 {
		goto bb
	}
	db = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if db != O {
		bm = db
		goto ba
	}
	p = as
a:
	aK = p
G:
	T = ar
	dk = aK
bc:
	if dk == 0 {
		goto bd
	}
	P = T
F:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = dl
	if P == dl {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto i
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	em = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = L
	if aY == 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < en {
		goto H
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eo
	if eo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto I
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	er = 0
	if l != 0 {
		goto be
	}
	D = er
	E = 0
	goto c
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto h
bf:
	f2 = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	f3 = Fn3972(m, f2, 2)
	a = m.M
	if f3 < 0 {
		aH = n
		goto Z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ap
		x = S
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		w = ap
		x = S
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = ap
	x = S
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto h
aW:
	fK = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	N = fK
	goto aX
aZ:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto ao
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fX)+112))
	S = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == bg {
		cD = bg
		goto bg
	}
	ap = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	if ap != 0 {
		goto bf
	}
	cD = 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto ap
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	fY = Fn3973(m)
	a = m.M
	if fY != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if S != 0 {
		goto bh
	}
	cH = 24710
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	fZ = m.G25
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, cG+49421, b+32)
	a = m.M
	goto l
bj:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cx + 1
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		be = ao
		bf = an
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy + 1
	be = ao
	bf = an
	goto ae
ad:
	if am < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fQ = m.G1
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+98363, b)
	a = m.M
	goto n
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto bj
	}
	am = cu
	goto ad
bl:
	if am < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	cv = m.G1
	if am == 1 {
		goto bm
	}
	cw = 24710
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv + cw
	fU = m.G25
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, cv+49421, b+16)
	a = m.M
	goto n
bm:
	cw = 98896
	goto bn
bh:
	cH = 98896
	goto bi
a2:
	f7 = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	o = f7
	goto a3
a4:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aq = m.Env.PyObject_VectorcallMethod(m, f9, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if cP < 1073741824 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
J:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	if aq == bj {
		ad = w
		ae = bj
		af = x
		ag = cN
		goto ag
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto aq
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	if g == cV {
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if l == 0 {
		D = w
		E = x
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		D = w
		E = x
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 == 0 {
		ez = w
		eA = x
		goto al
	}
	D = w
	E = x
	goto c
bp:
	bi = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cR = bi
br:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto J
bq:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ
	goto br
be:
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		D = er
		E = 0
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	aZ = 0
	if ey != 0 {
		D = aZ
		E = aZ
		goto c
	}
	ez = aZ
	eA = aZ
	goto al
ar:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(av)+92))
	z = *(*int32)(unsafe.Add(a, uint32(es)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(es))) = bN
	if z == bN {
		goto bs
	}
	g5 = m.G5
	if z != g5 {
		goto bt
	}
bs:
	if z == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto m
bd:
	gn = m.G63
	bv = 0
	if T == bv {
		e = bv
		goto as
	}
	Q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gn)))
	if Q == C {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if do&67108864 == 0 {
		goto bu
	}
	gq = Fn3811(m, Q, C)
	a = m.M
	bz = gq
at:
	if bz != 0 {
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bA = gy
bv:
	if bA == 0 {
		e = bv
		goto as
	}
	dt = bA
bw:
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	e = gz
as:
	gA = m.G64
	R = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = m.G65
	if e == R {
		goto M
	}
	t = *(*int32)(unsafe.Add(a, uint32(gB)))
	if e == t {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+84))
	if -1 < gD {
		goto au
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gE&64 == 0 {
		goto au
	}
	if R == 0 {
		goto bx
	}
	at = 1
	if e == R {
		q = at
		goto b
	}
	if e == t {
		q = at
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bB != 0 {
		goto by
	}
	bC = e
bz:
	if bC == 0 {
		goto bA
	}
	du = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if du != R {
		bC = du
		goto bz
	}
	q = at
b:
	aL = q
N:
	dD = aL
bB:
	if dD == 0 {
		goto bC
	}
M:
	dE = m.G1
	Fn3792(m, dE+3213, 1270, dE+969)
	a = m.M
	Fn3793(m, k, b+148, b+152, b+156)
	a = m.M
	dF = m.Env.PyThreadState_Get(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aN == 0 {
		goto av
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if gK == U {
		goto av
	}
	gL = m.Env.PyException_SetTraceback(m, aN, U)
	a = m.M
av:
	aO = *(*int32)(unsafe.Add(a, uint32(dF)+88))
	*(*int32)(unsafe.Add(a, uint32(dF)+88)) = aN
	if aO == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	if aM == 0 {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dI {
		goto P
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dJ
	if dJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	aP = 1276
	au = 0
	aQ = b + 156
	aR = b + 152
	aS = b + 148
	if U == au {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	Y = aQ
	Z = au
	aa = aR
	ab = aP
	ac = aS
	goto e
am:
	gj = m.Env.PyErr_GivenExceptionMatches(m, f, O)
	a = m.M
	if gj == 0 {
		goto bD
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)+88))
	P = gk
	goto F
a8:
	df = 1
	if f == s {
		p = df
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if br == 0 {
		goto bE
	}
	dg = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 1 <= dg {
		goto bF
	}
	aK = 0
	goto G
bb:
	gg = m.G14
	if O == gg {
		p = as
		goto a
	}
	bq = f
bG:
	if bq == 0 {
		goto bH
	}
	de = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if de != s {
		bq = de
		goto bG
	}
	p = as
	goto a
a9:
	dc = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if !(1 <= dc) {
		aK = 0
		goto G
	}
	bn = bl + 16
	bo = dc + -1
bI:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = base.B2i32(dd == O) | base.B2i32(dd == s)
	if bp != 0 {
		p = bp
		goto a
	}
	if bo != 0 {
		bn = bn + 4
		bo = bo + -1
		goto bI
	}
	p = bp
	goto a
bH:
	gh = m.G14
	aK = base.B2i32(s == gh)
	goto G
bE:
	bu = f
bJ:
	if bu == 0 {
		goto bK
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if dj != s {
		bu = dj
		goto bJ
	}
	p = df
	goto a
bF:
	bs = br + 16
	bt = dg + -1
bL:
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	di = base.B2i32(dh == s)
	if dh == s {
		p = di
		goto a
	}
	if bt != 0 {
		bs = bs + 4
		bt = bt + -1
		goto bL
	}
	p = di
	goto a
bK:
	gi = m.G14
	p = base.B2i32(s == gi)
	goto a
bD:
	gl = m.Env.PyErr_GivenExceptionMatches(m, f, s)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(k)+88))
	T = gm
	dk = gl
	goto bc
o:
	d2 = m.G1
	Fn3792(m, d2+3213, 1270, d2+969)
	a = m.M
	Fn3793(m, k, b+156, b+152, b+148)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bM:
	gZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[63])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if d5 == 0 {
		goto bN
	}
	g1 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	u = g1
bO:
	if u == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aV = m.Env.PyObject_VectorcallMethod(m, g4, b+112, int32(-2147483646), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto Q
	}
	bM = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		d9 = bM
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8
bQ:
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if aV == 0 {
		goto ar
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aW == 0 {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aX == ej {
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto i
bu:
	gr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if -1 < gs {
		goto p
	}
	if -1 < do {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if gt&1073741824 == 0 {
		goto p
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gu&64 == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if bw == 0 {
		goto bR
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if dp < 1 {
		dt = T
		goto bw
	}
	bx = bw + 16
	dq = dp
bS:
	gv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if gv == C {
		goto o
	}
	dr = dq + -1
	if dr == 0 {
		bA = T
		goto bv
	}
	bx = bx + 4
	dq = dr
	goto bS
p:
	gx = m.Env.PyErr_GivenExceptionMatches(m, Q, C)
	a = m.M
	bz = gx
	goto at
bR:
	by = Q
bT:
	if by == 0 {
		goto bU
	}
	ds = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if ds == C {
		goto o
	}
	by = ds
	goto bT
bU:
	gw = m.G14
	bz = base.B2i32(C == gw)
	goto at
bC:
	gM = m.G71
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = Fn3791(m, k, gN)
	a = m.M
	if gO != 0 {
		goto bV
	}
	dM = 0
	eU = dM
	eV = dM
	eW = 1270
	goto ah
au:
	gI = m.Env.PyErr_GivenExceptionMatches(m, e, R)
	a = m.M
	if gI != 0 {
		goto M
	}
	gJ = m.Env.PyErr_GivenExceptionMatches(m, e, t)
	a = m.M
	dD = gJ
	goto bB
bx:
	dy = 1
	if e == t {
		q = dy
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bH == 0 {
		goto bW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if 1 <= dz {
		goto bX
	}
	aL = 0
	goto N
bA:
	gF = m.G14
	if R == gF {
		q = at
		goto b
	}
	bG = e
bY:
	if bG == 0 {
		goto bZ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if dx != t {
		bG = dx
		goto bY
	}
	q = at
	goto b
by:
	dv = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if !(1 <= dv) {
		aL = 0
		goto N
	}
	bD = bB + 16
	bE = dv + -1
b0:
	dw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = base.B2i32(dw == R) | base.B2i32(dw == t)
	if bF != 0 {
		q = bF
		goto b
	}
	if bE != 0 {
		bD = bD + 4
		bE = bE + -1
		goto b0
	}
	q = bF
	goto b
bZ:
	gG = m.G14
	aL = base.B2i32(t == gG)
	goto N
bW:
	bK = e
b1:
	if bK == 0 {
		goto b2
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dC != t {
		bK = dC
		goto b1
	}
	q = dy
	goto b
bX:
	bI = bH + 16
	bJ = dz + -1
b3:
	dA = *(*int32)(unsafe.Add(a, uint32(bI)))
	dB = base.B2i32(dA == t)
	if dA == t {
		q = dB
		goto b
	}
	if bJ != 0 {
		bI = bI + 4
		bJ = bJ + -1
		goto b3
	}
	q = dB
	goto b
b2:
	gH = m.G14
	q = base.B2i32(t == gH)
	goto b
bV:
	dN = m.G1
	Fn3792(m, dN+3213, 1270, dN+969)
	a = m.M
	Fn3793(m, k, b+156, b+152, b+148)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
b4:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	dQ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, gQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto az
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aT == 0 {
		goto b6
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dT {
		goto aA
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dU
	if dU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto aC
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	gS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3770(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	goto i
b6:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn3987(m, aU, b+136, b+140, b+144)
	a = m.M
	Fn3793(m, aU, b+124, b+128, b+132)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto aD
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3794(m, aU, gT, gU, gV)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3838(m, aU, gW, gX, gY)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	Y = b + 144
	Z = i
	aa = b + 140
	ab = 1278
	ac = b + 136
	goto e
bN:
	g2 = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	u = g2
	goto bO
bt:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ev {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ev + 1
b7:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aw != 0 {
		goto b8
	}
	bP = 0
aE:
	V = bP
	W = bO
	bQ = z
	goto ai
b8:
	ew = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ew {
		bP = aw
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew + 1
	bP = aw
	goto aE
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, b, bz, fn, aM, bA, a2, bB, a3, bC, a4, fo, fp, a5, bD, a6 int32
	var bE, aN, fq, fr, fs, a7, ft, fu, bF, a8, a9, bG, fv, bH, bI, ba int32
	var P, Q, fw, fx, fy, fz, bJ, fA, bK, e, c, fB, bL, fC, fD, bM int32
	var bN, bO, bP, fE, fF, bb, d, bQ, bR, bS, bT, bU, fG, bV, fH, bc int32
	var fI, Y, bW, bX, fJ, fK, fL, bY, r, fM, bZ, fN, b0, fO, fP, l int32
	var bd, b1, b2, fQ, b3, fR, b4, fS, fT, v, aO, fU, b5, fV, b6, fW int32
	var fX, x, aP, fY, fZ, be, bf, b7, b8, b9, ca, cb, cc, R, y, f0 int32
	var z, cd, A, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aQ, co, cp int32
	var cq, cr, cs, f1, ct, f2, cu, f3, f4, cv, cw, cx, cy, f5, cz, f6 int32
	var cA, f7, f8, n, cB, cC, cD, f9, ga, bg, aR, cE, bh, cF, cG, cH int32
	var cI, cJ, gb, cK, gc, cL, gd, ge, k, gf, gg, gh, Z, cM, aS, cN int32
	var gi, cO, gj, gk, gl, bi, aT, cP, cQ, cR, cS, cT, cU, gm, gn, aU int32
	var f, cV, cW, gp, cX, gq, bj, gr, aa, cY, cZ, gs, gt, gu, c0, s int32
	var gv, c1, gw, c2, gx, gy, o, c3, c4, gz, c5, gA, c6, gB, gC, w int32
	var c7, gD, c8, gE, c9, gF, gG, B, da, db, dc, dd, gH, gI, bk, bl int32
	var de, df, dg, dh, di, C, S, dj, gJ, D, dk, E, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, aV, dv, dw, dx, dy, gK, dz, gL, dA, gM int32
	var gN, dB, dC, dD, dE, gO, dF, gP, dG, gQ, gR, p, dH, dI, gS, gT int32
	var bm, aW, dJ, bn, dK, dL, dM, dN, dO, gU, dP, gV, dQ, gW, gX, F int32
	var gY, gZ, g0, dR, dS, dT, dU, g1, g2, dV, t, dW, dX, g3, dY, g4 int32
	var bo, g5, ab, dZ, d0, g6, g7, g8, d1, u, g9, d2, ha, d3, hb, hc int32
	var q, d4, d5, hd, d6, he, d7, hf, hg, G, d8, d9, ea, eb, ec, ed int32
	var hh, hi, bp, bq, ee, ef, eg, eh, ei, T, ej, H, hj, hk, I, ek int32
	var J, el, em, en, eo, ep, eq, er, es, br, et, eu, ev, hl, ew, hm int32
	var ex, hn, ho, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, U, V int32
	var W, X, eJ, eK, eL, eM, eN, eO, eP, ac, eQ, eR, eS, eT, bs, bt int32
	var bu, bv, bw, bx, by, ad, ae, af, ag, ah, ai, aj, eU, eV, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, eW, eX, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, eY, eZ, K, L, N, O, e0, e1, e2, e3 int32
	var e4, e5, g, h, i, j, e6, aG, aH, aI, aJ, e7, e8, e9, fa, fb int32
	var fc, aX, fd, fe, aY, ff, fg, aK, aZ, hp, hq, hr, a0, fh, fi, a1 int32
	var fj, fk, fl, aL int32
	var hs int64
	_, _ = fs, hr
	fm = m.G0
	b = fm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bz = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	hs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto c
	}
	if aM == 0 {
		goto z
	}
	bA = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto A
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 24710
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+98279, b)
	a = m.M
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto l
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	fl = m.G1
	Fn4344(m, fl+69119, 40, fl+1095)
	a = m.M
	aL = 0
e:
	m.G0 = b + 96
	return aL
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 == 0 {
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fh {
		goto d
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi
	if fi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 24710
	hp = m.G10
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, aZ+98279, b+32)
	a = m.M
	goto c
ar:
	aK = P + 2
	goto b
as:
	aK = P + 3
	goto b
f:
	fA = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[70])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if bL == 0 {
		goto at
	}
	fC = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, e)
	a = m.M
	bM = fC
au:
	bN = 0
	if bN <= bM {
		goto av
	}
	bS = 0
	bT = 41
aw:
	bU = 0
	g = bS
	h = bU
	i = bU
	j = bT
a:
	e6 = m.G1
	Fn4344(m, e6+69119, j, e6+1095)
	a = m.M
	aG = g
	aH = h
	aI = i
	aJ = bN
ax:
	if aH == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if aI == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	if aG == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fd {
		goto p
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fe
	if fe != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		aL = aJ
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		aL = aJ
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		aL = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aL = aJ
	goto e
B:
	bF = (2 - l2) & 3
	if bF == 0 {
		ba = l2
		goto ay
	}
	a8 = l2
	a9 = b + 56 + l2<<2
	bG = bF
az:
	fv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fv == 0 {
		aK = a8
		goto b
	}
	bH = a8 + 1
	bI = bG + -1
	if bI != 0 {
		a8 = bH
		a9 = a9 + 4
		bG = bI
		goto az
	}
	ba = bH
ay:
	if uint32(l2+1) < 3 {
		goto f
	}
	P = ba
	Q = b + 56 + ba<<2
aA:
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fw == 0 {
		aK = P
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fx != 0 {
		goto aB
	}
	aK = P + 1
	goto b
ao:
	a7 = 0
	ft = m.G1
	fu = Fn4471(m, l3, bA, b+64, a7, b+56, l2, aM, ft+69317, a7)
	a = m.M
	if fu < a7 {
		goto c
	}
	goto B
z:
	if l2 != 2 {
		goto aq
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	goto f
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bC + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = 0
	fo = m.G1
	fp = Fn4471(m, l3, bA, b+64, a4, b+56, l2, aM, fo+69317, a4)
	a = m.M
	if fp < a4 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto A
aB:
	fy = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fy == 0 {
		goto ar
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fz == 0 {
		goto as
	}
	bJ = P + 4
	if bJ != 2 {
		P = bJ
		Q = Q + 16
		goto aA
	}
	goto f
at:
	fD = m.Env.PyObject_SetAttr(m, c, bK, e)
	a = m.M
	bM = fD
	goto au
aG:
	fG = m.G5
	if d == fG {
		goto g
	}
	bV = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[71])))
	bc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[72])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		r = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW + 1
	r = Y
C:
	fM = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[73])))
	fN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b0 == 0 {
		goto aI
	}
	fO = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, r, bZ)
	a = m.M
	l = fO
aJ:
	if l != 0 {
		goto aK
	}
	bd = 0
	d8 = bd
	d9 = bd
	ea = r
	eb = bd
	ec = 45
aL:
	ed = 0
	ad = d8
	ae = d9
	af = ea
	ag = eb
	ah = ec
	ai = ed
	aj = ed
D:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eU {
		ak = ad
		al = ae
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eV
	if eV != 0 {
		ak = ad
		al = ae
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ak = ad
	al = ae
	am = ag
	an = ah
	ao = ai
	ap = aj
q:
	if ao == 0 {
		aw = ak
		ax = al
		ay = am
		az = an
		aA = ap
		goto r
	}
	aq = ak
	ar = al
	as = am
	at = an
	au = ao
	av = ap
E:
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		aw = aq
		ax = ar
		ay = as
		az = at
		aA = av
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		aw = aq
		ax = ar
		ay = as
		az = at
		aA = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = av
r:
	if aA == 0 {
		K = aw
		L = ax
		N = ay
		O = az
		goto s
	}
	aB = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
F:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		K = aB
		L = aC
		N = aD
		O = aE
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		K = aB
		L = aC
		N = aD
		O = aE
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	K = aB
	L = aC
	N = aD
	O = aE
s:
	if N == 0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e1
	if e1 != 0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e2 = K
	e3 = L
	e4 = N
	e5 = O
aM:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	g = e2
	h = d
	i = e3
	j = e5
	goto a
av:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
aN:
	bP = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bb = 0
	d = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483646), bb)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if d != 0 {
		goto aG
	}
	bS = bb
	bT = 43
	goto aw
H:
	g = bb
	h = d
	i = 0
	j = 45
	goto a
I:
	if bu == 0 {
		ak = bs
		al = bt
		am = bv
		an = bw
		ao = bx
		ap = by
		goto q
	}
	ad = bs
	ae = bt
	af = bu
	ag = bv
	ah = bw
	ai = bx
	aj = by
	goto D
J:
	eR = 0
	if ac == eR {
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eS {
		goto t
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eT
	if eT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	bs = eQ
	bt = eL
	bu = eM
	bv = eR
	bw = eN
	bx = eO
	by = eP
	goto I
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eJ {
		g = U
		h = d
		i = V
		j = X
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eK
	if eK != 0 {
		g = U
		h = d
		i = V
		j = X
		goto a
	}
	e2 = U
	e3 = V
	e4 = W
	e5 = X
	goto aM
K:
	U = eG
	V = 0
	W = eH
	X = eI
	goto h
L:
	eG = eF
	eH = k
	eI = 48
	goto K
M:
	g = t
	h = d
	i = f
	j = 59
	goto a
i:
	eB = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < eC {
		eE = eB
		goto aO
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC + 1
	eE = eD
aO:
	aG = t
	aH = d
	aI = f
	aJ = eE
	goto ax
aP:
	hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hi = m.G43
	if hh == hi {
		goto aQ
	}
	ei = b + 64 | 4
	T = q
	ej = -2147483647
	H = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hk = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[76])))
	if I == 0 {
		et = T
		eu = G
		ev = H
		goto aS
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ek + 1
aT:
	J = m.Env.PyObject_Vectorcall(m, T, ei, ej, I)
	a = m.M
	if H == 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		goto u
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < er {
		goto P
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = es
	if es != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if J != 0 {
		goto aU
	}
	br = 0
	et = br
	eu = br
	ev = br
aS:
	eL = f
	eM = et
	eN = 59
	eO = 0
	eP = eu
	ac = ev
	eQ = t
	goto J
g:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + 1
aV:
	cU = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = 0
	f = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), aU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if f != 0 {
		goto aW
	}
	g = aU
	h = d
	i = 0
	j = 50
	goto a
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aX
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bX, fK)
	a = m.M
	if fL == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bY = Fn4347(m, bc)
	a = m.M
	if bY == 0 {
		goto H
	}
	r = bY
	goto C
aI:
	fP = m.Env.PyObject_GetAttr(m, r, bZ)
	a = m.M
	l = fP
	goto aJ
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	fQ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[78])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b4 == 0 {
		goto aY
	}
	fS = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	v = fS
aZ:
	if v != 0 {
		goto a0
	}
	aO = 0
	aq = aO
	ar = aO
	as = aO
	at = 45
	au = l
	av = aO
	goto E
aY:
	fT = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	v = fT
	goto aZ
a0:
	fU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[79])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b6 == 0 {
		goto a1
	}
	fW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	x = fW
a2:
	if x != 0 {
		goto a3
	}
	aP = 0
	ad = aP
	ae = aP
	af = v
	ag = aP
	ah = 46
	ai = l
	aj = aP
	goto D
a1:
	fX = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	x = fX
	goto a2
a3:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fZ = m.G43
	if fY == fZ {
		goto a4
	}
	cb = b + 68
	cc = -2147483648
	R = l
	y = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	f0 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[80])))
	if z == 0 {
		co = v
		cp = R
		cq = x
		cr = y
		goto a6
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cd + 1
a7:
	A = m.Env.PyObject_Vectorcall(m, R, cb, cc, z)
	a = m.M
	if y == 0 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	if A != 0 {
		goto a8
	}
	aQ = 0
	co = aQ
	cp = aQ
	cq = aQ
	cr = aQ
a6:
	cs = 0
	eL = cs
	eM = co
	eN = 45
	eO = cp
	eP = cq
	ac = cr
	eQ = cs
	goto J
a4:
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b7 + 1
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b8 + 1
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cb = b + 64
	cc = 1
	R = be
	y = bf
	goto a5
a8:
	f1 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[81])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f2)+76))
	if cu == 0 {
		goto bb
	}
	f3 = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, A)
	a = m.M
	cv = f3
bc:
	cw = 0
	if cw <= cv {
		goto bd
	}
	eG = cw
	eH = A
	eI = 45
	goto K
bb:
	f4 = m.Env.PyObject_SetAttr(m, c, ct, A)
	a = m.M
	cv = f4
	goto bc
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	f5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[81])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cA == 0 {
		goto be
	}
	f7 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	n = f7
bf:
	cB = 47
	if n != 0 {
		goto bg
	}
	cC = 0
	g = cC
	h = d
	i = cC
	j = cB
	goto a
be:
	f8 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	n = f8
	goto bf
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cD + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bg = 0
	aR = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), bg)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto w
	}
	bh = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		cG = bh
		goto bi
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF
bi:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aR == 0 {
		g = bg
		h = d
		i = 0
		j = cB
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	gb = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[83])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cL == 0 {
		goto bj
	}
	gd = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	k = gd
bk:
	if k != 0 {
		goto bl
	}
	g = bg
	h = d
	i = 0
	j = 48
	goto a
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	k = ge
	goto bk
bl:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gg = m.G20
	gh = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[74])))
	if gf != gg {
		goto bm
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cM <= aS {
		goto Z
	}
	if aS <= cM>>1 {
		goto Z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS + 1
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+aS<<2))) = Z
j:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto g
bm:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bi = 0
	aT = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483646), bi)
	a = m.M
	if aT == bi {
		eF = bi
		goto L
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cP {
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ
	if cQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto j
Z:
	cO = 0
	gj = m.Env.PyList_Append(m, k, Z)
	a = m.M
	if cO <= gj {
		goto j
	}
	eF = cO
	goto L
aW:
	gp = m.G5
	if f == gp {
		goto k
	}
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[71])))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[72])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bj, gr)
	a = m.M
	if aa == 0 {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		s = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY + 1
	s = aa
aa:
	gv = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[73])))
	gw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c2 == 0 {
		goto bp
	}
	gx = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	o = gx
bq:
	if o != 0 {
		goto br
	}
	da = 52
	db = s
	dc = 0
bs:
	dd = 0
	aq = dd
	ar = f
	as = dd
	at = da
	au = db
	av = dc
	goto E
k:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
bt:
	dU = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dV = 0
	t = m.Env.PyObject_VectorcallMethod(m, g2, b+64, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if t != 0 {
		goto bu
	}
	g = dV
	h = d
	i = f
	j = 57
	goto a
bo:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto ac
	}
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cZ, gt)
	a = m.M
	if gu != 0 {
		goto bv
	}
	g = aU
	h = d
	i = f
	j = 52
	goto a
ac:
	c0 = Fn4347(m, bj)
	a = m.M
	if c0 != 0 {
		s = c0
		goto aa
	}
	g = aU
	h = d
	i = f
	j = 52
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bp:
	gy = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	o = gy
	goto bq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gI = m.G43
	if gH == gI {
		goto bx
	}
	di = b + 68
	C = 0
	S = o
	dj = -2147483648
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	gJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[80])))
	if D != 0 {
		goto bz
	}
	dv = B
	dw = C
	dx = w
	dy = S
bA:
	bs = 0
	bt = f
	bu = dv
	bv = dw
	bw = 52
	bx = dx
	by = dy
	goto I
br:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	gz = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[78])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if c6 == 0 {
		goto bB
	}
	gB = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	w = gB
bC:
	if w != 0 {
		goto bD
	}
	c7 = 0
	aB = c7
	aC = f
	aD = c7
	aE = 52
	aF = o
	goto F
bB:
	gC = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	w = gC
	goto bC
bD:
	gD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[79])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if c9 == 0 {
		goto bE
	}
	gF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	B = gF
bF:
	if B != 0 {
		goto bw
	}
	da = 53
	db = w
	dc = o
	goto bs
bE:
	gG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	B = gG
	goto bF
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < de {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = de + 1
bG:
	df = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < df {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = df + 1
bH:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	di = b + 64
	C = bl
	S = bk
	dj = 1
	goto by
bI:
	gK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[86])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+76))
	if dA == 0 {
		goto bJ
	}
	gM = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, E)
	a = m.M
	dB = gM
bK:
	dC = 0
	if dC <= dB {
		goto bL
	}
	U = dC
	V = f
	W = E
	X = 52
	goto h
bz:
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dk + 1
bM:
	E = m.Env.PyObject_Vectorcall(m, S, di, dj, D)
	a = m.M
	if C == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	if E != 0 {
		goto bI
	}
	aV = 0
	dv = aV
	dw = aV
	dx = aV
	dy = aV
	goto bA
bJ:
	gN = m.Env.PyObject_SetAttr(m, c, dz, E)
	a = m.M
	dB = gN
	goto bK
bL:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	gO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[86])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dG == 0 {
		goto bN
	}
	gQ = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	p = gQ
bO:
	dH = 54
	if p != 0 {
		goto bP
	}
	g = 0
	h = d
	i = f
	j = dH
	goto a
bN:
	gR = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	p = gR
	goto bO
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dI + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = 0
	aW = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), bm)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		goto y
	}
	bn = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		dL = bn
		goto bR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK
bR:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if aW == 0 {
		g = bm
		h = d
		i = f
		j = dH
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dN {
		goto ak
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dO
	if dO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	gU = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[83])))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dQ == 0 {
		goto bS
	}
	gW = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	F = gW
bT:
	if F != 0 {
		goto bU
	}
	g = bm
	h = d
	i = f
	j = 55
	goto a
bS:
	gX = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	F = gX
	goto bT
bU:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[77])))
	g0 = Fn4480(m, F, gZ)
	a = m.M
	if g0 == -1 {
		U = 0
		V = f
		W = F
		X = 55
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto k
bu:
	g3 = m.G5
	if t == g3 {
		goto i
	}
	dY = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[71])))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[72])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bo, g5)
	a = m.M
	if ab == 0 {
		goto bV
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dZ {
		u = ab
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dZ + 1
	u = ab
al:
	g9 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87])))
	ha = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if d3 == 0 {
		goto bW
	}
	hb = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, u, d2)
	a = m.M
	q = hb
bX:
	if q != 0 {
		goto bY
	}
	aB = t
	aC = f
	aD = 0
	aE = 59
	aF = u
	goto F
bV:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bZ
	}
	g6 = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d0, g7)
	a = m.M
	if g8 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	d1 = Fn4347(m, bo)
	a = m.M
	if d1 == 0 {
		goto M
	}
	u = d1
	goto al
bW:
	hc = m.Env.PyObject_GetAttr(m, u, d2)
	a = m.M
	q = hc
	goto bX
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	hd = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[79])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if d7 == 0 {
		goto b0
	}
	hf = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	G = hf
b1:
	if G != 0 {
		goto aP
	}
	d8 = t
	d9 = f
	ea = q
	eb = 0
	ec = 62
	goto aL
b0:
	hg = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	G = hg
	goto b1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	ei = b + 64
	T = bp
	ej = 2
	H = bq
	goto aR
aU:
	hl = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[88])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hm)+76))
	if ex == 0 {
		goto b4
	}
	hn = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, c, ew, J)
	a = m.M
	ey = hn
b5:
	if 0 <= ey {
		goto b6
	}
	U = t
	V = f
	W = J
	X = 59
	goto h
b4:
	ho = m.Env.PyObject_SetAttr(m, c, ew, J)
	a = m.M
	ey = ho
	goto b5
b6:
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto i
}
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, eJ, b, c, eK, eL, bf, eM, eN, eO, eP, x, bg, eQ, eR, eS int32
	var bh, bi, eT, eU, s, bj, bk, bl, L, eV, bm, bn, A, eW, bo, bp int32
	var bq, d, eX, br, bs, B, bt, bu, bv, ai, eY, bw, C, eZ, aj, aJ int32
	var bx, by, bz, bA, N, W, bB, bC, bD, X, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, e0, aK, D, e1, bO, aL, bP, aM, bQ, e2, h, i int32
	var j, bR, bS, e3, aN, e4, Y, bT, bU, e5, e6, e7, bV, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, bW, e8, e9, bX, bY, fa, fb, y, fc, fd int32
	var bZ, fe, ff, fg, fh, q, b0, fi, aX, fj, b1, fk, fl, b2, fm, fn int32
	var fo, fp, b3, Z, b4, b5, fq, fr, ak, al, b6, b7, b8, b9, O, aa int32
	var ca, cb, t, cc, cd, ce, cf, cg, ch, z, fs, ci, cj, E, ft, ck int32
	var cl, fu, fv, cm, u, fw, cn, co, F, cp, cq, cr, am, fx, G, cs int32
	var fy, an, aY, ct, cu, cv, cw, ab, P, cx, cy, cz, o, cA, cB, cC int32
	var cD, cE, cF, cG, fz, aZ, H, fA, cH, a0, cI, a1, cJ, fB, ac, ad int32
	var ae, fC, cK, fD, cL, fE, cM, cN, ao, fF, cO, af, fG, fH, cP, fI int32
	var fJ, cQ, cR, ap, cS, cT, fK, fL, fM, fN, a2, Q, v, aq, r, a3 int32
	var I, J, R, cU, ar, cV, cW, cX, cY, cZ, c0, c1, fO, c2, fP, c3 int32
	var fQ, c4, fR, fS, fT, c5, fU, fV, fW, fX, S, c6, c7, c8, c9, da int32
	var as, db, dc, dd, de, df, dg, fY, dh, fZ, di, f0, dj, f1, f2, f3 int32
	var dk, dl, f4, f5, dm, f6, f7, f8, f9, T, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, a4, ag, a5, K, a6 int32
	var a7, a8, a9, dE, dF, ga, gb, gc, ah, w, dG, dH, dI, dJ, gd, ge int32
	var gf, gg, gh, ba, dK, dL, gi, gj, gk, gl, bb, k, l, g, e, f int32
	var at, dM, dN, au, dO, dP, dQ, dR, av, dS, dT, dU, gm, gn, gp, U int32
	var gq, dV, gr, gs, gt, dW, gu, gv, gw, gx, p, dX, dY, dZ, d0, gy int32
	var gz, gA, gB, gC, bc, d1, d2, gD, gE, gF, gG, bd, d3, aw, d4, d5 int32
	var d6, d7, ax, d8, d9, ay, ea, eb, ec, az, ed, ee, ef, aA, eg, eh int32
	var ei, aB, ej, ek, el, em, en, eo, ep, gH, aC, gI, gJ, gK, gL, aD int32
	var eq, er, es, et, eu, n, aE, ev, ew, aF, ex, ey, aG, ez, eA, gM int32
	var eB, eC, eD, gN, be, gO, eE, eF, aH, eG, eH, gP, eI int32
	var aI int64
	_, _ = eS, fg
	V = 0
	eJ = m.G0
	b = eJ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eK {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		eI = V
	}
aD:
	m.G0 = b + 48
	return eI
L:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eI = gP
	goto aD
M:
	gO = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(gO)+40))
	if eE == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	if eF == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eF
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eG {
		goto g
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eH
	if eH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto L
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6828(m, l0)
	a = m.M
	goto L
c:
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		goto d
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = eD + 1
	goto d
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ev {
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ew
	if ew != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
h:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aF == 0 {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto i
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG == 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eA
	if eA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gM == 0 {
		goto d
	}
	Fn7084(m, 0)
	a = m.M
	eB = m.G1
	Fn6817(m, eB+33379, n, eB+2180)
	a = m.M
	goto d
O:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto c
aE:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6772(m, gH)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	gI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6772(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6772(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	Fn7097(m, l1, a4, a6, a9)
	a = m.M
	Fn6772(m, a7)
	a = m.M
	Fn6772(m, a5)
	a = m.M
	Fn6772(m, a8)
	a = m.M
	if K == aC {
		goto c
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[89])))
	aD = Fn6854(m, K, gL, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if aD != 0 {
		goto aF
	}
	n = 108
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	dU = m.G1
	Fn6817(m, dU+33342, 108, dU+2180)
	a = m.M
	Fn7085(m, l1, b+32, b+40, b+36)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gp
	U = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if U == 0 {
		goto o
	}
	gq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gq)+64))
	if dV != 0 {
		goto aG
	}
	gr = m.Env.PyObject_Call(m, g, U, int32(0))
	a = m.M
	p = gr
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto S
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d0
	if d0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if p == 0 {
		goto o
	}
	gy = m.G31
	if p == gy {
		goto T
	}
	gz = m.G30
	if p == gz {
		goto T
	}
	gA = m.G5
	if p != gA {
		goto aH
	}
T:
	gB = m.G31
	bc = base.B2i32(p == gB)
aI:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if bc < 0 {
		goto o
	}
	if bc != 0 {
		goto aJ
	}
	gD = m.Env.PyThreadState_Get(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6845(m, gD, gE, gF, gG)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
o:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = l
	if aw == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ax = 108
	if f == 0 {
		n = ax
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		n = ax
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d9
	if d9 != 0 {
		n = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ax
	goto b
V:
	Fn6772(m, dE)
	a = m.M
	Fn6772(m, dC)
	a = m.M
	Fn6772(m, dD)
	a = m.M
	dF = m.G1
	Fn6817(m, dF+33342, 109, dF+2180)
	a = m.M
	Fn7085(m, l1, b+36, b+40, b+32)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gc
	ah = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if ah == 0 {
		goto r
	}
	w = Fn6854(m, ag, ah, 0)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		goto X
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dJ
	if dJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if w == 0 {
		goto r
	}
	gd = m.G31
	if w == gd {
		goto Y
	}
	ge = m.G30
	if w == ge {
		goto Y
	}
	gf = m.G5
	if w != gf {
		goto aK
	}
Y:
	gg = m.G31
	ba = base.B2i32(w == gg)
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dL
	if dL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	if ba < 0 {
		goto r
	}
	if ba != 0 {
		goto aE
	}
	gi = m.Env.PyThreadState_Get(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6845(m, gi, gj, gk, gl)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
r:
	Fn7097(m, l1, a4, a6, a9)
	a = m.M
	k = 0
	l = a5
	g = K
	e = a7
	f = a8
	goto a
aa:
	dB = 0
	dC = dB
	dD = ds
	a4 = dt
	ag = du
	a5 = dv
	K = dw
	a6 = dx
	a7 = dy
	a8 = dz
	a9 = dA
	dE = dB
	goto V
s:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dr
	ds = dr
	dt = ac
	du = u
	dv = h
	dw = d
	dx = ad
	dy = i
	dz = j
	dA = ae
	goto aa
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fY
	goto d
t:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if T != 0 {
		goto aM
	}
	n = 108
	goto b
aN:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+15237)
	a = m.M
	if f5 != 0 {
		goto ac
	}
	dm = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, r, di, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		T = dm
		goto t
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ac
	}
	f7 = m.G1
	f8 = m.G12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+46857)
	a = m.M
ac:
	T = 0
	goto t
u:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = z
	l = h
	g = d
	e = i
	f = j
	goto a
aO:
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.Env.PyErr_SetObject(m, f3, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto u
v:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a3
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if ar == cV {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	if v == c2 {
		goto f
	}
	fP = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[89])))
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if c4 != 0 {
		goto aP
	}
	fR = m.Env.PyObject_Call(m, v, c3, int32(0))
	a = m.M
	S = fR
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if S != 0 {
		goto aQ
	}
	k = 0
	l = aq
	g = r
	e = I
	f = J
	goto a
af:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if fd != 0 {
		goto aR
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ + 74698
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bZ+63452, b+16)
	a = m.M
	k = 0
	l = h
	g = d
	e = i
	f = j
	goto a
aS:
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetObject(m, fb, bn)
	a = m.M
	n = L
	goto b
z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		n = L
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		n = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = L
	goto b
aT:
	e8 = m.G4
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetObject(m, e9, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aI
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aI
	if l2 != 0 {
		goto aU
	}
	ds = 0
	dt = aT
	du = aU
	dv = aS
	dw = aQ
	dx = aW
	dy = aP
	dz = aR
	dA = aV
	goto aa
aB:
	eL = m.G5
	if l2 == eL {
		goto aV
	}
	bf = 107
	if l2 == 0 {
		n = bf
		goto b
	}
	eM = m.G1
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+30419)
	a = m.M
	n = bf
	goto b
aV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	if x == 0 {
		bg = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bg + 55428
		eQ = m.G15
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
		eS = m.Env.PyErr_Format(m, eR, bg+63452, b)
		a = m.M
		n = 108
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
aW:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	s = m.Env.PyObject_VectorcallMethod(m, eU, b+20, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto ag
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	L = 108
	if s == bl {
		n = L
		goto b
	}
	eV = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[91])))
	A = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if A == 0 {
		goto aS
	}
	eW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if bo != 0 {
		goto aX
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		d = A
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + 1
	d = A
ah:
	eX = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[92])))
	B = m.Env.X_PyType_Lookup(m, br, bs)
	a = m.M
	if B == 0 {
		goto aT
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+136))
	if bu != 0 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	bw = bt
	C = B
a0:
	eZ = m.G43
	if bw == eZ {
		goto a1
	}
	N = 0
	W = C
	bB = b + 24
	bC = -2147483648
a2:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	X = Fn6815(m, W, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if N == bD {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI
	if X == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto aj
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto ak
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bN = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aK = e0
a3:
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if D == 0 {
		goto a4
	}
	e1 = m.G5
	if D != e1 {
		goto a5
	}
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bO != 0 {
		aK = bO
		goto a3
	}
	aL = 0
	h = aL
	i = aL
	j = aL
a6:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[93])))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[94])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aN, e4)
	a = m.M
	if Y == bR {
		goto a7
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	y = Y
	goto af
aX:
	bq = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, A, s, bm)
	a = m.M
	if bq == 0 {
		n = L
		goto b
	}
	d = bq
	goto ah
aY:
	ai = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, B, s, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	if ai == 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bw = eY
	C = ai
	goto a0
a1:
	aj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
a9:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto al
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	N = aJ
	W = aj
	bB = b + 20
	bC = 1
	goto a2
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bP + 1
bb:
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bQ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bQ + 1
bc:
	e2 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	h = D
	i = aM
	j = e2
	goto a6
a7:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto am
	}
	e5 = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bU, e6)
	a = m.M
	if e7 != 0 {
		goto bd
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	k = bV
	l = h
	g = d
	e = i
	f = j
	goto a
am:
	aO = Fn6820(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		y = aO
		goto af
	}
	k = 0
	l = h
	g = d
	e = i
	f = j
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		a2 = l2
		Q = aT
		v = aU
		aq = aS
		r = aQ
		a3 = aW
		I = aP
		J = aR
		R = aV
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	a2 = l2
	Q = aT
	v = aU
	aq = aS
	r = aQ
	a3 = aW
	I = aP
	J = aR
	R = aV
	goto v
aR:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = m.Env.PyDict_Copy(m, fh)
	a = m.M
	if q == 0 {
		k = 0
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)+64))
	if b1 == 0 {
		goto be
	}
	fk = m.G1
	fl = m.Env.Py_EnterRecursiveCall(m, fk+15237)
	a = m.M
	if fl != 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, aX, b0, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		Z = b2
		goto an
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm != 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	fn = m.G1
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+46857)
	a = m.M
	k = q
	l = h
	g = d
	e = i
	f = j
	goto a
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto ao
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fr = m.G43
	if fq == fr {
		goto bf
	}
	O = 0
	aa = y
	ca = bN
	cb = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	t = Fn6815(m, aa, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if O == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto ap
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf
	if cf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto aq
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	if t == z {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[91])))
	E = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if E == 0 {
		goto bh
	}
	ft = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ft)+136))
	if ck != 0 {
		goto bi
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		u = E
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cl + 1
	u = E
ar:
	fw = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[92])))
	F = m.Env.X_PyType_Lookup(m, cn, co)
	a = m.M
	if F == 0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+136))
	if cq != 0 {
		goto bj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cr + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = F
	cs = cp
bl:
	fy = m.G43
	if cs == fy {
		goto bm
	}
	ab = G
	P = 0
	cx = bN
	cy = -2147483648
bn:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	o = Fn6815(m, ab, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if P == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto as
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	if o == cE {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto at
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aZ = fz
bo:
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if H == 0 {
		goto bp
	}
	fA = m.G5
	if H != fA {
		goto bq
	}
bp:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cH != 0 {
		aZ = cH
		goto bo
	}
	a0 = 0
	ac = a0
	ad = a0
	ae = a0
br:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fC = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[95])))
	if cK != fD {
		goto bs
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cL + 1
bt:
	fE = m.G5
	cM = Fn6833(m, o, fE, b+44)
	a = m.M
	if cM != 1 {
		cR = cM
		ap = o
		goto au
	}
	be = o
	goto M
be:
	b3 = m.Env.PyObject_Call(m, aX, b0, q)
	a = m.M
	if b3 == 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	Z = b3
	goto an
bf:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6 + 1
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto av
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	O = ak
	aa = al
	ca = b + 20
	cb = 2
	goto bg
bi:
	cm = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, E, t, ci)
	a = m.M
	if cm == 0 {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	u = cm
	goto ar
bh:
	fu = m.G4
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetObject(m, fv, cj)
	a = m.M
	k = z
	l = h
	g = d
	e = i
	f = j
	goto a
bj:
	am = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, F, t, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	if am == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = am
	cs = fx
	goto bl
bm:
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cu {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cu + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	ab = an
	P = aY
	cx = b + 20
	cy = 1
	goto bn
bq:
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cI + 1
by:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cJ + 1
bz:
	fB = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ac = a1
	ad = H
	ae = fB
	goto br
au:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto ax
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	if cR == 0 {
		goto bA
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = fL
	dD = fK
	a4 = ac
	ag = u
	a5 = h
	K = d
	a6 = ad
	a7 = i
	a8 = j
	a9 = ae
	dE = fM
	goto V
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(cK)+108))
	if cN == 0 {
		goto bB
	}
	ao = m.T0[cN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ao == 0 {
		goto s
	}
	fF = m.Env.PyIter_Check(m, ao)
	a = m.M
	if fF != 0 {
		af = ao
		goto ay
	}
	Fn7102(m, ao)
	a = m.M
	goto s
ay:
	fG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	cP = m.T0[fH].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	if cP != 0 {
		be = af
		goto M
	}
	fI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = Fn6849(m, fI, b+44)
	a = m.M
	if fJ != 0 {
		goto bC
	}
	cQ = 0
bD:
	cR = cQ
	ap = af
	goto au
bB:
	cO = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if cO == 0 {
		goto s
	}
	af = cO
	goto ay
bC:
	cQ = -1
	goto bD
bA:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = fN
	Q = ac
	v = u
	aq = h
	r = d
	a3 = ad
	I = i
	J = j
	R = ae
	goto v
f:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	if as == 0 {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto E
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto F
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	if dg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	if r == dh {
		goto e
	}
	fZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[89])))
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if dj != 0 {
		goto aN
	}
	f1 = m.Env.PyObject_Call(m, r, di, int32(0))
	a = m.M
	T = f1
	goto t
aP:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+15237)
	a = m.M
	if fT != 0 {
		goto az
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, v, c3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		S = c5
		goto ad
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto az
	}
	fV = m.G1
	fW = m.G12
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+46857)
	a = m.M
az:
	S = 0
	goto ad
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c8 {
		goto f
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c9
	if c9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
aM:
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
aK:
	gh = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ba = gh
	goto aL
aJ:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay == 0 {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az == ec {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == ef {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = l
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	if aB == ej {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if e == 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if f == 0 {
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto c
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep == 0 {
		eu = f
		goto O
	}
	goto c
aG:
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+15237)
	a = m.M
	if gt != 0 {
		goto aA
	}
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		p = dW
		goto Q
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto aA
	}
	gv = m.G1
	gw = m.G12
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+46857)
	a = m.M
aA:
	p = 0
	goto Q
aH:
	gC = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bc = gC
	goto aI
aF:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto c
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto c
	}
	eu = aD
	goto O
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dU, b, V, aC, aD, a6, aE, dV, dW, a7, dX, a8, dY, a9, aF int32
	var ba, dZ, bb, d0, bc, aG, bd, d1, be, d2, bf, aH, bg, d3, bh, d4 int32
	var bi, aI, bj, d5, bk, d6, bl, aJ, bm, d7, bn, d8, bo, aK, d9, W int32
	var ea, eb, ec, X, bp, bq, aL, br, ed, Y, ee, bs, ef, eg, eh, E int32
	var ei, bt, bu, ej, bv, ek, el, bw, aM, em, en, J, bx, c, F, Z int32
	var aa, ab, ac, ad, by, bz, eo, aN, ep, K, bA, ae, eq, er, es, af int32
	var bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, ak, bL int32
	var bM, bN, bO, et, eu, ev, bP, r, ew, ex, aO, aP, bQ, bR, bS, bT int32
	var bU, o, y, bV, ey, z, bW, al, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, ez, eA, b7, b8, eB, eC, b9, aQ, eD, ca, cb, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cc, aR, cd, ce, cf, cg, eM, s, ch, ci, e int32
	var eN, cj, eO, ck, eP, eQ, g, cl, eR, eS, cm, cn, co, L, eT, cp int32
	var eU, am, aS, an, ao, cq, ap, d, N, cr, p, q, eV, eW, cs, eX int32
	var aT, ct, aU, cu, cv, aV, aW, cw, cx, eY, eZ, e0, cy, cz, cA, O int32
	var f, cB, cC, G, e1, e2, e3, cD, e4, A, cE, e5, e6, aq, cF, cG int32
	var cH, cI, e7, P, ar, e8, e9, fa, cJ, x, cK, fb, fc, fd, cL, H int32
	var cM, cN, fe, B, cO, ff, fg, as, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var fh, aX, fi, Q, cX, cY, fj, fk, fl, cZ, t, fm, fn, aY, aZ, c0 int32
	var c1, c2, c3, C, I, c4, c5, fo, D, c6, at, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, R, dl, dm, dn, do, dp, dq int32
	var a0, a1, a2, a3, dr, h, i, n, j, k, l, ds, dt, du, dv, dw int32
	var dx, dy, u, v, w, dz, S, T, au, dA, dB, dC, dD, av, dE, dF int32
	var aw, dG, dH, ax, dI, dJ, ay, dK, dL, az, dM, dN, aA, dO, dP, aB int32
	var dQ, dR, U int32
	var a4, fp, fq, fr, fs, ft, fu, dS, dT int64
	var fv float64
	_, _ = ec, es
	a5 = 0
	a4 = 0
	dU = m.G0
	b = dU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	V = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	if l3 == a5 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto i
	}
	if aC == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 57076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 98896
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ae+98279, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	bN = m.G1
	Fn7465(m, bN+57072, 847, bN+1473)
	a = m.M
	U = 0
e:
	m.G0 = b + 144
	return U
H:
	if T == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		U = S
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		U = S
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		U = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	U = S
	goto e
b:
	dz = m.G1
	Fn7465(m, dz+57072, v, dz+1473)
	a = m.M
	S = 0
	T = u
	au = w
	goto H
J:
	u = 0
	v = dy
	w = c
	goto b
K:
	dy = 848
	goto J
w:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G43
	if ew == ex {
		goto an
	}
	bU = b + 96 | 4
	o = 0
	y = r
	bV = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ey = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[100])))
	if z == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aq:
	al = m.Env.PyObject_Vectorcall(m, y, bU, bV, z)
	a = m.M
	if o == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	b3 = 0
	if al != 0 {
		goto ar
	}
	u = b3
	v = 848
	w = c
	goto b
as:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto at
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bO, eu)
	a = m.M
	if ev == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bP = Fn7466(m, aN)
	a = m.M
	if bP == 0 {
		goto K
	}
	r = bP
	goto w
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
au:
	bz = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[101])))
	aN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[102])))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aN, ep)
	a = m.M
	if K == 0 {
		goto as
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		r = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
	r = K
	goto w
F:
	if l2 != 1 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	ed = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Y < 1073741824 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
N:
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = m.G30
	E = *(*int32)(unsafe.Add(a, uint32(eh)))
	if E < 1073741824 {
		goto ax
	}
	ei = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
ay:
	bu = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	ej = *(*int32)(unsafe.Add(a, uint32(bu)))
	aM = ej
az:
	em = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	if 1073741823 < aM {
		goto O
	}
	en = m.G30
	*(*int32)(unsafe.Add(a, uint32(en))) = aM + 1
O:
	J = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bx = m.G5
	c = bx
	F = bx
	Z = J
	aa = J
	ab = J
	ac = J
	goto y
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bp {
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	if bq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
G:
	aE = 0
	dV = m.G1
	dW = Fn7598(m, l3, l1+l2<<2, b+96, aE, b+64, l2, aC, dV+57076, aE)
	a = m.M
	if dW < aE {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 != 0 {
		aF = a7
		goto aA
	}
	dX = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < a8 {
		goto aB
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = a8 + 1
aB:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	aF = a9
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba != 0 {
		aG = ba
		goto aC
	}
	dZ = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bb {
		goto aD
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb + 1
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	aG = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd != 0 {
		aH = bd
		goto aE
	}
	d1 = m.G30
	be = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < be {
		goto aF
	}
	d2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d2))) = be + 1
aF:
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	aH = bf
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg != 0 {
		aI = bg
		goto aG
	}
	d3 = m.G30
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bh {
		goto aH
	}
	d4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d4))) = bh + 1
aH:
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	aI = bi
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj != 0 {
		aJ = bj
		goto aI
	}
	d5 = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bk {
		goto aJ
	}
	d6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d6))) = bk + 1
aJ:
	bl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	aJ = bl
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm != 0 {
		aK = bm
		goto aK
	}
	d7 = m.G30
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto aL
	}
	d8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
aL:
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	aK = bo
aK:
	if l2 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 57076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 98896
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, W+98279, b+32)
	a = m.M
	goto i
al:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	goto G
aw:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	if Y == 1073741823 {
		goto N
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = Y + 2
	goto N
aN:
	bv = m.G30
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	if E < 1073741822 {
		goto aO
	}
	ek = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	goto O
ax:
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto ay
aO:
	el = m.G30
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(el))) = bw
	aM = bw
	goto az
an:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ + 1
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bU = b + 96
	o = aP
	y = aO
	bV = 2
	goto ao
a:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if h == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if j == 0 {
		u = i
		v = k
		w = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		u = i
		v = k
		w = l
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		u = i
		v = k
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = i
	v = k
	w = l
	goto b
A:
	dr = 0
	h = dr
	i = a0
	n = a1
	j = dr
	k = a2
	l = a3
	goto a
R:
	a0 = f
	a1 = d
	a2 = 856
	a3 = e
	goto A
S:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		dq = dn
		goto aR
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	dq = dp
aR:
	S = dq
	T = dl
	au = dm
	goto H
f:
	eN = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[103])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ck == 0 {
		goto aS
	}
	eP = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, ad, cj)
	a = m.M
	g = eP
aT:
	if g != 0 {
		goto aU
	}
	u = b3
	v = 852
	w = e
	goto b
c:
	if s != 0 {
		goto aV
	}
	dy = 851
	goto J
B:
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto aX
	}
	cg = cf
aY:
	eM = m.Env.PyLong_FromLong(m, cg+-1)
	a = m.M
	s = eM
	goto c
ap:
	cc = 848
	aR = 0
	if o == aR {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	b6 = m.G5
	if c == b6 {
		e = b6
		goto f
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[104])))
	b7 = Fn7656(m, c, eA)
	a = m.M
	if !(0 <= b7) {
		u = 0
		v = 849
		w = c
		goto b
	}
	if b7 == 0 {
		dl = 0
		dm = c
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G36
	eC = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[105])))
	if b8 != eB {
		goto aZ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ&1 == 0 {
		goto a0
	}
	eD = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = eD
	goto c
aZ:
	eJ = m.G35
	if b8 != eJ {
		goto a1
	}
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eK = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, float64(-1)))
	a = m.M
	s = eK
	goto c
a0:
	ca = aQ & 2
	cb = int32(uint32(aQ) >> 3)
	if cb == 1 {
		goto aW
	}
	if cb != 2 {
		goto a2
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dS = ft<<30 | fu
	if ca != 0 {
		goto a3
	}
	dT = dS
a4:
	eE = m.Env.PyLong_FromLongLong(m, dT+-1)
	a = m.M
	s = eE
	goto c
a2:
	eF = m.G36
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	s = eI
	goto c
a3:
	dT = 0 - dS
	goto a4
a1:
	eL = m.Env.PyNumber_Subtract(m, c, b9)
	a = m.M
	s = eL
	goto c
aX:
	cg = 0 - cf
	goto aY
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		e = s
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto f
aS:
	eQ = m.Env.PyObject_GetAttr(m, ad, cj)
	a = m.M
	g = eQ
	goto aT
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = m.G20
	if cl == eR {
		goto a5
	}
	eS = m.G21
	if cl != eS {
		goto a6
	}
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm <= 1073741823 {
		goto a7
	}
	ap = 0
	d = g
	N = 0
C:
	cr = b + 100
	p = 0
	q = ap
g:
	if N != 0 {
		goto a8
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eV != eW {
		goto a9
	}
	if cs <= q {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eX+q<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ct < 1073741824 {
		cv = ct
		aV = aT
		goto U
	}
	aW = aT
V:
	O = q + 1
	f = aW
ba:
	if p == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	G = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[106])))
	e3 = m.Env.PyObject_HasAttrWithError(m, f, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = G
		i = f
		n = d
		j = G
		k = 853
		l = e
		goto a
	case 1:
		p = f
		q = O
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	e4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[107])))
	if A == cD {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cE + 1
bc:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[108])))
	aq = m.Env.PyObject_Vectorcall(m, e6, cr, int32(-2147483648), A)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if aq != 0 {
		goto bd
	}
bb:
	h = 0
	i = f
	n = d
	j = G
	k = 854
	l = e
	goto a
X:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	dk = 852
	R = 0
	if L == R {
		u = R
		v = dk
		w = e
		goto b
	}
	h = R
	i = R
	n = L
	j = R
	k = dk
	l = e
	goto a
Z:
	if 1073741823 < aS {
		ap = am
		d = an
		N = ao
		goto C
	}
	cq = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		ap = am
		d = an
		N = ao
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	d = an
	N = ao
	goto C
a6:
	L = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if L == 0 {
		goto X
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cp == 0 {
		goto X
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	am = -1
	aS = eU
	an = L
	ao = cp
	goto Z
a7:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	co = 0
	am = co
	aS = cn
	an = g
	ao = co
	goto Z
h:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dl = p
	dm = e
	goto S
a8:
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cw != 0 {
		O = q
		f = cw
		goto ba
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn7464(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto be
	}
	cy = 0
	h = cy
	i = p
	n = d
	j = cy
	k = 852
	l = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
	aW = aV
	goto V
a9:
	if cs <= q {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cu {
		aW = aU
		goto V
	}
	cv = cu
	aV = aU
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	e7 = m.G1
	P = 855
	ar = m.Env.PyObject_Repr(m, f)
	a = m.M
	if ar == 0 {
		h = 0
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[109])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fa = m.G17
	if e9 == fa {
		x = ar
		goto ac
	}
	cJ = Fn7688(m, ar, e8)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto ac
	}
	h = 0
	i = f
	n = d
	j = G
	k = P
	l = e
	goto a
ac:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	H = Fn7649(m, b+132, 3, fd+16, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if H == 0 {
		h = x
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	fe = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[107])))
	if B == 0 {
		h = 0
		i = f
		n = d
		j = H
		k = P
		l = e
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cO + 1
bf:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[108])))
	as = m.Env.PyObject_Vectorcall(m, fg, cr, int32(-2147483647), B)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if as == 0 {
		cT = 0
		h = cT
		i = f
		n = d
		j = cT
		k = P
		l = e
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	cW = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[112])))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aX, fi)
	a = m.M
	if Q == 0 {
		goto bg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		t = Q
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
	t = Q
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fn = m.G43
	if fm == fn {
		goto bh
	}
	C = 0
	I = t
	c4 = -2147483647
	c5 = b + 96 | 4
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fo = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[113])))
	if D == 0 {
		de = C
		df = I
		goto bj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c6 + 1
bk:
	at = m.Env.PyObject_Vectorcall(m, I, c5, c4, D)
	a = m.M
	if C == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	if at != 0 {
		goto bl
	}
	dd = 0
	de = dd
	df = dd
bj:
	h = de
	i = f
	n = d
	j = df
	k = 856
	l = e
	goto a
bg:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bm
	}
	fj = m.G11
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cY, fk)
	a = m.M
	if fl == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cZ = Fn7466(m, aX)
	a = m.M
	if cZ == 0 {
		goto R
	}
	t = cZ
	goto ah
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	C = aZ
	I = aY
	c4 = 2
	c5 = b + 96
	goto bi
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		p = f
		q = O
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		p = f
		q = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = f
	q = O
	goto g
}
func Fn9430(m *base.Module) int32 {
	a := m.M
	var bs, b, an, c, N, bt, bu, bv, bw, bx, ao, F, by, bz, bA, bB int32
	var bC, bD, ap, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var aq, O, bQ, bR, bS, bT, bU, ar, P, bV, bW, bX, bY, bZ, as, Q int32
	var b0, b1, b2, b3, b4, at, G, b5, b6, b7, b8, b9, ca, au, R, cb int32
	var cc, cd, ce, cf, av, q, cg, ch, ci, cj, ck, cl, cm, aw, H, cn int32
	var co, cp, cq, cr, cs, ax, r, ct, cu, cv, cw, cx, cy, cz, ay, S int32
	var cA, cB, cC, cD, cE, az, T, cF, cG, cH, cI, cJ, aA, U, cK, cL int32
	var cM, cN, cO, aB, h, cP, cQ, cR, aC, cS, cT, cU, cV, aD, I, cW int32
	var cX, cY, cZ, c0, c1, aE, f, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var aF, i, db, dc, dd, de, df, dg, dh, di, aG, V, dj, dk, dl, dm int32
	var dn, aH, W, do, dp, dq, dr, ds, aI, X, dt, du, dv, dw, dx, aJ int32
	var J, dy, dz, dA, dB, dC, dD, aK, s, dE, dF, dG, dH, dI, dJ, dK int32
	var aL, t, dL, dM, dN, dO, dP, dQ, dR, aM, u, dS, dT, dU, dV, dW int32
	var dX, dY, aN, v, dZ, d0, d1, d2, d3, d4, d5, aO, w, d6, d7, d8 int32
	var d9, ea, eb, ec, aP, Y, ed, ee, ef, eg, eh, aQ, K, ei, ej, ek int32
	var el, em, en, aR, d, eo, ep, eq, er, es, et, eu, ev, aS, ew, ex int32
	var ey, ez, aT, x, eA, eB, eC, eD, eE, eF, eG, aU, Z, eH, eI, eJ int32
	var eK, eL, aV, L, eM, aW, eN, eO, eP, eQ, aX, aa, eR, eS, eT, eU int32
	var eV, aY, j, eW, eX, eY, eZ, e0, e1, e2, e3, aZ, y, e4, e5, e6 int32
	var e7, e8, e9, fa, a0, ab, fb, fc, fd, fe, ff, a1, ac, fg, fh, fi int32
	var fj, fk, a2, ad, fl, fm, fn, fo, fp, a3, g, fq, a4, fr, fs, ft int32
	var fu, fv, fw, fx, a5, z, fy, fz, fA, fB, fC, fD, fE, a6, ae, fF int32
	var fG, fH, fI, fJ, a7, A, fK, fL, fM, fN, fO, fP, fQ, a8, af, fR int32
	var fS, fT, fU, fV, a9, ag, fW, fX, fY, fZ, f0, ba, ah, f1, f2, f3 int32
	var f4, f5, bb, k, f6, f7, f8, f9, ga, gb, gc, gd, bc, ai, ge, gf int32
	var gg, gh, gi, bd, l, gj, gk, gl, gm, gn, gp, gq, gr, be, B, gs int32
	var gt, gu, gv, gw, gx, gy, bf, aj, gz, gA, gB, gC, gD, bg, n, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, bh, o, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, bi, p, gU, gV, gW, gX, gY, gZ, g0, g1, bj, C, g2, g3, g4 int32
	var g5, g6, g7, g8, bk, D, g9, ha, hb, hc, hd, he, hf, bl, E, hg int32
	var hh, hi, hj, hk, hl, hm, bm, bn, bo, al, bp, am, bq, br, ak int32
	bs = m.G0
	b = bs - 288
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	ao = Fn9449(m, b+236, b+240, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119]))) = ao
	if ao == 0 {
		goto a
	}
	F = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	ap = Fn9449(m, b+232, b+240, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124]))) = ap
	if ap == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bP
	aq = Fn9449(m, b+228, b+240, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = aq
	if aq == 0 {
		goto a
	}
	O = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126])))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	ar = Fn9449(m, b+224, b+240, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139]))) = ar
	if ar == 0 {
		goto a
	}
	P = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	as = Fn9449(m, b+220, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[128])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	at = Fn9449(m, b+216, b+240, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	au = Fn9449(m, b+212, b+240, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[116])))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	av = Fn9449(m, b+208, b+240, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151]))) = av
	if av == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	aw = Fn9449(m, b+204, b+240, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))) = aw
	if aw == 0 {
		goto a
	}
	H = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	ax = Fn9449(m, b+200, b+240, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	ay = Fn9449(m, b+196, b+240, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	cD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	az = Fn9449(m, b+192, b+240, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[167]))) = az
	if az == 0 {
		goto a
	}
	T = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
	cI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	aA = Fn9449(m, b+188, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[169]))) = aA
	if aA == 0 {
		goto a
	}
	U = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	cN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	aB = Fn9449(m, b+184, b+240, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172]))) = aB
	if aB == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cR
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aC
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	aD = Fn9449(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))) = aD
	if aD == 0 {
		goto a
	}
	I = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[116])))
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	aE = Fn9449(m, b+176, b+240, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[179]))) = aE
	if aE == 0 {
		goto a
	}
	f = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	aF = Fn9449(m, b+172, b+240, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	aG = Fn9449(m, b+168, b+240, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	aH = Fn9449(m, b+164, b+240, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[195]))) = aH
	if aH == 0 {
		goto a
	}
	W = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[189])))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[197])))
	aI = Fn9449(m, b+160, b+240, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[198]))) = aI
	if aI == 0 {
		goto a
	}
	X = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	dw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[200])))
	dx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[201])))
	aJ = Fn9449(m, b+156, b+240, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[202]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[205])))
	aK = Fn9449(m, b+152, b+240, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[206]))) = aK
	if aK == 0 {
		goto a
	}
	s = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	aL = Fn9449(m, b+148, b+240, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212]))) = aL
	if aL == 0 {
		goto a
	}
	t = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	aM = Fn9449(m, b+144, b+240, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	aN = Fn9449(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222]))) = aN
	if aN == 0 {
		goto a
	}
	v = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	aO = Fn9449(m, b+136, b+240, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[229])))
	aP = Fn9449(m, b+132, b+240, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[230]))) = aP
	if aP == 0 {
		goto a
	}
	Y = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[232])))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	aQ = Fn9449(m, b+128, b+240, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[233]))) = aQ
	if aQ == 0 {
		goto a
	}
	K = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	aR = Fn9449(m, b+124, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238]))) = aR
	if aR == 0 {
		goto a
	}
	d = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	aT = Fn9449(m, b+120, b+240, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245]))) = aT
	if aT == 0 {
		goto a
	}
	x = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	aU = Fn9449(m, b+116, b+240, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248]))) = aU
	if aU == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[239])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	aV = Fn9449(m, b+112, b+240, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[250]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eM
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	eN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	eP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252])))
	aX = Fn9449(m, b+108, b+240, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[253]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[255])))
	aY = Fn9449(m, b+104, b+240, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[256]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	aZ = Fn9449(m, b+100, b+240, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	a0 = Fn9449(m, b+96, b+240, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[264])))
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	a1 = Fn9449(m, b+92, b+240, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[265]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[267])))
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	a2 = Fn9449(m, b+88, b+240, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[268]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[270])))
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	a3 = Fn9449(m, b+84, b+240, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[271]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fq
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	a5 = Fn9449(m, b+80, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274]))) = a5
	if a5 == 0 {
		goto a
	}
	z = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	fE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[276])))
	a6 = Fn9449(m, b+76, b+240, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[277]))) = a6
	if a6 == 0 {
		goto a
	}
	ae = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[279])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[280])))
	a7 = Fn9449(m, b+72, b+240, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[281]))) = a7
	if a7 == 0 {
		goto a
	}
	A = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[116])))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[283])))
	a8 = Fn9449(m, b+68, b+240, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284]))) = a8
	if a8 == 0 {
		goto a
	}
	af = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[116])))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[286])))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	a9 = Fn9449(m, b+64, b+240, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287]))) = a9
	if a9 == 0 {
		goto a
	}
	ag = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[116])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[289])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	ba = Fn9449(m, b+60, b+240, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[290]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[292])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[293])))
	bb = Fn9449(m, b+56, b+240, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[294]))) = bb
	if bb == 0 {
		goto a
	}
	k = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[297])))
	bc = Fn9449(m, b+52, b+240, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298]))) = bc
	if bc == 0 {
		goto a
	}
	ai = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[300])))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[138])))
	bd = Fn9449(m, b+48, b+240, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[301]))) = bd
	if bd == 0 {
		goto a
	}
	l = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	gq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	gr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	be = Fn9449(m, b+44, b+240, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304]))) = be
	if be == 0 {
		goto a
	}
	B = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	bf = Fn9449(m, b+40, b+240, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[307]))) = bf
	if bf == 0 {
		goto a
	}
	aj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[116])))
	gC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[309])))
	gD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	bg = Fn9449(m, b+36, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[310]))) = bg
	if bg == 0 {
		goto a
	}
	n = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	gL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	bh = Fn9449(m, b+32, b+240, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	bi = Fn9449(m, b+28, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314]))) = bi
	if bi == 0 {
		goto a
	}
	p = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[319])))
	bj = Fn9449(m, b+24, b+240, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[320]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	bk = Fn9449(m, b+20, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324]))) = bk
	if bk == 0 {
		goto a
	}
	D = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	he = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[326])))
	hf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[327])))
	bl = Fn9449(m, b+16, b+240, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[328]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	hl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[330])))
	hm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[331])))
	bm = Fn9449(m, b+12, b+240, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[332]))) = bm
	if bm == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		ak = 0
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	al = 0
	if bo == al {
		br = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 288
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = br
	goto b
a:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		ak = an
		goto b
	}
	am = -1
	bq = bp + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		ak = am
		goto b
	}
	br = am
	goto c
}
func Fn9536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, eX, b, a3, a4, a5, bC, a6, bD, a7, bE, a8, bF, a9, bG, ba int32
	var eY, eZ, bH, e0, am, bI, bb, bJ, e1, an, bK, bc, bL, e2, ao, bM int32
	var bd, bN, e3, bO, e4, bP, be, e5, ap, e6, e7, e8, aq, bQ, bR, I int32
	var ar, bS, bT, as, bU, bV, bW, at, bX, bY, bZ, b0, au, b1, bf, bg int32
	var bh, bi, bj, b2, e9, av, b3, bk, fa, aw, b4, bl, fb, ax, b5, bm int32
	var fc, b6, fd, b7, d, u, e, z, v, b8, b9, ca, w, cb, cc, cd int32
	var ce, fe, cf, cg, ay, bn, ff, J, fg, ch, ci, cj, fh, fi, fj, az int32
	var ck, cl, aA, cm, cn, aB, co, cp, aC, cq, cr, cs, fk, fl, ct, cu int32
	var fm, fn, E, cv, cw, bo, fo, fp, c, cx, cy, cz, fq, fr, fs, ft int32
	var fu, aD, fv, cA, fw, cB, fx, cC, cD, fy, aE, fz, cE, fA, cF, fB int32
	var cG, cH, aF, fC, fD, aG, fE, fF, X, Y, cI, cJ, fG, cK, fH, fI int32
	var fJ, fK, cL, cM, cN, fL, fM, fN, fO, cO, cP, cQ, aH, fP, fQ, aI int32
	var fR, fS, Z, aa, cR, cS, cT, fT, bp, fU, ab, cU, cV, fV, fW, fX int32
	var cW, x, fY, cX, fZ, cY, f0, f1, y, cZ, c0, f2, f3, bq, br, c1 int32
	var c2, c3, c4, ac, c5, K, c6, c7, o, c8, c9, da, db, dc, f4, f5 int32
	var dd, de, aJ, df, f6, dg, bs, dh, di, ad, f7, f8, f9, ga, dj, dk int32
	var dl, gb, gc, gd, aK, dm, bt, dn, bu, do, dp, ae, af, dq, dr, p int32
	var ds, dt, du, ge, bv, A, ag, gf, gg, dv, dw, dx, dy, dz, g, f int32
	var gh, gi, gj, gk, dA, dB, gl, L, dC, gm, gn, B, dD, dE, dF, gp int32
	var gq, dG, gr, gs, gt, gu, dH, gv, gw, ah, dI, dJ, aL, dK, dL, dM int32
	var gx, dN, gy, dO, gz, gA, t, gB, gC, gD, gE, dP, dQ, dR, dS, gF int32
	var aM, gG, dT, gH, gI, F, dU, ai, dV, dW, dX, bw, dY, dZ, gJ, d0 int32
	var gK, gL, aN, d1, d2, gM, d3, gN, d4, gO, gP, bx, d5, d6, N, C int32
	var D, O, gQ, d7, gR, d8, gS, gT, d9, gU, ea, gV, eb, gW, gX, ec int32
	var gY, ed, gZ, ee, g0, g1, ef, eg, eh, ei, P, Q, R, S, ej, ek int32
	var el, em, en, eo, ep, g2, eq, er, g3, g4, g5, es, et, q, r, s int32
	var aO, by, bz, bA, eu, ev, ew, aP, aQ, aR, bB, ex, ey, aS, aT, aU int32
	var aV, aW, aX, G, ez, eA, h, i, j, k, l, n, eB, T, U, aj int32
	var ak, V, W, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aY, eM, eN int32
	var aZ, eO, eP, a0, eQ, eR, a1, eS, eT, a2, eU, eV, al int32
	var eW, g6, g7, g8 int64
	_, _, _, _, _, _, _ = e8, fg, fj, ga, gd, gu, g5
	H = 0
	eX = m.G0
	b = eX - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	a3 = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g8
	if l3 == H {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto i
	}
	if a4 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 81865
	fg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ch = J + 5792
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 1 {
		goto ay
	}
	ci = 5
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if l2 < 1 {
		goto aA
	}
	cj = J + 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, J+98279, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aA == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aC == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	cs = m.G1
	Fn9448(m, cs+79528, 12, cs+741)
	a = m.M
	al = 0
d:
	m.G0 = b + 192
	return al
n:
	if U == 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto p
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eI {
		goto G
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eJ
	if eJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto H
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aY == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aZ == 0 {
		goto s
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto t
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a1 == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a2 == 0 {
		al = V
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eU {
		al = V
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV
	if eV != 0 {
		al = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	al = V
	goto d
a:
	eB = m.G1
	Fn9448(m, eB+79528, l, eB+741)
	a = m.M
	T = h
	U = i
	aj = j
	ak = k
	V = ca
	W = n
	goto n
aC:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[336])))
	c = m.Env.PyUnicode_Join(m, fp, E)
	a = m.M
	if c != 0 {
		goto aD
	}
	cx = 0
	aO = E
	by = 29
	bz = cx
	bA = cx
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if bA != 0 {
		aP = by
		aQ = bz
		aR = bA
		goto J
	}
	ew = 0
	aV = ew
	aW = ew
	aX = by
	G = bz
v:
	if G == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	h = aV
	i = c
	j = d
	k = e
	l = aX
	n = aW
	goto a
K:
	bo = 0
	h = bo
	i = bo
	j = d
	k = e
	l = 29
	n = bo
	goto a
L:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if E != 0 {
		goto aC
	}
	goto K
N:
	fn = m.Env.PyObject_VectorcallDict(m, ay, cf, int32(-2147483646), int32(0))
	a = m.M
	E = fn
	goto L
O:
	cu = *(*int32)(unsafe.Add(a, uint32(ay+ct)))
	if cu == 0 {
		goto N
	}
	fm = m.T0[cu].(func(*base.Module, int32, int32, int32, int32) int32)(m, ay, cf, -2147483646, 0)
	a = m.M
	E = fm
	goto L
aF:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+85)))
	if fk&8 == 0 {
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	ct = fl
	goto O
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
aH:
	ca = 0
	w = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if w == ca {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = z
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = e
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cf = b + 132
	cg = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[337])))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[338])))
	if bn != ff {
		goto aF
	}
	ct = 24
	goto O
A:
	I = 0
	switch l2 + -1 {
	case 0:
		bf = I
		bg = H
		bh = I
		bi = I
		goto P
	case 1:
		bY = H
		bZ = I
		b0 = I
		goto Q
	case 2:
		bV = H
		bW = I
		goto R
	case 3:
		bT = H
		goto S
	case 4:
		goto aM
	default:
		goto av
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aq == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
B:
	ba = 0
	eY = m.G1
	eZ = Fn9537(m, l3, l1+l2<<2, b+128, ba, b+160, l2, a4, eY+81865, ba)
	a = m.M
	if eZ < ba {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH != 0 {
		bb = bH
		goto aN
	}
	e0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[336])))
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	bb = am
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != 0 {
		bc = bJ
		goto aP
	}
	e1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[336])))
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	bc = an
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bL != 0 {
		bd = bL
		goto aR
	}
	e2 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[336])))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	bd = ao
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bN != 0 {
		be = bN
		goto aT
	}
	e3 = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < bO {
		goto aU
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = bO + 1
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	be = bP
aT:
	if l2 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e5 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 98896
	e6 = m.G10
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, ap+98279, b+96)
	a = m.M
	goto i
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	goto B
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	goto C
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	goto D
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bD + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	goto E
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bC + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	goto F
P:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	if bi != 0 {
		bk = bi
		goto a1
	}
	e9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[336])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	bk = av
a1:
	if bh != 0 {
		bl = bh
		goto a3
	}
	fa = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[336])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	bl = aw
a3:
	if bf != 0 {
		bm = bf
		goto a5
	}
	fb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[336])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	bm = ax
a5:
	if bg != 0 {
		d = bm
		u = bg
		e = bl
		z = bk
		goto e
	}
	fc = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < b6 {
		goto a7
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = b6 + 1
a7:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	d = bm
	u = b7
	e = bl
	z = bk
	goto e
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b1 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bf = bZ
	bg = bY
	bh = b0
	bi = au
	goto P
R:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bX + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bY = bV
	bZ = bW
	b0 = at
	goto Q
S:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	bV = bT
	bW = as
	goto R
aM:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	bT = ar
	goto S
aw:
	ch = J + 6863
	goto ax
ay:
	ci = 1
	goto az
aA:
	cj = J + 98896
	goto aB
f:
	aV = 0
	aW = aS
	aX = aT
	G = aU
	goto v
J:
	bB = 0
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ey
	if ey != 0 {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aV = 0
	aW = bB
	aX = aP
	G = aQ
	goto v
aD:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fq = m.G5
	if c != fq {
		goto bc
	}
	fr = m.G1
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+67305)
	a = m.M
	fu = m.G5
	q = 0
	r = fu
	s = 30
b:
	h = q
	i = r
	j = d
	k = e
	l = s
	n = 0
	goto a
bc:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD&28 != 4 {
		goto bd
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD&32 == 0 {
		goto be
	}
	if aD&64 != 0 {
		goto bf
	}
	cA = 28
bg:
	cB = c + cA
bh:
	fx = m.Env.Memchr(m, cB, int32(13), fv)
	a = m.M
	if fx == 0 {
		aE = aD
		goto U
	}
x:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	aG = 31
	fE = m.G25
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	X = Fn9439(m, fF, b+132, -2147483647, aF)
	a = m.M
	if X == aF {
		q = aF
		r = c
		s = aG
		goto b
	}
	Y = 0
	Fn9481(m, X, Y, Y)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		q = Y
		r = c
		s = aG
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		q = Y
		r = c
		s = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	q = Y
	r = c
	s = aG
	goto b
V:
	q = et
	r = c
	s = 30
	goto b
W:
	fG = m.G5
	if u != fG {
		goto bi
	}
	cK = 0
	N = cK
	C = d
	D = e
	O = cK
bj:
	gQ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[340])))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if d8 == 0 {
		goto bk
	}
	gS = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, v, d7, z)
	a = m.M
	d9 = gS
bl:
	if 0 <= d9 {
		goto bm
	}
	h = N
	i = c
	j = C
	k = D
	l = 50
	n = O
	goto a
U:
	if aE&28 != 4 {
		goto bn
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE&32 == 0 {
		goto bo
	}
	if aE&64 != 0 {
		goto bp
	}
	cE = 28
bq:
	cF = c + cE
br:
	fB = m.Env.Memchr(m, cF, int32(10), fz)
	a = m.M
	if fB != 0 {
		goto x
	}
	goto W
bd:
	cC = 0
	cD = m.Env.PyUnicode_FindChar(m, c, int32(13), cC, int32(2147483647), int32(1))
	a = m.M
	if cD == -2 {
		et = cC
		goto V
	}
	if -1 < cD {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = fy
	goto U
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cB = fw
	goto bh
bf:
	cA = 20
	goto bg
bn:
	cG = 0
	cH = m.Env.PyUnicode_FindChar(m, c, int32(10), cG, int32(2147483647), int32(1))
	a = m.M
	if cH == -2 {
		et = cG
		goto V
	}
	if cH < 0 {
		goto W
	}
	goto x
bo:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fA
	goto br
bp:
	cE = 20
	goto bq
X:
	q = es
	r = c
	s = 38
	goto b
y:
	q = 0
	r = c
	s = 41
	goto b
Y:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	eo = 41
	ep = 0
	g2 = Fn9540(m)
	a = m.M
	if g2 != 0 {
		aS = ep
		aT = eo
		aU = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	eq = m.G1
	if A != 0 {
		goto bs
	}
	er = 24710
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eq + er
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eq+49421, b+80)
	a = m.M
	aS = ep
	aT = eo
	aU = A
	goto f
g:
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = P
	i = c
	j = d
	k = e
	l = Q
	n = R
	goto a
bi:
	fH = m.G31
	if e == fH {
		goto aa
	}
	fI = m.G30
	if e == fI {
		goto aa
	}
	fJ = m.G5
	if e != fJ {
		goto bu
	}
aa:
	fK = m.G31
	cN = base.B2i32(e == fK)
bv:
	if cN != 0 {
		goto bw
	}
	fL = m.G31
	if d == fL {
		goto ab
	}
	fM = m.G30
	if d == fM {
		goto ab
	}
	fN = m.G5
	if d != fN {
		goto bx
	}
ab:
	fO = m.G31
	cQ = base.B2i32(d == fO)
by:
	if cQ == 0 {
		goto bz
	}
bw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	aI = 39
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	Z = Fn9439(m, fS, b+132, -2147483647, aH)
	a = m.M
	if Z == aH {
		q = aH
		r = c
		s = aI
		goto b
	}
	aa = 0
	Fn9481(m, Z, aa, aa)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		q = aa
		r = c
		s = aI
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		q = aa
		r = c
		s = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	q = aa
	r = c
	s = aI
	goto b
bu:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cM < cL {
		es = cL
		goto X
	}
	cN = cM
	goto bv
bz:
	cT = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[342])))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[343])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if ab == 0 {
		goto bA
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		x = ab
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU + 1
	x = ab
ac:
	fY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[344])))
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cY == 0 {
		goto bB
	}
	f0 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, x, cX)
	a = m.M
	y = f0
bC:
	if y != 0 {
		goto bD
	}
	aP = 41
	aQ = 0
	aR = x
	goto J
bx:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cP < cO {
		es = cO
		goto X
	}
	cQ = cP
	goto by
bA:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bE
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cV, fW)
	a = m.M
	if fX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cW = Fn9455(m, bp)
	a = m.M
	if cW == 0 {
		goto y
	}
	x = cW
	goto ac
bB:
	f1 = m.Env.PyObject_GetAttr(m, x, cX)
	a = m.M
	y = f1
	goto bC
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G43
	if f2 == f3 {
		goto bF
	}
	ac = y
	c5 = b + 132
	K = 0
	c6 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	c7 = 0
	o = Fn9439(m, ac, c5, c6, c7)
	a = m.M
	if K == c7 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto ae
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if o == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f4 = m.G21
	if dc == f4 {
		goto bH
	}
	f5 = m.G20
	if dc != f5 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dd != 2 {
		ad = dd
		goto af
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		dg = de
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dg = f6
bJ:
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dh <= 1073741823 {
		bu = bs
		do = dh
		dp = aJ
		goto ag
	}
	ae = bs
	af = aJ
ah:
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		g = ae
		f = af
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	if dr == 0 {
		dx = ae
		dy = af
		dz = o
		goto ai
	}
	g = ae
	f = af
h:
	gh = m.G31
	if g == gh {
		goto aj
	}
	gi = m.G30
	if g == gi {
		goto aj
	}
	gj = m.G5
	if g != gj {
		goto bK
	}
aj:
	gk = m.G31
	dB = base.B2i32(g == gk)
bL:
	if dB == 0 {
		goto bM
	}
	gl = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[345])))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	B = m.Env.PyObject_VectorcallMethod(m, gn, b+128, int32(-2147483645), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if B != 0 {
		goto bO
	}
	h = g
	i = c
	j = d
	k = e
	l = 44
	n = f
	goto a
bF:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	ac = bq
	c5 = b + 128
	K = br
	c6 = 2
	goto bG
ai:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	g = dx
	f = dy
	goto h
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ge = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	A = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if A != 0 {
		goto bS
	}
	el = 0
	goto Y
an:
	ds = 0
	P = ds
	Q = 41
	R = ds
	S = o
	goto g
bI:
	p = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if p != 0 {
		goto bR
	}
	goto an
ag:
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	ae = bu
	af = dp
	goto ah
bT:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
bU:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= dn {
		ae = bt
		af = aK
		goto ah
	}
	bu = bt
	do = dn
	dp = aK
	goto ag
af:
	if ad < 3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	f7 = m.G1
	f8 = m.G25
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+98363, b+48)
	a = m.M
	goto an
bH:
	di = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if di == 2 {
		goto bT
	}
	ad = di
	goto af
bV:
	dj = 0
	if ad < dj {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dk = m.G1
	if ad != 0 {
		goto bX
	}
	dl = 24710
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk + dl
	gb = m.G25
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dk+49421, b+64)
	a = m.M
bW:
	P = 0
	Q = 41
	R = dj
	S = o
	goto g
bX:
	dl = 98896
	goto bY
bS:
	ag = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		el = 1
		goto Y
	}
	gf = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gg = Fn9538(m, gf)
	a = m.M
	if !(0 <= gg) {
		aO = ag
		by = 41
		bz = A
		bA = p
		goto aE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		g = ag
		f = A
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		g = ag
		f = A
		goto h
	}
	dx = ag
	dy = A
	dz = p
	goto ai
bK:
	dA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto bL
	}
	h = g
	i = c
	j = d
	k = e
	l = 42
	n = f
	goto a
bM:
	gx = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[347])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dO == 0 {
		goto bZ
	}
	gz = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	t = gz
b0:
	if t != 0 {
		goto b1
	}
	h = g
	i = c
	j = d
	k = e
	l = 46
	n = f
	goto a
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G17
	if dF == gp {
		goto b2
	}
	gq = m.G5
	if B != gq {
		dG = m.G1
		gr = *(*int32)(unsafe.Add(a, uint32(dF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
		gs = m.G10
		gt = *(*int32)(unsafe.Add(a, uint32(gs)))
		gu = m.Env.PyErr_Format(m, gt, dG+24481, b+32)
		a = m.M
		aV = g
		aW = f
		aX = 44
		G = B
		goto v
	}
b2:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	gv = m.G25
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ah = Fn9439(m, gw, b+132, -2147483647, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto ao
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	aL = 43
	if ah == 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dK = 0
	Fn9481(m, ah, dK, dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dL {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dM
	if dM != 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = aL
	n = f
	goto a
bZ:
	gA = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	t = gA
	goto b0
b1:
	gB = m.G31
	if t == gB {
		goto ap
	}
	gC = m.G30
	if t == gC {
		goto ap
	}
	gD = m.G5
	if t != gD {
		goto b3
	}
ap:
	gE = m.G31
	dQ = base.B2i32(t == gE)
b4:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dQ == 0 {
		goto b5
	}
	gG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[347])))
	if aM == 0 {
		goto b6
	}
	gH = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, dT)
	a = m.M
	F = gH
b7:
	if F != 0 {
		goto b8
	}
	h = g
	i = c
	j = d
	k = e
	l = 47
	n = f
	goto a
b3:
	dP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dP {
		dQ = dP
		goto b4
	}
	P = g
	Q = 46
	R = f
	S = t
	goto g
b5:
	gJ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[348])))
	if aM == 0 {
		goto b9
	}
	gK = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, d0)
	a = m.M
	aN = gK
ca:
	if aN != 0 {
		goto cb
	}
	h = g
	i = c
	j = d
	k = e
	l = 48
	n = f
	goto a
b6:
	gI = m.Env.PyObject_GetAttr(m, f, dT)
	a = m.M
	F = gI
	goto b7
b8:
	dU = 0
	ai = Fn9539(m, F, dU, dU)
	a = m.M
	if ai == 0 {
		P = g
		Q = 47
		R = f
		S = F
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto ar
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	dX = 0
	Fn9481(m, ai, dX, dX)
	a = m.M
	bw = 47
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = bw
	n = f
	goto a
b9:
	gL = m.Env.PyObject_GetAttr(m, f, d0)
	a = m.M
	aN = gL
	goto ca
cb:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	gM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[128])))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if d4 == 0 {
		goto cc
	}
	gO = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	bx = gO
cd:
	if bx != 0 {
		goto ce
	}
	h = g
	i = c
	j = d
	k = aN
	l = 49
	n = f
	goto a
cc:
	gP = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	bx = gP
	goto cd
ce:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	N = g
	C = bx
	D = aN
	O = f
	goto bj
bk:
	gT = m.Env.PyObject_SetAttr(m, v, d7, z)
	a = m.M
	d9 = gT
	goto bl
bm:
	gU = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[349])))
	gV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if eb == 0 {
		goto cf
	}
	gW = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, v, ea, D)
	a = m.M
	ec = gW
cg:
	if 0 <= ec {
		goto ch
	}
	h = N
	i = c
	j = C
	k = D
	l = 51
	n = O
	goto a
cf:
	gX = m.Env.PyObject_SetAttr(m, v, ea, D)
	a = m.M
	ec = gX
	goto cg
ch:
	gY = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[350])))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if ee == 0 {
		goto ci
	}
	g0 = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, v, ed, C)
	a = m.M
	ef = g0
cj:
	if 0 <= ef {
		goto ck
	}
	h = N
	i = c
	j = C
	k = D
	l = 52
	n = O
	goto a
ci:
	g1 = m.Env.PyObject_SetAttr(m, v, ed, C)
	a = m.M
	ef = g1
	goto cj
ck:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		T = N
		U = c
		aj = C
		ak = D
		V = eg
		W = O
		goto n
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	T = N
	U = c
	aj = C
	ak = D
	V = ei
	W = O
	goto n
bs:
	er = 98896
	goto bt
}
