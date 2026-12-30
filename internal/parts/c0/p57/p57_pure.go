//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p56"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 43768
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 30144
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aK+122397, c)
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
	Fn388(m, fd+43749, 862, fd+2351)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by + 43768
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = by + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by + 30144
	hE = m.G10
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, by+122397, c+32)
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
	Fn388(m, eG+43749, t, eG+2351)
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
	fm = Fn524(m, l3, b1, c+56, bG, c+72, l2, aJ, fl+43768, bG)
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
	fh = Fn524(m, l3, b1, c+56, bD, c+72, l2, aJ, fg+43768, bD)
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
	Fn388(m, eW+43749, bv, eW+2351)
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
	Fn388(m, eB+43749, bX, eB+2351)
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
	cy = Fn392(m, Z, H)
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
	cA = Fn573(m, Z, H)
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
	cQ = Fn573(m, D, J)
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
	Fn388(m, eq+43749, ai, eq+2351)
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
	eg = Fn559(m, e, f)
	a = m.M
	if aR <= eg {
		goto ba
	}
	ag = 904
	ah = aR
	goto g
bb:
	dz = 0
	aa = Fn394(m, F, L, dz)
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
	c2 = Fn573(m, E, K)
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
	dg = Fn392(m, e, f)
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
	g = Fn590(m, r, ab, dI)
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
	ac = Fn394(m, G, N, dU)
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
	i = Fn590(m, s, ad, d1)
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
	d6 = Fn392(m, g, i)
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
	d8 = Fn573(m, g, i)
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
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + 46799
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ + 122975
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aJ+122397, c+16)
	a = m.M
b:
	fy = m.G1
	Fn388(m, fy+46780, 1021, fy+2351)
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
	Fn388(m, eS+46780, s, eS+2351)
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
	fN = Fn524(m, l3, l1+l2<<2, c+72, bo, c+68, l2, bm, fM+46799, bo)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH + 46799
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH + 122975
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aH+122397, c+48)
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
	Fn388(m, fl+46780, bS, fl+2351)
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
	an = Fn399(m, ii, c+76, -2147483647)
	a = m.M
	if an == eE {
		s = eF
		goto a
	}
	eG = 0
	Fn401(m, an, eG, eG)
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
	Fn388(m, eA+46780, ak, eA+2351)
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
	cp = Fn595(m, D, gs)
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
	aN = Fn620(m, l, T)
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
	cD = Fn402(m, aO, gE)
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
	cQ = Fn423(m, gT)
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
	hq = m.Env.PyErr_Format(m, hp, hn+122758, c)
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
	dB = Fn573(m, f, i)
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
	dM = Fn394(m, f, g, 1)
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
	d4 = Fn402(m, x, h5)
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
	ao = Fn399(m, im, c+76, -2147483647)
	a = m.M
	if ao == eK {
		s = eL
		goto a
	}
	eM = 0
	Fn401(m, ao, eM, eM)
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
func Fn5329(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, d, eR, bG, eS, eT, eU, bH, bI, aC, a5, bJ, bK, bL, bM, bN int32
	var bO, a6, eV, eW, eX, eY, a7, bP, a8, bQ, eZ, bR, a9, e0, bS, e1 int32
	var bT, bU, bV, bW, bX, bY, bZ, ba, g, an, b0, b1, bb, e2, e3, V int32
	var aD, s, e4, e5, b2, b3, e6, b4, b5, bc, ao, e7, e8, bd, aE, be int32
	var bf, aF, aG, bg, aH, bh, bi, e9, b6, b7, aI, fa, aJ, b8, b9, fb int32
	var ca, cb, fc, bj, cc, fd, cd, fe, ce, cf, cg, bk, bl, bm, ff, fg int32
	var fh, ch, fi, ci, fj, cj, fk, ck, ap, cl, cm, cn, co, fl, fm, bn int32
	var fn, fo, fp, cp, cq, cr, cs, ct, cu, cv, fq, fr, fs, ft, fu, bo int32
	var fv, fw, fx, fy, bp, fz, fA, cw, fB, fC, k, bq, fD, fE, fF, fG int32
	var fH, fI, W, aK, fJ, fK, X, cx, fL, fM, fN, cy, cz, br, fO, fP int32
	var fQ, j, cA, cB, aL, cC, Y, cD, fR, fS, fT, cE, cF, Z, cG, fU int32
	var fV, fW, cH, cI, cJ, cK, cL, fX, fY, t, cM, fZ, cN, aa, cO, f0 int32
	var f1, f2, cP, cQ, cR, cS, cT, f3, f4, u, cU, f5, cV, ab, cW, f6 int32
	var f7, f8, cX, cY, cZ, c0, f9, ga, p, gb, c1, gc, c2, gd, ge, v int32
	var c3, c4, aM, gf, gg, gh, c5, c6, c7, c8, gi, gj, w, gk, c9, ac int32
	var da, gl, gm, gn, db, dc, dd, de, df, gp, gq, x, gr, dg, ad, dh int32
	var gs, gt, gu, di, dj, dk, dl, dm, dn, gv, gw, aq, do, gx, gy, ae int32
	var dp, dq, aN, dr, gz, gA, gB, ds, dt, h, du, gC, gD, i, aO, gE int32
	var dv, gF, gG, e, gH, gI, dw, dx, dy, gJ, gK, dz, bs, aP, l, bt int32
	var dA, gL, gM, gN, ar, gO, gP, gQ, gR, n, gS, as, gT, gU, gV, dB int32
	var gW, gX, dC, dD, dE, dF, y, f, dG, dH, gY, gZ, g0, dI, dJ, g1 int32
	var g2, g3, dK, dL, g4, g5, g6, bu, dM, g7, g8, g9, at, ha, hb, hc int32
	var hd, o, he, au, hf, hg, hh, dN, hi, hj, dO, dP, dQ, dR, bv, av int32
	var hk, hl, z, q, dS, dT, hm, hn, ho, aw, hp, hq, hr, hs, A, ht int32
	var ax, dU, B, dV, dW, dX, dY, hu, hv, hw, dZ, hx, hy, d0, d1, d2 int32
	var d3, d4, d5, hz, hA, C, hB, d6, d7, hC, hD, hE, d8, d9, ea, eb int32
	var ec, ed, ee, ef, af, eg, eh, hF, hG, hH, ei, ej, ag, ah, ai, ek int32
	var bw, el, ay, az, aA, em, en, eo, aQ, aR, aS, ep, D, E, F, G int32
	var bx, by, bz, aj, ak, al, am, aT, aU, aV, aW, aB, r, H, I, J int32
	var K, L, N, O, eq, er, aX, aY, aZ, a0, a1, a2, a3, es, et, P int32
	var Q, R, S, T, U, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var bA, bB, eF, eG, hI, hJ, hK, bC, bD, eH, eI, eJ, eK, b, c, hL int32
	var eL, hM, hN, bE, eM, a4, hO, eN, eO, hP, hQ, hR, hS, hT, hU, eP int32
	var bF int32
	_, _, _, _, _ = eZ, gS, he, ht, hB
	eQ = m.G0
	d = eQ - 256
	m.G0 = d
	eR = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[20])))
	if bG == 0 {
		goto ae
	}
	if bG != l0 {
		goto af
	}
	bF = 0
w:
	m.G0 = d + 256
	return bF
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH + 1
ag:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[20]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[21]))) = aC
	a5 = 0
	if aC != 0 {
		goto ah
	}
	b = a5
	c = 1
a:
	hL = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[20])))
	if eL == 0 {
		goto ai
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[21])))
	if b^1|base.B2i32(hN == 0) != 0 {
		a4 = eL
		goto aj
	}
	bE = m.G1
	Fn5345(m, bE+28708, c, bE+1952)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	if eM == 0 {
		goto c
	}
	a4 = eM
aj:
	hO = m.G1
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[20]))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eN {
		goto c
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eO
	if eO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[20])))
	if hU != 0 {
		goto ak
	}
	eP = -1
al:
	bF = eP
	goto w
af:
	eS = m.G1
	eT = m.G6
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+119885)
	a = m.M
	bF = -1
	goto w
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
am:
	bK = m.G1
	bL = m.Env.PyImport_AddModuleRef(m, bK+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[22]))) = bL
	if bL == 0 {
		b = a5
		c = 1
		goto a
	}
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[23]))) = bN
	if bN == 0 {
		b = a5
		c = 1
		goto a
	}
	bO = 0
	a6 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	eW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	eX = m.Env.PyObject_SetAttrString(m, eV, a6+104043, eW)
	a = m.M
	if !(bO <= eX) {
		b = bO
		c = 1
		goto a
	}
	eY = m.G7
	a7 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if a7&-65536 == 51314688 {
		goto an
	}
	bP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(a7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(a7)>>(uint(bP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a8 + 28713
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a8 + 60639
	bQ = d + 48
	eZ = m.Env.PyOS_snprintf(m, bQ, int32(200), a8+90976, d+bP)
	a = m.M
	bR = 1
	a9 = 0
	e0 = m.Env.PyErr_WarnEx(m, a9, bQ, bR)
	a = m.M
	if e0 < a9 {
		b = a9
		c = bR
		goto a
	}
an:
	bS = 0
	e1 = m.G1
	bT = m.Env.PyTuple_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24]))) = bT
	if bT == 0 {
		b = bS
		c = 1
		goto a
	}
	bU = 0
	bV = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, bV+122975, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25]))) = bW
	if bW == 0 {
		b = bU
		c = 1
		goto a
	}
	bX = 0
	bY = m.G1
	bZ = m.Env.PyUnicode_FromStringAndSize(m, bY+122975, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[26]))) = bZ
	if bZ == 0 {
		b = bX
		c = 1
		goto a
	}
	ba = 0
	g = m.Env.PyBytes_FromStringAndSize(m, ba, int32(828))
	a = m.M
	if g == ba {
		b = ba
		c = 1
		goto a
	}
	an = g + 16
	b0 = 0
	b1 = b0
	bb = b0
ao:
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+357040+bb))))
	V = b1
	aD = e3 | 65280
	s = bb + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+357040+s))))
	*(*uint8)(unsafe.Add(a, uint32(an+V))) = uint8(e5)
	b2 = 1
	aF = V + b2
	aG = s + b2
ar:
	if 828 <= uint32(aF) {
		goto as
	}
	if aD&512 == 0 {
		b1 = aF
		bb = aG
		goto ao
	}
	V = aF
	aD = int32(uint32(aD) >> 1)
	s = aG
	goto ap
as:
	if aG != 620 {
		goto at
	}
	bg = 0
	aH = bg
	bh = bg
	bi = bg
au:
	e9 = m.G1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+356784+aH))))
	b7 = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, an+bh, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aI
	if aI == b7 {
		aJ = aI
		goto x
	}
	if uint32(bi) < 11 {
		aJ = aI
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aJ = fa
x:
	if aJ != 0 {
		goto av
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	b = 0
	c = 1
	goto a
aq:
	b3 = s + 2
	e6 = m.G1
	b4 = e6 + 357040 + s
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	bc = b5 & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b4+1))))
	if b5 <= -1 {
		goto aw
	}
	bd = b3
	aE = ao
	be = bc
z:
	bf = aE + 3
	if bf == 0 {
		goto ax
	}
	base.MemoryCopy(m, an+V, an+(V-(be+aE))+-3, bf)
ax:
	aF = bf + V
	aG = bd
	goto ar
aw:
	if !(base.I32_extend8_s(ao) < 0) {
		bd = b3
		aE = ao & 31
		be = ao<<2&384 + bc
		goto z
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+357040+s+2))))
	bd = s + 3
	aE = e8
	be = ao<<7&16256 + bc
	goto z
A:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = eJ
	c = eK
	goto a
at:
	hI = m.G1
	hJ = m.G6
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+89267)
	a = m.M
	bC = 1
	bD = 0
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eH {
		b = bD
		c = bC
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eI
	if eI != 0 {
		b = bD
		c = bC
		goto a
	}
	eJ = bD
	eK = bC
	goto A
ay:
	fc = m.G1
	bj = an + ca
	cc = m.Env.PyBytes_FromStringAndSize(m, bj, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[27]))) = cc
	if cc == 0 {
		goto j
	}
	fd = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, bj+5, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[28]))) = cd
	if cd == 0 {
		goto j
	}
	fe = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, bj+19, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[29]))) = ce
	if ce == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = 124
az:
	bl = 1
	bm = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff+927716+bk)))
	fh = m.Env.PyObject_Hash(m, fg)
	a = m.M
	if fh == -1 {
		b = bm
		c = bl
		goto a
	}
	ch = bk + 4
	if ch != 384 {
		bk = ch
		goto az
	}
	fi = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[30]))) = ci
	if ci == 0 {
		b = bm
		c = bl
		goto a
	}
	fj = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[31]))) = cj
	if cj == 0 {
		b = bm
		c = bl
		goto a
	}
	fk = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = fk
	ck = 1
	ap = m.Env.PyTuple_Pack(m, ck, d)
	a = m.M
	if ap == 0 {
		goto aA
	}
	cl = m.G1
	cm = Fn5330(m, 0, cl+732848, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[32]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cn {
		bn = cm
		goto aB
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = co
	if co != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[32])))
	bn = fm
aB:
	if bn != 0 {
		cp = bn
		goto C
	}
aA:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aD
	}
	b = ck
	c = 1
	goto a
av:
	fb = m.G1
	*(*int32)(unsafe.Add(a, uint32(fb+927716+aH+124))) = aJ
	ca = bh + b6
	cb = bi + 1
	if cb != 62 {
		aH = aH + 4
		bh = ca
		bi = cb
		goto au
	}
	goto ay
j:
	bA = 1
	bB = 0
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		b = bB
		c = bA
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	if eG == 0 {
		eJ = bB
		eK = bA
		goto A
	}
	b = bB
	c = bA
	goto a
C:
	cq = m.G1
	cr = 0
	cs = Fn5330(m, cp, cq+732936, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33]))) = cs
	if cs == cr {
		goto aE
	}
	ct = m.G1
	cu = 0
	cv = Fn5330(m, cu, ct+732956, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[34]))) = cv
	if cv != 0 {
		goto aF
	}
aE:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto b
	}
aF:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto b
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto b
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[35])))
	if fu == 0 {
		goto aG
	}
	bo = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	fw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[36])))
	fx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	fy = m.Env.PyObject_SetAttr(m, fv, fw, fx)
	a = m.M
	if fy < 0 {
		goto b
	}
aG:
	bp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bp == 0 {
		goto b
	}
	fz = m.G1
	fA = m.Env.PyDict_GetItemString(m, bp, fz+28713)
	a = m.M
	if fA != 0 {
		goto aH
	}
	cw = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[20])))
	fC = m.Env.PyDict_SetItemString(m, bp, cw+28713, fB)
	a = m.M
	if fC < 0 {
		goto b
	}
aH:
	k = m.G1
	bq = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = k + 928080
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = k + 928036
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = k + 928028
	fD = Fn5331(m)
	a = m.M
	if fD < 0 {
		goto b
	}
	fE = Fn5332(m)
	a = m.M
	if fE < 0 {
		goto b
	}
	fF = Fn5333(m)
	a = m.M
	if fF < 0 {
		goto b
	}
	fG = Fn5334(m)
	a = m.M
	if fG < 0 {
		goto b
	}
	fH = Fn5335(m)
	a = m.M
	if fH < 0 {
		goto b
	}
	fI = Fn5336(m)
	a = m.M
	if fI < 0 {
		goto b
	}
	W = 1
	aK = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[44])))
	X = Fn5337(m, fK, aK, aK)
	a = m.M
	if X != 0 {
		goto aI
	}
	b = W
	c = 3
	goto a
aD:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[32])))
	cp = fp
	goto C
b:
	eE = 1
	b = eE
	c = eE
	goto a
aI:
	cx = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[21])))
	fM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[44])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, X)
	a = m.M
	if 0 <= fN {
		goto aJ
	}
	aU = X
	aV = 3
	aW = aK
k:
	aB = 0
	r = aU
	H = aV
	I = aB
	J = aW
	K = aB
	L = aB
	N = aB
	O = aB
g:
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if L == 0 {
		P = H
		Q = I
		R = J
		S = K
		T = N
		U = O
		goto l
	}
	aX = H
	aY = I
	aZ = J
	a0 = K
	a1 = L
	a2 = N
	a3 = O
aK:
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		P = aX
		Q = aY
		R = aZ
		S = a0
		T = a2
		U = a3
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		P = aX
		Q = aY
		R = aZ
		S = a0
		T = a2
		U = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	P = aX
	Q = aY
	R = aZ
	S = a0
	T = a2
	U = a3
l:
	if T == 0 {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto m
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ew {
		goto n
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	if ex != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if S == 0 {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto o
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if R == 0 {
		b = W
		c = P
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		b = W
		c = P
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		b = W
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = W
	c = P
	goto a
aJ:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	br = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[47])))
	j = Fn5337(m, fQ, d+48, 2)
	a = m.M
	if j == 0 {
		b = W
		c = 4
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	aL = 4
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[45])))
	Y = Fn5338(m, j, cC)
	a = m.M
	if Y == 0 {
		aU = j
		aV = aL
		aW = aK
		goto k
	}
	cD = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[21])))
	fT = m.Env.PyDict_SetItem(m, fS, cC, Y)
	a = m.M
	if fT < cD {
		aj = j
		ak = aL
		al = cD
		am = Y
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	Z = Fn5338(m, j, cB)
	a = m.M
	if Z == 0 {
		by = j
		bz = aL
		goto q
	}
	cG = 0
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[21])))
	fW = m.Env.PyDict_SetItem(m, fV, cB, Z)
	a = m.M
	if fW < cG {
		aj = j
		ak = aL
		al = cG
		am = Z
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	cL = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	t = Fn5337(m, fY, d+48, 1)
	a = m.M
	if t != 0 {
		goto aL
	}
	b = 1
	c = 5
	goto a
d:
	aT = 0
	r = aj
	H = ak
	I = aT
	J = al
	K = aT
	L = am
	N = aT
	O = aT
	goto g
q:
	aU = by
	aV = bz
	aW = 0
	goto k
aL:
	cM = 5
	fZ = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[48])))
	aa = Fn5338(m, t, cN)
	a = m.M
	if aa == 0 {
		by = t
		bz = cM
		goto q
	}
	cO = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[21])))
	f2 = m.Env.PyDict_SetItem(m, f1, cN, aa)
	a = m.M
	if f2 < cO {
		aj = t
		ak = cM
		al = cO
		am = aa
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	cT = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[51])))
	u = Fn5337(m, f4, d+48, 1)
	a = m.M
	if u == 0 {
		b = 1
		c = 6
		goto a
	}
	cU = 6
	f5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[50])))
	ab = Fn5338(m, u, cV)
	a = m.M
	if ab == 0 {
		by = u
		bz = cU
		goto q
	}
	cW = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[21])))
	f8 = m.Env.PyDict_SetItem(m, f7, cV, ab)
	a = m.M
	if f8 < cW {
		aj = u
		ak = cU
		al = cW
		am = ab
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		goto L
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c0
	if c0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[44])))
	p = Fn5339(m, ga)
	a = m.M
	if p == 0 {
		b = 1
		c = 8
		goto a
	}
	gb = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[52])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if c2 == 0 {
		goto aM
	}
	gd = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, p, c1)
	a = m.M
	v = gd
aN:
	if v != 0 {
		goto aO
	}
	aU = p
	aV = 8
	aW = 0
	goto k
aM:
	ge = m.Env.PyObject_GetAttr(m, p, c1)
	a = m.M
	v = ge
	goto aN
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aM = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[53])))
	gh = m.Env.PyObject_RichCompare(m, v, gg, int32(5))
	a = m.M
	c5 = Fn5340(m, gh)
	a = m.M
	if aM <= c5 {
		goto aP
	}
	D = 8
	E = v
	F = aM
	G = 0
e:
	bx = 0
	aX = D
	aY = bx
	aZ = bx
	a0 = bx
	a1 = E
	a2 = F
	a3 = G
	goto aK
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if c5 == 0 {
		goto aQ
	}
	c8 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[51])))
	w = Fn5337(m, gj, d+48, 1)
	a = m.M
	if w != 0 {
		goto aR
	}
	b = 1
	c = 9
	goto a
h:
	dn = 13
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	aq = Fn5339(m, gw)
	a = m.M
	if aq != 0 {
		goto aS
	}
	b = 1
	c = dn
	goto a
O:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto h
aQ:
	df = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[55])))
	x = Fn5337(m, gq, d+48, 1)
	a = m.M
	if x != 0 {
		goto aT
	}
	b = 1
	c = 11
	goto a
aR:
	gk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[54])))
	ac = Fn5338(m, w, c9)
	a = m.M
	if ac == 0 {
		D = 9
		E = w
		F = aM
		G = 0
		goto e
	}
	da = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[21])))
	gn = m.Env.PyDict_SetItem(m, gm, c9, ac)
	a = m.M
	if !(da <= gn) {
		aj = ac
		ak = 9
		al = da
		am = w
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de == 0 {
		dm = w
		goto O
	}
	goto h
aT:
	gr = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[54])))
	ad = Fn5338(m, x, dg)
	a = m.M
	if ad == 0 {
		D = 11
		E = x
		F = aM
		G = 0
		goto e
	}
	dh = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[21])))
	gu = m.Env.PyDict_SetItem(m, gt, dg, ad)
	a = m.M
	if !(dh <= gu) {
		aj = ad
		ak = 11
		al = dh
		am = x
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto h
	}
	dm = x
	goto O
aS:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = do
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gy
	ae = Fn5341(m, aq, d+52, -2147483647, do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ae == 0 {
		b = 1
		c = dn
		goto a
	}
	aN = 0
	dr = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[21])))
	gA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[56])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, ae)
	a = m.M
	if !(aN <= gB) {
		D = 13
		E = ae
		F = 0
		G = aN
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = 1
		c = 16
		goto a
	}
	du = 16
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[45])))
	i = Fn5339(m, gD)
	a = m.M
	if i == 0 {
		D = du
		E = h
		F = 0
		G = aN
		goto e
	}
	aO = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	dv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[57])))
	gF = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[58])))
	gG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	e = Fn5342(m, i, gE, dv, dv, h, gF, gG)
	a = m.M
	if e == 0 {
		D = du
		E = h
		F = i
		G = aN
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gI = m.G9
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[24])))
	dy = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[60])))
	if gH != gI {
		goto aU
	}
	gJ = m.Env.PyDict_SetItem(m, e, dy, dx)
	a = m.M
	dz = gJ
aV:
	bs = 0
	if bs <= dz {
		goto aW
	}
	aQ = 24
	aR = 0
	aS = bs
r:
	ep = 0
	r = e
	H = aQ
	I = aR
	J = aS
	K = ep
	L = h
	N = i
	O = ep
	goto g
aU:
	gK = m.Env.PyObject_SetItem(m, e, dy, dx)
	a = m.M
	dz = gK
	goto aV
aW:
	aP = 26
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		en = aP
		eo = bs
		goto T
	}
	bt = 0
	dA = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[61])))
	gM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[54])))
	gN = m.Env.PyDict_SetItem(m, l, gL, gM)
	a = m.M
	if gN < bt {
		ay = aP
		az = bt
		aA = l
		goto i
	}
	ar = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	gP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	gR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[63])))
	n = Fn5343(m, ar+732800, gO, gP, gQ, gR)
	a = m.M
	if n == 0 {
		ay = aP
		az = bt
		aA = l
		goto i
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G9
	gV = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[64])))
	if gT != gU {
		goto aX
	}
	gW = m.Env.PyDict_SetItem(m, e, dB, n)
	a = m.M
	dC = gW
aY:
	dD = 0
	if dC < dD {
		ag = aP
		ah = dD
		ai = n
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	y = 29
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		bw = y
		goto t
	}
	dG = 0
	dH = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[65])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[66])))
	g0 = m.Env.PyDict_SetItem(m, f, gY, gZ)
	a = m.M
	if g0 < dG {
		ag = y
		ah = dG
		ai = f
		goto f
	}
	dI = 0
	dJ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[67])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[68])))
	g3 = m.Env.PyDict_SetItem(m, f, g1, g2)
	a = m.M
	if g3 < dI {
		ag = y
		ah = dI
		ai = f
		goto f
	}
	dK = 0
	dL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[69])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[70])))
	g6 = m.Env.PyDict_SetItem(m, f, g4, g5)
	a = m.M
	if g6 < dK {
		ag = y
		ah = dK
		ai = f
		goto f
	}
	bu = 0
	dM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[61])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[71])))
	g9 = m.Env.PyDict_SetItem(m, f, g7, g8)
	a = m.M
	if g9 < bu {
		ag = y
		ah = bu
		ai = f
		goto f
	}
	at = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[72])))
	hb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	hc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	hd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73])))
	o = Fn5343(m, at+732816, ha, hb, hc, hd)
	a = m.M
	if o == 0 {
		ag = y
		ah = bu
		ai = f
		goto f
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = f
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
	if au == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	hf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = m.G9
	hh = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[74])))
	if hf != hg {
		goto aZ
	}
	hi = m.Env.PyDict_SetItem(m, e, dN, o)
	a = m.M
	dO = hi
a0:
	dP = 0
	if dO < dP {
		ay = y
		az = dP
		aA = o
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bv = 0
	av = 37
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[46])))
	z = Fn5339(m, hl)
	a = m.M
	if z == bv {
		en = av
		eo = bv
		goto T
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		aQ = av
		aR = z
		aS = bv
		goto r
	}
	dS = 0
	dT = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[61])))
	hn = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[71])))
	ho = m.Env.PyDict_SetItem(m, q, hm, hn)
	a = m.M
	if ho < dS {
		goto W
	}
	aw = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	hq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	hr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	hs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	A = Fn5343(m, aw+732832, hp, hq, hr, hs)
	a = m.M
	if A == 0 {
		goto W
	}
	ht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	if ax == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = A
	B = Fn5341(m, z, d+52, -2147483647, dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	if B == 0 {
		bw = av
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hv = m.G9
	hw = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[77])))
	if hu != hv {
		goto a1
	}
	hx = m.Env.PyDict_SetItem(m, e, dZ, B)
	a = m.M
	d0 = hx
a2:
	d1 = 0
	if d0 < d1 {
		ay = av
		az = d1
		aA = B
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	d4 = 16
	d5 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[57])))
	hA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[24])))
	C = Fn5344(m, i, hz, hA, e, h)
	a = m.M
	if C == 0 {
		bw = d4
		goto t
	}
	hB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	d6 = 0
	d7 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[21])))
	hD = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[57])))
	hE = m.Env.PyDict_SetItem(m, hC, hD, C)
	a = m.M
	if hE < d6 {
		ay = d4
		az = d6
		aA = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto aa
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto ac
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto ad
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto b
	}
	eg = 0
	eh = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[21])))
	hG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, af)
	a = m.M
	if eg <= hH {
		goto a3
	}
	D = 1
	E = af
	F = eg
	G = 0
	goto e
T:
	aQ = en
	aR = 0
	aS = eo
	goto r
i:
	em = 0
	r = e
	H = ay
	I = em
	J = az
	K = em
	L = h
	N = i
	O = aA
	goto g
aX:
	gX = m.Env.PyObject_SetItem(m, e, dB, n)
	a = m.M
	dC = gX
	goto aY
t:
	el = 0
	aQ = bw
	aR = el
	aS = el
	goto r
f:
	ek = 0
	r = e
	H = ag
	I = ek
	J = ah
	K = ai
	L = h
	N = i
	O = ek
	goto g
aZ:
	hj = m.Env.PyObject_SetItem(m, e, dN, o)
	a = m.M
	dO = hj
	goto a0
W:
	r = e
	H = av
	I = z
	J = q
	K = dS
	L = h
	N = i
	O = 0
	goto g
a1:
	hy = m.Env.PyObject_SetItem(m, e, dZ, B)
	a = m.M
	d0 = hy
	goto a2
a3:
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ei {
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ej
	if ej != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
ai:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP != 0 {
		goto c
	}
	hQ = m.G1
	hR = m.G3
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+28708)
	a = m.M
	goto c
ak:
	eP = 0
	goto al
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, eG, f, eH, aU, aV, bi, eI, eJ, N, aD, eK, eL, eM, aE, bj int32
	var ac, bk, aF, bl, eN, bm, bn, ak, eO, aG, eP, eQ, eR, bo, bp, eS int32
	var bq, br, bs, bt, bu, bv, g, bw, eT, aH, eU, bx, eV, by, eW, eX int32
	var n, eY, bz, eZ, bA, e0, e1, i, bB, bC, bD, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, aI, bE, bF, bG, fa, aJ, bH, bI, bJ, h, bK, fb, aW int32
	var fc, al, bL, bM, fd, fe, ff, bN, o, fg, bO, fh, bP, fi, fj, p int32
	var aK, bQ, bR, fk, bS, aX, fl, bT, fm, fn, q, bU, fo, bV, fp, bW int32
	var fq, fr, O, bX, bY, bZ, fs, b0, b1, b2, b3, b4, ft, aY, fu, am int32
	var b5, b6, fv, fw, fx, b7, r, fy, b8, fz, b9, fA, fB, s, ca, cb int32
	var cc, fC, cd, aZ, fD, ce, fE, fF, t, cf, fG, cg, fH, ch, fI, fJ int32
	var P, ci, cj, ck, fK, cl, cm, cn, co, cp, fL, a0, fM, an, cq, cr int32
	var fN, fO, fP, cs, u, fQ, ct, fR, cu, fS, fT, v, aL, cv, cw, fU int32
	var cx, a1, fV, cy, fW, fX, w, cz, fY, cA, fZ, cB, f0, f1, Q, cC int32
	var cD, cE, f2, cF, cG, cH, cI, cJ, f3, a2, f4, ao, cK, cL, f5, f6 int32
	var f7, cM, x, f8, cN, f9, cO, ga, gb, F, a3, cP, cQ, cR, ap, gc int32
	var gd, ge, gf, ad, cS, gg, cT, cU, cV, cW, cX, gh, a4, gi, aq, cY int32
	var cZ, gj, gk, gl, c0, y, gm, c1, gn, c2, gp, gq, G, a5, c3, c4 int32
	var c5, ar, gr, gs, gt, gu, ae, c6, gv, c7, c8, c9, da, db, gw, a6 int32
	var gx, as, dc, dd, gy, gz, gA, de, z, gB, df, gC, dg, gD, gE, H int32
	var a7, dh, di, dj, at, gF, gG, gH, gI, af, dk, gJ, dl, dm, dn, do int32
	var dp, gK, a8, gL, au, dq, dr, gM, gN, gO, ds, A, gP, dt, gQ, du int32
	var gR, gS, I, a9, dv, dw, dx, av, gT, gU, gV, gW, ag, dy, gX, dz int32
	var dA, dB, dC, dD, gY, ba, gZ, aw, dE, dF, g0, g1, g2, dG, B, g3 int32
	var dH, g4, dI, g5, g6, J, bb, dJ, dK, dL, ax, g7, g8, g9, ha, ah int32
	var dM, hb, dN, dO, dP, dQ, dR, hc, bc, hd, ay, dS, dT, he, hf, hg int32
	var dU, C, hh, dV, hi, dW, hj, hk, K, bd, dX, dY, dZ, az, hl, hm int32
	var hn, ho, ai, d0, hp, d1, d2, d3, d4, aA, aB, hq, hr, L, hs, d5 int32
	var ht, d6, hu, hv, D, d7, d8, hw, d9, be, hx, ea, hy, hz, E, hA int32
	var eb, hB, ec, hC, hD, R, ed, ee, ef, hE, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, S, T, er, bf, bg, es, j, k, l, b, c int32
	var d, e, et, eu, aM, aN, aO, aP, ev, ew, U, V, W, aQ, aR, aS int32
	var ex, ey, X, Y, ez, eA, Z, aa, eB, aj, ab, eC, eD, aT, eE, eF int32
	var aC int32
	var hF int64
	_, _, _ = eM, eO, eR
	bh = 0
	eG = m.G0
	f = eG - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bh
	eH = m.G1
	hF = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hF
	if l3 == bh {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto e
	}
	if aU == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 27237
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG + 3117
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG + 122975
	eP = m.G10
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, aG+122397, f)
	a = m.M
e:
	bv = m.G1
	Fn7957(m, bv+27209, 292, bv+1407)
	a = m.M
	aC = 0
h:
	m.G0 = f + 64
	return aC
i:
	eC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aT == 0 {
		aC = ab
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eE {
		aC = ab
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eF
	if eF != 0 {
		aC = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aC = ab
	goto h
c:
	eB = m.G1
	Fn7957(m, eB+27209, aa, eB+1407)
	a = m.M
	aj = Z
	ab = 0
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		aH = ac
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = eT
av:
	eU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[82])))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if by == 0 {
		goto aw
	}
	eW = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aH, bx)
	a = m.M
	n = eW
ax:
	if n != 0 {
		goto ay
	}
	Z = g
	aa = 295
	goto c
q:
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	bq = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, aF, 0)
	a = m.M
	if bq != 0 {
		g = bq
		goto p
	}
	br = 292
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		Z = bs
		aa = br
		goto c
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	Z = bu
	aa = br
	goto c
az:
	if N == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
j:
	bk = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[81])))
	if bl < 1 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if eN != 12 {
		goto q
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81]))) = bn
	ak = *(*int32)(unsafe.Add(a, uint32(bm+944804+bn<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	eO = m.Env.PyObject_Init(m, ak, aF)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	g = ak
	goto p
m:
	if l2 != 1 {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aE
	ac = aE
	goto j
n:
	eI = m.G1
	eJ = Fn8126(m, l3, l1+l2<<2, f+56, f+52, l2, aU, eI+27237)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if eJ < 0 {
		goto az
	}
	if l2 != 0 {
		ac = N
		goto j
	}
	if N != 0 {
		ac = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD + 27237
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aD + 3117
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aD + 122975
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, aD+122397, f+32)
	a = m.M
	goto e
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aV
	goto n
aw:
	eX = m.Env.PyObject_GetAttr(m, aH, bx)
	a = m.M
	n = eX
	goto ax
ay:
	eY = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[83])))
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bA == 0 {
		goto aC
	}
	e0 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, bz)
	a = m.M
	i = e0
aD:
	if i != 0 {
		goto aE
	}
	bB = 0
	aM = bB
	aN = n
	aO = bB
	aP = 295
aF:
	ev = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ev {
		U = aM
		V = aO
		W = aP
		goto f
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ew
	if ew != 0 {
		U = aM
		V = aO
		W = aP
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	U = aM
	V = aO
	W = aP
f:
	if V == 0 {
		X = U
		Y = W
		goto k
	}
	aQ = U
	aR = V
	aS = W
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		X = aQ
		Y = aS
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ey
	if ey != 0 {
		X = aQ
		Y = aS
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	X = aQ
	Y = aS
k:
	if X == 0 {
		Z = g
		aa = Y
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		Z = g
		aa = Y
		goto c
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		Z = g
		aa = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Z = g
	aa = Y
	goto c
aC:
	e1 = m.Env.PyObject_GetAttr(m, n, bz)
	a = m.M
	i = e1
	goto aD
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	e2 = m.G5
	if i == e2 {
		e3 = m.G1
		e4 = m.G10
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		m.Env.PyErr_SetString(m, e5, e3+76398)
		a = m.M
		e6 = m.G5
		aQ = 0
		aR = e6
		aS = 295
		goto aG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e8 = m.G9
	if e7 != e8 {
		goto aH
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e9 != 1 {
		goto aI
	}
	h = i
g:
	bK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84])))
	aW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[85])))
	fc = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fb, aW, fc)
	a = m.M
	if al == 0 {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bL {
		o = al
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bL + 1
	o = al
s:
	fg = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[86])))
	fh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if bP == 0 {
		goto aK
	}
	fi = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, o, bO)
	a = m.M
	p = fi
aL:
	aK = 296
	if p == 0 {
		bf = o
		bg = aK
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	fk = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[87])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if bT == 0 {
		goto aM
	}
	fm = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, aX, bS)
	a = m.M
	q = fm
aN:
	bU = 0
	if q != 0 {
		goto aO
	}
	b = bU
	c = p
	d = 0
	e = aK
a:
	et = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < et {
		goto u
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eu
	if eu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		U = b
		V = d
		W = e
		goto f
	}
	aM = b
	aN = c
	aO = d
	aP = e
	goto aF
v:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = bJ
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = i
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bG
	fa = m.G9
	aJ = Fn7949(m, fa, f+60, -2147483647)
	a = m.M
	if aJ != 0 {
		goto aP
	}
	U = bG
	V = i
	W = 294
	goto f
aI:
	aI = m.Env.PyDict_Copy(m, i)
	a = m.M
	if aI == 0 {
		U = 0
		V = i
		W = 295
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		h = aI
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF == 0 {
		bJ = aI
		goto v
	}
	h = aI
	goto g
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		h = aJ
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		h = aJ
		goto g
	}
	bJ = aJ
	goto v
b:
	b = j
	c = 0
	d = k
	e = l
	goto a
w:
	es = 0
	j = es
	k = es
	l = 296
	goto b
aJ:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aQ
	}
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bM, fe)
	a = m.M
	if ff == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bN = Fn7960(m, aW)
	a = m.M
	if bN == 0 {
		goto w
	}
	o = bN
	goto s
aK:
	fj = m.Env.PyObject_GetAttr(m, o, bO)
	a = m.M
	p = fj
	goto aL
l:
	j = 0
	k = bf
	l = bg
	goto b
aM:
	fn = m.Env.PyObject_GetAttr(m, aX, bS)
	a = m.M
	q = fn
	goto aN
aO:
	fo = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[88])))
	fp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if bW == 0 {
		goto aR
	}
	fq = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, q, bV)
	a = m.M
	O = fq
aS:
	if O == 0 {
		b = bU
		c = p
		d = q
		e = aK
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	bZ = 0
	fs = m.Env.PyDict_SetItem(m, h, p, O)
	a = m.M
	if bZ <= fs {
		goto aT
	}
	b = O
	c = p
	d = bZ
	e = aK
	goto a
aR:
	fr = m.Env.PyObject_GetAttr(m, q, bV)
	a = m.M
	O = fr
	goto aS
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	b4 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[84])))
	aY = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[85])))
	fu = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aY, fu)
	a = m.M
	if am == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		r = am
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b5 + 1
	r = am
A:
	fy = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if b9 == 0 {
		goto aV
	}
	fA = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, r, b8)
	a = m.M
	s = fA
aW:
	ca = 297
	if s == 0 {
		S = r
		T = ca
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	fC = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[87])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ce == 0 {
		goto aX
	}
	fE = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, aZ, cd)
	a = m.M
	t = fE
aY:
	cf = 0
	if t != 0 {
		goto aZ
	}
	b = 0
	c = s
	d = cf
	e = 298
	goto a
C:
	er = 0
	j = er
	k = er
	l = 297
	goto b
aU:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a0
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, b6, fw)
	a = m.M
	if fx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b7 = Fn7960(m, aY)
	a = m.M
	if b7 == 0 {
		goto C
	}
	r = b7
	goto A
aV:
	fB = m.Env.PyObject_GetAttr(m, r, b8)
	a = m.M
	s = fB
	goto aW
d:
	j = S
	k = 0
	l = T
	goto b
aX:
	fF = m.Env.PyObject_GetAttr(m, aZ, cd)
	a = m.M
	t = fF
	goto aY
aZ:
	fG = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[90])))
	fH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if ch == 0 {
		goto a1
	}
	fI = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, t, cg)
	a = m.M
	P = fI
a2:
	if P != 0 {
		goto a3
	}
	b = t
	c = s
	d = cf
	e = 298
	goto a
a1:
	fJ = m.Env.PyObject_GetAttr(m, t, cg)
	a = m.M
	P = fJ
	goto a2
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	ck = 0
	fK = m.Env.PyDict_SetItem(m, h, s, P)
	a = m.M
	if !(ck <= fK) {
		b = ck
		c = s
		d = P
		e = ca
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto F
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	cp = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[84])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[85])))
	fM = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a0, fM)
	a = m.M
	if an == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		u = an
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cq + 1
	u = an
G:
	fQ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[91])))
	fR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cu == 0 {
		goto a5
	}
	fS = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, u, ct)
	a = m.M
	v = fS
a6:
	aL = 300
	if v == 0 {
		bf = u
		bg = aL
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	fU = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[87])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cy == 0 {
		goto a7
	}
	fW = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a1, cx)
	a = m.M
	w = fW
a8:
	cz = 0
	if w != 0 {
		goto a9
	}
	b = cz
	c = v
	d = 0
	e = aL
	goto a
I:
	eq = 0
	j = eq
	k = eq
	l = 300
	goto b
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ba
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cr, fO)
	a = m.M
	if fP == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cs = Fn7960(m, a0)
	a = m.M
	if cs == 0 {
		goto I
	}
	u = cs
	goto G
a5:
	fT = m.Env.PyObject_GetAttr(m, u, ct)
	a = m.M
	v = fT
	goto a6
a7:
	fX = m.Env.PyObject_GetAttr(m, a1, cx)
	a = m.M
	w = fX
	goto a8
a9:
	fY = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[91])))
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cB == 0 {
		goto bb
	}
	f0 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, w, cA)
	a = m.M
	Q = f0
bc:
	if Q == 0 {
		b = cz
		c = v
		d = w
		e = aL
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	cE = 0
	f2 = m.Env.PyDict_SetItem(m, h, v, Q)
	a = m.M
	if cE <= f2 {
		goto bd
	}
	b = Q
	c = v
	d = cE
	e = aL
	goto a
bb:
	f1 = m.Env.PyObject_GetAttr(m, w, cA)
	a = m.M
	Q = f1
	goto bc
bd:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto K
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	cJ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[85])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f3, a2, f4)
	a = m.M
	if ao == 0 {
		goto be
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		x = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK + 1
	x = ao
M:
	f8 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[92])))
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cO == 0 {
		goto bf
	}
	ga = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, x, cN)
	a = m.M
	F = ga
bg:
	a3 = 301
	if F == 0 {
		S = x
		T = a3
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cR = 0
	ap = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[93])))
	gd = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	ge = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[84])))
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	ad = Fn7955(m, ap+784896, cR, gc, g, gd, ge, gf)
	a = m.M
	if ad != 0 {
		goto bh
	}
	b = cR
	c = F
	d = 0
	e = a3
	goto a
O:
	ep = 0
	j = ep
	k = ep
	l = 301
	goto b
be:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bi
	}
	f5 = m.G11
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cL, f6)
	a = m.M
	if f7 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cM = Fn7960(m, a2)
	a = m.M
	if cM == 0 {
		goto O
	}
	x = cM
	goto M
bf:
	gb = m.Env.PyObject_GetAttr(m, x, cN)
	a = m.M
	F = gb
	goto bg
bh:
	cS = 0
	gg = m.Env.PyDict_SetItem(m, h, F, ad)
	a = m.M
	if !(cS <= gg) {
		b = ad
		c = F
		d = cS
		e = a3
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	cX = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[84])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
	gi = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gh, a4, gi)
	a = m.M
	if aq == 0 {
		goto bj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		y = aq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY + 1
	y = aq
R:
	gm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[96])))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if c2 == 0 {
		goto bk
	}
	gp = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, y, c1)
	a = m.M
	G = gp
bl:
	a5 = 302
	if G == 0 {
		S = y
		T = a5
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	c5 = 0
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	gs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	gt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[84])))
	gu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	ae = Fn7955(m, ar+784912, c5, gr, g, gs, gt, gu)
	a = m.M
	if ae != 0 {
		goto bm
	}
	b = c5
	c = G
	d = 0
	e = a5
	goto a
T:
	eo = 0
	j = eo
	k = eo
	l = 302
	goto b
bj:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bn
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cZ, gk)
	a = m.M
	if gl == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c0 = Fn7960(m, a4)
	a = m.M
	if c0 == 0 {
		goto T
	}
	y = c0
	goto R
bk:
	gq = m.Env.PyObject_GetAttr(m, y, c1)
	a = m.M
	G = gq
	goto bl
bm:
	c6 = 0
	gv = m.Env.PyDict_SetItem(m, h, G, ae)
	a = m.M
	if !(c6 <= gv) {
		b = ae
		c = G
		d = c6
		e = a5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	db = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[84])))
	a6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
	gx = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gw, a6, gx)
	a = m.M
	if as == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dc {
		z = as
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dc + 1
	z = as
W:
	gB = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[98])))
	gC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dg == 0 {
		goto bp
	}
	gD = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, z, df)
	a = m.M
	H = gD
bq:
	a7 = 305
	if H == 0 {
		S = z
		T = a7
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	dj = 0
	at = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	gG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	gI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	af = Fn7955(m, at+784928, dj, gF, g, gG, gH, gI)
	a = m.M
	if af != 0 {
		goto br
	}
	b = dj
	c = H
	d = 0
	e = a7
	goto a
Y:
	en = 0
	j = en
	k = en
	l = 305
	goto b
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bs
	}
	gy = m.G11
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dd, gz)
	a = m.M
	if gA == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	de = Fn7960(m, a6)
	a = m.M
	if de == 0 {
		goto Y
	}
	z = de
	goto W
bp:
	gE = m.Env.PyObject_GetAttr(m, z, df)
	a = m.M
	H = gE
	goto bq
br:
	dk = 0
	gJ = m.Env.PyDict_SetItem(m, h, H, af)
	a = m.M
	if !(dk <= gJ) {
		b = af
		c = H
		d = dk
		e = a7
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto Z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		goto aa
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = do
	if do != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	dp = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[84])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	gL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gK, a8, gL)
	a = m.M
	if au == 0 {
		goto bt
	}
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		A = au
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dq + 1
	A = au
ab:
	gP = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[100])))
	gQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if du == 0 {
		goto bu
	}
	gR = m.T0[du].(func(*base.Module, int32, int32) int32)(m, A, dt)
	a = m.M
	I = gR
bv:
	a9 = 306
	if I == 0 {
		S = A
		T = a9
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dv {
		goto ac
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dw
	if dw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	dx = 0
	av = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	gU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	gV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84])))
	gW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	ag = Fn7955(m, av+784944, dx, gT, g, gU, gV, gW)
	a = m.M
	if ag != 0 {
		goto bw
	}
	b = dx
	c = I
	d = 0
	e = a9
	goto a
ad:
	em = 0
	j = em
	k = em
	l = 306
	goto b
bt:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bx
	}
	gM = m.G11
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, dr, gN)
	a = m.M
	if gO == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ds = Fn7960(m, a8)
	a = m.M
	if ds == 0 {
		goto ad
	}
	A = ds
	goto ab
bu:
	gS = m.Env.PyObject_GetAttr(m, A, dt)
	a = m.M
	I = gS
	goto bv
bw:
	dy = 0
	gX = m.Env.PyDict_SetItem(m, h, I, ag)
	a = m.M
	if !(dy <= gX) {
		b = ag
		c = I
		d = dy
		e = a9
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto af
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	dD = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[84])))
	ba = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gY, ba, gZ)
	a = m.M
	if aw == 0 {
		goto by
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		B = aw
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE + 1
	B = aw
ag:
	g3 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[102])))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dI == 0 {
		goto bz
	}
	g5 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, B, dH)
	a = m.M
	J = g5
bA:
	bb = 311
	if J == 0 {
		S = B
		T = bb
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	dL = 0
	ax = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[93])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	ha = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	ah = Fn7955(m, ax+784960, dL, g7, g, g8, g9, ha)
	a = m.M
	if ah != 0 {
		goto bB
	}
	b = dL
	c = J
	d = 0
	e = bb
	goto a
ai:
	el = 0
	j = el
	k = el
	l = 311
	goto b
by:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bC
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dF, g1)
	a = m.M
	if g2 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dG = Fn7960(m, ba)
	a = m.M
	if dG == 0 {
		goto ai
	}
	B = dG
	goto ag
bz:
	g6 = m.Env.PyObject_GetAttr(m, B, dH)
	a = m.M
	J = g6
	goto bA
bB:
	dM = 0
	hb = m.Env.PyDict_SetItem(m, h, J, ah)
	a = m.M
	if !(dM <= hb) {
		b = ah
		c = J
		d = dM
		e = bb
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto ak
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[84])))
	bc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[85])))
	hd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bc, hd)
	a = m.M
	if ay == 0 {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		C = ay
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS + 1
	C = ay
al:
	hh = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[104])))
	hi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dW == 0 {
		goto bE
	}
	hj = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, C, dV)
	a = m.M
	K = hj
bF:
	bd = 312
	if K == 0 {
		S = C
		T = bd
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	dZ = 0
	az = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	hm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	hn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	ho = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[105])))
	ai = Fn7955(m, az+784976, dZ, hl, g, hm, hn, ho)
	a = m.M
	if ai != 0 {
		goto bG
	}
	b = dZ
	c = K
	d = 0
	e = bd
	goto a
an:
	ek = 0
	j = ek
	k = ek
	l = 312
	goto b
bD:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bH
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dU = Fn7960(m, bc)
	a = m.M
	if dU == 0 {
		goto an
	}
	C = dU
	goto al
bE:
	hk = m.Env.PyObject_GetAttr(m, C, dV)
	a = m.M
	K = hk
	goto bF
bG:
	d0 = 0
	hp = m.Env.PyDict_SetItem(m, h, K, ai)
	a = m.M
	if !(d0 <= hp) {
		b = ai
		c = K
		d = d0
		e = bd
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto ao
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d2
	if d2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ap:
	aA = 0
	aB = 313
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[85])))
	L = Fn7947(m, hr)
	a = m.M
	if L == aA {
		bf = aA
		bg = aB
		goto l
	}
	hs = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[106])))
	ht = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d6 == 0 {
		goto bI
	}
	hu = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, L, d5)
	a = m.M
	D = hu
bJ:
	if D == 0 {
		j = L
		k = aA
		l = aB
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	hw = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[87])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ea == 0 {
		goto bK
	}
	hy = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, be, d9)
	a = m.M
	E = hy
bL:
	if E != 0 {
		goto bM
	}
	b = 0
	c = D
	d = aA
	e = aB
	goto a
bI:
	hv = m.Env.PyObject_GetAttr(m, L, d5)
	a = m.M
	D = hv
	goto bJ
bK:
	hz = m.Env.PyObject_GetAttr(m, be, d9)
	a = m.M
	E = hz
	goto bL
bM:
	hA = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[107])))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if ec == 0 {
		goto bN
	}
	hC = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, E, eb)
	a = m.M
	R = hC
bO:
	if R == 0 {
		b = E
		c = D
		d = aA
		e = aB
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	ef = 0
	hE = m.Env.PyDict_SetItem(m, h, D, R)
	a = m.M
	if ef <= hE {
		goto bP
	}
	b = ef
	c = D
	d = R
	e = aB
	goto a
bN:
	hD = m.Env.PyObject_GetAttr(m, E, eb)
	a = m.M
	R = hD
	goto bO
bP:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		goto as
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ei {
		aj = g
		ab = h
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	if ej != 0 {
		aj = g
		ab = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aj = g
	ab = h
	goto i
}
func Fn8495(m *base.Module, l0 int32) int32 {
	a := m.M
	var dZ, d, d0, aZ, d1, d2, d3, a0, a1, af, at, a2, a3, a4, a5, a6 int32
	var a7, au, d4, d5, d6, d7, av, a8, aw, a9, d8, ba, ax, d9, bb, ea int32
	var bc, bd, be, bf, bg, bh, bi, ay, l, V, bj, bk, az, eb, ec, E int32
	var ag, w, ed, ee, bl, bm, ef, bn, bo, aA, W, eg, eh, aB, ah, aC int32
	var aD, ai, aj, aE, ak, aF, aG, ei, bp, bq, al, ej, am, br, bs, ek int32
	var bt, bu, el, bv, bw, em, bx, by, bz, aH, an, ao, en, eo, ep, bA int32
	var eq, bB, er, bC, es, bD, et, bE, X, bF, bG, bH, bI, eu, ev, aI int32
	var ew, ex, ey, bJ, bK, bL, bM, bN, bO, bP, ez, eA, eB, eC, eD, aJ int32
	var eE, eF, eG, eH, aK, eI, eJ, bQ, eK, eL, r, aL, eM, eN, eO, eP int32
	var F, aM, eQ, eR, eS, eT, eU, eV, ap, G, bR, bS, eW, eX, eY, bT int32
	var bU, bV, eZ, aN, e0, x, bW, e1, bX, H, e2, e3, e4, bY, bZ, b0 int32
	var b1, aO, e5, e6, aP, e7, n, b2, b3, aq, b4, I, e8, e9, fa, b5 int32
	var b6, J, fb, fc, fd, b7, b8, b9, ca, cb, fe, aQ, ff, y, cc, fg int32
	var cd, K, fh, fi, fj, ce, cf, cg, ch, aR, fk, fl, ci, fm, z, cj int32
	var fn, ck, L, fo, fp, fq, cl, cm, cn, co, fr, fs, o, ft, fu, fv int32
	var fw, cp, cq, cr, cs, ct, aS, fx, fy, cu, fz, A, cv, fA, cw, N int32
	var fB, fC, fD, cx, cy, cz, cA, fE, fF, u, fG, cB, fH, cC, fI, fJ int32
	var B, cD, cE, fK, fL, fM, cF, cG, cH, cI, fN, cJ, p, cK, cL, cM int32
	var O, fO, fP, fQ, cN, cO, P, fR, fS, fT, cP, cQ, cR, cS, cT, fU int32
	var cU, q, cV, cW, cX, Q, fV, fW, fX, cY, cZ, R, fY, fZ, f0, c0 int32
	var c1, c2, c3, c4, c5, f1, f2, Y, f3, f4, S, c6, c7, c8, f5, f6 int32
	var f7, c9, da, db, f8, f9, Z, ga, gb, T, dc, dd, de, gc, gd, ge int32
	var df, dg, h, ar, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var i, C, dh, gs, gt, gu, di, gv, gw, gx, dj, gy, gz, gA, dk, gB int32
	var gC, gD, dl, gE, gF, gG, dm, gH, gI, gJ, aa, gK, gL, gM, gN, s int32
	var gO, dn, do, dp, dq, dr, ds, dt, gP, gQ, gR, du, dv, t, dw, dx int32
	var gS, gT, gU, ab, dy, gV, gW, gX, gY, v, gZ, ac, dz, dA, g0, g1 int32
	var g2, dB, dC, U, dD, dE, g3, g4, g5, dF, dG, ad, ae, dH, dI, D int32
	var e, f, g, dJ, dK, j, k, dL, dM, dN, aT, aU, dO, dP, g6, g7 int32
	var g8, aV, aW, dQ, dR, dS, dT, b, c, g9, dU, ha, hb, aX, dV, as int32
	var hc, dW, dX, hd, he, hf, hg, hh, hi, dY, aY int32
	var hj, hk int64
	_, _, _ = d8, gO, gZ
	dZ = m.G0
	d = dZ - 256
	m.G0 = d
	d0 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[108])))
	if aZ == 0 {
		goto V
	}
	if aZ != l0 {
		goto W
	}
	aY = 0
j:
	m.G0 = d + 256
	return aY
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0 + 1
X:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[108]))) = l0
	af = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109]))) = af
	at = 0
	if af != 0 {
		goto Y
	}
	b = at
	c = 1
a:
	g9 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[108])))
	if dU == 0 {
		goto Z
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[109])))
	if b^1|base.B2i32(hb == 0) != 0 {
		as = dU
		goto aa
	}
	aX = m.G1
	Fn8507(m, aX+90343, c, aX+2636)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[108])))
	if dV == 0 {
		goto e
	}
	as = dV
aa:
	hc = m.G1
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[108]))) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
e:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[108])))
	if hi != 0 {
		goto ab
	}
	dY = -1
ac:
	aY = dY
	goto j
W:
	d1 = m.G1
	d2 = m.G6
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+121680)
	a = m.M
	aY = -1
	goto j
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
ad:
	a3 = m.G1
	a4 = m.Env.PyImport_AddModuleRef(m, a3+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[110]))) = a4
	if a4 == 0 {
		b = at
		c = 1
		goto a
	}
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[111]))) = a6
	if a6 == 0 {
		b = at
		c = 1
		goto a
	}
	a7 = 0
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[108])))
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110])))
	d6 = m.Env.PyObject_SetAttrString(m, d4, au+104043, d5)
	a = m.M
	if !(a7 <= d6) {
		b = a7
		c = 1
		goto a
	}
	d7 = m.G7
	av = *(*int32)(unsafe.Add(a, uint32(d7)))
	if av&-65536 == 51314688 {
		goto ae
	}
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(av) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(av)>>(uint(a8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw + 90348
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw + 60639
	a9 = d + 48
	d8 = m.Env.PyOS_snprintf(m, a9, int32(200), aw+90976, d+a8)
	a = m.M
	ba = 1
	ax = 0
	d9 = m.Env.PyErr_WarnEx(m, ax, a9, ba)
	a = m.M
	if d9 < ax {
		b = ax
		c = ba
		goto a
	}
ae:
	bb = 0
	ea = m.G1
	bc = m.Env.PyTuple_New(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[112]))) = bc
	if bc == 0 {
		b = bb
		c = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, be+122975, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[113]))) = bf
	if bf == 0 {
		b = bd
		c = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyUnicode_FromStringAndSize(m, bh+122975, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114]))) = bi
	if bi == 0 {
		b = bg
		c = 1
		goto a
	}
	ay = 0
	l = m.Env.PyBytes_FromStringAndSize(m, ay, int32(898))
	a = m.M
	if l == ay {
		b = ay
		c = 1
		goto a
	}
	V = l + 16
	bj = 0
	bk = bj
	az = bj
af:
	eb = m.G1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+425680+az))))
	E = bk
	ag = ec | 65280
	w = az + 1
ag:
	if ag&1 == 0 {
		goto ah
	}
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+425680+w))))
	*(*uint8)(unsafe.Add(a, uint32(V+E))) = uint8(ee)
	bl = 1
	ai = E + bl
	aj = w + bl
ai:
	if 898 <= uint32(ai) {
		goto aj
	}
	if ag&512 == 0 {
		bk = ai
		az = aj
		goto af
	}
	E = ai
	ag = int32(uint32(ag) >> 1)
	w = aj
	goto ag
aj:
	if aj != 677 {
		goto ak
	}
	aE = 0
	ak = aE
	aF = aE
	aG = aE
al:
	ei = m.G1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ei+425408+ak))))
	bq = 0
	al = m.Env.PyUnicode_DecodeUTF8(m, V+aF, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	if al == bq {
		am = al
		goto k
	}
	if uint32(aG) < 14 {
		am = al
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = ej
k:
	if am != 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	b = 0
	c = 1
	goto a
ah:
	bm = w + 2
	ef = m.G1
	bn = ef + 425680 + w
	bo = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	aA = bo & 255
	W = int32(*(*uint8)(unsafe.Add(a, uint32(bn+1))))
	if bo <= -1 {
		goto an
	}
	aB = bm
	ah = W
	aC = aA
m:
	aD = ah + 3
	if aD == 0 {
		goto ao
	}
	base.MemoryCopy(m, V+E, V+(E-(aC+ah))+-3, aD)
ao:
	ai = aD + E
	aj = aB
	goto ai
an:
	if !(base.I32_extend8_s(W) < 0) {
		aB = bm
		ah = W & 31
		aC = W<<2&384 + aA
		goto m
	}
	eg = m.G1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+425680+w+2))))
	aB = w + 3
	ah = eh
	aC = W<<7&16256 + aA
	goto m
n:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = dS
	c = dT
	goto a
ak:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+89267)
	a = m.M
	aV = 1
	aW = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dQ {
		b = aW
		c = aV
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		b = aW
		c = aV
		goto a
	}
	dS = aW
	dT = aV
	goto n
ap:
	el = m.G1
	bv = V + bt
	bw = m.Env.PyBytes_FromStringAndSize(m, bv, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[115]))) = bw
	if bw == 0 {
		goto o
	}
	em = m.G1
	bx = m.Env.PyBytes_FromStringAndSize(m, bv+23, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[116]))) = bx
	if bx == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aH = 116
aq:
	an = 1
	ao = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en+948836+aH)))
	ep = m.Env.PyObject_Hash(m, eo)
	a = m.M
	if ep == -1 {
		b = ao
		c = an
		goto a
	}
	bA = aH + 4
	if bA != 388 {
		aH = bA
		goto aq
	}
	eq = m.G1
	bB = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[117]))) = bB
	if bB == 0 {
		b = ao
		c = an
		goto a
	}
	er = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[118]))) = bC
	if bC == 0 {
		b = ao
		c = an
		goto a
	}
	es = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[119]))) = bD
	if bD == 0 {
		b = ao
		c = an
		goto a
	}
	et = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	bE = 1
	X = m.Env.PyTuple_Pack(m, bE, d)
	a = m.M
	if X == 0 {
		goto ar
	}
	bF = m.G1
	bG = Fn8496(m, 0, bF+789040, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[120]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		aI = bG
		goto as
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[120])))
	aI = ev
as:
	if aI != 0 {
		bJ = aI
		goto q
	}
ar:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto au
	}
	b = bE
	c = 1
	goto a
am:
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek+948836+ak+116))) = am
	bt = aF + bp
	bu = aG + 1
	if bu != 66 {
		ak = ak + 4
		aF = bt
		aG = bu
		goto al
	}
	goto ap
o:
	aT = 1
	aU = 0
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		b = aU
		c = aT
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP == 0 {
		dS = aU
		dT = aT
		goto n
	}
	b = aU
	c = aT
	goto a
q:
	bK = m.G1
	bL = 0
	bM = Fn8496(m, bJ, bK+789128, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[121]))) = bM
	if bM == bL {
		goto av
	}
	bN = m.G1
	bO = 0
	bP = Fn8496(m, bO, bN+789148, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[122]))) = bP
	if bP != 0 {
		goto aw
	}
av:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez != 0 {
		goto c
	}
aw:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA != 0 {
		goto c
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto c
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[123])))
	if eD == 0 {
		goto ax
	}
	aJ = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[108])))
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	eG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[125])))
	eH = m.Env.PyObject_SetAttr(m, eE, eF, eG)
	a = m.M
	if eH < 0 {
		goto c
	}
ax:
	aK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aK == 0 {
		goto c
	}
	eI = m.G1
	eJ = m.Env.PyDict_GetItemString(m, aK, eI+90348)
	a = m.M
	if eJ != 0 {
		goto ay
	}
	bQ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[108])))
	eL = m.Env.PyDict_SetItemString(m, aK, bQ+90348, eK)
	a = m.M
	if eL < 0 {
		goto c
	}
ay:
	r = m.G1
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128]))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129]))) = r + 949200
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130]))) = r + 949152
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))) = r + 949140
	eM = Fn8497(m)
	a = m.M
	if eM < 0 {
		goto c
	}
	eN = Fn8498(m)
	a = m.M
	if eN < 0 {
		goto c
	}
	eO = Fn8499(m)
	a = m.M
	if eO < 0 {
		goto c
	}
	eP = Fn8500(m)
	a = m.M
	if eP < 0 {
		goto c
	}
	F = 1
	aM = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[109])))
	eR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132])))
	eS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[133])))
	eT = m.Env.PyDict_SetItem(m, eQ, eR, eS)
	a = m.M
	if 0 <= eT {
		goto az
	}
	b = F
	c = 3
	goto a
au:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[120])))
	bJ = ey
	goto q
c:
	dN = 1
	b = dN
	c = dN
	goto a
az:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[134])))
	ap = 0
	G = Fn8501(m, eV, ap, ap, ap, ap)
	a = m.M
	if G == 0 {
		b = F
		c = 8
		goto a
	}
	bR = 0
	bS = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[109])))
	eX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, G)
	a = m.M
	if bR <= eY {
		goto aA
	}
	e = G
	f = 8
	g = bR
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if g == 0 {
		b = F
		c = f
		goto a
	}
	j = f
	k = g
d:
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		b = F
		c = j
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		b = F
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = F
	c = j
	goto a
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	bV = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eZ
	aN = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[136])))
	x = Fn8501(m, e0, d+48, 1, aN, aN)
	a = m.M
	if x == 0 {
		b = 1
		c = 9
		goto a
	}
	bW = 9
	e1 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[135])))
	H = Fn8502(m, x, bX)
	a = m.M
	if H == 0 {
		e = x
		f = bW
		g = aN
		goto b
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[109])))
	e4 = m.Env.PyDict_SetItem(m, e3, bX, H)
	a = m.M
	if !(0 <= e4) {
		e = x
		f = bW
		g = H
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aO = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e6
	aP = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[139])))
	n = Fn8501(m, e7, d+48, 2, aP, aP)
	a = m.M
	if n == 0 {
		b = 1
		c = 10
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[138])))
	aq = 10
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[137])))
	I = Fn8502(m, n, b4)
	a = m.M
	if I == 0 {
		e = n
		f = aq
		g = aP
		goto b
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[109])))
	fa = m.Env.PyDict_SetItem(m, e9, b4, I)
	a = m.M
	if !(0 <= fa) {
		e = n
		f = aq
		g = I
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	J = Fn8502(m, n, b3)
	a = m.M
	if J == 0 {
		e = n
		f = aq
		g = 0
		goto b
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[109])))
	fd = m.Env.PyDict_SetItem(m, fc, b3, J)
	a = m.M
	if fd < 0 {
		e = n
		f = aq
		g = J
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cb = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fe
	aQ = 0
	ff = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[141])))
	y = Fn8501(m, ff, d+48, 1, aQ, aQ)
	a = m.M
	if y == 0 {
		b = 1
		c = 11
		goto a
	}
	cc = 11
	fg = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[140])))
	K = Fn8502(m, y, cd)
	a = m.M
	if K == 0 {
		e = y
		f = cc
		g = aQ
		goto b
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[109])))
	fj = m.Env.PyDict_SetItem(m, fi, cd, K)
	a = m.M
	if !(0 <= fj) {
		e = y
		f = cc
		g = K
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aR = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[143])))
	ci = 1
	fm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[144])))
	z = Fn8501(m, fl, d+48, ci, fm, ci)
	a = m.M
	if z == 0 {
		b = 1
		c = 13
		goto a
	}
	cj = 13
	fn = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[142])))
	L = Fn8502(m, z, ck)
	a = m.M
	if L == 0 {
		e = z
		f = cj
		g = 0
		goto b
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[109])))
	fq = m.Env.PyDict_SetItem(m, fp, ck, L)
	a = m.M
	if fq < 0 {
		e = z
		f = cj
		g = L
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto B
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[137])))
	o = Fn8503(m, fs)
	a = m.M
	if o == 0 {
		b = 1
		c = 15
		goto a
	}
	ft = m.G31
	if o == ft {
		goto C
	}
	fu = m.G30
	if o == fu {
		goto C
	}
	fv = m.G5
	if o != fv {
		goto aB
	}
C:
	fw = m.G31
	cr = base.B2i32(o == fw)
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if cr == 0 {
		goto h
	}
	aS = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[146])))
	cu = 1
	fz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[147])))
	A = Fn8501(m, fy, d+48, cu, fz, cu)
	a = m.M
	if A != 0 {
		goto aD
	}
	b = 1
	c = 16
	goto a
aB:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cp <= cq {
		cr = cq
		goto aC
	}
	e = o
	f = 15
	g = cp
	goto b
h:
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[134])))
	u = Fn8503(m, fF)
	a = m.M
	if u != 0 {
		goto aE
	}
	b = 1
	c = 18
	goto a
aD:
	cv = 16
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[145])))
	N = Fn8502(m, A, cw)
	a = m.M
	if N == 0 {
		e = A
		f = cv
		g = 0
		goto b
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[109])))
	fD = m.Env.PyDict_SetItem(m, fC, cw, N)
	a = m.M
	if fD < 0 {
		e = A
		f = cv
		g = N
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
aE:
	fG = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[148])))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cC == 0 {
		goto aF
	}
	fI = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	B = fI
aG:
	if B != 0 {
		goto aH
	}
	e = u
	f = 18
	g = 0
	goto b
aF:
	fJ = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	B = fJ
	goto aG
aH:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[149])))
	fM = m.Env.PyObject_RichCompare(m, B, fL, int32(5))
	a = m.M
	cF = Fn8504(m, fM)
	a = m.M
	if !(0 <= cF) {
		j = 18
		k = B
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if cF == 0 {
		goto aI
	}
	cI = m.G1
	hj = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hj
	fN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[139])))
	cJ = 0
	p = Fn8501(m, fN, d+48, 2, cJ, cJ)
	a = m.M
	if p != 0 {
		goto aJ
	}
	b = 1
	c = 19
	goto a
g:
	c5 = 23
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[138])))
	Y = Fn8503(m, f2)
	a = m.M
	if Y == 0 {
		D = c5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f4
	S = Fn8505(m, Y, d+52, -2147483647)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	if S == 0 {
		D = c5
		goto f
	}
	c8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[109])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[151])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, S)
	a = m.M
	if 0 <= f7 {
		goto aK
	}
	j = 23
	k = S
	goto d
I:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto g
aI:
	cT = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hk
	fU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[152])))
	cU = 0
	q = Fn8501(m, fU, d+48, 2, cU, cU)
	a = m.M
	if q != 0 {
		goto aL
	}
	b = 1
	c = 21
	goto a
aJ:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[153])))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[150])))
	O = Fn8502(m, p, cM)
	a = m.M
	if O == 0 {
		j = 19
		k = p
		goto d
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[109])))
	fQ = m.Env.PyDict_SetItem(m, fP, cM, O)
	a = m.M
	if !(0 <= fQ) {
		e = O
		f = 19
		g = p
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	P = Fn8502(m, p, cL)
	a = m.M
	if P == 0 {
		j = 19
		k = p
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[109])))
	fT = m.Env.PyDict_SetItem(m, fS, cL, P)
	a = m.M
	if !(0 <= fT) {
		e = P
		f = 19
		g = p
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS == 0 {
		c4 = p
		goto I
	}
	goto g
aL:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[153])))
	cX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[150])))
	Q = Fn8502(m, q, cX)
	a = m.M
	if Q == 0 {
		j = 21
		k = q
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[109])))
	fX = m.Env.PyDict_SetItem(m, fW, cX, Q)
	a = m.M
	if !(0 <= fX) {
		e = Q
		f = 21
		g = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	R = Fn8502(m, q, cW)
	a = m.M
	if R == 0 {
		j = 21
		k = q
		goto d
	}
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[109])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cW, R)
	a = m.M
	if !(0 <= f0) {
		e = R
		f = 21
		g = q
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto g
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto g
	}
	c4 = q
	goto I
f:
	b = 1
	c = D
	goto a
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	db = 24
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[150])))
	Z = Fn8503(m, f9)
	a = m.M
	if Z == 0 {
		D = db
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	T = Fn8505(m, Z, d+52, -2147483647)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if T == 0 {
		D = db
		goto f
	}
	de = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[109])))
	gd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[154])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, T)
	a = m.M
	if !(0 <= ge) {
		j = 24
		k = T
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = 1
		c = 27
		goto a
	}
	ar = 27
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[155])))
	gh = m.G30
	gi = m.Env.PyDict_SetItem(m, h, gg, gh)
	a = m.M
	if gi < 0 {
		j = ar
		k = h
		goto d
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[156])))
	gl = m.G5
	gm = m.Env.PyDict_SetItem(m, h, gk, gl)
	a = m.M
	if gm < 0 {
		j = ar
		k = h
		goto d
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[157])))
	gq = m.G5
	gr = m.Env.PyDict_SetItem(m, h, gp, gq)
	a = m.M
	if gr < 0 {
		j = ar
		k = h
		goto d
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		j = ar
		k = h
		goto d
	}
	C = 27
	dh = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[158])))
	gt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[159])))
	gu = m.Env.PyDict_SetItem(m, i, gs, gt)
	a = m.M
	if gu < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	di = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[155])))
	gw = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[160])))
	gx = m.Env.PyDict_SetItem(m, i, gv, gw)
	a = m.M
	if gx < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dj = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[156])))
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[161])))
	gA = m.Env.PyDict_SetItem(m, i, gy, gz)
	a = m.M
	if gA < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dk = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[157])))
	gC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[162])))
	gD = m.Env.PyDict_SetItem(m, i, gB, gC)
	a = m.M
	if gD < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dl = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[163])))
	gF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[164])))
	gG = m.Env.PyDict_SetItem(m, i, gE, gF)
	a = m.M
	if gG < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	dm = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[165])))
	gI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[151])))
	gJ = m.Env.PyDict_SetItem(m, i, gH, gI)
	a = m.M
	if gJ < 0 {
		e = i
		f = C
		g = h
		goto b
	}
	aa = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[166])))
	gL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[167])))
	gM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	gN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[168])))
	s = Fn8506(m, aa+789008, 8, gK, gL, gM, gN)
	a = m.M
	if s == 0 {
		e = i
		f = C
		g = h
		goto b
	}
	gO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = h
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dn + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = i
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = do + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto Q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto R
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	dt = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[109])))
	gQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[166])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, s)
	a = m.M
	if 0 <= gR {
		goto aO
	}
	ad = 27
	ae = s
S:
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		D = ad
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		D = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	D = ad
	goto f
aO:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		b = 1
		c = 70
		goto a
	}
	dw = 70
	dx = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[165])))
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[145])))
	gU = m.Env.PyDict_SetItem(m, t, gS, gT)
	a = m.M
	if gU < 0 {
		ad = dw
		ae = t
		goto S
	}
	ab = m.G1
	dy = 0
	gV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169])))
	gW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[167])))
	gX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	gY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[170])))
	v = Fn8506(m, ab+789024, dy, gV, gW, gX, gY)
	a = m.M
	if v == dy {
		ad = dw
		ae = t
		goto S
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
	if ac == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	dz = 0
	dA = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[109])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[169])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, v)
	a = m.M
	if !(dz <= g2) {
		e = v
		f = 70
		g = dz
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		goto c
	}
	dD = 0
	dE = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[109])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[171])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, U)
	a = m.M
	if !(dD <= g5) {
		e = U
		f = 1
		g = dD
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
Z:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto e
	}
	he = m.G1
	hf = m.G3
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+90343)
	a = m.M
	goto e
ab:
	dY = 0
	goto ac
}
func Fn9267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fN
	hX = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 23870
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	cx = ak + 6181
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
	cz = ak + 30144
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ak+122397, b)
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
	Fn8947(m, cC+23850, 161, cC+918)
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
	Fn8947(m, ft+23850, Z, ft+918)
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
	Fn8947(m, fs+23850, bB, fs+918)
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
	p = Fn9272(m, k, b5, b5)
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
	Fn8947(m, cY+23850, 164, cY+918)
	a = m.M
	K = 0
	w = b
	goto d
H:
	f5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[174])))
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
	cE = Fn8967(m, bL)
	a = m.M
	if cE == 0 {
		goto G
	}
	x = cE
	goto H
p:
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[175])))
	bL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[176])))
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
	fP = Fn9245(m, l3, l1+l2<<2, b+88, bH, b+104, l2, bE, fO+23870, bH)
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
	bl = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 23870
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm + 122975
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, bm+122397, b+64)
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
	bp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[177])))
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
	cx = ak + 7131
	goto aM
aN:
	cy = 1
	goto aO
aP:
	cz = ak + 122975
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
	g = Fn8957(m, aG, cN, cO, bO)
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[178])))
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
	gj = Fn8997(m, c6, gi)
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[177])))
	dg = Fn9268(m, h, gs)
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
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[177])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[179])))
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
	hf = m.Env.PyErr_Format(m, he, hc+49538, b+48)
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
	g6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[175])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[180])))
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
	di = Fn9269(m, e, 0)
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
	dD = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[177])))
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
	gQ = m.Env.PyErr_Format(m, gP, gN+81188, b+32)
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
	dB = Fn9269(m, e, 0)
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
	dV = Fn8967(m, b1)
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
	hk = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[175])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[180])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[181])))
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
	d4 = Fn8967(m, b2)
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
	hv = m.Env.Py_EnterRecursiveCall(m, hu+19140)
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
	m.Env.PyErr_SetString(m, hz, hx+55227)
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[182])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[183])))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[184])))
	if eo < 1 {
		goto aB
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if hC != 28 {
		goto aB
	}
	ep = m.G1
	eq = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[184]))) = eq
	O = *(*int32)(unsafe.Add(a, uint32(ep+952004+eq<<2)+uint32(_consts[185])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[186])))
	hH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187])))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[189])))
	hK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[190])))
	an = Fn9271(m, hG, hF+5604, hH, P, hI, hJ, hK)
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
	Fn8947(m, eB+32394, bw, eB+918)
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
		hP = Fn9273(m, g, p)
		a = m.M
		l = hP
		goto aH
	}
b5:
	hQ = Fn9274(m, g, p)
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[191])))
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
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bZ, eP, b, d, eQ, eR, b0, eS, eT, eU, eV, b1, bp, eW, b2, eX int32
	var eY, eZ, e0, b3, e1, b4, bq, e2, b5, e3, e4, A, b6, b7, b8, b9 int32
	var ca, e5, e6, cb, br, e7, cc, e8, e9, l, fa, fb, fc, cd, ce, cf int32
	var fd, aI, bs, cg, aJ, fe, ch, bt, ff, ci, fg, fh, u, cj, ck, cl int32
	var fi, fj, aK, cm, bu, cn, co, cp, cq, cr, cs, fk, bv, fl, ah, ct int32
	var cu, fm, fn, fo, cv, cw, v, fp, cx, fq, cy, fr, fs, f, cz, cA int32
	var cB, cC, p, cD, x, cE, cF, bw, cG, ft, fu, bx, cH, aL, cI, cJ int32
	var W, cK, cL, fv, fw, B, cM, cN, fx, by, fy, bz, cO, cP, aM, cQ int32
	var cR, cS, q, bA, cT, cU, cV, r, X, fz, fA, fB, fC, fD, cW, bB int32
	var fE, fF, cX, fG, fH, fI, fJ, cY, ai, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, aN, c8, c9, fK, aO, fL, da, db, aP, bC, fM, fN, fO, dc int32
	var dd, fP, fQ, n, de, fR, fS, df, dg, dh, aQ, di, fT, dj, fU, bD int32
	var aR, aS, aT, dk, c, aU, aj, s, fV, fW, dl, fX, bE, dm, bF, dn int32
	var do, bG, bH, dp, dq, fY, fZ, f0, dr, ds, dt, du, f1, e, C, dv int32
	var f2, f3, dw, dx, aV, dy, f4, dz, bI, dA, dB, ak, f5, f6, f7, f8 int32
	var bJ, dC, dD, dE, f9, ga, gb, aW, dF, bK, dG, dH, dI, bL, al, am int32
	var dJ, dK, t, dL, dM, gc, bM, y, an, dN, gd, ge, dO, dP, dQ, dR int32
	var dS, ao, ap, aX, dT, dU, aY, dV, dW, gf, gg, bN, aZ, bO, dX, bP int32
	var dY, gh, dZ, bQ, d0, gi, o, d1, k, gj, d2, a0, gk, a1, gl, gm int32
	var gn, d3, Y, a2, gp, gq, Z, d4, d5, d6, gr, gs, gt, d7, d8, d9 int32
	var gu, gv, gw, gx, ea, gy, gz, gA, gB, gC, gD, a3, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, gE, el, em, gF, gG, gH, en, w, aq, ar int32
	var as, eo, ep, eq, bR, D, E, F, G, H, er, es, a4, et, eu, ev int32
	var ew, ex, ey, a5, a6, a7, a8, a9, ez, z, aa, ab, ac, ad, ae, af int32
	var eA, eB, bS, bT, bU, bV, bW, bX, I, J, K, L, N, O, eC, eD int32
	var at, au, av, aw, ax, ay, az, aA, ba, bb, bc, bd, be, bf, bg, bh int32
	var eE, eF, aB, aC, aD, aE, aF, aG, aH, bi, bj, bk, bl, bm, bn, bo int32
	var eG, eH, P, Q, R, S, T, U, eI, eJ, eK, eL, g, i, h, j int32
	var gI, eM, V, ag, bY, gJ, eN, eO int32
	_, _, _ = f8, gb, gH
	bZ = 0
	eP = m.G0
	b = eP - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eQ {
	case 0:
		goto am
	case 1:
		goto an
	default:
		eN = b
		eO = bZ
	}
ao:
	m.G0 = eN + 64
	return eO
z:
	gJ = *(*int32)(unsafe.Add(a, uint32(bY)+60))
	eN = bY
	eO = gJ
	goto ao
c:
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = -1
	Fn8975(m, V)
	a = m.M
	bY = ag
	goto z
a:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if gI == 0 {
		V = g
		ag = h
		goto c
	}
	eM = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, eM+24930, j, eM+918)
	a = m.M
	V = g
	ag = h
	goto c
h:
	if S == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if U == 0 {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eK {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eL
	if eL != 0 {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = P
	i = Q
	h = R
	j = T
	goto a
A:
	eG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eG {
		P = bi
		Q = bj
		R = bk
		S = bl
		T = bn
		U = bo
		goto h
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eH
	if eH != 0 {
		P = bi
		Q = bj
		R = bk
		S = bl
		T = bn
		U = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	P = bi
	Q = bj
	R = bk
	S = bl
	T = bn
	U = bo
	goto h
i:
	if aF == 0 {
		P = aB
		Q = aC
		R = aD
		S = aE
		T = aG
		U = aH
		goto h
	}
	bi = aB
	bj = aC
	bk = aD
	bl = aE
	bm = aF
	bn = aG
	bo = aH
	goto A
B:
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eE {
		aB = ba
		aC = bb
		aD = bc
		aE = bd
		aF = be
		aG = bf
		aH = bh
		goto i
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eF
	if eF != 0 {
		aB = ba
		aC = bb
		aD = bc
		aE = bd
		aF = be
		aG = bf
		aH = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = ba
	aC = bb
	aD = bc
	aE = bd
	aF = be
	aG = bf
	aH = bh
	goto i
j:
	if az == 0 {
		aB = at
		aC = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = aA
		goto i
	}
	ba = at
	bb = au
	bc = av
	bd = aw
	be = ax
	bf = ay
	bg = az
	bh = aA
	goto B
f:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		at = l0
		au = l1
		av = b
		aw = I
		ax = J
		ay = K
		az = N
		aA = O
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		at = l0
		au = l1
		av = b
		aw = I
		ax = J
		ay = K
		az = N
		aA = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	at = l0
	au = l1
	av = b
	aw = I
	ax = J
	ay = K
	az = N
	aA = O
	goto j
C:
	if bV == 0 {
		at = l0
		au = l1
		av = b
		aw = bS
		ax = bT
		ay = bU
		az = bW
		aA = bX
		goto j
	}
	I = bS
	J = bT
	K = bU
	L = bV
	N = bW
	O = bX
	goto f
d:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto D
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	bS = ae
	bT = ab
	bU = aa
	bV = ac
	bW = ad
	bX = af
	goto C
k:
	ez = 0
	z = a5
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	ae = ez
	af = ez
	goto d
E:
	a5 = ev
	a6 = ew
	a7 = 0
	a8 = ex
	a9 = ey
	goto k
F:
	ev = et
	ew = eu
	ex = 0
	ey = 0
	goto E
G:
	a4 = 0
	I = a4
	J = a4
	K = er
	L = es
	N = a4
	O = a4
	goto f
b:
	a5 = D
	a6 = E
	a7 = F
	a8 = G
	a9 = H
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fL
	da = b + 52
	db = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[192])))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[193])))
	if bC != fM {
		goto ap
	}
	dc = 24
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(aP+dc)))
	if dd == 0 {
		goto H
	}
	fP = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aP, da, -2147483646, 0)
	a = m.M
	n = fP
ar:
	if n != 0 {
		goto as
	}
	g = l0
	i = l1
	h = b
	j = 591
	goto a
q:
	fp = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[194])))
	fq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cy == 0 {
		goto at
	}
	fr = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, v, cx)
	a = m.M
	f = fr
au:
	cz = 587
	if f == 0 {
		er = cz
		es = v
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto I
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	if cB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	cC = 0
	p = m.Env.PyList_New(m, cC)
	a = m.M
	if p != 0 {
		goto av
	}
	cD = 0
	ba = l0
	bb = l1
	bc = b
	bd = cD
	be = cC
	bf = 588
	bg = f
	bh = cD
	goto B
an:
	if l2 != 0 {
		goto aw
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
am:
	eR = m.G5
	if l2 == eR {
		goto ax
	}
	b0 = 575
	if l2 == 0 {
		g = l0
		i = l1
		h = b
		j = b0
		goto a
	}
	eS = m.G1
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+77816)
	a = m.M
	g = l0
	i = l1
	h = b
	j = b0
	goto a
ax:
	eV = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[195])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eW)+76))
	if b2 == 0 {
		goto ay
	}
	eX = m.G31
	eY = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, bp, b1, eX)
	a = m.M
	b3 = eY
az:
	if 0 <= b3 {
		goto aA
	}
	g = l0
	i = l1
	h = b
	j = 577
	goto a
ay:
	eZ = m.G31
	e0 = m.Env.PyObject_SetAttr(m, bp, b1, eZ)
	a = m.M
	b3 = e0
	goto az
aA:
	e1 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[196])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b5 == 0 {
		goto aB
	}
	e3 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, bq, b4)
	a = m.M
	A = e3
aC:
	if A != 0 {
		goto aD
	}
	g = l0
	i = l1
	h = b
	j = 579
	goto a
aB:
	e4 = m.Env.PyObject_GetAttr(m, bq, b4)
	a = m.M
	A = e4
	goto aC
aD:
	b6 = m.Env.PyObject_Size(m, A)
	a = m.M
	if b6 == -1 {
		et = A
		eu = 579
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if b6 != 0 {
		goto aE
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		V = l0
		ag = b
		goto c
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = ca + 1
	V = l0
	ag = b
	goto c
aE:
	e6 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[196])))
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e7 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cc == 0 {
		goto aF
	}
	e8 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, br, cb)
	a = m.M
	l = e8
aG:
	if l != 0 {
		goto aH
	}
	g = l0
	i = l1
	h = b
	j = 584
	goto a
aF:
	e9 = m.Env.PyObject_GetAttr(m, br, cb)
	a = m.M
	l = e9
	goto aG
aH:
	fa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fb = m.G20
	if fa != fb {
		goto K
	}
	fc = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, l)
	a = m.M
	if fc == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if cd <= 1073741823 {
		goto aI
	}
	aJ = l
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	fe = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[196])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ff = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if ci == 0 {
		goto aJ
	}
	fg = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, bt, ch)
	a = m.M
	u = fg
aK:
	cj = 585
	if u == 0 {
		g = l0
		i = l1
		h = b
		j = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + 1
aL:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	aK = m.Env.PyObject_VectorcallMethod(m, fj, b+48, int32(-2147483647), cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto s
	}
	bu = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		co = bu
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto s
	}
	co = cn
aM:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if aK == 0 {
		g = l0
		i = l1
		h = b
		j = cj
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	cs = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[175])))
	bv = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[198])))
	fl = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bv, fl)
	a = m.M
	if ah == 0 {
		goto aN
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		v = ah
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	v = ah
	goto q
M:
	if 1073741823 < bs {
		aJ = aI
		goto r
	}
	cg = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		aJ = aI
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = aI
	goto r
K:
	cf = m.Env.PySequence_List(m, l)
	a = m.M
	if cf != 0 {
		goto aO
	}
	et = l
	eu = 584
	goto F
aI:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	aI = l
	bs = ce
	goto M
aO:
	fd = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = cf
	bs = fd
	goto M
aJ:
	fh = m.Env.PyObject_GetAttr(m, bt, ch)
	a = m.M
	u = fh
	goto aK
aN:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto N
	}
	fm = m.G11
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cu, fn)
	a = m.M
	if fo != 0 {
		goto aP
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
N:
	cv = Fn8967(m, bv)
	a = m.M
	if cv != 0 {
		v = cv
		goto q
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cw {
		aO = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cw + 1
	aO = l2
	goto p
at:
	fs = m.Env.PyObject_GetAttr(m, v, cx)
	a = m.M
	f = fs
	goto au
av:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
aQ:
	cF = -1
	bw = 0
aR:
	cG = cF + 1
	ft = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ft <= cG {
		goto aS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(fu+bw)))
	cH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cH + 1
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	if aL == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cK + 1
aU:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	B = m.Env.PyObject_VectorcallMethod(m, fw, b+48, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if B != 0 {
		goto aV
	}
	cQ = 0
aW:
	z = x
	aa = 588
	ab = cQ
	ac = p
	ad = f
	ae = 0
	af = 0
	goto d
aS:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	q = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if q != 0 {
		goto aX
	}
	bA = 0
	I = bA
	J = bA
	K = cz
	L = p
	N = f
	O = bA
	goto f
aY:
	cQ = B
	goto aW
aV:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fx <= by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = by + 1
	fy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+by<<2))) = B
	aM = 0
u:
	if aM == 0 {
		cF = cG
		bw = bw + 4
		goto aR
	}
	goto aY
aZ:
	bz = m.Env.PyList_Append(m, p, B)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		aM = bz
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		aM = bz
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aM = bz
	goto u
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cV = 589
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		ev = q
		ew = cV
		ex = 0
		ey = f
		goto E
	}
	X = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[200])))
	fB = m.G31
	fC = m.Env.PyDict_SetItem(m, r, fA, fB)
	a = m.M
	if fC < X {
		D = q
		E = cV
		F = X
		G = r
		H = f
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if cW == 0 {
		goto a0
	}
	bB = 587
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+19140)
	a = m.M
	if fF != 0 {
		D = q
		E = bB
		F = X
		G = r
		H = f
		goto b
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, f, q, r)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		ai = cX
		goto R
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		D = q
		E = bB
		F = X
		G = r
		H = f
		goto b
	}
	fH = m.G1
	fI = m.G12
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+55227)
	a = m.M
	a5 = q
	a6 = bB
	a7 = X
	a8 = r
	a9 = f
	goto k
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	c5 = Fn9287(m, l0, ai, b+60)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	if c5 == 1 {
		goto a1
	}
	if c5 == 0 {
		goto a2
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
a0:
	cY = m.Env.PyObject_Call(m, f, q, r)
	a = m.M
	if cY != 0 {
		ai = cY
		goto R
	}
	a5 = q
	a6 = 587
	a7 = X
	a8 = r
	a9 = f
	goto k
a2:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aO = fK
	goto p
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bY = b
	goto z
H:
	fQ = m.Env.PyObject_VectorcallDict(m, aP, da, int32(-2147483646), int32(0))
	a = m.M
	n = fQ
	goto ar
ap:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+85)))
	if fN&8 == 0 {
		goto H
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	dc = fO
	goto aq
as:
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fR = m.G20
	if de == fR {
		goto a3
	}
	fS = m.G21
	if de != fS {
		goto a4
	}
a3:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df <= 1073741823 {
		goto a5
	}
	c = n
	aU = 0
	aj = 0
w:
	s = aU
e:
	if aj != 0 {
		goto a6
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fV != fW {
		goto a7
	}
	if dl <= s {
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(fX+s<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dm < 1073741824 {
		do = dm
		bG = bE
		goto W
	}
	bH = bE
X:
	e = bH
	C = s + 1
a8:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f2 = m.G21
	if dv == f2 {
		goto a9
	}
	f3 = m.G20
	if dv != f3 {
		goto ba
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw != 2 {
		ak = dw
		goto Y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dy {
		dz = dx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dy + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dz = f4
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dA <= 1073741823 {
		dH = aV
		dI = dA
		bL = bI
		goto Z
	}
	al = aV
	am = bI
aa:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		ao = al
		ap = am
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK == 0 {
		dQ = al
		dR = e
		dS = am
		goto ab
	}
	ao = al
	ap = am
m:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	if aX == 0 {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	if aY == 0 {
		goto y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		goto y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dW
	if dW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
y:
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if bN == aZ {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+172))
	if bO == 0 {
		goto bc
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if dX < 1 {
		s = C
		goto e
	}
	bP = bO + 16
	dY = dX
bd:
	gh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gh == aZ {
		goto n
	}
	dZ = dY + -1
	if dZ == 0 {
		s = C
		goto e
	}
	bP = bP + 4
	dY = dZ
	goto bd
ac:
	bR = 0
	I = bR
	J = ep
	K = 591
	L = eq
	N = bR
	O = bR
	goto f
ad:
	if 1073741823 < bD {
		c = aR
		aU = aS
		aj = aT
		goto w
	}
	dk = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		c = aR
		aU = aS
		aj = aT
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aR
	aU = aS
	aj = aT
	goto w
a4:
	aQ = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aQ != 0 {
		goto be
	}
	di = 0
	bi = l0
	bj = l1
	bk = b
	bl = di
	bm = n
	bn = 591
	bo = di
	goto A
a5:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	dh = 0
	bD = dg
	aR = n
	aS = dh
	aT = dh
	goto ad
be:
	fT = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fT)+112))
	if dj == 0 {
		ep = n
		eq = aQ
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = fU
	aR = aQ
	aS = -1
	aT = dj
	goto ad
g:
	eo = 0
	bS = eo
	bT = aq
	bU = ar
	bV = c
	bW = as
	bX = eo
	goto C
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto ae
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	gE = Fn9329(m)
	a = m.M
	if gE != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	el = m.G1
	if y != 0 {
		goto bh
	}
	em = 30144
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	gF = m.G25
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, el+59132, b+32)
	a = m.M
bg:
	en = 591
	w = 0
	if y == w {
		I = w
		J = w
		K = en
		L = c
		N = w
		O = w
		goto f
	}
	z = y
	aa = en
	ab = w
	ac = c
	ad = w
	ae = w
	af = w
	goto d
l:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		V = l0
		ag = b
		goto c
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = du + 1
	V = l0
	ag = b
	goto c
a6:
	dp = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dp != 0 {
		e = dp
		C = s
		goto a8
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto l
	}
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = Fn8997(m, dq, fZ)
	a = m.M
	if f0 != 0 {
		goto bj
	}
	er = 591
	es = c
	goto G
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = do + 1
	bH = bG
	goto X
a7:
	if dl <= s {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dn {
		bH = bF
		goto X
	}
	do = dn
	bG = bF
	goto W
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ag:
	goto bf
ab:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	ao = dQ
	ap = dS
	goto m
ba:
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == 0 {
		ep = e
		eq = c
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	gc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	y = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if y != 0 {
		goto bk
	}
	ei = 0
	goto ag
Z:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dI + 1
	al = dH
	am = bL
	goto aa
bl:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF + 1
bm:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dG {
		al = aW
		am = bK
		goto aa
	}
	dH = aW
	dI = dG
	bL = bK
	goto Z
Y:
	if ak < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+122481, b)
	a = m.M
	aq = e
	ar = 591
	as = 0
	goto g
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB == 2 {
		goto bl
	}
	ak = dB
	goto Y
bn:
	bJ = 0
	dC = 591
	if ak < bJ {
		aq = e
		ar = dC
		as = bJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	dD = m.G1
	if ak == 1 {
		goto bo
	}
	dE = 30144
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD + dE
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dD+59132, b+16)
	a = m.M
	aq = e
	ar = dC
	as = bJ
	goto g
bo:
	dE = 122975
	goto bp
bk:
	an = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if an == 0 {
		ei = 1
		goto ag
	}
	dN = 0
	gd = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ge = Fn9332(m, gd, 2)
	a = m.M
	if !(dN <= ge) {
		z = y
		aa = 591
		ab = dN
		ac = c
		ad = an
		ae = t
		af = 0
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		ao = y
		ap = an
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		ao = y
		ap = an
		goto m
	}
	dQ = y
	dR = t
	dS = an
	goto ab
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d1 + 1
bq:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto br
	}
	aq = 0
	ar = 594
	as = o
	goto g
bc:
	bQ = bN
bs:
	if bQ == 0 {
		goto bt
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if d0 != aZ {
		bQ = d0
		goto bs
	}
	goto n
bt:
	gi = m.G14
	if aZ != gi {
		s = C
		goto e
	}
	goto n
br:
	gj = m.G1
	d2 = 595
	a0 = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = m.Env.PyObject_Repr(m, gk)
	a = m.M
	if a1 == a0 {
		D = k
		E = d2
		F = a0
		G = c
		H = o
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[201])))
	gm = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gn = m.G17
	if gm == gn {
		Y = a1
		goto bu
	}
	d3 = Fn9299(m, a1, gl)
	a = m.M
	if d3 == 0 {
		D = k
		E = d2
		F = a0
		G = c
		H = o
		goto b
	}
	Y = d3
bu:
	a2 = 594
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[202])))
	Z = m.Env.PyUnicode_Concat(m, gq, Y)
	a = m.M
	if Z == 0 {
		z = k
		aa = a2
		ab = a0
		ac = c
		ad = o
		ae = Y
		af = 0
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	d6 = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[203])))
	gt = m.Env.PyDict_SetItem(m, k, gs, Z)
	a = m.M
	if !(d6 <= gt) {
		z = k
		aa = a2
		ab = d6
		ac = c
		ad = o
		ae = 0
		af = Z
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto aj
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	d9 = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[204])))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gx = m.Env.PyDict_SetItem(m, k, gv, gw)
	a = m.M
	if gx < d9 {
		D = k
		E = a2
		F = d9
		G = c
		H = o
		goto b
	}
	ea = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[205])))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < ea {
		D = k
		E = a2
		F = ea
		G = c
		H = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	a3 = m.Env.PyObject_VectorcallMethod(m, gD, b+48, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto ak
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto al
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if a3 == 0 {
		ef = 0
		aq = ef
		ar = 593
		as = ef
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eg {
		s = C
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eh
	if eh != 0 {
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	s = C
	goto e
bh:
	em = 122975
	goto bi
}
func Fn11082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g8 = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 122975
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aE+122397, b+48)
	a = m.M
d:
	fh = m.G1
	Fn10781(m, fh+3749, 1266, fh+884)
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
	Fn10781(m, fa+3749, az, fa+884)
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
	bV = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[208])))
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
	fl = Fn10947(m, l3, l1+l2<<2, b+112, b+108, l2, a9, fk+3911)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 3911
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 122975
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+122397, b+80)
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
	cc = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[209])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[210])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[211])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[212])))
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
	Fn10782(m, av, b+144, b+140, b+136)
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
	gb = m.G80
	O = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G79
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
	f3 = Fn10961(m, f2, 2)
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
	fY = Fn10962(m)
	a = m.M
	if fY != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if S != 0 {
		goto bh
	}
	cH = 30144
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	fZ = m.G25
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, cG+59132, b+32)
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
	fT = m.Env.PyErr_Format(m, fS, fQ+122481, b)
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
	cw = 30144
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv + cw
	fU = m.G25
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, cv+59132, b+16)
	a = m.M
	goto n
bm:
	cw = 122975
	goto bn
bh:
	cH = 122975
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[213])))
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
	gn = m.G67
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
	gq = Fn10800(m, Q, C)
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
	gA = m.G74
	R = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = m.G75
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
	Fn10781(m, dE+3749, 1270, dE+884)
	a = m.M
	Fn10782(m, k, b+148, b+152, b+156)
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
	Fn10781(m, d2+3749, 1270, d2+884)
	a = m.M
	Fn10782(m, k, b+156, b+152, b+148)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bM:
	gZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[212])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[214])))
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
	gM = m.G70
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = Fn10780(m, k, gN)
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
	Fn10781(m, dN+3749, 1270, dN+884)
	a = m.M
	Fn10782(m, k, b+156, b+152, b+148)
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
	gP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[216])))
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
	Fn10759(m, gR)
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
	Fn10759(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	goto i
b6:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn10976(m, aU, b+136, b+140, b+144)
	a = m.M
	Fn10782(m, aU, b+124, b+128, b+132)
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
	Fn10783(m, aU, gT, gU, gV)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10827(m, aU, gW, gX, gY)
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
func Fn11468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	hs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[218])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 82922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 30144
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+122397, b)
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
	Fn11333(m, fl+82724, 40, fl+1070)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 82922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 30144
	hp = m.G10
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, aZ+122397, b+32)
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
	bK = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[219])))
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
	Fn11333(m, e6+82724, j, e6+1070)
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
	fu = Fn11460(m, l3, bA, b+64, a7, b+56, l2, aM, ft+82922, a7)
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
	fp = Fn11460(m, l3, bA, b+64, a4, b+56, l2, aM, fo+82922, a4)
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
	fH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[220])))
	bc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[221])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[222])))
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
	fE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[224])))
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
	I = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[225])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[224])))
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
	bY = Fn11336(m, bc)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[227])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[228])))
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
	z = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[229])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[230])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[230])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[231])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[232])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[223])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[233])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[220])))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[221])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[222])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[224])))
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
	c0 = Fn11336(m, bj)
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
	D = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[229])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[227])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[228])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[235])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[235])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[231])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[232])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[226])))
	g0 = Fn11469(m, F, gZ)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[220])))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[221])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[236])))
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
	d1 = Fn11336(m, bo)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[228])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[237])))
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
func Fn11654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ef, b, n, aS, eg, aa, aT, ax, aU, ay, aV, eh, ei, az, aW int32
	var aA, aX, ab, ej, ek, el, em, en, aY, aB, aC, aZ, eo, a0, a1, aD int32
	var D, E, ep, eq, er, es, a2, et, a3, f, d, eu, a4, ev, ew, g int32
	var ex, ey, ez, eA, a5, a6, a7, a8, a9, ba, bb, eB, eC, ac, bc, bd int32
	var be, bf, eD, bg, ad, eE, eF, eG, bh, u, bi, eH, eI, eJ, bj, bk int32
	var N, bl, bm, bn, eK, eL, O, bo, bp, bq, aE, br, bs, bt, eM, bu int32
	var eN, bv, eO, eP, h, bw, eQ, eR, eS, eT, bx, by, bz, bA, bB, eU int32
	var bC, eV, bD, eW, eX, i, eY, eZ, e0, e1, bE, bF, bG, bH, bI, bJ int32
	var bK, e2, e3, ae, bL, bM, bN, bO, e4, bP, af, e5, e6, e7, bQ, v int32
	var bR, e8, e9, fa, bS, P, bT, bU, bV, fb, fc, Q, bW, bX, bY, aF int32
	var bZ, b0, b1, fd, b2, fe, b3, ff, fg, j, fh, fi, fj, fk, b4, b5 int32
	var b6, b7, b8, b9, ca, fl, fm, ag, cb, cc, cd, ce, fn, cf, ah, fo int32
	var fp, fq, cg, w, ch, fr, fs, ft, ci, R, cj, ck, cl, fu, fv, S int32
	var cm, cn, co, aG, cp, cq, cr, fw, cs, fx, ct, fy, fz, r, fA, cu int32
	var fB, cv, fC, fD, o, cw, cx, T, fE, fF, aH, aI, cy, cz, cA, cB int32
	var F, U, cC, cD, c, cE, cF, cG, cH, cI, cJ, cK, fG, aJ, fH, V int32
	var cL, cM, fI, fJ, fK, cN, s, fL, cO, fM, cP, fN, fO, p, cQ, cR int32
	var fP, cS, fQ, cT, fR, fS, G, fT, fU, aK, aL, cU, cV, cW, cX, H int32
	var W, cY, cZ, c0, ai, c1, c2, c3, c4, c5, c6, c7, c8, fV, c9, fW int32
	var da, fX, fY, k, db, dc, fZ, f0, aj, dd, aM, de, df, dg, dh, di int32
	var dj, f1, dk, f2, dl, f3, f4, I, f5, f6, ak, dm, dn, do, dp, dq int32
	var dr, f7, ds, f8, dt, f9, ga, l, du, gb, gc, gd, ge, dv, dw, dx int32
	var dy, dz, dA, gf, gg, q, dB, dC, gh, gi, gj, gk, dD, dE, dF, dG int32
	var dH, dI, gl, gm, al, dJ, dK, dL, dM, X, B, dN, dO, am, dP, dQ int32
	var dR, aN, aO, e, dS, an, ao, ap, dT, dU, J, K, L, dV, dW, x int32
	var y, z, dX, dY, aP, aQ, aR, C, A, dZ, aq, d0, d1, t, ar, d2 int32
	var d3, as, d4, d5, d6, d7, Y, at, gn, gp, gq, au, d8, d9, av, ea int32
	var eb, ec, ed, ee, Z int32
	var gr int64
	_, _ = el, gq
	aw = 0
	ef = m.G0
	b = ef - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == aw {
		Z = aw
		goto h
	}
	aS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eg
	gr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gr
	if l3 == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto w
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto x
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 57720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 30144
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ab+122397, b)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto n
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	ee = m.G1
	Fn11527(m, ee+57606, 206, ee+1191)
	a = m.M
	Z = aw
h:
	m.G0 = b + 96
	return Z
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 57720
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30144
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, at+122397, b+32)
	a = m.M
	goto i
aw:
	Y = D + 2
	goto f
ax:
	Y = D + 3
	goto f
k:
	et = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[240])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a4 == 0 {
		goto ay
	}
	ev = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	g = ev
az:
	if g != 0 {
		goto aA
	}
	e = 211
a:
	dS = m.G1
	Fn11527(m, dS+57606, e, dS+1191)
	a = m.M
	t = 0
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	d6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= d6 {
		Z = t
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	if d7 != 0 {
		Z = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Z = t
	goto h
z:
	aY = (2 - l2) & 3
	if aY == 0 {
		aD = l2
		goto aB
	}
	aB = l2
	aC = b + 64 + l2<<2
	aZ = aY
aC:
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eo == 0 {
		Y = aB
		goto f
	}
	a0 = aB + 1
	a1 = aZ + -1
	if a1 != 0 {
		aB = a0
		aC = aC + 4
		aZ = a1
		goto aC
	}
	aD = a0
aB:
	if uint32(l2+1) < 3 {
		goto k
	}
	D = aD
	E = b + 64 + aD<<2
aD:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if ep == 0 {
		Y = D
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if eq != 0 {
		goto aE
	}
	Y = D + 1
	goto f
at:
	em = m.G1
	en = Fn11628(m, l3, aT, b+80, n, b+64, l2, aa, em+57720, 1)
	a = m.M
	if en < 0 {
		goto i
	}
	goto z
w:
	if l2 != 2 {
		goto av
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto k
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	eh = m.G1
	ei = Fn11628(m, l3, aT, b+80, n, b+64, l2, aa, eh+57720, 1)
	a = m.M
	if ei < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto z
au:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto x
aE:
	er = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if er == 0 {
		goto aw
	}
	es = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if es == 0 {
		goto ax
	}
	a2 = D + 4
	if a2 != 2 {
		D = a2
		E = E + 16
		goto aD
	}
	goto k
ay:
	ew = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	g = ew
	goto az
l:
	t = 0
	goto d
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto l
b:
	dZ = m.G1
	Fn11527(m, dZ+57606, C, dZ+1191)
	a = m.M
	if A == 0 {
		goto l
	}
	aq = A
	goto A
q:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	C = aP
	A = aR
	goto b
e:
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		C = x
		A = z
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		C = x
		A = z
		goto b
	}
	aP = x
	aQ = y
	aR = z
	goto q
m:
	dV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dV {
		C = J
		A = L
		goto b
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dW
	if dW == 0 {
		aP = J
		aQ = K
		aR = L
		goto q
	}
	C = J
	A = L
	goto b
B:
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dT {
		C = an
		A = ap
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	if dU == 0 {
		aP = an
		aQ = ao
		aR = ap
		goto q
	}
	C = an
	A = ap
	goto b
aA:
	ex = m.G31
	if g == ex {
		goto C
	}
	ey = m.G30
	if g == ey {
		goto C
	}
	ez = m.G5
	if g != ez {
		goto aJ
	}
C:
	eA = m.G31
	a7 = base.B2i32(g == eA)
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if a7 != 0 {
		goto aL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
aM:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ac = m.Env.PyObject_VectorcallMethod(m, eC, b+80, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if ac != 0 {
		goto aN
	}
	e = 212
	goto a
aJ:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto aK
	}
	x = 211
	y = g
	z = a5
	goto e
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = aN
	goto a
aL:
	eM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[242])))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bv == 0 {
		goto aO
	}
	eO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	h = eO
aP:
	bw = 214
	if h == 0 {
		e = bw
		goto a
	}
	eQ = m.G31
	if h == eQ {
		goto F
	}
	eR = m.G30
	if h == eR {
		goto F
	}
	eS = m.G5
	if h != eS {
		goto aQ
	}
F:
	eT = m.G31
	bz = base.B2i32(h == eT)
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if bz == 0 {
		goto H
	}
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[243])))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bD == 0 {
		goto aS
	}
	eW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	i = eW
aT:
	if i == 0 {
		e = bw
		goto a
	}
	eY = m.G31
	if i == eY {
		goto I
	}
	eZ = m.G30
	if i == eZ {
		goto I
	}
	e0 = m.G5
	if i != e0 {
		goto aU
	}
I:
	e1 = m.G31
	bG = base.B2i32(i == e1)
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if bG != 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
aW:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ae = m.Env.PyObject_VectorcallMethod(m, e3, b+80, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if ae != 0 {
		goto aX
	}
	e = 215
	goto a
aN:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	eD = m.G1
	bg = 213
	ad = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ad == 0 {
		e = bg
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[244])))
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eG = m.G17
	if eF == eG {
		u = ad
		goto aY
	}
	bh = Fn11639(m, ad, eE)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	u = bh
aY:
	bi = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = 31
	bk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	N = Fn11635(m, b+80, 3, eJ+bj, bk<<25>>(uint(bj)%32)+int32(uint32(bk)>>2)&7)
	a = m.M
	if N == 0 {
		J = 213
		K = u
		L = 0
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	eK = m.G6
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	O = Fn11553(m, eL, b+76, -2147483647, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	bq = 213
	if O == 0 {
		e = bq
		goto a
	}
	aE = 0
	Fn11559(m, O, aE, aE, aE)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	bt = 213
	if bs == 0 {
		aN = bt
		aO = O
		goto r
	}
	e = bt
	goto a
aO:
	eP = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	h = eP
	goto aP
aQ:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bx <= by {
		bz = by
		goto aR
	}
	x = 214
	y = h
	z = bx
	goto e
H:
	fd = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[247])))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b3 == 0 {
		goto aZ
	}
	ff = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	j = ff
a0:
	if j != 0 {
		goto a1
	}
	e = 217
	goto a
aS:
	eX = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	i = eX
	goto aT
aU:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aV
	}
	x = 214
	y = i
	z = bE
	goto e
aX:
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	e4 = m.G1
	bP = 216
	af = m.Env.PyObject_Repr(m, d)
	a = m.M
	if af == 0 {
		e = bP
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[244])))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e7 = m.G17
	if e6 == e7 {
		v = af
		goto a2
	}
	bQ = Fn11639(m, af, e5)
	a = m.M
	if bQ == 0 {
		e = bP
		goto a
	}
	v = bQ
a2:
	bR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = Fn11635(m, b+80, 3, fa+22, bS<<25>>31+int32(uint32(bS)>>2)&7)
	a = m.M
	if P == 0 {
		an = 216
		ao = v
		ap = 0
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	Q = Fn11553(m, fc, b+76, -2147483647, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	bY = 216
	if Q == 0 {
		e = bY
		goto a
	}
	aF = 0
	Fn11559(m, Q, aF, aF, aF)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		e = bY
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	b1 = 216
	if b0 != 0 {
		e = b1
		goto a
	}
	aN = b1
	aO = Q
	goto r
aZ:
	fg = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	j = fg
	goto a0
a1:
	fh = m.G31
	if j == fh {
		goto R
	}
	fi = m.G30
	if j == fi {
		goto R
	}
	fj = m.G5
	if j != fj {
		goto a3
	}
R:
	fk = m.G31
	b6 = base.B2i32(j == fk)
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if b6 == 0 {
		goto a5
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
a6:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ag = m.Env.PyObject_VectorcallMethod(m, fm, b+80, int32(-2147483647), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	if ag != 0 {
		goto a7
	}
	e = 218
	goto a
a3:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto a4
	}
	x = 217
	y = j
	z = b4
	goto e
U:
	dP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
V:
	dR = m.G1
	Fn11527(m, dR+57606, dO, dR+1191)
	a = m.M
	t = 0
	goto d
a5:
	fw = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[249])))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if ct == 0 {
		goto a8
	}
	fy = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	r = fy
a9:
	if r != 0 {
		goto ba
	}
	e = 220
	goto a
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	fn = m.G1
	cf = 219
	ah = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ah == 0 {
		e = cf
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[244])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fq = m.G17
	if fp == fq {
		w = ah
		goto bb
	}
	cg = Fn11639(m, ah, fo)
	a = m.M
	if cg == 0 {
		e = cf
		goto a
	}
	w = cg
bb:
	ch = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ft = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = Fn11635(m, b+80, 3, ft+27, ci<<25>>31+int32(uint32(ci)>>2)&7)
	a = m.M
	if R == 0 {
		dO = 219
		am = w
		goto U
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	S = Fn11553(m, fv, b+76, -2147483647, cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	co = 219
	if S == 0 {
		e = co
		goto a
	}
	aG = 0
	Fn11559(m, S, aG, aG, aG)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		e = co
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	cr = 219
	if cq == 0 {
		aN = cr
		aO = S
		goto r
	}
	e = cr
	goto a
a8:
	fz = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	r = fz
	goto a9
ba:
	fA = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[251])))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cv == 0 {
		goto bc
	}
	fC = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	o = fC
bd:
	if o != 0 {
		goto be
	}
	J = 220
	K = r
	L = 0
	goto m
bc:
	fD = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	o = fD
	goto bd
be:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	T = m.Env.PyDict_Copy(m, n)
	a = m.M
	if T == 0 {
		dO = 220
		am = o
		goto U
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = m.G43
	if fE == fF {
		goto bf
	}
	F = 0
	U = o
	cC = b + 84
	cD = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	c = m.Env.PyObject_VectorcallDict(m, U, cC, cD, T)
	a = m.M
	if F == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if c != 0 {
		goto bh
	}
	e = 220
	goto a
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cz + 1
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	F = aI
	U = aH
	cC = b + 80
	cD = 2
	goto bg
bh:
	cK = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[252])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[253])))
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fG, aJ, fH)
	a = m.M
	if V == 0 {
		goto bk
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		s = V
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
	s = V
ad:
	fL = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[254])))
	fM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cP == 0 {
		goto bl
	}
	fN = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, s, cO)
	a = m.M
	p = fN
bm:
	if p != 0 {
		goto bn
	}
	J = 222
	K = s
	L = c
	goto m
c:
	dN = m.G1
	Fn11527(m, dN+57606, B, dN+1191)
	a = m.M
	aq = c
	goto A
t:
	B = 222
	goto c
bk:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bo
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cM, fJ)
	a = m.M
	if fK == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cN = Fn11569(m, aJ)
	a = m.M
	if cN == 0 {
		goto t
	}
	s = cN
	goto ad
bl:
	fO = m.Env.PyObject_GetAttr(m, s, cO)
	a = m.M
	p = fO
	goto bm
bn:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	fP = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[255])))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cT == 0 {
		goto bp
	}
	fR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, d, cS)
	a = m.M
	G = fR
bq:
	if G != 0 {
		goto br
	}
	an = 222
	ao = p
	ap = c
	goto B
bp:
	fS = m.Env.PyObject_GetAttr(m, d, cS)
	a = m.M
	G = fS
	goto bq
br:
	fT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fU = m.G43
	if fT == fU {
		goto bs
	}
	H = 0
	W = p
	cY = b + 84
	cZ = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	c0 = 0
	ai = Fn11553(m, W, cY, cZ, c0)
	a = m.M
	if H == c0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	if ai == 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	fV = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[243])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if da == 0 {
		goto bu
	}
	fX = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	k = fX
bv:
	db = 228
	if k == 0 {
		B = db
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, f0, b+80, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto v
	}
	aM = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		df = aM
		goto bx
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto v
	}
	df = de
bx:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aj == 0 {
		B = db
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
by:
	f1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[257])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dl == 0 {
		goto bz
	}
	f3 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	I = f3
bA:
	if I != 0 {
		goto bB
	}
	J = 229
	K = c
	L = c
	goto m
bs:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cU + 1
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV + 1
bD:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	H = aL
	W = aK
	cY = b + 80
	cZ = 3
	goto bt
bu:
	fY = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	k = fY
	goto bv
bz:
	f4 = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	I = f4
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483646), int32(0))
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if ak == 0 {
		B = 229
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	f7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[247])))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dt == 0 {
		goto bE
	}
	f9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	l = f9
bF:
	du = 231
	if l == 0 {
		B = du
		goto c
	}
	gb = m.G31
	if l == gb {
		goto an
	}
	gc = m.G30
	if l == gc {
		goto an
	}
	gd = m.G5
	if l != gd {
		goto bG
	}
an:
	ge = m.G31
	dw = base.B2i32(l == ge)
bH:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if dw == 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
bI:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, gg, b+80, int32(-2147483647), dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if q == 0 {
		B = du
		goto c
	}
	gh = m.G31
	if q == gh {
		goto aq
	}
	gi = m.G30
	if q == gi {
		goto aq
	}
	gj = m.G5
	if q != gj {
		goto bJ
	}
aq:
	gk = m.G31
	dE = base.B2i32(q == gk)
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if dE != 0 {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bL:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	al = m.Env.PyObject_VectorcallMethod(m, gm, b+80, int32(-2147483647), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if al != 0 {
		goto bM
	}
	B = 232
	goto c
bE:
	ga = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	l = ga
	goto bF
bG:
	dv = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dv {
		dw = dv
		goto bH
	}
	x = 231
	y = l
	z = c
	goto e
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		t = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	if X == 1073741823 {
		t = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		t = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = c
	goto d
bJ:
	dD = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dD {
		dE = dD
		goto bK
	}
	x = 231
	y = q
	z = c
	goto e
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dL {
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dM
	if dM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
}
