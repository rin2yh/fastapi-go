//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p59"
	"unsafe"
)

func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, eF, b, eG, bj, bk, bQ, eH, eI, w, aL, eJ, eK, eL, aM, bR int32
	var q, bS, bT, eM, bl, eN, aa, bU, aN, eO, eP, eQ, bV, bW, bX, eR int32
	var eS, eT, bY, r, eU, eV, bm, bn, bZ, b0, b1, b2, J, ab, b3, b4 int32
	var l, b5, b6, b7, b8, b9, ca, cb, cc, eW, bo, cd, eX, eY, ac, ce int32
	var eZ, bp, e0, ad, cf, cg, e1, e2, e3, ch, s, e4, e5, bq, br, ci int32
	var cj, ck, cl, K, ae, cm, cn, n, co, cp, cq, cr, cs, e6, e7, ct int32
	var cu, cv, cw, aO, cx, e8, cy, e9, bs, aP, aQ, aR, cz, aS, g, af int32
	var cA, c, k, e, f, fa, fb, cB, fc, bt, cC, bu, cD, cE, bv, bw int32
	var cF, cG, fd, fe, ff, bx, cH, cI, fg, cJ, fh, cK, fi, fj, fk, fl int32
	var cL, fm, fn, fo, cM, cN, by, i, o, cO, fp, fq, cP, cQ, aT, cR int32
	var fr, cS, bz, cT, cU, ag, fs, ft, fu, fv, cV, cW, fw, fx, fy, aU int32
	var cX, bA, cY, bB, cZ, c0, ah, ai, c1, c2, p, c3, c4, fz, bC, t int32
	var aj, fA, fB, c5, c6, c7, c8, c9, d, j, da, db, dc, dd, fC, de int32
	var fD, fE, fF, fG, ak, bD, df, dg, fH, dh, fI, fJ, fK, fL, fM, di int32
	var fN, dj, fO, al, dk, fP, dl, dm, fQ, fR, L, bE, dn, do, dp, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, dq, dr, f3, N, am, ds int32
	var dt, f4, du, f5, f6, f7, an, bF, dv, dw, f8, dx, f9, ga, gb, gc int32
	var gd, dy, ge, dz, gf, ao, dA, gg, dB, dC, gh, gi, dD, bG, gj, dE int32
	var dF, gk, gl, gm, gn, gp, gq, gr, gs, dG, dH, gt, h, dI, dJ, gu int32
	var gv, O, gw, ap, bH, dK, bI, dL, dM, dN, dO, aq, dP, dQ, bJ, bK int32
	var bL, gx, gy, bM, dR, bN, gz, dS, gA, gB, ar, dT, aV, dU, gC, dV int32
	var gD, dW, gE, dX, gF, gG, as, at, au, dY, dZ, d0, d1, d2, d3, gH int32
	var d4, d5, gI, gJ, gK, P, u, Q, R, S, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, av, aw, ax, ay, az, aA, aB, aC, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ef, eg, x, y, z, A, B, C, D, E, F int32
	var eh, ei, ej, ek, el, em, aD, aE, aF, aG, aH, aI, en, eo, bO, a6 int32
	var a7, a8, a9, ba, bb, ep, T, U, V, W, X, Y, bc, bd, be, bf int32
	var bg, bh, eq, er, G, Z, v, H, I, es, et, eu, ev, ew, ex, bi int32
	var ey, ez, eA, aJ, aK int32
	var gL, gM, gN, eB, eC, gO, gP, eD, eE int64
	var gQ, gR, gS float64
	_, _, _, _, _ = eL, eQ, fv, fy, gK
	bP = 0
	eF = m.G0
	b = eF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	eG = m.G1
	gL = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	if l3 == bP {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto b
	}
	if bj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 19462
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 95378
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aN+94797, b+48)
	a = m.M
b:
	eA = m.G1
	Fn481(m, eA+19450, 193, eA+2093)
	a = m.M
	aJ = b
	aK = 0
g:
	m.G0 = aJ + 112
	return aK
h:
	if I == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bi == 0 {
		aJ = v
		aK = H
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		aJ = v
		aK = H
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		aJ = v
		aK = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aJ = v
	aK = H
	goto g
J:
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eq {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = er
	if er != 0 {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	G = bc
	Z = bd
	v = be
	H = bg
	I = bh
	goto h
d:
	if W == 0 {
		G = T
		Z = U
		v = V
		H = X
		I = Y
		goto h
	}
	bc = T
	bd = U
	be = V
	bf = W
	bg = X
	bh = Y
	goto J
i:
	ep = m.G1
	Fn481(m, ep+19450, ba, ep+2093)
	a = m.M
	T = a6
	U = a7
	V = a8
	W = a9
	X = 0
	Y = bb
	goto d
K:
	bO = 0
	a6 = bO
	a7 = q
	a8 = b
	a9 = bO
	ba = 195
	bb = bO
	goto i
r:
	eU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eV = m.G21
	if eU == eV {
		goto am
	}
	J = 0
	ab = r
	b3 = b + 108
	b4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	l = Fn479(m, ab, b3, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	b9 = 0
	if l != 0 {
		goto ao
	}
	ca = 0
	a6 = ca
	a7 = q
	a8 = b
	a9 = ca
	ba = 195
	bb = b9
	goto i
ap:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aq
	}
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bX, eS)
	a = m.M
	if eT == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bY = Fn484(m, bl)
	a = m.M
	if bY == 0 {
		goto K
	}
	r = bY
	goto r
ar:
	if w == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bS + 1
as:
	bT = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	bl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2])))
	eN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eM, bl, eN)
	a = m.M
	if aa == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		r = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
	r = aa
	goto r
G:
	if l2 != 1 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	q = aM
	goto t
H:
	eH = m.G1
	eI = Fn569(m, l3, l1+l2<<2, b+104, b+100, l2, bj, eH+19462)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eI < 0 {
		goto ar
	}
	if l2 != 0 {
		q = w
		goto t
	}
	if w != 0 {
		q = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 19462
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 95378
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aL+94797, b+80)
	a = m.M
	goto b
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto H
am:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b0 + 1
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	J = bn
	ab = bm
	b3 = b + 104
	b4 = 2
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	eW = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[3])))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		ac = bo
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[3])))
	ac = eY
ax:
	ce = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	bp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, bp, e0)
	a = m.M
	if ad == 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		s = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	s = ad
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = m.G21
	if e4 == e5 {
		goto az
	}
	K = 0
	ae = s
	cm = b + 108
	cn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	n = Fn479(m, ae, cm, cn)
	a = m.M
	if K == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	if n != 0 {
		goto aB
	}
	en = 198
	eo = 0
aC:
	a6 = 0
	a7 = l
	a8 = b
	a9 = ac
	ba = en
	bb = eo
	goto i
Q:
	en = 198
	eo = b9
	goto aC
ay:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aD
	}
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cg, e2)
	a = m.M
	if e3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ch = Fn484(m, bp)
	a = m.M
	if ch == 0 {
		goto Q
	}
	s = ch
	goto O
az:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	K = br
	ae = bq
	cm = b + 104
	cn = 2
	goto aA
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G30
	if cs == e6 {
		goto aG
	}
	e7 = m.G31
	if cs != e7 {
		goto aH
	}
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if ct <= 1073741823 {
		goto aI
	}
	aS = 0
	g = n
	af = 0
v:
	cA = 0
	c = ac
	k = aS
	e = cA
	f = cA
a:
	if af != 0 {
		goto aJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G30
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa != fb {
		goto aK
	}
	if cB <= k {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fc+k<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cC < 1073741824 {
		cE = cC
		bv = bt
		goto S
	}
	bw = bt
T:
	i = bw
	o = k + 1
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G31
	if cO == fp {
		goto aM
	}
	fq = m.G30
	if cO != fq {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cP != 2 {
		ag = cP
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		cS = cQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
	fr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = fr
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cT <= 1073741823 {
		bB = bz
		cZ = cT
		c0 = aT
		goto V
	}
	ah = bz
	ai = aT
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		d = ah
		j = ai
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = ah
		c8 = i
		c9 = ai
		goto X
	}
	d = ah
	j = ai
k:
	if e == 0 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	fC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[5])))
	if d == de {
		goto y
	}
	fD = m.G5
	if d == fD {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = m.G20
	if fE != fF {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fG != 1 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = ak & 32
	df = int32(uint32(ak)>>2) & 7
	if df == 1 {
		goto aR
	}
	if df != 2 {
		goto aS
	}
	if bD == 0 {
		goto aT
	}
	if ak&64 != 0 {
		goto aU
	}
	dg = 28
aV:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(d+dg))))
	al = fH
l:
	if al == 40 {
		goto y
	}
Y:
	f4 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[6])))
	if d == du {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = m.G20
	if f5 != f6 {
		goto aW
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f7 != 1 {
		k = o
		e = j
		f = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = an & 32
	dv = int32(uint32(an)>>2) & 7
	if dv == 1 {
		goto aX
	}
	if dv != 2 {
		goto aY
	}
	if bF == 0 {
		goto aZ
	}
	if an&64 != 0 {
		goto a0
	}
	dw = 28
a1:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dw))))
	ao = f8
m:
	if ao != 41 {
		k = o
		e = j
		f = d
		goto a
	}
z:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G34
	gi = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[7])))
	if dC != gh {
		goto a2
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto a3
	}
	gj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = gj
e:
	if h != 0 {
		goto a4
	}
	as = c
	at = 202
	au = 0
n:
	dY = 0
	av = as
	aw = dY
	ax = at
	ay = j
	az = d
	aA = dY
	aB = g
	aC = au
A:
	if aB == 0 {
		x = av
		y = aw
		z = b
		A = ax
		B = ay
		C = az
		D = l
		E = aA
		F = aC
		goto B
	}
	aW = av
	aX = aw
	aY = b
	aZ = ax
	a0 = ay
	a1 = az
	a2 = l
	a3 = aA
	a4 = aB
	a5 = aC
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ef {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eg
	if eg != 0 {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	x = aW
	y = aX
	z = aY
	A = aZ
	B = a0
	C = a1
	D = a2
	E = a3
	F = a5
B:
	if E == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto D
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if F == 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aD = x
	aE = z
	aF = A
	aG = B
	aH = C
	aI = D
o:
	a6 = aH
	a7 = aI
	a8 = aE
	a9 = aD
	ba = aF
	bb = aG
	goto i
Z:
	av = d8
	aw = d9
	ax = ea
	ay = eb
	az = ec
	aA = ed
	aB = ee
	aC = 0
	goto A
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	d8 = P
	d9 = 0
	ea = 198
	eb = Q
	ec = R
	ed = 0
	ee = S
	goto Z
ab:
	if 1073741823 < bs {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	cz = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	g = aQ
	af = aR
	goto v
aH:
	cw = 0
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO != 0 {
		goto a6
	}
	cx = 0
	P = ac
	u = n
	Q = cw
	R = cx
	S = cx
	goto c
aI:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	cv = 0
	bs = cu
	aP = cv
	aQ = n
	aR = cv
	goto ab
a6:
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	if cy == 0 {
		P = ac
		u = n
		Q = cw
		R = 0
		S = aO
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = e9
	aP = -1
	aQ = aO
	aR = cy
	goto ab
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	d2 = 198
	d3 = 0
	gH = Fn582(m)
	a = m.M
	if gH != 0 {
		d8 = c
		d9 = d3
		ea = d2
		eb = e
		ec = f
		ed = t
		ee = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ
	d4 = m.G1
	if t != 0 {
		goto a7
	}
	d5 = 24961
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, d4+48057, b+32)
	a = m.M
	av = c
	aw = d3
	ax = d2
	ay = e
	az = f
	aA = t
	aB = g
	aC = 0
	goto A
a9:
	gC = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dV {
		goto ba
	}
	gD = m.G11
	*(*int32)(unsafe.Add(a, uint32(gD))) = dV + 1
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	gE = m.G11
	if dW <= 1073741823 {
		goto bb
	}
	T = d
	U = l
	V = b
	W = h
	X = gE
	Y = j
	goto d
j:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[3])))
	fh = m.G12
	if c != cJ {
		goto bc
	}
	T = f
	U = l
	V = b
	W = c
	X = fh
	Y = e
	goto d
aJ:
	cF = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cF != 0 {
		i = cF
		o = k
		goto aL
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto j
	}
	fd = m.G25
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = Fn503(m, cG, fe)
	a = m.M
	if ff != 0 {
		goto bd
	}
	bx = 0
	aW = c
	aX = bx
	aY = b
	aZ = 198
	a0 = e
	a1 = f
	a2 = l
	a3 = bx
	a4 = g
	a5 = bx
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cE + 1
	bw = bv
	goto T
aK:
	if cB <= k {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+k<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cD {
		bw = bu
		goto T
	}
	cE = cD
	bv = bu
	goto S
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G34
	if cK != fi {
		goto be
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fk = m.G11
	fl = m.G12
	if fj&1 != 0 {
		goto bf
	}
	cL = fk
bg:
	by = cL
af:
	bc = f
	bd = l
	be = b
	bf = c
	bg = by
	bh = e
	goto J
bh:
	aD = c
	aE = b
	aF = 205
	aG = e
	aH = f
	aI = l
	goto o
be:
	fm = m.G33
	if cK != fm {
		goto bi
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fn = m.G11
	fo = m.G12
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto bj
	}
	cM = fn
bk:
	by = cM
	goto af
bf:
	cL = fl
	goto bg
bi:
	cN = m.Env.PyObject_RichCompare(m, c, cJ, int32(2))
	a = m.M
	if cN == 0 {
		goto bh
	}
	by = cN
	goto af
bj:
	cM = fo
	goto bk
X:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c7
	j = c9
	goto k
aN:
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	t = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t != 0 {
		goto bl
	}
	dZ = 0
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
	ah = bB
	ai = c0
	goto W
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bn:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= cY {
		ah = bA
		ai = aU
		goto W
	}
	bB = bA
	cZ = cY
	c0 = aU
	goto V
U:
	if ag < 3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fs = m.G1
	ft = m.G24
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+94881, b)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cU == 2 {
		goto bm
	}
	ag = cU
	goto U
bo:
	if ag < 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cV = m.G1
	if ag == 1 {
		goto bp
	}
	cW = 24961
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV + cW
	fw = m.G24
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cV+48057, b+16)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
bp:
	cW = 95378
	goto bq
bl:
	aj = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aj == 0 {
		dZ = 1
		goto ac
	}
	fA = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fB = Fn578(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		av = c
		aw = aj
		ax = 198
		ay = e
		az = f
		aA = t
		aB = g
		aC = p
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		d = aj
		j = t
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		d = aj
		j = t
		goto k
	}
	c7 = aj
	c8 = p
	c9 = t
	goto X
E:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	k = o
	e = j
	f = d
	goto a
f:
	if N != 0 {
		am = N
		goto E
	}
	as = c
	at = 200
	au = 0
	goto n
br:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if do != 0 {
		goto bs
	}
	dr = dq
bt:
	f3 = m.Env.PyLong_FromLong(m, dr+1)
	a = m.M
	N = f3
	goto f
aP:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[6])))
	f2 = m.G5
	if f1 != f2 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
y:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G34
	fR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[7])))
	if dm != fQ {
		goto bu
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE&1 == 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dn {
		am = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dn + 1
	am = L
	goto E
aQ:
	dk = 0
	fP = m.Env.PyObject_RichCompare(m, d, de, int32(2))
	a = m.M
	dl = Fn586(m, fP)
	a = m.M
	if dk <= dl {
		goto bw
	}
	as = c
	at = 199
	au = dk
	goto n
aS:
	if bD == 0 {
		goto bx
	}
	if ak&64 != 0 {
		goto by
	}
	di = 28
bz:
	dj = d + di
bA:
	fO = *(*int32)(unsafe.Add(a, uint32(dj)))
	al = fO
	goto l
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	al = fM
	goto l
aR:
	if bD == 0 {
		goto bB
	}
	if ak&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh))))
	al = fI
	goto l
aU:
	dg = 20
	goto aV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	al = fK
	goto l
bC:
	dh = 20
	goto bD
bx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dj = fN
	goto bA
by:
	di = 20
	goto bz
bw:
	if dl == 0 {
		goto Y
	}
	goto y
bu:
	fX = m.G33
	if dm != fX {
		goto bE
	}
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(gR, float64(1)))
	a = m.M
	N = fY
	goto f
bv:
	do = bE & 2
	dp = int32(uint32(bE) >> 3)
	if dp == 1 {
		goto br
	}
	if dp != 2 {
		goto bF
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eB = gM<<30 | gN
	if do != 0 {
		goto bG
	}
	eC = eB
bH:
	fS = m.Env.PyLong_FromLongLong(m, eC+1)
	a = m.M
	N = fS
	goto f
bF:
	fT = m.G34
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	N = fW
	goto f
bG:
	eC = 0 - eB
	goto bH
bE:
	fZ = m.Env.PyNumber_InPlaceAdd(m, c, L)
	a = m.M
	N = fZ
	goto f
bs:
	dr = 0 - dq
	goto bt
aW:
	dA = 0
	gg = m.Env.PyObject_RichCompare(m, d, du, int32(2))
	a = m.M
	dB = Fn586(m, gg)
	a = m.M
	if dA <= dB {
		goto bI
	}
	as = c
	at = 201
	au = dA
	goto n
aY:
	if bF == 0 {
		goto bJ
	}
	if an&64 != 0 {
		goto bK
	}
	dy = 28
bL:
	dz = d + dy
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(dz)))
	ao = gf
	goto m
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
	ao = gd
	goto m
aX:
	if bF == 0 {
		goto bN
	}
	if an&64 != 0 {
		goto bO
	}
	dx = 28
bP:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+dx))))
	ao = f9
	goto m
a0:
	dw = 20
	goto a1
bN:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	ao = gb
	goto m
bO:
	dx = 20
	goto bP
bJ:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dz = ge
	goto bM
bK:
	dy = 20
	goto bL
bI:
	if dB == 0 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	gt = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	h = gt
	goto e
a2:
	gq = m.G33
	if dC != gq {
		goto bT
	}
	gS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gS, float64(-1)))
	a = m.M
	h = gr
	goto e
a3:
	dE = bG & 2
	dF = int32(uint32(bG) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eD = gO<<30 | gP
	if dE != 0 {
		goto bV
	}
	eE = eD
bW:
	gk = m.Env.PyLong_FromLongLong(m, eE+-1)
	a = m.M
	h = gk
	goto e
bU:
	gl = m.G34
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	h = gp
	goto e
bV:
	eE = 0 - eD
	goto bW
bT:
	gs = m.Env.PyNumber_InPlaceSubtract(m, c, dD)
	a = m.M
	h = gs
	goto e
bR:
	dH = 0 - dG
	goto bS
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	gu = m.G5
	gv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[3])))
	if h == gu {
		goto ai
	}
	gw = m.G5
	if O == gw {
		goto ai
	}
	if h == O {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ap != bH {
		goto bX
	}
	aq = int32(uint32(ap) >> 3)
bY:
	if aq == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if aq == 1 {
		goto bZ
	}
	dP = aq << 2
	dQ = 8
	bJ = h + dP + dQ
	bK = aq
	bL = O + dP + dQ
b0:
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = gx - gy
	if uint32(bK) < 2 {
		ar = bM
		goto aj
	}
	dR = -4
	if bM == 0 {
		bJ = bJ + dR
		bK = bK + -1
		bL = bL + dR
		goto b0
	}
	ar = bM
aj:
	if ar == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if ap&2 != 0 {
		goto b1
	}
	dT = ar
b2:
	aV = dT
F:
	dU = int32(uint32(aV) >> 31)
b3:
	if dU == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	goto a9
bZ:
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ar = gA - gB
	goto aj
ai:
	bN = 0
	gz = m.Env.PyObject_RichCompare(m, h, O, bN)
	a = m.M
	dS = Fn586(m, gz)
	a = m.M
	if bN <= dS {
		dU = dS
		goto b3
	}
	as = h
	at = 203
	au = bN
	goto n
bX:
	dK = 3
	bI = ap & dK
	dL = bH & dK
	if !(uint32(bI) <= uint32(dL)) {
		aV = -1
		goto F
	}
	if !(uint32(dL) <= uint32(bI)) {
		aV = 1
		goto F
	}
	dM = 3
	dN = int32(uint32(ap) >> (uint(dM) % 32))
	dO = (dN - int32(uint32(bH)>>(uint(dM)%32))) * (1 - bI)
	if dO != 0 {
		aV = dO
		goto F
	}
	aq = dN
	goto bY
b1:
	dT = 0 - ar
	goto b2
bb:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	gF = m.G11
	if dX != 0 {
		T = d
		U = l
		V = b
		W = h
		X = gF
		Y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	gG = m.G11
	T = d
	U = l
	V = b
	W = h
	X = gG
	Y = j
	goto d
a7:
	d5 = 95378
	goto a8
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eL, b, b0, eM, bF, bG, b1, bH, b2, eN, eO, aa, eP, b3, eQ, b4 int32
	var aN, b5, eR, b6, eS, aO, b7, bI, af, b8, eT, b9, eU, ca, bJ, eV int32
	var cb, eW, ag, eX, cc, cd, eY, eZ, e0, ce, cf, aP, cg, ch, ci, aQ int32
	var cj, i, g, ck, cl, aR, e1, e2, r, e3, e4, cm, p, cn, e5, bK int32
	var e6, ah, co, cp, e7, e8, e9, cq, D, fa, cr, fb, cs, fc, fd, E int32
	var ai, ct, cu, fe, ff, bL, bM, cv, cw, cx, cy, cz, ab, aj, cA, cB int32
	var j, cC, cD, cE, cF, cG, cH, cI, fg, fh, cJ, bN, cK, cL, cM, cN int32
	var fi, fj, fk, fl, fm, fn, fo, fp, ak, Q, fq, bO, aS, cO, n, fr int32
	var fs, cP, cQ, cR, aT, ft, bP, aU, cS, c, cT, fu, bQ, fv, al, cU int32
	var cV, fw, fx, fy, cW, F, fz, cX, fA, cY, fB, fC, G, am, cZ, c0 int32
	var fD, fE, bR, bS, c1, c2, c3, c4, ac, an, c5, c6, c7, d, c8, c9 int32
	var da, db, dc, dd, fF, fG, e, de, df, fH, fI, bT, dg, fJ, fK, aV int32
	var fL, dh, fM, di, fN, fO, aW, dj, dk, dl, f, fP, dm, dn, fQ, fR int32
	var do, dp, dq, fS, fT, dr, fU, ds, fV, h, dt, fW, du, dv, dw, aX int32
	var fX, fY, dx, dy, fZ, f0, f1, f2, dz, R, f3, f4, k, dA, dB, dC int32
	var f5, dD, dE, dF, aY, f6, f7, dG, dH, f8, S, f9, ga, l, dI, dJ int32
	var T, ad, bU, dK, gb, dL, dM, dN, aZ, gc, gd, dO, ge, U, gf, gg int32
	var o, dP, dQ, gh, a0, dR, gi, gj, gk, dS, s, gl, a1, gm, gn, gp int32
	var dT, P, a2, gq, dU, gr, gs, dV, dW, dX, dY, gt, gu, gv, gw, gx int32
	var ao, ap, aq, ar, dZ, as, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, gy, gz, gA, bV, bW, bX, ec, bY, bZ, q, t, u, v, w int32
	var x, y, z, A, B, C, ed, ee, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, ef, eg, at, au, av, aw, ax, ay, az, aA, aB, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, eh, ei, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bm, bn, bo, bp, bq, br, bs, bt, ej, ek, bu, bv, bw, bx, by, bz int32
	var V, el, em, en, eo, ep, H, I, J, K, L, N, eq, aK, W, O int32
	var X, aL, Y, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, bA int32
	var bB, bC, eD, eE, ae, Z, eF, eG, bD, eH, eI, bE, eJ, eK, aM int32
	var gB int64
	var gC float64
	_, _ = eX, e0
	eL = m.G0
	b = eL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	b0 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eM
	gB = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gB
	if l3 == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF <= -1 {
		goto c
	}
	if bF == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 63210
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 24961
	eX = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aw
	}
	cc = ag + 7248
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 0 {
		goto ay
	}
	cd = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, ag+94797, b)
	a = m.M
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	ci = m.G1
	Fn481(m, ci+63198, 287, ci+2093)
	a = m.M
	aM = 0
d:
	m.G0 = b + 80
	return aM
m:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cl + 1
aB:
	aR = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[10])))
	r = Fn476(m, e2, aR, aR)
	a = m.M
	if r == aR {
		goto aC
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[11])))
	cm = 0
	p = Fn476(m, e4, cm, cm)
	a = m.M
	if p != 0 {
		goto aD
	}
	eo = 300
aE:
	ep = 0
	H = eo
	I = i
	J = ep
	K = aR
	L = g
	N = ep
b:
	eq = m.G1
	Fn481(m, eq+63198, H, eq+2093)
	a = m.M
	aK = I
	W = J
	O = 0
	X = K
	aL = L
	Y = N
n:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto L
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if p == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto p
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ez {
		goto r
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eA
	if eA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if aL == 0 {
		ae = aK
		Z = O
		goto t
	}
	bA = aK
	bB = O
	bC = aL
aF:
	eD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eD {
		ae = bA
		Z = bB
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eE
	if eE != 0 {
		ae = bA
		Z = bB
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ae = bA
	Z = bB
t:
	eF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 0 {
		aM = Z
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eJ {
		aM = Z
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eK
	if eK != 0 {
		aM = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aM = Z
	goto d
e:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	i = cj
	g = aQ
	goto m
aG:
	if aa == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
I:
	switch l2 {
	case 0:
		goto aH
	case 1:
		bI = 0
		goto N
	case 2:
		goto aI
	default:
		goto av
	}
J:
	eN = m.G1
	eO = Fn569(m, l3, l1+l2<<2, b+32, b+24, l2, bF, eN+63210)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eO < 0 {
		goto aG
	}
	if aa != 0 {
		aN = aa
		goto aJ
	}
	eP = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < b3 {
		goto aK
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b3 + 1
aK:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	aN = b4
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b5 != 0 {
		i = b5
		g = aN
		goto m
	}
	eR = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < b6 {
		aQ = aN
		goto e
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = b6 + 1
	aQ = aN
	goto e
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = b2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	goto J
au:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < b1 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = b1 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	goto K
O:
	eV = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < cb {
		aQ = bJ
		goto e
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = cb + 1
	aQ = bJ
	goto e
aH:
	eT = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < b9 {
		goto aN
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = b9 + 1
aN:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	bJ = ca
	goto O
N:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if bI != 0 {
		i = bI
		g = af
		goto m
	}
	bJ = af
	goto O
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	bI = aO
	goto N
aw:
	cc = ag + 7675
	goto ax
ay:
	cd = 0
	goto az
P:
	eo = 302
	goto aE
f:
	if V == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	en = m.G1
	Fn481(m, en+63198, bx, en+2093)
	a = m.M
	aK = bu
	W = bv
	O = 0
	X = bw
	aL = by
	Y = bz
	goto n
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		bu = bm
		bv = bn
		bw = bo
		bx = bp
		by = bq
		bz = br
		V = bs
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek
	if ek != 0 {
		bu = bm
		bv = bn
		bw = bo
		bx = bp
		by = bq
		bz = br
		V = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bu = bm
	bv = bn
	bw = bo
	bx = bp
	by = bq
	bz = br
	V = bs
	goto f
g:
	if aJ == 0 {
		bu = aC
		bv = aD
		bw = aE
		bx = aF
		by = aG
		bz = aH
		V = aI
		goto f
	}
	bm = aC
	bn = aD
	bo = aE
	bp = aF
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eh {
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		aH = bj
		aI = bk
		aJ = bl
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ei
	if ei != 0 {
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		aH = bj
		aI = bk
		aJ = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = be
	aD = bf
	aE = bg
	aF = bh
	aG = bi
	aH = bj
	aI = bk
	aJ = bl
	goto g
h:
	if at == 0 {
		aC = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		goto g
	}
	bd = at
	be = au
	bf = av
	bg = aw
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto R
S:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		aA = ba
		aB = bb
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eg
	if eg != 0 {
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		aA = ba
		aB = bb
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	at = a3
	au = a4
	av = a5
	aw = a6
	ax = a7
	ay = a8
	az = a9
	aA = ba
	aB = bb
	goto h
a:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if C == 0 {
		at = t
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		az = z
		aA = A
		aB = B
		goto h
	}
	a3 = t
	a4 = u
	a5 = v
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	bb = B
	bc = C
	goto S
w:
	H = bY
	I = i
	J = bZ
	K = c
	L = g
	N = 0
	goto b
U:
	bY = 303
	bZ = cG
	goto w
i:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[15])))
	k = m.Env.PyObject_Format(m, R, f4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dA {
		goto V
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dB
	if dB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	if k != 0 {
		goto aQ
	}
	H = 311
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
aC:
	dz = m.G1
	Fn481(m, dz+63198, 299, dz+2093)
	a = m.M
	bA = i
	bB = 0
	bC = g
	goto aF
aD:
	cn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bK, e6)
	a = m.M
	if ah == 0 {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		D = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	D = ah
W:
	fa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[12])))
	fb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cs == 0 {
		goto aS
	}
	fc = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, D, cr)
	a = m.M
	E = fc
aT:
	if E != 0 {
		goto aU
	}
	ai = 0
	bd = D
	be = i
	bf = ai
	bg = ai
	bh = 302
	bi = g
	bj = ai
	bk = ai
	bl = ai
	goto R
aR:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aV
	}
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cp, e8)
	a = m.M
	if e9 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cq = Fn484(m, bK)
	a = m.M
	if cq == 0 {
		goto P
	}
	D = cq
	goto W
aS:
	fd = m.Env.PyObject_GetAttr(m, D, cr)
	a = m.M
	E = fd
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	fe = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ff = m.G21
	if fe == ff {
		goto aW
	}
	cz = b + 36
	ab = 0
	aj = E
	cA = -2147483648
aX:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	j = Fn479(m, aj, cz, cA)
	a = m.M
	if ab == cB {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	cG = 0
	if j != 0 {
		goto aY
	}
	cH = 0
	H = 302
	I = i
	J = cG
	K = cH
	L = g
	N = cH
	goto b
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cv + 1
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cw + 1
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	cz = b + 32
	ab = bM
	aj = bL
	cA = 1
	goto aX
aY:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fg = m.G34
	fh = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[13])))
	if cI != fg {
		goto a1
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bN&1 == 0 {
		goto a2
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK <= 1073741823 {
		goto a3
	}
	n = j
y:
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fs = m.G34
	if fr != fs {
		goto a4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if cP <= 1073741823 {
		goto a5
	}
	c = n
z:
	cT = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[14])))
	fv = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bQ, fv)
	a = m.M
	if al == 0 {
		goto a6
	}
	cU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cU {
		F = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cU + 1
	F = al
aa:
	fz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[16])))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cY == 0 {
		goto a7
	}
	fB = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, F, cX)
	a = m.M
	G = fB
a8:
	if G != 0 {
		goto a9
	}
	am = 0
	a3 = am
	a4 = i
	a5 = am
	a6 = c
	a7 = 303
	a8 = g
	a9 = am
	ba = am
	bb = am
	bc = F
	goto S
ab:
	if 1073741823 < bO {
		n = aS
		goto y
	}
	cO = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		n = aS
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = aS
	goto y
j:
	if ak != 0 {
		goto ba
	}
	Q = 0
	q = j
	t = Q
	u = i
	v = Q
	w = Q
	x = 302
	y = g
	z = Q
	A = Q
	B = Q
	C = Q
	goto a
a1:
	fn = m.G33
	if cI != fn {
		goto bb
	}
	gC = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fo = m.Env.PyFloat_FromDouble(m, base.F64_mul(gC, float64(100)))
	a = m.M
	ak = fo
	goto j
a2:
	if bN&-8 != 8 {
		goto bc
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bN&2 != 0 {
		goto bd
	}
	cN = cM
be:
	fi = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cN)*100)
	a = m.M
	ak = fi
	goto j
a3:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	bO = cL
	aS = j
	goto ab
bc:
	fj = m.G34
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+48))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	fm = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, j, cJ)
	a = m.M
	ak = fm
	goto j
bd:
	cN = 0 - cM
	goto be
bb:
	fp = m.Env.PyNumber_Multiply(m, j, cJ)
	a = m.M
	ak = fp
	goto j
ba:
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = fq
	aS = ak
	goto ab
ac:
	if 1073741823 < bP {
		c = aU
		goto z
	}
	cS = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		c = aU
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aU
	goto z
a4:
	cR = m.Env.PyNumber_Long(m, n)
	a = m.M
	if cR != 0 {
		goto bf
	}
	aT = 0
	bm = i
	bn = aT
	bo = aT
	bp = 302
	bq = g
	br = aT
	bs = aT
	bt = n
	goto Q
a5:
	cQ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	bP = cQ
	aU = n
	goto ac
bf:
	ft = *(*int32)(unsafe.Add(a, uint32(n)))
	bP = ft
	aU = cR
	goto ac
a6:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bg
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cV, fx)
	a = m.M
	if fy == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cW = Fn484(m, bQ)
	a = m.M
	if cW == 0 {
		goto U
	}
	F = cW
	goto aa
a7:
	fC = m.Env.PyObject_GetAttr(m, F, cX)
	a = m.M
	G = fC
	goto a8
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	fD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fE = m.G21
	if fD == fE {
		goto bh
	}
	ac = 0
	an = G
	c5 = b + 36
	c6 = -2147483648
bi:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	d = Fn479(m, an, c5, c6)
	a = m.M
	if ac == c7 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto ae
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	if d != 0 {
		goto bj
	}
	bY = 303
	bZ = 0
	goto w
bh:
	bR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c1 + 1
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
bl:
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
	ac = bS
	an = bR
	c5 = b + 32
	c6 = 1
	goto bi
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dc + 1
bm:
	dd = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	e = m.Env.PyObject_VectorcallMethod(m, fG, b+32, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if e == 0 {
		bY = 304
		bZ = d
		goto w
	}
	fH = m.G5
	if g != fH {
		goto bn
	}
	fI = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[19])))
	dg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dg {
		aV = bT
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dg + 1
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[19])))
	aV = fK
bo:
	fL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < dh {
		f = aV
		goto k
	}
	fM = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = di
	if di == 0 {
		dl = aV
		goto ah
	}
	f = aV
k:
	fP = m.G5
	if i != fP {
		h = i
		goto ai
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dm + 1
bp:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	do = m.Env.PyObject_VectorcallMethod(m, fR, b+32, int32(-2147483647), dn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	fS = m.G5
	if do != 0 {
		goto bq
	}
	H = 310
	I = fS
	J = d
	K = c
	L = f
	N = e
	goto b
ah:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = dl
	goto k
bn:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[21])))
	aW = m.Env.PyNumber_Add(m, fO, g)
	a = m.M
	if aW == 0 {
		H = 308
		I = i
		J = d
		K = c
		L = g
		N = e
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		f = aW
		goto k
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		f = aW
		goto k
	}
	dl = aW
	goto ah
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+87)))
	if fW&1 == 0 {
		goto br
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		R = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	R = c
	goto i
bq:
	fT = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < dr {
		goto ak
	}
	fU = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = ds
	if ds != 0 {
		goto ak
	}
	fV = m.G5
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ak:
	h = do
	goto ai
br:
	dv = *(*int32)(unsafe.Add(a, uint32(dt)+48))
	if dv == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+64))
	if dw == 0 {
		goto B
	}
	aX = m.T0[dw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aX == 0 {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fY = m.G34
	if fX == fY {
		R = aX
		goto i
	}
	dx = Fn608(m, aX)
	a = m.M
	if dx != 0 {
		R = dx
		goto i
	}
	H = 311
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
B:
	dy = 311
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ != 0 {
		H = dy
		I = h
		J = d
		K = c
		L = f
		N = e
		goto b
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+64035)
	a = m.M
	H = dy
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if f5&1 == 0 {
		goto bs
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		S = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
	S = d
C:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[15])))
	l = m.Env.PyObject_Format(m, S, ga)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	T = 311
	ad = 0
	if l != 0 {
		goto bt
	}
	bU = 0
	q = k
	t = bU
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = bU
	C = bU
	goto a
D:
	ec = 0
	q = k
	t = bV
	u = h
	v = d
	w = c
	x = bW
	y = f
	z = e
	A = ec
	B = ec
	C = bX
	goto a
am:
	gy = m.G1
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.Env.PyErr_SetString(m, gA, gy+64035)
	a = m.M
	bV = eb
	bW = 311
	bX = 0
	goto D
bs:
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	if dE == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+64))
	if dF == 0 {
		goto E
	}
	aY = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY == 0 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	f7 = m.G34
	if f6 == f7 {
		S = aY
		goto C
	}
	dG = Fn608(m, aY)
	a = m.M
	if dG != 0 {
		S = dG
		goto C
	}
	dH = 0
	bV = dH
	bW = 311
	bX = dH
	goto D
E:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		eb = 0
		goto am
	}
	bV = 0
	bW = 311
	bX = 0
	goto D
bt:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+87)))
	if gb&1 == 0 {
		goto bu
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		U = e
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dL + 1
	U = e
F:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	o = m.Env.PyObject_Format(m, U, gg)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if o == 0 {
		goto G
	}
	gh = m.G1
	a0 = m.Env.PyObject_Str(m, f)
	a = m.M
	if a0 == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = 0
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[22])))
	gj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gk = m.G20
	if gj == gk {
		s = a0
		goto ao
	}
	dS = Fn580(m, a0, gi)
	a = m.M
	if dS != 0 {
		s = dS
		goto ao
	}
	q = k
	t = l
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = o
	C = 0
	goto a
G:
	dR = 0
	q = k
	t = l
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = dR
	C = dR
	goto a
bu:
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	if dM == 0 {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+64))
	if dN == 0 {
		goto H
	}
	aZ = m.T0[dN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aZ == 0 {
		goto H
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gd = m.G34
	if gc == gd {
		U = aZ
		goto F
	}
	dO = Fn608(m, aZ)
	a = m.M
	if dO != 0 {
		U = dO
		goto F
	}
	goto G
H:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		eb = l
		goto am
	}
	goto G
ao:
	gl = m.G1
	a1 = m.Env.PyObject_Str(m, h)
	a = m.M
	if a1 == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = s
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[22])))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gp = m.G20
	if gn == gp {
		P = a1
		goto bv
	}
	dT = Fn580(m, a1, gm)
	a = m.M
	if dT == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = s
		goto a
	}
	P = dT
bv:
	a2 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq
	dU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	gr = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	dV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	dW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	dX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	dY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	as = Fn581(m, b+32, 10, gt+gu+gv+gw+gx+5, dW<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dW)>>(uint(aq)%32))&ar|(dV<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dV)>>(uint(aq)%32))&ar)|(dX<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dX)>>(uint(aq)%32))&ar)|(dY<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dY)>>(uint(aq)%32))&ar)|(dZ<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dZ)>>(uint(aq)%32))&ar))
	a = m.M
	if as == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = P
		B = o
		C = s
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ar
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		aK = h
		W = d
		O = as
		X = c
		aL = f
		Y = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ea + 1
	aK = h
	W = d
	O = as
	X = c
	aL = f
	Y = e
	goto n
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, dI, b, bi, aM, aN, bj, aO, bk, aP, bl, dJ, dK, bm, dL, ah int32
	var bn, aQ, bo, dM, ai, bp, aR, dN, aj, dO, dP, dQ, ak, bq, br, al int32
	var bs, bt, am, bu, aS, aT, aU, bv, dR, an, bw, aV, dS, ao, bx, ap int32
	var L, f, A, dT, dU, S, dV, N, dW, by, bz, bA, dX, dY, dZ, aq int32
	var bB, bC, ar, bD, bE, bF, bG, bH, d0, aW, d1, T, bI, bJ, d2, d3 int32
	var d4, bK, aX, bL, d5, d6, bM, bN, as, bO, d7, aY, at, bP, d8, bQ int32
	var au, bR, bS, U, d9, ea, eb, ec, aZ, bT, bU, bV, ed, ee, ef, V int32
	var bW, W, bX, X, bY, av, g, eg, aw, Y, eh, Z, ei, aa, ej, bZ int32
	var ek, el, b0, b1, B, c, e, em, b2, en, b3, eo, b4, ep, h, b5 int32
	var eq, b6, er, es, a0, et, eu, b7, ev, b8, ew, ex, ey, ez, i, b9 int32
	var ca, O, eA, a1, C, eB, cb, a2, cc, a3, cd, eC, ax, j, k, eD int32
	var eE, ce, d, cf, eF, eG, ay, cg, ch, ci, cj, ck, eH, eI, eJ, a4 int32
	var eK, eL, cl, eM, cm, eN, eO, eP, eQ, P, cn, az, co, cp, cq, cr int32
	var cs, ct, cu, D, aA, cv, eR, E, w, eS, cw, eT, eU, eV, eW, eX int32
	var a5, cx, a6, cy, eY, cz, a7, cA, eZ, e0, a8, aB, e1, a9, e2, ab int32
	var cB, cC, e3, e4, e5, cD, n, e6, e7, ba, bb, cE, cF, cG, cH, cI int32
	var ac, Q, cJ, cK, cL, cM, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT int32
	var cU, x, cV, aC, cW, cX, cY, cZ, ad, c0, c1, bf, bg, c2, c3, c4 int32
	var e8, e9, fa, fb, fc, y, fd, fe, aD, aE, c5, c6, c7, c8, c9, R int32
	var ae, da, bh, db, dc, dd, de, df, o, p, dg, dh, di, aF, F, G int32
	var H, l, I, J, K, aG, dj, dk, aH, dl, dm, aI, dn, do, dp, dq int32
	var dr, q, r, s, t, u, v, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, z, aJ, dC, dD, aK, dE, dF, aL, dG, dH, af int32
	var ff, fg int64
	_, _, _, _, _, _ = dQ, dW, dZ, ec, ef, fc
	ag = 0
	dI = m.G0
	b = dI - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bi = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	if l3 == ag {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 52429
	dW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	by = N + 7248
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto al
	}
	bz = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto an
	}
	bA = N + 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, N+94797, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	bF = m.G1
	Fn481(m, bF+52417, 452, bF+2093)
	a = m.M
	af = 0
h:
	m.G0 = b + 160
	return af
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		af = z
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		af = z
		goto h
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		af = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	af = z
	goto h
c:
	if q == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if s == 0 {
		z = r
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		z = r
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		z = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = r
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dr = m.G1
	Fn481(m, dr+52417, I, dr+2093)
	a = m.M
	q = F
	r = 0
	s = G
	t = H
	u = J
	v = K
	goto c
K:
	aF = 0
	F = aF
	G = dg
	H = aF
	l = dh
	I = di
	J = aF
	K = aF
	goto b
a:
	dg = 0
	dh = o
	di = p
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G21
	if fd == fe {
		goto ap
	}
	c9 = b + 132
	R = 0
	ae = y
	da = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	bh = Fn479(m, ae, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if R == 0 {
		goto x
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto x
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if bh != 0 {
		z = bh
		goto d
	}
	o = dd
	p = 455
	goto a
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G31
	if bL == d5 {
		goto as
	}
	d6 = m.G30
	if bL != d6 {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bM != 3 {
		U = bM
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		aY = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = d7
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	at = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bP {
		bQ = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bP + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = d8
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	B = as
	c = au
	e = at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	em = m.G5
	if B != em {
		h = B
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b2 + 1
ay:
	en = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < b3 {
		goto O
	}
	eo = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = b4
	if b4 != 0 {
		goto O
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
O:
	h = L
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b5 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	b6 = b + 132
	er = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	es = m.G35
	a0 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if er != a0 {
		goto az
	}
	b7 = 24
aA:
	ev = m.G35
	b8 = *(*int32)(unsafe.Add(a, uint32(ev+b7)))
	if b8 == 0 {
		goto P
	}
	ew = m.G35
	ex = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, ew, b6, -2147483646, 0)
	a = m.M
	i = ex
aB:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i != 0 {
		goto aC
	}
	ca = 0
	F = h
	G = ca
	H = ca
	l = b9
	I = 464
	J = c
	K = e
	goto b
Q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aW, d1)
	a = m.M
	if T == bG {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	y = T
	goto L
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+87)))
	if dU&4 == A {
		goto Q
	}
	S = 0
	dV = m.Env.PyObject_Size(m, f)
	a = m.M
	switch dV + 1 {
	case 0:
		F = S
		G = S
		H = S
		l = A
		I = 454
		J = S
		K = S
		goto b
	default:
		goto Q
	case 4:
		goto ar
	}
G:
	switch l2 + -1 {
	case 0:
		aS = 0
		aT = ag
		goto R
	case 1:
		bt = ag
		goto S
	case 2:
		goto aF
	default:
		goto ai
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
H:
	dJ = m.G1
	dK = Fn569(m, l3, l1+l2<<2, b+128, b+112, l2, aM, dJ+52429)
	a = m.M
	if dK < 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm != 0 {
		aQ = bm
		goto aG
	}
	dL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[31])))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aQ = ah
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		aR = bo
		goto aI
	}
	dM = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[32])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aR = ai
aI:
	if l2 != 0 {
		ap = aQ
		L = aR
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		ap = aQ
		L = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 52429
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 95378
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+94797, b+80)
	a = m.M
	goto k
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto H
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto I
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto J
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if aS != 0 {
		aV = aS
		goto aO
	}
	dR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[31])))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	aV = an
aO:
	if aT != 0 {
		ap = aV
		L = aT
		goto i
	}
	dS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[32])))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = aV
	L = ao
	goto i
S:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	aS = am
	aT = bt
	goto R
aF:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	bt = al
	goto S
aj:
	by = N + 7675
	goto ak
al:
	bz = 1
	goto am
an:
	bA = N + 95378
	goto ao
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bJ, d3)
	a = m.M
	if d4 != 0 {
		goto aT
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	o = bK
	p = 455
	goto a
T:
	aX = Fn484(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		y = aX
		goto L
	}
	o = 0
	p = 455
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	c4 = 0
	e8 = Fn582(m)
	a = m.M
	if e8 != 0 {
		o = c4
		p = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	e9 = m.G1
	fa = m.G24
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+48057, b+64)
	a = m.M
	o = c4
	p = av
	goto a
at:
	av = 459
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g == 0 {
		o = A
		p = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	Y = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	eh = m.G1
	if Y != 0 {
		goto aU
	}
	bf = 0
	bg = eh + 24961
	goto y
aV:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aW:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
aX:
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		B = V
		c = X
		e = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bY + 1
	B = V
	c = X
	e = W
	goto e
N:
	if U < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	d9 = m.G1
	ea = m.G24
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+94881, b+32)
	a = m.M
	o = A
	p = 459
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS == 3 {
		goto aV
	}
	U = bS
	goto N
aY:
	aZ = 0
	bT = 459
	if U < aZ {
		o = aZ
		p = bT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	bU = m.G1
	if U == 1 {
		goto aZ
	}
	bV = 24961
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + bV
	ed = m.G24
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, bU+48057, b+48)
	a = m.M
	o = aZ
	p = bT
	goto a
aZ:
	bV = 95378
	goto a0
aU:
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	ei = m.G1
	if Z == 0 {
		bf = 1
		bg = ei + 95378
		goto y
	}
	aa = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ej = m.G1
	if aa == 0 {
		bf = 2
		bg = ej + 24961
		goto y
	}
	bZ = 0
	ek = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	el = Fn578(m, ek, 3)
	a = m.M
	if !(bZ <= el) {
		dg = bZ
		dh = g
		di = av
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = Y
	c = aa
	e = Z
	goto e
P:
	ey = m.G35
	ez = m.Env.PyObject_VectorcallDict(m, ey, b6, int32(-2147483646), int32(0))
	a = m.M
	i = ez
	goto aB
az:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+85)))
	if et&8 == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	b7 = eu
	goto aA
aC:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(O)+92))
	a1 = eA
a1:
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C == 0 {
		goto a2
	}
	eB = m.G5
	if C != eB {
		goto a3
	}
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cb != 0 {
		a1 = cb
		goto a1
	}
	a2 = 0
	ax = a2
	j = a2
	k = a2
a4:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[33])))
	ce = 0
	d = Fn476(m, eE, ce, ce)
	a = m.M
	if d != 0 {
		goto a5
	}
	D = 468
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	cv = *(*int32)(unsafe.Add(a, uint32(O)+88))
	eR = m.G42
	if cv == aA {
		x = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	w = *(*int32)(unsafe.Add(a, uint32(eR)))
	if E == w {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if cw&67108864 == 0 {
		goto a6
	}
	eT = Fn570(m, E, w)
	a = m.M
	a8 = eT
W:
	if a8 == 0 {
		x = D
		goto f
	}
z:
	aB = m.G1
	Fn481(m, aB+52417, D, aB+2093)
	a = m.M
	Fn579(m, O, b+152, b+148, b+156)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a9, e2)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		n = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB + 1
	n = ab
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e7 = m.G21
	if e6 == e7 {
		goto a8
	}
	cI = -2147483647
	ac = n
	Q = 0
	cJ = b + 132
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	cK = Fn479(m, ac, cJ, cI)
	a = m.M
	if Q == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if cK == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn575(m, O, j, ax, k)
	a = m.M
	q = h
	r = cK
	s = d
	t = i
	u = c
	v = e
	goto c
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + 1
ba:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bb:
	eC = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ax = C
	j = a3
	k = eC
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, eG, b+128, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if ay == 0 {
		D = 469
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ck = b + 128 | 4
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[29])))
	eJ = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eI != a4 {
		goto bd
	}
	cl = 24
be:
	eM = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(eM+cl)))
	if cm == 0 {
		goto ae
	}
	eN = m.G20
	eO = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, eN, ck, -2147483645, 0)
	a = m.M
	P = eO
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if P != 0 {
		goto bg
	}
	D = 470
	goto V
ae:
	eP = m.G20
	eQ = m.Env.PyObject_VectorcallDict(m, eP, ck, int32(-2147483645), int32(0))
	a = m.M
	P = eQ
	goto bf
bd:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+85)))
	if eK&8 == 0 {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	cl = eL
	goto be
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(O)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	if az == co {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = h
	r = P
	s = d
	t = i
	u = c
	v = e
	goto c
f:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ax
	if aC == 0 {
		goto E
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ad = 0
	if k == ad {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = h
	G = d
	H = i
	l = ad
	I = x
	J = c
	K = e
	goto b
a6:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto j
	}
	if -1 < cw {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if eW&1073741824 == 0 {
		goto j
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eX&64 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a5 == 0 {
		goto bh
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cx < 1 {
		x = D
		goto f
	}
	a6 = a5 + 16
	cy = cx
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eY == w {
		goto z
	}
	cz = cy + -1
	if cz == 0 {
		x = D
		goto f
	}
	a6 = a6 + 4
	cy = cz
	goto bi
j:
	e0 = m.Env.PyErr_GivenExceptionMatches(m, E, w)
	a = m.M
	a8 = e0
	goto W
bh:
	a7 = E
bj:
	if a7 == 0 {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cA != w {
		a7 = cA
		goto bj
	}
	goto z
bk:
	eZ = m.G18
	a8 = base.B2i32(w == eZ)
	goto W
B:
	x = 473
	goto f
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bl
	}
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cC, e4)
	a = m.M
	if e5 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cD = Fn484(m, a9)
	a = m.M
	if cD == 0 {
		goto B
	}
	n = cD
	goto X
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cE + 1
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	cI = 2
	ac = ba
	Q = bb
	cJ = b + 128
	goto a9
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	c9 = b + 128
	R = aD
	ae = aE
	da = 2
	goto aq
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dt, b, du, am, an, aR, dv, dw, q, af, dx, dy, dz, ag, aS int32
	var x, aT, dA, ao, dB, G, aU, ah, dC, dD, dE, aV, aW, aX, dF, dG int32
	var dH, aY, k, dI, dJ, ap, aq, aZ, a0, a1, a2, a3, H, y, a4, d int32
	var a5, a6, a7, a8, a9, dK, ar, dL, I, ba, bb, bc, dM, dN, dO, as int32
	var dP, J, at, bd, be, dQ, au, dR, K, bf, bg, bh, dS, dT, dU, av int32
	var dV, L, aw, bi, bj, dW, ax, dX, N, bk, bl, dY, dZ, d0, bm, bn int32
	var l, d1, d2, ay, az, bo, bp, bq, br, O, z, bs, bt, j, bu, bv int32
	var bw, bx, by, ai, bz, d3, bA, bB, P, d4, d5, bC, bD, bE, bF, r int32
	var bG, d6, Q, d7, d8, d9, ea, eb, h, bH, bI, bJ, bK, ec, ed, bL int32
	var ee, ef, eg, R, bM, bN, bO, bP, bQ, eh, ei, bR, aj, bS, bT, bU int32
	var bV, bW, bX, bY, ej, aA, ek, S, bZ, b0, b1, el, em, en, aB, eo int32
	var T, aC, b2, b3, ep, aD, eq, U, b4, b5, er, es, et, b6, i, b7 int32
	var eu, aE, ev, V, b8, b9, ew, ex, ey, ca, n, ez, eA, aF, aG, cb int32
	var cc, cd, ce, W, A, cf, cg, B, ch, ci, cj, ck, cl, X, cm, cn int32
	var eB, eC, aH, aI, co, cp, cq, cr, C, cs, Y, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, eD, aJ, eE, Z, cD, cE, eF, eG, eH, cF, o int32
	var eI, eJ, aK, aL, cG, cH, cI, cJ, aa, cK, D, cL, e, cM, cN, cO int32
	var cP, eK, eL, eM, eN, cQ, cR, cS, s, cT, cU, eO, aM, eP, ab, cV int32
	var cW, eQ, eR, eS, cX, p, eT, eU, aN, aO, cY, cZ, c0, c1, E, ac int32
	var c2, c3, f, c4, c5, c6, c7, eV, eW, eX, eY, c8, c9, da, t, db int32
	var eZ, e0, e1, dc, dd, de, e2, e3, df, e4, e5, ad, dg, aP, u, v int32
	var ak, F, dh, di, dj, dk, dl, c, dm, g, dn, do, w, al, dp, dq int32
	var dr, ae int32
	var e6, ds int64
	_, _, _, _ = dz, dE, d4, ei
	aQ = 0
	dt = m.G0
	b = dt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	du = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e6
	if l3 == aQ {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 5457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 95378
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ah+94797, b)
	a = m.M
d:
	dr = m.G1
	Fn814(m, dr+5434, 92, dr+3294)
	a = m.M
	ae = 0
f:
	m.G0 = b + 64
	return ae
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		ae = w
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		ae = w
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ae = w
	goto f
b:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		w = g
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		w = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = g
	goto g
a:
	dm = m.G1
	Fn814(m, dm+5434, c, dm+3294)
	a = m.M
	g = 0
	goto b
h:
	c = 94
	goto a
k:
	bY = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[36])))
	aA = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	ek = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aA, ek)
	a = m.M
	if S == 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if bZ < 1073741824 {
		goto au
	}
	if d == S {
		goto l
	}
B:
	cC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[39])))
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aJ, eE)
	a = m.M
	if Z == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		o = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
	o = Z
C:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eJ = m.G21
	if eI == eJ {
		goto aw
	}
	aa = o
	cK = b + 60
	D = 0
	cL = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	e = Fn811(m, aa, cK, cL)
	a = m.M
	if D == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if e != 0 {
		goto ay
	}
	c = 101
	goto a
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d2 = m.G21
	if d1 == d2 {
		goto az
	}
	O = l
	z = 0
	bs = b + 60
	bt = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	j = Fn811(m, O, bs, bt)
	a = m.M
	if z == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if j != 0 {
		goto aB
	}
	c = 95
	goto a
p:
	bn = m.G1
	Fn814(m, bn+5434, 93, bn+3294)
	a = m.M
	w = 0
	goto g
q:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G21
	if dI == dJ {
		goto aC
	}
	a3 = b + 60
	H = k
	y = 0
	a4 = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	d = Fn811(m, H, a3, a4)
	a = m.M
	if y == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if d == 0 {
		goto p
	}
	a9 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[36])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if ba < 1073741824 {
		goto aF
	}
	if d != I {
		goto s
	}
e:
	bj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[41])))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ax, dX)
	a = m.M
	if N == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		l = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bk + 1
	l = N
	goto n
aH:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto aI
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aX, dG)
	a = m.M
	if dH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aY = Fn817(m, ao)
	a = m.M
	if aY == 0 {
		goto p
	}
	k = aY
	goto q
aJ:
	if q == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
t:
	aT = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	ao = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	dB = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ao, dB)
	a = m.M
	if G == 0 {
		goto aH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		k = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
	k = G
	goto q
z:
	if l2 != 1 {
		goto as
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	x = ag
	goto t
A:
	dv = m.G1
	dw = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, am, dv+5457)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dw < 0 {
		goto aJ
	}
	if l2 != 0 {
		x = q
		goto t
	}
	if q != 0 {
		x = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 5457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 95378
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, af+94797, b+32)
	a = m.M
	goto d
ar:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto A
aC:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ + 1
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	a3 = b + 56
	H = ap
	y = aq
	a4 = 2
	goto aD
s:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[42])))
	dR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, au, dR)
	a = m.M
	if K == 0 {
		goto aO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf < 1073741824 {
		goto aP
	}
	if d == K {
		goto e
	}
	goto k
H:
	if 1073741823 < at {
		goto I
	}
	bd = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if d != J {
		goto s
	}
	goto e
aE:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aQ
	}
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bc, dN)
	a = m.M
	if dO == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	as = Fn817(m, ar)
	a = m.M
	if as == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	J = as
	at = dP
	goto H
aF:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	J = I
	at = bb
	goto H
I:
	if d == J {
		goto e
	}
	goto s
J:
	if 1073741823 < aw {
		goto K
	}
	bi = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if d != L {
		goto k
	}
	goto e
aO:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aR
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bh, dT)
	a = m.M
	if dU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	av = Fn817(m, au)
	a = m.M
	if av == 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	L = av
	aw = dV
	goto J
aP:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	L = K
	aw = bg
	goto J
K:
	if d != L {
		goto k
	}
	goto e
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bl, dZ)
	a = m.M
	if d0 != 0 {
		goto aS
	}
	c = 95
	goto a
L:
	bm = Fn817(m, ax)
	a = m.M
	if bm != 0 {
		l = bm
		goto n
	}
	c = 95
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	O = ay
	z = az
	bs = b + 56
	bt = 2
	goto aA
aB:
	by = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	if bz < 1 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if d3 != 16 {
		goto N
	}
	bA = m.G1
	bB = bz + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44]))) = bB
	P = *(*int32)(unsafe.Add(a, uint32(bA+818932+bB<<2)+760))
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(P))) = ds
	d4 = m.Env.PyObject_Init(m, P, ai)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	r = P
aV:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aW:
	d6 = m.G2
	Q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	h = Fn819(m, d7, d6+313, d8, r, d9, ea, eb)
	a = m.M
	if h == 0 {
		R = r
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ed)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	if ec == bL {
		goto aX
	}
	ee = m.G1
	ef = m.G24
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+49784)
	a = m.M
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto i
	}
	bW = h
aZ:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
i:
	bX = m.G1
	Fn814(m, bX+5434, 95, bX+3294)
	a = m.M
	g = 0
	goto b
aX:
	eh = m.G5
	ei = Fn832(m, h, eh, b+56)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(bR)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == bR {
		goto aY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		g = aj
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		g = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = aj
	goto b
u:
	bM = m.G1
	Fn814(m, bM+29005, 95, bM+3294)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ == 0 {
		bW = j
		goto aZ
	}
	goto i
N:
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+152))
	bC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, ai, 0)
	a = m.M
	if bC != 0 {
		r = bC
		goto aV
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		R = bD
		goto u
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	R = bF
	goto u
j:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto R
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if v == 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	dl = m.G1
	Fn814(m, dl+5434, ak, dl+3294)
	a = m.M
	g = 0
	goto b
l:
	b3 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[50])))
	eq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aD, eq)
	a = m.M
	if U == 0 {
		goto a0
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		i = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	i = U
S:
	b7 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[36])))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[41])))
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aE, ev)
	a = m.M
	if V == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
	n = V
T:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = m.G21
	if ez == eA {
		goto a2
	}
	W = n
	A = 0
	cf = b + 60
	cg = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = Fn811(m, W, cf, cg)
	a = m.M
	if A == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	cl = 98
	if B == 0 {
		cB = cl
		goto V
	}
	X = Fn925(m, B)
	a = m.M
	if X == 0 {
		v = B
		ak = cl
		F = i
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = m.G21
	if eB == eC {
		goto a4
	}
	C = 0
	cs = b + 60
	Y = i
	ct = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	cu = Fn811(m, Y, cs, ct)
	a = m.M
	if C == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if cu != 0 {
		g = cu
		goto b
	}
	c = 98
	goto a
Z:
	if 1073741823 < aC {
		goto aa
	}
	b2 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if d != T {
		goto B
	}
	goto l
at:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ab
	}
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, b1, em)
	a = m.M
	if en != 0 {
		goto a6
	}
	c = 97
	goto a
au:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	T = S
	aC = b0
	goto Z
ab:
	aB = Fn817(m, aA)
	a = m.M
	if aB != 0 {
		goto a7
	}
	c = 97
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = aB
	aC = eo
	goto Z
aa:
	if d != T {
		goto B
	}
	goto l
a0:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, b5, es)
	a = m.M
	if et != 0 {
		goto a8
	}
	c = 98
	goto a
ac:
	b6 = Fn817(m, aD)
	a = m.M
	if b6 != 0 {
		i = b6
		goto S
	}
	c = 98
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
V:
	v = 0
	ak = cB
	F = i
	goto j
ad:
	cB = 98
	goto V
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a9
	}
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b9, ex)
	a = m.M
	if ey == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ca = Fn817(m, aE)
	a = m.M
	if ca == 0 {
		goto ad
	}
	n = ca
	goto T
a2:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cb + 1
ba:
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	W = aF
	A = aG
	cf = b + 56
	cg = 2
	goto a3
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	C = aI
	cs = b + 56
	Y = aH
	ct = 2
	goto a5
av:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ag
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cE, eG)
	a = m.M
	if eH != 0 {
		goto be
	}
	c = 101
	goto a
ag:
	cF = Fn817(m, aJ)
	a = m.M
	if cF != 0 {
		o = cF
		goto C
	}
	c = 101
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	aa = aK
	cK = b + 56
	D = aL
	cL = 2
	goto ax
ay:
	eK = m.G12
	if e == eK {
		goto ai
	}
	eL = m.G11
	if e == eL {
		goto ai
	}
	eM = m.G5
	if e != eM {
		goto bh
	}
ai:
	eN = m.G12
	cS = base.B2i32(e == eN)
bi:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if cS != 0 {
		goto bj
	}
	if 1073741823 < s {
		goto aj
	}
	cT = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	cU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[36])))
	aM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[39])))
	eP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aM, eP)
	a = m.M
	if ab == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		p = ab
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
	p = ab
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eU = m.G21
	if eT == eU {
		goto bl
	}
	E = 0
	ac = p
	c2 = b + 60
	c3 = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	f = Fn811(m, ac, c2, c3)
	a = m.M
	if E == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto al
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c7
	if c7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	if f != 0 {
		goto bn
	}
	c = 102
	goto a
bh:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bi
	}
	v = cQ
	ak = 101
	F = e
	goto j
c:
	g = u
	goto b
am:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aP
	goto c
bj:
	if 1073741823 < s {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		u = e
		goto c
	}
	aP = e
	goto am
bk:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto an
	}
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cW, eR)
	a = m.M
	if eS != 0 {
		goto bo
	}
	c = 102
	goto a
an:
	cX = Fn817(m, aM)
	a = m.M
	if cX != 0 {
		p = cX
		goto ak
	}
	c = 102
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bl:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY + 1
bp:
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cZ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cZ + 1
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto ao
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	E = aO
	ac = aN
	c2 = b + 56
	c3 = 2
	goto bm
bn:
	eV = m.G12
	if f == eV {
		goto ap
	}
	eW = m.G11
	if f == eW {
		goto ap
	}
	eX = m.G5
	if f != eX {
		goto br
	}
ap:
	eY = m.G12
	da = base.B2i32(f == eY)
bs:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if da != 0 {
		goto bt
	}
	if 1073741823 < t {
		goto aq
	}
	db = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[51])))
	e1 = m.Env.PyObject_HasAttrWithError(m, d, e0)
	a = m.M
	switch e1 + 1 {
	case 0:
		c = 103
		goto a
	case 1:
		goto bu
	default:
	}
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		g = dc
		goto b
	}
	de = m.G12
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	g = de
	goto b
br:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bs
	}
	v = c8
	ak = 102
	F = f
	goto j
bu:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[52])))
	df = m.Env.PyObject_HasAttrWithError(m, d, e3)
	a = m.M
	if df != -1 {
		goto bv
	}
	c = 104
	goto a
bt:
	if 1073741823 < t {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	if t == 1073741823 {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		aP = f
		goto am
	}
	u = f
	goto c
bv:
	e4 = m.G11
	e5 = m.G12
	if df != 0 {
		goto bw
	}
	ad = e4
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		g = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dg + 1
	g = ad
	goto b
bw:
	ad = e5
	goto bx
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eZ, b, bX, e0, aL, bY, bh, bZ, bi, b0, e1, e2, bj, b1, bk, b2 int32
	var aM, e3, e4, e5, e6, e7, b3, bl, bm, b4, e8, b5, b6, bn, S, T int32
	var e9, fa, fb, fc, b7, U, aN, b8, e, b9, ca, fd, bo, fe, Z, cb int32
	var cc, ff, fg, fh, cd, s, fi, fj, bp, bq, ce, cf, cg, ch, aa, ci int32
	var cj, V, ck, i, cl, cm, cn, co, br, bs, cp, fk, fl, cq, cr, cs int32
	var aO, fm, ct, fn, bt, aP, aQ, aR, cu, aS, f, ab, bu, j, k, l int32
	var t, fo, fp, cv, fq, bv, cw, bw, cx, cy, bx, by, cz, cA, fr, fs int32
	var ft, ac, cB, cC, cD, cE, cF, cG, cH, cI, fu, D, cJ, fv, cK, fw int32
	var fx, fy, fz, fA, cL, cM, fB, fC, cN, fD, cO, fE, fF, p, cP, cQ int32
	var cR, fG, fH, q, cS, bz, cT, cU, cV, cW, fI, fJ, cX, cY, fK, fL int32
	var cZ, c0, c1, c2, c3, fM, fN, fO, fP, c4, c5, fQ, fR, ad, c6, c7 int32
	var aT, c8, aU, u, c9, da, db, fS, bA, fT, ae, dc, dd, fU, fV, fW int32
	var de, v, fX, fY, bB, bC, df, dg, dh, di, af, dj, dk, W, dl, n int32
	var dm, dn, do, dp, E, ag, dq, fZ, f0, dr, ds, dt, aV, du, f1, dv int32
	var f2, aW, aX, bD, aY, dw, aZ, c, ah, F, g, h, f3, f4, dx, f5 int32
	var bE, dy, bF, dz, bG, dA, bH, dB, dC, f6, f7, f8, dD, dE, dF, dG int32
	var d, dH, f9, ga, dI, dJ, a0, dK, gb, dL, bI, dM, dN, ai, gc, gd int32
	var ge, gf, bJ, dO, dP, gg, gh, gi, a1, dQ, bK, dR, dS, bL, dT, aj int32
	var ak, dU, dV, o, dW, dX, gj, bM, G, al, dY, gk, gl, dZ, d0, d1 int32
	var d2, d3, H, X, d4, d5, d6, d7, gm, a2, d8, d9, ea, gn, eb, ec int32
	var gp, gq, gr, am, an, ao, ap, aq, ed, ee, ef, eg, eh, ei, ej, ek int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, ar, as, at, au, av, aw, ax, ay int32
	var az, a3, a4, a5, a6, a7, a8, a9, ba, bb, el, em, I, J, K, L int32
	var N, O, P, Q, en, eo, aA, ep, eq, er, aB, aC, aD, aE, es, et int32
	var eu, ev, ew, ex, ey, bV, w, x, y, Y, z, R, aF, A, B, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bW, aG int32
	var aH, eO, eP, C, r, bc, eQ, eR, bd, eS, eT, aI, be, gs, gt, gu int32
	var bf, eU, eV, bg, eW, eX, eY, aJ, aK int32
	var gv int64
	_, _, _, _, _, _ = e5, fz, gf, gi, gr, gu
	eZ = m.G0
	b = eZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e0
	gv = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	if l3 == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto c
	}
	if aL == 0 {
		goto M
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto N
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM + 65095
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM + 24961
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aM+94797, b+64)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	eY = m.G1
	Fn1806(m, eY+65068, 1267, eY+2056)
	a = m.M
	aJ = 0
	aK = b
e:
	m.G0 = aK + 144
	return aJ
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf == 0 {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eV
	if eV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 65095
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 24961
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, be+94797, b+96)
	a = m.M
	goto c
ax:
	aI = S + 2
	goto a
ay:
	aI = S + 3
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b8 = 0
	e = m.Env.PySet_New(m, b8)
	a = m.M
	if e != 0 {
		goto az
	}
	b9 = m.G1
	Fn1806(m, b9+65068, 1272, b9+2056)
	a = m.M
	C = b8
	r = b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if bc == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if bd == 0 {
		aJ = C
		aK = r
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eS {
		aJ = C
		aK = r
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT
	if eT != 0 {
		aJ = C
		aK = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aJ = C
	aK = r
	goto e
O:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bn = l2
		goto aA
	}
	bl = l2
	bm = b + 136 + l2<<2
	b4 = b3
aB:
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if e8 == 0 {
		aI = bl
		goto a
	}
	b5 = bl + 1
	b6 = b4 + -1
	if b6 != 0 {
		bl = b5
		bm = bm + 4
		b4 = b6
		goto aB
	}
	bn = b5
aA:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = bn
	T = b + 136 + bn<<2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e9 == 0 {
		aI = S
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fa != 0 {
		goto aD
	}
	aI = S + 1
	goto a
au:
	e6 = m.G1
	e7 = Fn2072(m, l3, bY, b+120, b+136, l2, aL, e6+65095)
	a = m.M
	if e7 < 0 {
		goto c
	}
	goto O
M:
	if l2 != 2 {
		goto aw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	goto f
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	e1 = m.G1
	e2 = Fn2072(m, l3, bY, b+120, b+136, l2, aL, e1+65095)
	a = m.M
	if e2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto O
av:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	goto N
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fb == 0 {
		goto ax
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fc == 0 {
		goto ay
	}
	b7 = S + 4
	if b7 != 2 {
		S = b7
		T = T + 16
		goto aC
	}
	goto f
az:
	ca = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[55])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[56])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if Z == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		s = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb + 1
	s = Z
P:
	fi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fj = m.G21
	if fi == fj {
		goto aJ
	}
	aa = s
	ci = -2147483647
	cj = b + 124
	V = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	ck = 0
	i = Fn1802(m, aa, cj, ci, ck)
	a = m.M
	if V == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	br = 1274
	bs = 0
	if i != 0 {
		goto aL
	}
	aB = 0
	aC = bs
	aD = e
	aE = br
h:
	es = 0
	et = aB
	eu = es
	ev = aC
	ew = aD
	ex = aE
	ey = es
aM:
	bV = 0
	w = bV
	x = et
	y = eu
	Y = ev
	z = bV
	R = ew
	aF = ex
	A = ey
	B = bV
i:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if x == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	eN = m.G1
	Fn1806(m, eN+65068, aF, eN+2056)
	a = m.M
	bW = 0
	if Y == bW {
		C = bW
		r = b
		goto g
	}
	aG = bW
	aH = Y
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eO {
		C = aG
		r = b
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eP
	if eP != 0 {
		C = aG
		r = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	C = aG
	r = b
	goto g
T:
	er = 0
	aB = er
	aC = er
	aD = e
	aE = 1274
	goto h
aI:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aN
	}
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cc, fg)
	a = m.M
	if fh == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cd = Fn1813(m, bo)
	a = m.M
	if cd == 0 {
		goto T
	}
	s = cd
	goto P
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	aa = bp
	ci = 2
	cj = b + 120
	V = bq
	goto aK
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = m.G30
	if cp == fk {
		goto aQ
	}
	fl = m.G31
	if cp != fl {
		goto aR
	}
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq <= 1073741823 {
		goto aS
	}
	aS = 0
	f = i
	ab = 0
x:
	bu = 0
	j = bu
	k = bu
	l = bu
	t = aS
y:
	if ab != 0 {
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fp = m.G30
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo != fp {
		goto aU
	}
	if cv <= t {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(fq+t<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cw < 1073741824 {
		cy = cw
		bx = bv
		goto V
	}
	by = bv
W:
	aU = t + 1
	u = by
aV:
	if j == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	db = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[55])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bA, fT)
	a = m.M
	if ae == 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		v = ae
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc + 1
	v = ae
X:
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G21
	if fX == fY {
		goto aX
	}
	af = v
	dj = b + 124
	dk = -2147483647
	W = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	dl = 0
	n = Fn1802(m, af, dj, dk, dl)
	a = m.M
	if W == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	E = 0
	ag = 1275
	if n == E {
		ej = ag
		ek = E
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = m.G30
	if dq == fZ {
		goto aZ
	}
	f0 = m.G31
	if dq != f0 {
		goto a0
	}
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr <= 1073741823 {
		goto a1
	}
	aZ = 0
	c = n
	ah = 0
B:
	F = aZ
	g = k
	h = l
a2:
	if ah != 0 {
		goto a3
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = m.G30
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f3 != f4 {
		goto a4
	}
	if dx <= F {
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f5+F<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dy < 1073741824 {
		bG = bE
		dA = dy
		goto aa
	}
	bH = bE
ab:
	dG = F + 1
	d = bH
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G31
	if dH == f9 {
		goto a6
	}
	ga = m.G30
	if dH != ga {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI != 2 {
		ai = dI
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dK {
		dL = dJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gb
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dM <= 1073741823 {
		dS = a0
		bL = bI
		dT = dM
		goto ad
	}
	aj = a0
	ak = bI
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		H = aj
		X = ak
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d1 = d
		d2 = aj
		d3 = ak
		goto af
	}
	H = aj
	X = ak
l:
	if g == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	gm = m.Env.PySet_Add(m, e, H)
	a = m.M
	if gm == 0 {
		F = dG
		g = H
		h = X
		goto a2
	}
	a2 = 0
	a3 = u
	a4 = c
	a5 = a2
	a6 = a2
	a7 = H
	a8 = X
	a9 = a2
	ba = 1273
	bb = a2
a9:
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	I = a3
	J = a4
	K = a5
	L = a6
	N = a7
	O = a9
	P = ba
	Q = bb
E:
	if N == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	aA = 0
	if I == aA {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = J
	x = K
	y = L
	Y = aA
	z = O
	R = e
	aF = P
	A = f
	B = Q
	goto i
ag:
	if 1073741823 < bt {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	cu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = aP
	f = aQ
	ab = aR
	goto x
aR:
	aO = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aO == 0 {
		aB = i
		aC = bs
		aD = e
		aE = br
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	if ct != 0 {
		goto ba
	}
	et = i
	eu = 0
	ev = bs
	ew = e
	ex = br
	ey = aO
	goto aM
aS:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	cs = 0
	bt = cr
	aP = cs
	aQ = i
	aR = cs
	goto ag
ba:
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = fn
	aP = -1
	aQ = aO
	aR = ct
	goto ag
m:
	if aw == 0 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = ax
		P = ay
		Q = az
		goto E
	}
	a3 = ar
	a4 = as
	a5 = at
	a6 = au
	a7 = av
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	goto a9
G:
	ar = u
	as = bO
	at = 0
	au = bP
	av = bQ
	aw = bR
	ax = bS
	ay = bT
	az = bU
	goto m
Z:
	bN = 0
	bO = bN
	bP = bN
	bQ = k
	bR = l
	bS = bN
	bT = ej
	bU = ek
	goto G
ah:
	ej = 1275
	ek = 0
	goto Z
ai:
	ar = u
	as = ed
	at = ee
	au = 0
	av = ef
	aw = eg
	ax = eh
	ay = ag
	az = ei
	goto m
b:
	ed = am
	ee = an
	ef = ao
	eg = ap
	eh = 0
	ei = aq
	goto ai
aj:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto ak
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	gn = Fn2077(m)
	a = m.M
	if gn != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	eb = m.G1
	if G != 0 {
		goto bc
	}
	ec = 24961
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	gp = m.G24
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, eb+48057, b+32)
	a = m.M
bb:
	bO = c
	bP = G
	bQ = g
	bR = h
	bS = 0
	bT = ag
	bU = 0
	goto G
j:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if l == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	fu = m.G1
	D = Fn2146(m, fu+826452, e, U)
	a = m.M
	if D != 0 {
		goto be
	}
	aT = 1278
K:
	c8 = m.G1
	Fn1806(m, c8+65068, aT, c8+2056)
	a = m.M
	aG = 0
	aH = e
	goto S
aT:
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cz != 0 {
		aU = t
		u = cz
		goto aV
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto j
	}
	fr = m.G25
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = Fn1841(m, cA, fs)
	a = m.M
	if ft != 0 {
		goto bf
	}
	ac = 0
	ar = j
	as = ac
	at = ac
	au = ac
	av = k
	aw = l
	ax = ac
	ay = 1274
	az = ac
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
	by = bx
	goto W
aU:
	if cv <= t {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cx {
		by = bw
		goto W
	}
	cy = cx
	bx = bw
	goto V
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fv = m.G47
	if cJ != fv {
		cK = m.G1
		fw = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + 11569
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
		fx = m.G10
		fy = *(*int32)(unsafe.Add(a, uint32(fx)))
		fz = m.Env.PyErr_Format(m, fy, cK+24732, b+48)
		a = m.M
		aB = 0
		aC = e
		aD = D
		aE = 1278
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	fB = m.G12
	if fA != 0 {
		ad = fB
		goto an
	}
	fC = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[58])))
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cO == 0 {
		goto bg
	}
	fE = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, aN, cN)
	a = m.M
	p = fE
bh:
	cP = 1279
	if p == 0 {
		aT = cP
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
bi:
	cR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = m.Env.PyObject_VectorcallMethod(m, fH, b+120, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto L
	}
	bz = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		cU = bz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT
bj:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if q == 0 {
		aT = cP
		goto K
	}
	cW = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[61])))
	cX = Fn2127(m, q, fJ)
	a = m.M
	if cX < cW {
		c7 = cW
		goto ao
	}
	if cX != 0 {
		goto bk
	}
	cY = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[62])))
	cZ = Fn2127(m, q, fL)
	a = m.M
	if cZ < cY {
		c7 = cY
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	if cZ != 0 {
		goto n
	}
bl:
	fR = m.G11
	ad = fR
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6 + 1
bm:
	aG = ad
	aH = e
	goto S
ao:
	aB = c7
	aC = e
	aD = q
	aE = 1279
	goto h
bg:
	fF = m.Env.PyObject_GetAttr(m, aN, cN)
	a = m.M
	p = fF
	goto bh
n:
	fM = m.G12
	if U == fM {
		goto aq
	}
	fN = m.G11
	if U == fN {
		goto aq
	}
	fO = m.G5
	if U != fO {
		goto bn
	}
aq:
	fP = m.G12
	c5 = base.B2i32(U == fP)
bo:
	fQ = m.G12
	if c5 != 0 {
		ad = fQ
		goto an
	}
	goto bl
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
bn:
	c4 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bo
	}
	aT = 1279
	goto K
aW:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, dd, fV)
	a = m.M
	if fW == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn1813(m, bA)
	a = m.M
	if de == 0 {
		goto ah
	}
	v = de
	goto X
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	af = bB
	dj = b + 120
	dk = 2
	W = bC
	goto aY
as:
	if 1073741823 < bD {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	dw = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aZ = aW
	c = aX
	ah = aY
	goto B
a0:
	aV = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aV != 0 {
		goto bs
	}
	du = 0
	ed = du
	ee = n
	ef = k
	eg = l
	eh = du
	ei = E
	goto ai
a1:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	dt = 0
	aW = dt
	aX = n
	bD = ds
	aY = dt
	goto as
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	if dv == 0 {
		am = aV
		an = n
		ao = k
		ap = l
		aq = E
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = -1
	aX = aV
	bD = f2
	aY = dv
	goto as
k:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	k = g
	l = h
	t = aU
	goto y
a3:
	dB = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dB != 0 {
		dG = F
		d = dB
		goto a5
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = Fn1841(m, dC, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	dD = 0
	bO = c
	bP = dD
	bQ = g
	bR = h
	bS = dD
	bT = ag
	bU = E
	goto G
aa:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
	bH = bG
	goto ab
a4:
	if dx <= F {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+F<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dz {
		bH = bF
		goto ab
	}
	bG = bF
	dA = dz
	goto aa
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
af:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	H = d2
	X = d3
	goto l
a7:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o == 0 {
		am = c
		an = d
		ao = g
		ap = h
		aq = E
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	G = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto bu
	}
	d8 = 0
	goto aj
ad:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dT + 1
	aj = dS
	ak = bL
	goto ae
bv:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dR {
		aj = a1
		ak = bK
		goto ae
	}
	dS = a1
	bL = bK
	dT = dR
	goto ad
ac:
	if ai < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gc = m.G1
	gd = m.G24
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+94881, b)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = E
	goto b
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 2 {
		goto bv
	}
	ai = dN
	goto ac
bx:
	bJ = 0
	if ai < bJ {
		am = c
		an = d
		ao = g
		ap = h
		aq = bJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dO = m.G1
	if ai == 1 {
		goto by
	}
	dP = 24961
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO + dP
	gg = m.G24
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dO+48057, b+16)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = bJ
	goto b
by:
	dP = 95378
	goto bz
bu:
	al = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		d8 = 1
		goto aj
	}
	dY = 0
	gk = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gl = Fn2080(m, gk, 2)
	a = m.M
	if !(dY <= gl) {
		ar = u
		as = c
		at = dY
		au = G
		av = g
		aw = h
		ax = al
		ay = ag
		az = o
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		H = G
		X = al
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		H = G
		X = al
		goto l
	}
	d1 = o
	d2 = G
	d3 = al
	goto af
bc:
	ec = 95378
	goto bd
}
func Fn2513(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, e, cx, aH, cy, cz, cA, aI, aJ, N, ac, aK, aL, aM, aN, aO int32
	var aP, ad, cB, cC, cD, cE, ae, aQ, af, aR, cF, aS, ag, cG, aT, cH int32
	var aU, aV, aW, aX, ah, aY, aZ, ai, a0, cI, a1, cJ, O, aj, a2, cK int32
	var a3, a4, a5, a6, cL, a7, g, h, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, ak, do int32
	var dp, dq, dr, al, ds, dt, a8, du, dv, a9, dw, P, l, ba, dx, bb int32
	var bc, bd, be, B, bf, bg, Q, dy, bh, R, bi, bj, p, C, bk, bl int32
	var bm, bn, am, bo, dz, an, ao, v, bp, dA, dB, dC, bq, br, D, E int32
	var dD, dE, j, dF, bs, dG, bt, dH, dI, w, S, bu, dJ, dK, x, bv int32
	var bw, bx, dL, dM, dN, by, bz, y, bA, dO, dP, dQ, bB, bC, bD, F int32
	var G, bE, bF, bG, c, b, dR, dS, dT, dU, dV, H, I, dW, T, bH int32
	var dX, U, ap, J, aq, ar, as, dY, dZ, d0, d1, d2, bI, bJ, at, bK int32
	var d3, V, bL, k, au, q, bM, i, bN, bO, av, bP, bQ, bR, bS, bT int32
	var bU, d4, d5, bV, bW, bX, z, d, A, W, bY, bZ, b0, b1, b2, b3 int32
	var d6, r, X, b4, b5, d7, n, b6, d8, Y, aw, K, ax, ay, az, d9 int32
	var b7, b8, L, aA, ea, aB, b9, ca, cb, s, eb, ec, cc, aC, aD, ed int32
	var o, Z, aE, aa, cd, ce, aF, t, cf, cg, ch, ci, cj, ee, ef, ck int32
	var eg, cl, cm, f, eh, ei, cn, u, ej, co, cp, cq, cr, cs, ek, ab int32
	var el, ct, cu, em, en, cv, aG int32
	var eo, ep, eq, er, es int64
	_, _, _ = cF, d5, ej
	cw = m.G0
	e = cw - 240
	m.G0 = e
	cx = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
o:
	m.G0 = e + 240
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64]))) = N
	ac = 0
	if N != 0 {
		goto H
	}
	c = ac
	b = 1
a:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[63])))
	if dS == 0 {
		goto I
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[64])))
	if c^1|base.B2i32(dU == 0) != 0 {
		goto c
	}
	dV = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[65])))
	if I == 0 {
		goto f
	}
	dW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[66])))
	if T < 1 {
		goto p
	}
	bH = T + -1
	dX = *(*int32)(unsafe.Add(a, uint32(I+bH<<3)+4))
	if dX < b {
		goto f
	}
	if T == 1 {
		goto p
	}
	U = 0
	ap = bH
J:
	J = int32(uint32(ap-U)>>1) + U
	aq = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aq {
		ar = U
		as = J
		goto K
	}
	if b <= aq {
		at = J
		goto L
	}
	ar = J + 1
	as = ap
K:
	if ar < as {
		U = ar
		ap = as
		goto J
	}
	bI = J
	bJ = aq
M:
	at = bI + base.B2i32(bJ < b)
L:
	if T <= at {
		goto f
	}
	bK = I + at<<3
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if d3 != b {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		f = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bL + 1
	f = V
b:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[64])))
	cn = 0
	u = m.Env.PyFrame_New(m, H, f, ei, cn)
	a = m.M
	if u == cn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ej = m.Env.PyTraceBack_Here(m, u)
	a = m.M
N:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if u == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto c
	}
	cs = u
O:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
c:
	ek = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[63])))
	if ab == 0 {
		goto d
	}
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[63]))) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
d:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[63])))
	if en != 0 {
		goto P
	}
	cv = -1
Q:
	aG = cv
	goto o
F:
	cy = m.G1
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+91365)
	a = m.M
	aG = -1
	goto o
H:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
R:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[67]))) = aM
	if aM == 0 {
		c = ac
		b = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[68]))) = aO
	if aO == 0 {
		c = ac
		b = 1
		goto a
	}
	aP = 0
	ad = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[67])))
	cD = m.Env.PyObject_SetAttrString(m, cB, ad+76223, cC)
	a = m.M
	if !(aP <= cD) {
		c = aP
		b = 1
		goto a
	}
	cE = m.G7
	ae = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ae&-65536 == 51314688 {
		goto S
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(e+aQ))) = int32(uint32(ae) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ae)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 37636
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af + 49329
	aR = e + 32
	cF = m.Env.PyOS_snprintf(m, aR, int32(200), af+66380, e)
	a = m.M
	aS = 1
	ag = 0
	cG = m.Env.PyErr_WarnEx(m, ag, aR, aS)
	a = m.M
	if cG < ag {
		c = ag
		b = aS
		goto a
	}
S:
	aT = 0
	cH = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[69]))) = aU
	if aU == 0 {
		c = aT
		b = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+95378, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[70]))) = aX
	if aX == 0 {
		c = aV
		b = 1
		goto a
	}
	ah = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+95378, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[71]))) = aZ
	if aZ == ah {
		c = ah
		b = 1
		goto a
	}
	ai = 0
	a0 = 1
	cI = m.G1
	a1 = m.Env.PyUnicode_DecodeUTF8(m, cI+160720, a0, ai)
	a = m.M
	if a1 == ai {
		goto g
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[72]))) = a1
	O = 28
	aj = a0
T:
	a2 = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a2+160672+O+-24))))
	a3 = cK & 31
	a4 = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, a2+160720+aj, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	if a5 == a4 {
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a6 == 0 {
		goto g
	}
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL+833428+O))) = a6
	a7 = O + 4
	if a7 != 72 {
		O = a7
		aj = aj + a3
		goto T
	}
	g = 0
	h = 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[72])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[73])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[74])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[75])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[76])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[77])))
	c3 = m.Env.PyObject_Hash(m, c2)
	a = m.M
	if c3 == -1 {
		c = g
		b = h
		goto a
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[78])))
	c6 = m.Env.PyObject_Hash(m, c5)
	a = m.M
	if c6 == -1 {
		c = g
		b = h
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[79])))
	c9 = m.Env.PyObject_Hash(m, c8)
	a = m.M
	if c9 == -1 {
		c = g
		b = h
		goto a
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[80])))
	dc = m.Env.PyObject_Hash(m, db)
	a = m.M
	if dc == -1 {
		c = g
		b = h
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[81])))
	df = m.Env.PyObject_Hash(m, de)
	a = m.M
	if df == -1 {
		c = g
		b = h
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[82])))
	di = m.Env.PyObject_Hash(m, dh)
	a = m.M
	if di == -1 {
		c = g
		b = h
		goto a
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[83])))
	dl = m.Env.PyObject_Hash(m, dk)
	a = m.M
	if dl == -1 {
		c = g
		b = h
		goto a
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[84])))
	if dn == 0 {
		goto U
	}
	ak = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
	dr = m.Env.PyObject_SetAttr(m, do, dp, dq)
	a = m.M
	if dr < 0 {
		goto e
	}
U:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto e
	}
	ds = m.G1
	dt = m.Env.PyDict_GetItemString(m, al, ds+37636)
	a = m.M
	if dt != 0 {
		goto V
	}
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[63])))
	dv = m.Env.PyDict_SetItemString(m, al, a8+37636, du)
	a = m.M
	if dv < 0 {
		goto e
	}
V:
	a9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	l = m.Env.PyImport_GetModule(m, P)
	a = m.M
	if l != 0 {
		goto W
	}
	ba = 0
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto X
	}
	bb = ba
Y:
	p = ba
	C = bb
h:
	bk = 1
	if C == bk {
		ao = p
		goto r
	}
	if C != -1 {
		goto Z
	}
	c = 1
	b = bk
	goto a
e:
	bG = 1
	c = bG
	b = bG
	goto a
i:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if bE <= 1073741823 {
		goto aa
	}
	c = 1
	b = F
	goto a
g:
	c = ai
	b = 1
	goto a
s:
	bp = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[64])))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[82])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, v)
	a = m.M
	if 0 <= dC {
		goto ab
	}
	F = 1
	G = v
	goto i
r:
	if ao == 0 {
		goto e
	}
	v = ao
	goto s
Z:
	am = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if p != 0 {
		an = p
		goto t
	}
	if am == 0 {
		an = p
		goto t
	}
	bo = 0
	dz = m.Env.PyImport_ImportModuleLevelObject(m, P, dw, am, bo, bo)
	a = m.M
	an = dz
t:
	Fn2512(m, am)
	a = m.M
	ao = an
	goto r
u:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		c = 1
		b = bc
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = 1
	if bm != 0 {
		c = bn
		b = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
W:
	bc = 1
	bd = m.Env.PyUnicode_FindChar(m, P, int32(46), int32(0), int32(2147483647), bc)
	a = m.M
	switch bd + 2 {
	case 0:
		goto u
	case 1:
		v = l
		goto s
	default:
	}
	be = 0
	B = m.Env.PyUnicode_Substring(m, P, be, bd)
	a = m.M
	if B == be {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = m.Env.PyImport_GetModule(m, B)
	a = m.M
	if Q != 0 {
		R = 1
		goto ac
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		goto ad
	}
	bh = 0
ae:
	R = bh
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		p = Q
		C = R
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		p = Q
		C = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = Q
	C = R
	goto h
X:
	bb = -1
	goto Y
ad:
	bh = -1
	goto ae
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	D = 1
	E = 3
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[82])))
	j = Fn2514(m, dE)
	a = m.M
	if j == 0 {
		c = D
		b = E
		goto a
	}
	dF = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[80])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bt == 0 {
		goto af
	}
	dH = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, bs)
	a = m.M
	w = dH
ag:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ah
	}
	if 1073741823 < S {
		goto x
	}
	bu = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dK
	x = Fn2515(m, w, e+36)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if x == 0 {
		c = D
		b = E
		goto a
	}
	bx = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64])))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[81])))
	dN = m.Env.PyDict_SetItem(m, dL, dM, x)
	a = m.M
	if 0 <= dN {
		goto ai
	}
	F = 3
	G = x
	goto i
af:
	dI = m.Env.PyObject_GetAttr(m, j, bs)
	a = m.M
	w = dI
	goto ag
ah:
	if 1073741823 < S {
		c = D
		b = E
		goto a
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		c = D
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = D
	b = E
	goto a
ai:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[64])))
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[77])))
	dQ = m.Env.PyDict_SetItem(m, dO, dP, y)
	a = m.M
	if !(0 <= dQ) {
		F = 1
		G = y
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
aa:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		c = 1
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = 1
	b = F
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(H)+88))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = au
	if k == au {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bM + 1
ak:
	i = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if i == 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
A:
	bO = m.G1
	av = m.Env.PyCode_NewEmpty(m, bO+2602, bO+37631, b)
	a = m.M
	if av != 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		cs = i
		goto O
	}
	goto c
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bI = 0
	bJ = d2
	goto M
I:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY != 0 {
		goto d
	}
	dZ = m.G1
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+37631)
	a = m.M
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = k
	if W == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	d6 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[65])))
	if r != 0 {
		goto am
	}
	X = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if X == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[65]))) = X
	*(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[66]))) = 274877906945
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	f = d
	goto b
aj:
	bV = 0
	bW = m.G1
	bX = m.Env.PyCode_NewEmpty(m, bW+2602, bW+37631, b)
	a = m.M
	if bX == bV {
		goto c
	}
	z = bV
	d = bX
	A = au
	goto j
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if d4 == i {
		z = i
		d = av
		A = q
		goto j
	}
	d5 = m.Env.PyException_SetTraceback(m, k, i)
	a = m.M
	z = i
	d = av
	A = q
	goto j
am:
	d7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[66])))
	if n < 1 {
		goto D
	}
	b6 = n + -1
	d8 = *(*int32)(unsafe.Add(a, uint32(r+b6<<3)+4))
	if d8 < b {
		s = n
		goto n
	}
	if n == 1 {
		goto D
	}
	Y = 0
	aw = b6
an:
	K = int32(uint32(aw-Y)>>1) + Y
	ax = *(*int32)(unsafe.Add(a, uint32(r+K<<3)+4))
	if b < ax {
		ay = Y
		az = K
		goto ao
	}
	if b <= ax {
		L = K
		goto ap
	}
	ay = K + 1
	az = aw
ao:
	if ay < az {
		Y = ay
		aw = az
		goto an
	}
	b7 = K
	b8 = ax
aq:
	L = b7 + base.B2i32(b8 < b)
ap:
	if n <= L {
		s = L
		goto n
	}
	aA = r + L<<3
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if ea != b {
		s = L
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		f = d
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cb
	if cb != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = d
	goto b
n:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[85])))
	if n != ec {
		o = n
		Z = r
		goto as
	}
	cc = n + 64
	aC = m.Env.PyMem_Realloc(m, r, cc<<3)
	a = m.M
	if aC == 0 {
		f = d
		goto b
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85]))) = cc
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[65]))) = aC
	ed = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[66])))
	o = ed
	Z = aC
as:
	if o <= s {
		ck = o
		goto at
	}
	aE = (o - s) & 3
	if aE == 0 {
		aF = o
		goto au
	}
	aa = o<<3 + Z + -8
	cd = aE
av:
	eo = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = eo
	ce = cd + -1
	if ce != 0 {
		aa = aa + -8
		cd = ce
		goto av
	}
	aF = o - aE
au:
	if 4294967292 < uint32(s-o) {
		goto aw
	}
	t = aF<<3 + Z + -32
	cf = aF
ax:
	cg = t + 24
	ep = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ep
	ch = t + 16
	eq = *(*int64)(unsafe.Add(a, uint32(ch)))
	ci = t + 8
	er = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = er
	*(*int64)(unsafe.Add(a, uint32(cg))) = eq
	es = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = es
	cj = cf + -4
	if s < cj {
		t = t + -32
		cf = cj
		goto ax
	}
aw:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[66])))
	ck = ef
at:
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[66]))) = ck + 1
	cl = Z + s<<3
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = b
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	f = d
	goto b
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b7 = 0
	b8 = d9
	goto aq
P:
	cv = 0
	goto Q
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cc, b, cd, c, s, t, at, u, au, ce, cf, cg, v, av, ch int32
	var w, aw, ci, cj, ax, ck, cl, cm, x, ay, cn, y, az, co, z, aA int32
	var cp, A, aB, cq, B, aC, cr, C, aD, cs, ct, aE, cu, cv, cw, cx int32
	var aF, cy, cz, cA, cB, aG, cC, cD, cE, cF, aH, cG, cH, cI, cJ, aI int32
	var cK, cL, cM, cN, aJ, cO, cP, cQ, cR, aK, cS, cT, cU, cV, aL, cW int32
	var cX, cY, D, aM, cZ, E, aN, c0, F, aO, c1, G, aP, c2, H, aQ int32
	var c3, I, aR, c4, J, aS, c5, K, aT, c6, L, aU, c7, N, aV, c8 int32
	var O, aW, c9, da, aX, db, dc, dd, P, aY, de, df, aZ, dg, dh, a0 int32
	var h, a1, Q, di, i, dj, dk, dl, j, a2, a3, R, a4, dm, a5, S int32
	var a6, dn, T, a7, do, dp, a8, dq, dr, ds, U, a9, dt, V, ba, du int32
	var W, bb, dv, X, bc, dw, Y, bd, dx, Z, be, dy, dz, bf, dA, dB int32
	var dC, dD, bg, dE, dF, dG, dH, bh, dI, dJ, dK, dL, bi, dM, dN, dO int32
	var dP, bj, dQ, dR, dS, dT, bk, dU, dV, dW, dX, bl, dY, dZ, d0, d1 int32
	var bm, d2, d3, d4, aa, bn, d5, ab, bo, d6, ac, bp, d7, ad, bq, d8 int32
	var ae, br, d9, af, bs, ea, ag, bt, eb, ah, bu, ec, ai, bv, ed, aj int32
	var bw, ee, ak, bx, ef, eg, by, eh, ei, ej, al, bz, ek, el, bA, em int32
	var en, bB, k, bC, l, e, eo, ep, eq, g, er, bD, bE, bF, es, et int32
	var eu, am, n, bG, bH, bI, bJ, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, bK, bL, bM, o, an, e1, e2, e3, bN int32
	var bO, e4, e5, d, bP, bQ, ao, bR, ap, e6, f, bS, e7, e8, p, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aq, b4, b5, b6, b7, ar int32
	var as, q, b8, b9, ca, cb int32
	_, _, _ = dl, er, eu
	r = 0
	cc = m.G0
	b = cc - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(132))
	cd = m.G1
	base.MemoryCopy(m, b+64, cd+681248, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bD = g + 7248
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 1 {
		goto u
	}
	bE = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if l2 < 1 {
		goto w
	}
	bF = g + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, g+94797, b)
	a = m.M
c:
	am = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+am)))
	if n == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bI = am + 4
	if bI != 132 {
		am = bI
		goto y
	}
	bJ = m.G1
	Fn3123(m, bJ+69606, 236, bJ+1898)
	a = m.M
	cb = 0
z:
	m.G0 = b + 352
	return cb
e:
	as = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+as)))
	if q == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ca = as + 4
	if ca != 132 {
		as = ca
		goto A
	}
	cb = ar
	goto z
a:
	b7 = m.G1
	Fn3123(m, b7+69606, 285, b7+1898)
	a = m.M
	ar = 0
	goto e
B:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bL = b + 68
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[86])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[87])))
	if an != e1 {
		goto D
	}
	bN = 24
E:
	bO = *(*int32)(unsafe.Add(a, uint32(o+bN)))
	if bO == 0 {
		goto j
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bL, -2147483646, 0)
	a = m.M
	d = e4
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = ao
		goto G
	}
	bR = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	ap = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	if f == 0 {
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
I:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[89])))
	p = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		ar = b1
		goto e
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	ar = b3
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	eo = m.G1
	ep = m.G6
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+45664)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a3 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ce = m.G1
	cf = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, s, ce+74495)
	a = m.M
	if cf < 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ci != 0 {
		goto O
	}
	cj = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ax {
		goto P
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax + 1
P:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cl
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cm != 0 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto ac
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto ad
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
ad:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cw != 0 {
		goto ae
	}
	cx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aF {
		goto af
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aF + 1
af:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cA != 0 {
		goto ag
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto ah
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
ah:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cD
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ai
	}
	cF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto aj
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
aj:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto ak
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto al
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
al:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto am
	}
	cN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aJ {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ + 1
an:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cQ != 0 {
		goto ao
	}
	cR = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aK {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aK + 1
ap:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cT
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cU != 0 {
		goto aq
	}
	cV = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aL {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL + 1
ar:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cX
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto as
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
as:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cZ != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c0 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c1 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c2 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c3 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c4 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c5 != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c6 != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if c7 != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c9 != 0 {
		goto aO
	}
	da = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aX {
		goto aP
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aX + 1
aP:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dc
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dd != 0 {
		goto aQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = P
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if de != 0 {
		goto aS
	}
	df = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aT
	}
	dg = m.G12
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aT:
	dh = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dh
aS:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a0 != 0 {
		Q = a0
		goto aU
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	Q = h
aU:
	if l2 != 0 {
		l = Q
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if di != 0 {
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, i+94797, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		a5 = a3
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a4 + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a5 = dm
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R
	if a5 != 0 {
		goto aZ
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
aZ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dn != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
a1:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto a3
	}
	dp = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a8 {
		goto a4
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a8 + 1
a4:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
a3:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto a5
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dt != 0 {
		goto a7
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = V
a7:
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if du != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = W
a9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dv != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dw != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Y
bd:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dx != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dy != 0 {
		goto bh
	}
	dz = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bf {
		goto bi
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf + 1
bi:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
bh:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dC != 0 {
		goto bj
	}
	dD = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bg {
		goto bk
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg + 1
bk:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dF
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bh {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bh + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bi {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bi + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bj {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bj + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bk {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bk + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bl {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bm {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d4 != 0 {
		goto bx
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aa
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d5 != 0 {
		goto bz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bo {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ab
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d6 != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ac
bB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if d7 != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d8 != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ae
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d9 != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ea != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if eb != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ah
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ec != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai
bN:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ed != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aj
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ee != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ak
bR:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ef != 0 {
		goto bT
	}
	eg = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < by {
		goto bU
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = by + 1
bU:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ei
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej != 0 {
		goto bV
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = al
bV:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ek != 0 {
		goto bX
	}
	el = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bA {
		goto bY
	}
	em = m.G12
	*(*int32)(unsafe.Add(a, uint32(em))) = bA + 1
bY:
	en = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
bX:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bB != 0 {
		l = bB
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a3 = j
	goto p
s:
	bD = g + 7675
	goto t
u:
	bE = 1
	goto v
w:
	bF = g + 95378
	goto x
j:
	e5 = m.Env.PyObject_VectorcallDict(m, o, bL, int32(-2147483646), int32(0))
	a = m.M
	d = e5
	goto F
D:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if e2&8 == 0 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = e3
	goto E
H:
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		b5 = aq
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4
b1:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cc, b, cd, c, s, t, at, u, au, ce, cf, cg, v, av, ch int32
	var w, aw, ci, cj, ax, ck, cl, cm, x, ay, cn, y, az, co, z, aA int32
	var cp, A, aB, cq, B, aC, cr, C, aD, cs, ct, aE, cu, cv, cw, cx int32
	var aF, cy, cz, cA, cB, aG, cC, cD, cE, cF, aH, cG, cH, cI, cJ, aI int32
	var cK, cL, cM, cN, aJ, cO, cP, cQ, cR, aK, cS, cT, cU, cV, aL, cW int32
	var cX, cY, D, aM, cZ, E, aN, c0, F, aO, c1, G, aP, c2, H, aQ int32
	var c3, I, aR, c4, J, aS, c5, K, aT, c6, L, aU, c7, N, aV, c8 int32
	var O, aW, c9, da, aX, db, dc, dd, P, aY, de, df, aZ, dg, dh, a0 int32
	var h, a1, Q, di, i, dj, dk, dl, j, a2, a3, R, a4, dm, a5, S int32
	var a6, dn, T, a7, do, dp, a8, dq, dr, ds, U, a9, dt, V, ba, du int32
	var W, bb, dv, X, bc, dw, Y, bd, dx, Z, be, dy, dz, bf, dA, dB int32
	var dC, dD, bg, dE, dF, dG, dH, bh, dI, dJ, dK, dL, bi, dM, dN, dO int32
	var dP, bj, dQ, dR, dS, dT, bk, dU, dV, dW, dX, bl, dY, dZ, d0, d1 int32
	var bm, d2, d3, d4, aa, bn, d5, ab, bo, d6, ac, bp, d7, ad, bq, d8 int32
	var ae, br, d9, af, bs, ea, ag, bt, eb, ah, bu, ec, ai, bv, ed, aj int32
	var bw, ee, ak, bx, ef, eg, by, eh, ei, ej, al, bz, ek, el, bA, em int32
	var en, bB, k, bC, l, e, eo, ep, eq, g, er, bD, bE, bF, es, et int32
	var eu, am, n, bG, bH, bI, bJ, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, bK, bL, bM, o, an, e1, e2, e3, bN int32
	var bO, e4, e5, d, bP, bQ, ao, bR, ap, e6, f, bS, e7, e8, p, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aq, b4, b5, b6, b7, ar int32
	var as, q, b8, b9, ca, cb int32
	_, _, _ = dl, er, eu
	r = 0
	cc = m.G0
	b = cc - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(132))
	cd = m.G1
	base.MemoryCopy(m, b+64, cd+681248, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bD = g + 7248
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 1 {
		goto u
	}
	bE = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if l2 < 1 {
		goto w
	}
	bF = g + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, g+94797, b)
	a = m.M
c:
	am = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+am)))
	if n == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bI = am + 4
	if bI != 132 {
		am = bI
		goto y
	}
	bJ = m.G1
	Fn3123(m, bJ+73855, 414, bJ+1898)
	a = m.M
	cb = 0
z:
	m.G0 = b + 352
	return cb
e:
	as = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+as)))
	if q == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ca = as + 4
	if ca != 132 {
		as = ca
		goto A
	}
	cb = ar
	goto z
a:
	b7 = m.G1
	Fn3123(m, b7+73855, 463, b7+1898)
	a = m.M
	ar = 0
	goto e
B:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bL = b + 68
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[86])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[87])))
	if an != e1 {
		goto D
	}
	bN = 24
E:
	bO = *(*int32)(unsafe.Add(a, uint32(o+bN)))
	if bO == 0 {
		goto j
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bL, -2147483646, 0)
	a = m.M
	d = e4
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = ao
		goto G
	}
	bR = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	ap = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	if f == 0 {
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
I:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[89])))
	p = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		ar = b1
		goto e
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	ar = b3
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	eo = m.G1
	ep = m.G6
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+45664)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a3 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ce = m.G1
	cf = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, s, ce+74495)
	a = m.M
	if cf < 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ci != 0 {
		goto O
	}
	cj = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ax {
		goto P
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax + 1
P:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cl
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cm != 0 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto ac
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto ad
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
ad:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cw != 0 {
		goto ae
	}
	cx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aF {
		goto af
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aF + 1
af:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cA != 0 {
		goto ag
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto ah
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
ah:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cD
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ai
	}
	cF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto aj
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
aj:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto ak
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto al
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
al:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto am
	}
	cN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aJ {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ + 1
an:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cQ != 0 {
		goto ao
	}
	cR = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aK {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aK + 1
ap:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cT
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cU != 0 {
		goto aq
	}
	cV = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aL {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL + 1
ar:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cX
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto as
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
as:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cZ != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c0 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c1 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c2 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c3 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c4 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c5 != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c6 != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if c7 != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c9 != 0 {
		goto aO
	}
	da = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aX {
		goto aP
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aX + 1
aP:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dc
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dd != 0 {
		goto aQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = P
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if de != 0 {
		goto aS
	}
	df = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aT
	}
	dg = m.G12
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aT:
	dh = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dh
aS:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a0 != 0 {
		Q = a0
		goto aU
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	Q = h
aU:
	if l2 != 0 {
		l = Q
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if di != 0 {
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, i+94797, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		a5 = a3
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a4 + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a5 = dm
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R
	if a5 != 0 {
		goto aZ
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
aZ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dn != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
a1:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto a3
	}
	dp = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a8 {
		goto a4
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a8 + 1
a4:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
a3:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto a5
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dt != 0 {
		goto a7
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = V
a7:
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if du != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = W
a9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dv != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dw != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Y
bd:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dx != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dy != 0 {
		goto bh
	}
	dz = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bf {
		goto bi
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf + 1
bi:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
bh:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dC != 0 {
		goto bj
	}
	dD = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bg {
		goto bk
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg + 1
bk:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dF
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bh {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bh + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bi {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bi + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bj {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bj + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bk {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bk + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bl {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bm {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d4 != 0 {
		goto bx
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aa
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d5 != 0 {
		goto bz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bo {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ab
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d6 != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ac
bB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if d7 != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d8 != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ae
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d9 != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ea != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if eb != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ah
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ec != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai
bN:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ed != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aj
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ee != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ak
bR:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ef != 0 {
		goto bT
	}
	eg = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < by {
		goto bU
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = by + 1
bU:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ei
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej != 0 {
		goto bV
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = al
bV:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ek != 0 {
		goto bX
	}
	el = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bA {
		goto bY
	}
	em = m.G12
	*(*int32)(unsafe.Add(a, uint32(em))) = bA + 1
bY:
	en = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
bX:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bB != 0 {
		l = bB
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a3 = j
	goto p
s:
	bD = g + 7675
	goto t
u:
	bE = 1
	goto v
w:
	bF = g + 95378
	goto x
j:
	e5 = m.Env.PyObject_VectorcallDict(m, o, bL, int32(-2147483646), int32(0))
	a = m.M
	d = e5
	goto F
D:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if e2&8 == 0 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = e3
	goto E
H:
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		b5 = aq
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4
b1:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, eb, b, e, br, bs, f, bt, bu, bv, aU, aV, bw, bx, ec, ed int32
	var ee, at, by, d, bz, bA, bB, ef, bC, eg, bD, eh, au, ei, ej, ek int32
	var av, bE, bF, el, c, aW, em, en, eo, ep, bG, bH, bI, aw, eq, aX int32
	var A, er, bJ, aY, bK, aZ, bL, es, K, p, q, bM, et, bN, eu, bO int32
	var ev, ew, n, L, bP, bQ, ex, ey, N, bR, bS, bT, bU, a0, bV, a1 int32
	var ez, eA, eB, bW, bX, bY, bZ, eC, ae, a2, b0, b1, O, eD, eE, a3 int32
	var P, af, b2, b3, b4, b5, b6, a4, b7, b8, b9, ag, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, a5, cj, ah, ck, ai, cl, cm, cn, ax, co, cp int32
	var x, r, ay, cq, cr, y, cs, eF, B, z, eG, ct, eH, eI, eJ, eK int32
	var eL, a6, cu, cv, a7, eM, cw, a8, cx, eN, eO, a9, eP, cy, eQ, cz int32
	var eR, eS, az, h, s, eT, cA, eU, cB, eV, eW, g, aA, eX, eY, eZ int32
	var e0, e1, e2, e3, aj, cC, cD, ba, e4, bb, cE, cF, t, bc, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, cG, cH, ff, cI, fg, cJ, fh, fi int32
	var bd, cK, be, fj, fk, cL, bf, cM, C, cN, bg, cO, cP, D, E, ak int32
	var Q, fl, cQ, fm, fn, cR, fo, fp, fq, fr, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, F, G, R, c0, bh, fs, c1, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, aB, l, bi, bj, al, aC, fE, c2, c3, c4, c5, aD int32
	var fF, c6, c7, fG, bk, c8, bl, fH, o, aE, bm, aF, H, aG, c9, da int32
	var fI, aH, db, aI, aJ, aK, fJ, dc, fK, dd, fL, de, fM, bn, bo, bp int32
	var bq, df, fN, dg, dh, fO, di, u, dj, fP, fQ, dk, dl, fR, fS, am int32
	var dm, dn, do, dp, dq, fT, fU, an, dr, ds, S, dt, du, aL, i, j int32
	var k, dv, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, ao, ap, aq, ar int32
	var T, U, V, W, X, Y, aN, dF, dG, Z, aa, ab, ac, v, w, aO int32
	var dH, dI, aP, dJ, dK, dL, dM, dN, dO, dP, aQ, aR, as, aS, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, aT, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, I, J int32
	_, _, _ = ek, fe, fG
	ad = 0
	eb = m.G0
	b = eb - 80
	m.G0 = b
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == ad {
		I = b
		J = ad
		goto c
	}
	br = 1
	if br < l2 {
		goto aj
	}
	bs = br
ak:
	f = m.Env.PyTuple_FromArray(m, l1+4, bs+-1)
	a = m.M
	if f != 0 {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		I = b
		J = ad
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu == 0 {
		d4 = b
		d5 = ad
		goto D
	}
	I = b
	J = ad
c:
	m.G0 = I + 80
	return J
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ea = m.G1
	Fn5134(m, ea+81909, 380, ea+2003)
	a = m.M
	I = b
	J = 0
	goto c
D:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = d4
	J = d5
	goto c
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if l3 == bv {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU <= -1 {
		goto d
	}
	if aU == 0 {
		goto G
	}
	if l2 == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	bx = 0
	ec = m.G1
	ed = Fn5294(m, l3, l1+l2<<2, b+48, e, b+36, bx, aU, ec+82336, 1)
	a = m.M
	if ed < bx {
		goto an
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = ee
ao:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bA + 1
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
aq:
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[90])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto ar
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	c = eh
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if c != 0 {
		goto at
	}
	aW = 0
	Z = e
	aa = aW
	ab = 381
	ac = f
	v = aW
	w = aW
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if w == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dO
	if dO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	dP = m.G1
	Fn5134(m, dP+81909, ab, dP+2003)
	a = m.M
	aQ = Z
	aR = 0
	as = aa
	aS = ac
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if c == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aT == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d2 {
		I = b
		J = aR
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	if d3 != 0 {
		I = b
		J = aR
		goto c
	}
	d4 = b
	d5 = aR
	goto D
aj:
	bs = l2
	goto ak
ar:
	el = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	c = el
	goto as
an:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 95378
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, au+94797, b)
	a = m.M
	goto d
G:
	if l2 < 1 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	d = at
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	em = m.G12
	if c == em {
		goto L
	}
	en = m.G11
	if c == en {
		goto L
	}
	eo = m.G5
	if c != eo {
		goto aw
	}
L:
	ep = m.G12
	bI = base.B2i32(c == ep)
ax:
	if bI == 0 {
		goto ay
	}
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	aX = eq
az:
	A = *(*int32)(unsafe.Add(a, uint32(aX)))
	if A == 0 {
		goto aA
	}
	er = m.G5
	if A != er {
		goto aB
	}
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bJ != 0 {
		aX = bJ
		goto az
	}
	aY = 0
	K = aY
	p = aY
	q = aY
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bM + 1
aD:
	et = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[91])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bO == 0 {
		goto aE
	}
	ev = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	n = ev
aF:
	if n == 0 {
		goto M
	}
	L = m.Env.PyNumber_Add(m, n, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	N = m.Env.PyObject_VectorcallMethod(m, ey, b+48, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if N != 0 {
		goto aG
	}
	ah = 384
h:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	x = N
	r = ah
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cs = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	eF = m.G29
	if cs != 0 {
		goto aH
	}
	i = r
	j = y
	k = 0
a:
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = K
	if aM == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto x
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ao = x
	ap = i
	aq = j
	ar = k
j:
	T = e
	U = ao
	V = ap
	W = f
	X = aq
	Y = ar
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN == 0 {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = T
	aa = U
	ab = V
	ac = W
	v = X
	w = Y
	goto e
R:
	dE = 0
	ao = dE
	ap = dC
	aq = dE
	ar = dD
	goto j
aw:
	bG = 0
	bH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bG <= bH {
		bI = bH
		goto ax
	}
	dC = 382
	dD = bG
	goto R
k:
	c0 = m.G1
	Fn5134(m, c0+81909, r, c0+2003)
	a = m.M
	Fn5345(m, aw, b+76, b+68, b+72)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G20
	if bh != fs {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		l = c
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
	l = c
S:
	bi = 389
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == -1 {
		i = bi
		j = y
		k = l
		goto a
	}
	al = b + 63
	aC = bj
aJ:
	fE = m.G1
	c2 = 100
	c3 = base.I32_div_s(aC, c2)
	c4 = aC - c3*c2
	c5 = c4 >> 31
	aD = c4 ^ c5 - c5
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE+266576+aD<<1))))
	*(*uint16)(unsafe.Add(a, uint32(al+-3))) = uint16(fF)
	c6 = al + -2
	if 198 < uint32(aC+99) {
		al = c6
		aC = c3
		goto aJ
	}
	c7 = al + -3
	fG = base.B2i32(uint32(aD) < 10)
	if uint32(aD) < 10 {
		goto aK
	}
	bk = c7
aL:
	c8 = b + 62 - bk
	if -1 < bj {
		o = c8
		aE = bk
		goto aM
	}
	if uint32(aD) < 10 {
		goto aN
	}
	bl = al + -4
aO:
	fH = 45
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fH)
	o = c8 + 1
	aE = bl
aM:
	if o == 1 {
		goto aP
	}
	bm = 0
	if bm < o {
		goto aQ
	}
	aF = bm
aR:
	H = m.Env.PyUnicode_New(m, aF, int32(127))
	a = m.M
	if H == 0 {
		i = bi
		j = bm
		k = l
		goto a
	}
	aG = aF - o
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c9&32 == 0 {
		goto aS
	}
	if c9&64 != 0 {
		goto aT
	}
	da = 28
aU:
	aH = H + da
aV:
	if aG < 1 {
		goto T
	}
	if aG == 0 {
		goto T
	}
	base.MemoryFill(m, aH, int32(32), aG)
T:
	if o < 1 {
		u = H
		goto y
	}
	db = o & 3
	if uint32(o) < 4 {
		bo = 0
		goto aW
	}
	aI = 0
aX:
	aJ = aH + aG + aI
	aK = aE + aI
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fJ)
	dc = 1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aK+dc))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dc))) = uint8(fK)
	dd = 2
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+dd))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dd))) = uint8(fL)
	de = 3
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aK+de))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+de))) = uint8(fM)
	bn = aI + 4
	if o&2147483644 != bn {
		aI = bn
		goto aX
	}
	if db == 0 {
		u = H
		goto y
	}
	bo = bn
aW:
	bp = aH + (bo + aF - o)
	bq = aE + bo
	df = db
aY:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fN)
	dg = 1
	dh = df + -1
	if dh != 0 {
		bp = bp + dg
		bq = bq + dg
		df = dh
		goto aY
	}
	u = H
y:
	dj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	dk = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	dl = 387
	fR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = Fn5348(m, b+48, 4, fR+fS+72, dk<<25>>31+int32(uint32(dk)>>2)&7)
	a = m.M
	if am != 0 {
		goto aZ
	}
	i = dl
	j = u
	k = l
	goto a
f:
	eT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[95])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cB == 0 {
		goto a0
	}
	eV = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	g = eV
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = 0
	if g == aA {
		R = aA
		goto g
	}
	eX = m.G5
	if g != eX {
		goto a2
	}
	eY = m.G1
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+55662)
	a = m.M
	R = aA
g:
	T = e
	U = h
	V = 392
	W = s
	X = 0
	Y = R
	goto Q
ay:
	eP = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[91])))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cz == 0 {
		goto a3
	}
	eR = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	az = eR
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	if az != 0 {
		goto a5
	}
	dC = 391
	dD = 0
	goto R
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bK + 1
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bL + 1
a7:
	es = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	K = A
	p = aZ
	q = es
	goto aC
aE:
	ew = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	n = ew
	goto aF
M:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	ax = 384
	if n == cn {
		x = ai
		r = ax
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		x = ai
		r = ax
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		x = ai
		r = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = ai
	r = ax
	goto i
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		a1 = a0
		goto a8
	}
	bV = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	a1 = bV
a8:
	ez = m.G5
	if c != ez {
		goto a9
	}
	P = 0
	af = a1
z:
	if 1073741823 < af {
		goto V
	}
	b2 = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = b3 + P
	b5 = 0
	if b5 < b4 {
		goto ba
	}
	b6 = b5
bb:
	if P < 0 {
		goto bc
	}
	a4 = P
bd:
	b7 = b3 - a4
	b8 = 0
	if b8 < b7 {
		goto be
	}
	b9 = b8
bf:
	ag = m.Env.PyTuple_FromArray(m, f+a4<<2+16, b9)
	a = m.M
	if ag != 0 {
		goto bg
	}
	ah = 385
	goto h
bh:
	a5 = 385
	if 1073741823 < a3 {
		ah = a5
		goto h
	}
	cj = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		ah = a5
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = a5
	goto h
a9:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&1 == 0 {
		goto bi
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = int32(uint32(bW) >> 3)
	switch bX {
	case 0:
		P = bX
		af = a1
		goto z
	case 1:
		goto bj
	default:
	}
	eC = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	O = eC
l:
	if O != -1 {
		eD = *(*int32)(unsafe.Add(a, uint32(c)))
		P = O
		af = eD
		goto z
	}
bk:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if eE != 0 {
		goto bh
	}
	P = -1
	af = a3
	goto z
bi:
	ae = m.Env.PyNumber_Index(m, c)
	a = m.M
	if ae == 0 {
		goto bk
	}
	a2 = Fn5330(m, ae)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b0 {
		O = a2
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1
	if b1 != 0 {
		O = a2
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = a2
	goto l
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bW&2 != 0 {
		goto bl
	}
	bZ = bY
bm:
	O = bZ
	goto l
bl:
	bZ = 0 - bY
	goto bm
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	if p == cc {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	if q == 0 {
		h = N
		s = ag
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		h = N
		s = ag
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		h = N
		s = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = N
	s = ag
	goto f
ba:
	b6 = b4
	goto bb
bc:
	a4 = b6
	goto bd
be:
	b9 = b7
	goto bf
aH:
	B = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	z = *(*int32)(unsafe.Add(a, uint32(eF)))
	if B == z {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if ct&67108864 == 0 {
		goto bn
	}
	eH = Fn5141(m, B, z)
	a = m.M
	a9 = eH
X:
	if a9 != 0 {
		goto k
	}
	i = r
	j = y
	k = 0
	goto a
bn:
	eI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+84))
	if -1 < eJ {
		goto m
	}
	if -1 < ct {
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if eK&1073741824 == 0 {
		goto m
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if eL&64 == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a6 == 0 {
		goto bo
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cu {
		goto bp
	}
	i = r
	j = y
	k = 0
	goto a
m:
	eO = m.Env.PyErr_GivenExceptionMatches(m, B, z)
	a = m.M
	a9 = eO
	goto X
bo:
	a8 = B
bq:
	if a8 == 0 {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cx == z {
		goto k
	}
	a8 = cx
	goto bq
bp:
	cv = cu
	a7 = a6 + 16
bs:
	eM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eM == z {
		goto k
	}
	cw = cv + -1
	if cw != 0 {
		cv = cw
		a7 = a7 + 4
		goto bs
	}
	i = r
	j = y
	k = 0
	goto a
br:
	eN = m.G18
	a9 = base.B2i32(z == eN)
	goto X
a3:
	eS = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	az = eS
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	h = az
	s = f
	goto f
a0:
	eW = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	g = eW
	goto a1
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G9
	if e1 != e2 {
		goto bt
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e3 != 1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	t = g
n:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	e5 = m.Env.PyDict_Update(m, t, e)
	a = m.M
	if -1 < e5 {
		goto bv
	}
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_ExceptionMatches(m, e7)
	a = m.M
	if e8 == 0 {
		R = bc
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fa
	fb = m.G1
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+50431, b+32)
	a = m.M
	R = bc
	goto g
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	e4 = m.G9
	bb = Fn5122(m, e4, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	if bb == ba {
		R = ba
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	t = bb
	goto n
bu:
	aj = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if aj == 0 {
		R = aA
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(cC <= 1073741823) {
		t = aj
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		t = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = aj
	goto n
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ff = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[96])))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cJ == 0 {
		goto bw
	}
	fh = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	bd = fh
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	cK = 393
	be = 0
	if bd == be {
		F = cK
		G = be
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fk = m.G31
	if fj != fk {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cM = h
bA:
	C = m.Env.PyNumber_Add(m, cM, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bB
	}
	cN = 0
	Z = t
	aa = h
	ab = 393
	ac = s
	v = cN
	w = cN
	goto e
bw:
	fi = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	bd = fi
	goto bx
b:
	T = t
	U = h
	V = F
	W = s
	X = 0
	Y = G
	goto Q
by:
	bf = m.Env.PySequence_Tuple(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf == 0 {
		F = cK
		G = be
		goto b
	}
	cM = bf
	goto bA
bB:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aa:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	E = m.Env.PyDict_Copy(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ak = 393
	if E == D {
		F = ak
		G = D
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fl)+64))
	if cQ == 0 {
		goto bC
	}
	fm = m.G1
	fn = m.Env.Py_EnterRecursiveCall(m, fm+12646)
	a = m.M
	if fn != 0 {
		F = ak
		G = D
		goto b
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, Q, C, E)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		cT = cR
		goto ab
	}
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo != 0 {
		F = ak
		G = D
		goto b
	}
	fp = m.G1
	fq = m.G14
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetString(m, fr, fp+45831)
	a = m.M
	F = ak
	G = D
	goto b
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aQ = t
	aR = cT
	as = h
	aS = s
	goto au
bC:
	cS = m.Env.PyObject_Call(m, Q, C, E)
	a = m.M
	if cS == 0 {
		F = ak
		G = D
		goto b
	}
	cT = cS
	goto ab
aI:
	ft = m.G34
	if bh != ft {
		goto bD
	}
	fu = m.G34
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = fw
af:
	if aB != 0 {
		l = aB
		goto S
	}
	i = 389
	j = y
	k = 0
	goto a
bD:
	fx = m.G33
	if bh == fx {
		fy = m.G33
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aB = fA
		goto af
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[97])))
	fD = m.Env.PyObject_Format(m, c, fC)
	a = m.M
	aB = fD
	goto af
aK:
	bk = c6
	goto aL
aN:
	bl = c7
	goto aO
aP:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	di = m.Env.PyUnicode_FromOrdinal(m, fO)
	a = m.M
	if di == 0 {
		i = bi
		j = y
		k = l
		goto a
	}
	u = di
	goto y
aQ:
	aF = o
	goto aR
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	aH = fI
	goto aV
aT:
	da = 20
	goto aU
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	fT = m.G10
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	an = Fn5122(m, fU, b+44, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if an == 0 {
		aL = dq
		goto C
	}
	S = 0
	Fn5167(m, an, S, S, S)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		aL = S
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		aL = S
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aL = S
C:
	i = dl
	j = 0
	k = aL
	goto a
}
func Fn7451(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, g, dO, ba, dP, dQ, dR, bb, bc, al, aC, bd, be, bf, bg, bh int32
	var bi, aD, dS, dT, dU, dV, aE, bj, aF, bk, dW, bl, aG, dX, bm, dY int32
	var bn, bo, bp, bq, br, bs, bt, aH, s, U, bu, bv, aI, dZ, d0, Q int32
	var am, G, d1, d2, bw, bx, d3, by, bz, aJ, V, d4, d5, aK, an, aL int32
	var aM, ao, ap, aN, aq, aO, aP, d6, d7, bA, bB, ar, d8, as, bC, bD int32
	var d9, bE, bF, ea, at, bG, eb, bH, ec, bI, ed, bJ, bK, bL, aQ, bM int32
	var ee, ef, eg, bN, bO, eh, bP, ei, bQ, W, bR, bS, bT, bU, ej, ek int32
	var bV, el, em, en, eo, aR, ep, eq, er, es, aS, et, eu, bW, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, R, bX, bY, eE, eF, eG, bZ, b0, b1 int32
	var eH, eI, S, aT, b2, eJ, eK, eL, b3, b4, eM, eN, C, eO, b5, eP int32
	var b6, eQ, eR, H, b7, b8, i, aU, b9, ca, cb, au, h, cc, cd, ce int32
	var cf, r, cg, aV, ch, eS, eT, e, ci, eU, eV, cj, ck, cl, u, cm int32
	var av, X, eW, eX, eY, eZ, B, e0, e1, e2, e3, e4, cn, e5, e6, co int32
	var cp, cq, cr, aw, Y, e7, e8, e9, fa, D, fb, fc, fd, fe, cs, ff int32
	var fg, ct, cu, cv, fh, fi, E, fj, cw, cx, cy, fk, fl, fm, cz, cA int32
	var cB, cC, cD, cE, cF, cG, fn, fo, F, fp, cH, fq, cI, fr, fs, I int32
	var cJ, cK, cL, cM, cN, j, cO, cP, cQ, cR, f, cS, cT, k, J, cU int32
	var cV, ft, d, fu, fv, cW, cX, v, cY, fw, fx, fy, cZ, fz, fA, fB int32
	var fC, fD, fE, c0, fF, fG, c1, c2, c3, c4, Z, fH, fI, fJ, fK, K int32
	var fL, L, c5, c6, fM, fN, fO, c7, fP, fQ, c8, c9, da, db, fR, fS int32
	var N, fT, dc, dd, fU, fV, fW, de, df, dg, dh, di, dj, dk, dl, T int32
	var dm, dn, fX, fY, fZ, do, dp, aW, aX, aY, dq, aZ, a0, a1, a2, a3 int32
	var w, x, t, y, z, A, dr, ds, l, n, o, p, q, dt, du, aa int32
	var ab, ac, ad, ae, af, ag, ah, dv, dw, ai, aj, ak, ax, ay, az, dx int32
	var dy, O, P, aA, dz, dA, dB, a4, a5, dC, dD, f0, f1, f2, a6, a7 int32
	var dE, dF, dG, dH, b, c, f3, dI, f4, f5, a8, dJ, aB, f6, dK, dL int32
	var f7, f8, f9, ga, gb, gc, dM, a9 int32
	_, _, _, _, _, _, _ = dW, e0, e1, fb, fj, fL, fT
	dN = m.G0
	g = dN - 256
	m.G0 = g
	dO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[98])))
	if ba == 0 {
		goto S
	}
	if ba != l0 {
		goto T
	}
	a9 = 0
j:
	m.G0 = g + 256
	return a9
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
U:
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99]))) = al
	aC = 0
	if al != 0 {
		goto V
	}
	b = 1
	c = aC
a:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[98])))
	if dI == 0 {
		goto W
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[99])))
	if c^1|base.B2i32(f5 == 0) != 0 {
		aB = dI
		goto X
	}
	a8 = m.G1
	Fn7467(m, a8+18007, b, a8+1836)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[98])))
	if dJ == 0 {
		goto e
	}
	aB = dJ
X:
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[98]))) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
e:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[98])))
	if gc != 0 {
		goto Y
	}
	dM = -1
Z:
	a9 = dM
	goto j
T:
	dP = m.G1
	dQ = m.G6
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+89410)
	a = m.M
	a9 = -1
	goto j
V:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
aa:
	be = m.G1
	bf = m.Env.PyImport_AddModuleRef(m, be+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100]))) = bf
	if bf == 0 {
		b = 1
		c = aC
		goto a
	}
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[101]))) = bh
	if bh == 0 {
		b = 1
		c = aC
		goto a
	}
	bi = 0
	aD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	dU = m.Env.PyObject_SetAttrString(m, dS, aD+76223, dT)
	a = m.M
	if !(bi <= dU) {
		b = 1
		c = bi
		goto a
	}
	dV = m.G7
	aE = *(*int32)(unsafe.Add(a, uint32(dV)))
	if aE&-65536 == 51314688 {
		goto ab
	}
	bj = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(aE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(aE)>>(uint(bj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF + 18012
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aF + 49329
	bk = g + 48
	dW = m.Env.PyOS_snprintf(m, bk, int32(200), aF+66380, g+bj)
	a = m.M
	bl = 1
	aG = 0
	dX = m.Env.PyErr_WarnEx(m, aG, bk, bl)
	a = m.M
	if dX < aG {
		b = bl
		c = aG
		goto a
	}
ab:
	bm = 0
	dY = m.G1
	bn = m.Env.PyTuple_New(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[102]))) = bn
	if bn == 0 {
		b = 1
		c = bm
		goto a
	}
	bo = 0
	bp = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, bp+95378, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[103]))) = bq
	if bq == 0 {
		b = 1
		c = bo
		goto a
	}
	br = 0
	bs = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, bs+95378, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104]))) = bt
	if bt == 0 {
		b = 1
		c = br
		goto a
	}
	aH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aH, int32(947))
	a = m.M
	if s == aH {
		b = 1
		c = aH
		goto a
	}
	U = s + 16
	bu = 0
	bv = bu
	aI = bu
ac:
	dZ = m.G1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+403776+aI))))
	Q = bv
	am = d0 | 65280
	G = aI + 1
ad:
	if am&1 == 0 {
		goto ae
	}
	d1 = m.G1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+403776+G))))
	*(*uint8)(unsafe.Add(a, uint32(U+Q))) = uint8(d2)
	bw = 1
	ao = Q + bw
	ap = G + bw
af:
	if 947 <= uint32(ao) {
		goto ag
	}
	if am&512 == 0 {
		bv = ao
		aI = ap
		goto ac
	}
	Q = ao
	am = int32(uint32(am) >> 1)
	G = ap
	goto ad
ag:
	if ap != 696 {
		goto ah
	}
	aN = 0
	aq = aN
	aO = aN
	aP = aN
ai:
	d6 = m.G1
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+403552+aq))))
	bA = d7 & 511
	bB = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aO, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ar
	if ar == bB {
		as = ar
		goto k
	}
	if uint32(aP) < 8 {
		as = ar
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	as = d8
k:
	if as != 0 {
		goto aj
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	b = 1
	c = 0
	goto a
ae:
	bx = G + 2
	d3 = m.G1
	by = d3 + 403776 + G
	bz = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	aJ = bz & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	if bz <= -1 {
		goto ak
	}
	aK = bx
	an = V
	aL = aJ
m:
	aM = an + 3
	if aM == 0 {
		goto al
	}
	base.MemoryCopy(m, U+Q, U+(Q-(aL+an))+-3, aM)
al:
	ao = aM + Q
	ap = aK
	goto af
ak:
	if !(base.I32_extend8_s(V) < 0) {
		aK = bx
		an = V & 31
		aL = V<<2&384 + aJ
		goto m
	}
	d4 = m.G1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+403776+G+2))))
	aK = G + 3
	an = d5
	aL = V<<7&16256 + aJ
	goto m
n:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = dG
	c = dH
	goto a
ah:
	f0 = m.G1
	f1 = m.G6
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+64509)
	a = m.M
	a6 = 1
	a7 = 0
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		b = a6
		c = a7
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		b = a6
		c = a7
		goto a
	}
	dG = a6
	dH = a7
	goto n
am:
	ea = m.G1
	at = U + bE
	bG = m.Env.PyBytes_FromStringAndSize(m, at, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[105]))) = bG
	if bG == 0 {
		goto f
	}
	eb = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, at+9, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[106]))) = bH
	if bH == 0 {
		goto f
	}
	ec = m.G1
	bI = m.Env.PyBytes_FromStringAndSize(m, at+32, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[107]))) = bI
	if bI == 0 {
		goto f
	}
	ed = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, at+59, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[108]))) = bJ
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aQ = 112
an:
	bM = 0
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee+894148+aQ)))
	eg = m.Env.PyObject_Hash(m, ef)
	a = m.M
	if eg == -1 {
		goto ao
	}
	bN = aQ + 4
	if bN == 352 {
		goto ap
	}
	aQ = bN
	goto an
aj:
	d9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d9+894148+aq+112))) = as
	bE = aO + bA
	bF = aP + 1
	if bF != 56 {
		aq = aq + 4
		aO = bE
		aP = bF
		goto ai
	}
	goto am
f:
	a4 = 1
	a5 = 0
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		b = a4
		c = a5
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dD
	if dD == 0 {
		dG = a4
		dH = a5
		goto n
	}
	b = a4
	c = a5
	goto a
ap:
	bO = 1
	eh = m.G1
	bP = m.Env.PyLong_FromLong(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[109]))) = bP
	if bP == 0 {
		b = bO
		c = bM
		goto a
	}
	ei = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = ei
	bQ = 1
	W = m.Env.PyTuple_Pack(m, bQ, g)
	a = m.M
	if W == 0 {
		goto aq
	}
	bR = m.G1
	bS = Fn7452(m, 0, bR+747616, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		bV = bS
		goto ar
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[110])))
	bV = ek
ar:
	if bV != 0 {
		goto p
	}
aq:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto p
	}
	b = 1
	c = bQ
	goto a
ao:
	b = 1
	c = bM
	goto a
p:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto c
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[111])))
	if eo == 0 {
		goto at
	}
	aR = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[98])))
	eq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[112])))
	er = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[113])))
	es = m.Env.PyObject_SetAttr(m, ep, eq, er)
	a = m.M
	if es < 0 {
		goto c
	}
at:
	aS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aS == 0 {
		goto c
	}
	et = m.G1
	eu = m.Env.PyDict_GetItemString(m, aS, et+18012)
	a = m.M
	if eu != 0 {
		goto au
	}
	bW = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[98])))
	ew = m.Env.PyDict_SetItemString(m, aS, bW+18012, ev)
	a = m.M
	if ew < 0 {
		goto c
	}
au:
	ex = Fn7453(m)
	a = m.M
	if ex < 0 {
		goto c
	}
	ey = Fn7454(m)
	a = m.M
	if ey < 0 {
		goto c
	}
	ez = Fn7455(m)
	a = m.M
	if ez < 0 {
		goto c
	}
	eA = Fn7456(m)
	a = m.M
	if eA < 0 {
		goto c
	}
	eB = Fn7457(m)
	a = m.M
	if eB < 0 {
		goto c
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[114])))
	R = Fn7458(m, eD)
	a = m.M
	if R == 0 {
		goto c
	}
	bX = 0
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[99])))
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[114])))
	eG = m.Env.PyDict_SetItem(m, eE, eF, R)
	a = m.M
	if bX <= eG {
		goto av
	}
	aW = 1
	aX = R
	aY = bX
q:
	dq = 0
	aZ = aW
	a0 = dq
	a1 = aX
	a2 = aY
	a3 = dq
r:
	w = aZ
	x = a0
	t = a1
	y = 0
	z = a2
	A = a3
d:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto s
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if z == 0 {
		aa = w
		ab = x
		ac = y
		ad = A
		goto g
	}
	l = w
	n = x
	o = y
	p = z
	q = A
b:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		aa = l
		ab = n
		ac = o
		ad = q
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		aa = l
		ab = n
		ac = o
		ad = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = l
	ab = n
	ac = o
	ad = q
g:
	if ab == 0 {
		ai = aa
		aj = ac
		ak = ad
		goto h
	}
	ae = aa
	af = ab
	ag = ac
	ah = ad
t:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		ai = ae
		aj = ag
		ak = ah
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		ai = ae
		aj = ag
		ak = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ai = ae
	aj = ag
	ak = ah
h:
	if ak == 0 {
		O = ai
		P = aj
		goto i
	}
	ax = ai
	ay = aj
	az = ak
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		O = ax
		P = ay
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		O = ax
		P = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	O = ax
	P = ay
i:
	aA = 1
	if P == 0 {
		b = O
		c = aA
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		b = O
		c = aA
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		b = O
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = O
	c = aA
	goto a
c:
	dB = 1
	b = dB
	c = dB
	goto a
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	b1 = 1
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[115])))
	S = Fn7458(m, eI)
	a = m.M
	if S == 0 {
		b = 2
		c = b1
		goto a
	}
	aT = 0
	b2 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[99])))
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[115])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, S)
	a = m.M
	if !(aT <= eL) {
		aW = 2
		aX = S
		aY = aT
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[114])))
	C = Fn7459(m, eN)
	a = m.M
	if C == 0 {
		b = 6
		c = b1
		goto a
	}
	eO = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[116])))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b6 == 0 {
		goto ax
	}
	eQ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, C, b5)
	a = m.M
	H = eQ
ay:
	if H != 0 {
		goto az
	}
	aW = 6
	aX = C
	aY = aT
	goto q
ax:
	eR = m.Env.PyObject_GetAttr(m, C, b5)
	a = m.M
	H = eR
	goto ay
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = H
	i = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if i == 0 {
		aU = 0
		l = 6
		n = aU
		o = aU
		p = H
		q = aU
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aA:
	au = 6
	h = Fn7460(m, i)
	a = m.M
	if h == 0 {
		cc = 0
		aZ = au
		a0 = cc
		a1 = i
		a2 = i
		a3 = cc
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cf = 0
	r = Fn7461(m, h)
	a = m.M
	if r == 0 {
		cg = 0
		w = au
		x = h
		t = i
		y = cf
		z = cg
		A = cg
		goto d
	}
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	eS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[118])))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[119])))
	e = Fn7462(m, r, h, ch, ch, eS, eT)
	a = m.M
	if e == 0 {
		w = au
		x = h
		t = i
		y = cf
		z = r
		A = 0
		goto d
	}
	if h == i {
		goto aB
	}
	ci = 0
	eU = m.G1
	eV = m.Env.PyDict_SetItemString(m, e, eU+76538, i)
	a = m.M
	if eV < ci {
		w = au
		x = h
		t = i
		y = ci
		z = r
		A = e
		goto d
	}
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cl = 0
	u = m.Env.PyList_New(m, cl)
	a = m.M
	if u == 0 {
		l = 6
		n = h
		o = cl
		p = r
		q = e
		goto b
	}
	cm = 21
	av = 0
	X = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[120])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[118])))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	B = Fn7463(m, X+747568, av, eW, av, eX, eY, eZ)
	a = m.M
	if B == av {
		w = cm
		x = h
		t = u
		y = av
		z = r
		A = e
		goto d
	}
	e0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	e1 = m.Env.PyList_Append(m, u, B)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = m.G9
	e4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[122])))
	if e2 != e3 {
		goto aC
	}
	e5 = m.Env.PyDict_SetItem(m, e, cn, B)
	a = m.M
	co = e5
aD:
	if 0 <= co {
		goto aE
	}
	w = cm
	x = h
	t = u
	y = B
	z = r
	A = e
	goto d
aC:
	e6 = m.Env.PyObject_SetItem(m, e, cn, B)
	a = m.M
	co = e6
	goto aD
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	cr = 24
	aw = 0
	Y = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	D = Fn7463(m, Y+747584, aw, e7, aw, e8, e9, fa)
	a = m.M
	if D == aw {
		w = cr
		x = h
		t = u
		y = aw
		z = r
		A = e
		goto d
	}
	fb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = m.G9
	fe = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[125])))
	if fc != fd {
		goto aF
	}
	ff = m.Env.PyDict_SetItem(m, e, cs, D)
	a = m.M
	ct = ff
aG:
	if 0 <= ct {
		goto aH
	}
	w = cr
	x = h
	t = u
	y = D
	z = r
	A = e
	goto d
aF:
	fg = m.Env.PyObject_SetItem(m, e, cs, D)
	a = m.M
	ct = fg
	goto aG
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[117])))
	E = Fn7464(m, r, fi, h, e)
	a = m.M
	if E == 0 {
		aZ = 6
		a0 = h
		a1 = u
		a2 = r
		a3 = e
		goto r
	}
	fj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	Fn7465(m, u, E)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cy = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[99])))
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[117])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, E)
	a = m.M
	if !(0 <= fm) {
		l = 6
		n = h
		o = E
		p = r
		q = e
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[115])))
	F = Fn7459(m, fo)
	a = m.M
	if F == 0 {
		b = 28
		c = 1
		goto a
	}
	fp = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[126])))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cI == 0 {
		goto aI
	}
	fr = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, F, cH)
	a = m.M
	I = fr
aJ:
	if I != 0 {
		goto aK
	}
	cJ = 0
	ae = 28
	af = F
	ag = cJ
	ah = cJ
	goto t
aI:
	fs = m.Env.PyObject_GetAttr(m, F, cH)
	a = m.M
	I = fs
	goto aJ
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	cM = 28
	cN = 0
	j = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if j == 0 {
		cO = 0
		l = cM
		n = cO
		o = cN
		p = I
		q = cO
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
aL:
	f = Fn7460(m, j)
	a = m.M
	if f == 0 {
		l = cM
		n = j
		o = cN
		p = j
		q = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	k = Fn7461(m, f)
	a = m.M
	if k == 0 {
		ae = 28
		af = j
		ag = 0
		ah = f
		goto t
	}
	J = 28
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[127])))
	ft = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	d = Fn7462(m, k, f, cV, cV, ft, 0)
	a = m.M
	if d == 0 {
		l = J
		n = j
		o = 0
		p = k
		q = f
		goto b
	}
	if f == j {
		goto aM
	}
	fu = m.G1
	fv = m.Env.PyDict_SetItemString(m, d, fu+76538, j)
	a = m.M
	if fv < 0 {
		l = J
		n = j
		o = d
		p = k
		q = f
		goto b
	}
aM:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		l = J
		n = 0
		o = d
		p = k
		q = f
		goto b
	}
	cY = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[128])))
	fx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[129])))
	fy = m.Env.PyDict_SetItem(m, v, fw, fx)
	a = m.M
	if fy < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	cZ = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[130])))
	fA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[129])))
	fB = m.Env.PyDict_SetItem(m, v, fz, fA)
	a = m.M
	if fB < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = m.G9
	fE = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[131])))
	if fC != fD {
		goto aN
	}
	fF = m.Env.PyDict_SetItem(m, d, c0, v)
	a = m.M
	c1 = fF
aO:
	if c1 < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto L
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	c4 = 0
	Z = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132])))
	fI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	K = Fn7463(m, Z+747600, 2, fH, c4, fI, fJ, fK)
	a = m.M
	if K != 0 {
		goto aP
	}
	l = 32
	n = c4
	o = d
	p = k
	q = f
	goto b
aN:
	fG = m.Env.PyObject_SetItem(m, d, c0, v)
	a = m.M
	c1 = fG
	goto aO
aP:
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	L = Fn7466(m, K)
	a = m.M
	if L == 0 {
		l = 32
		n = K
		o = d
		p = k
		q = f
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G9
	fO = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[134])))
	if fM != fN {
		goto aQ
	}
	fP = m.Env.PyDict_SetItem(m, d, c7, L)
	a = m.M
	c8 = fP
aR:
	c9 = 0
	if c9 <= c8 {
		goto aS
	}
	w = 32
	x = c9
	t = L
	y = d
	z = k
	A = f
	goto d
aQ:
	fQ = m.Env.PyObject_SetItem(m, d, c7, L)
	a = m.M
	c8 = fQ
	goto aR
aS:
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = db
	if db != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[127])))
	N = Fn7464(m, k, fS, f, d)
	a = m.M
	if N == 0 {
		l = J
		n = 0
		o = d
		p = k
		q = f
		goto b
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	dc = 0
	dd = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[99])))
	fV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, N)
	a = m.M
	if !(dc <= fW) {
		w = 28
		x = dc
		t = N
		y = d
		z = k
		A = f
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto c
	}
	dm = 0
	dn = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[99])))
	fY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[135])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, T)
	a = m.M
	if !(dm <= fZ) {
		ax = 1
		ay = dm
		az = T
		goto aw
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
W:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 != 0 {
		goto e
	}
	f8 = m.G1
	f9 = m.G3
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.Env.PyErr_SetString(m, ga, f8+18007)
	a = m.M
	goto e
Y:
	dM = 0
	goto Z
}
func Fn9174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, dM, b, dN, aA, aB, aY, dO, dP, x, aa, dQ, dR, dS, ab, aZ int32
	var aC, a0, y, dT, aD, z, dU, a1, aE, ac, dV, dW, dX, a2, a3, a4 int32
	var aF, a5, dY, A, f, g, a6, aG, dZ, d0, B, a7, d1, d2, d, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, d3, bi, bj, C, d4, bk, bl int32
	var ad, S, d5, D, t, d6, bm, d7, d8, d9, ea, eb, aH, bn, aI, bo int32
	var ec, bp, aJ, bq, ed, ee, aK, ef, ae, br, af, bs, bt, eg, bu, eh int32
	var bv, ag, bw, bx, by, bz, ei, bA, ej, bB, bC, bD, ah, bE, bF, bG int32
	var bH, bI, bJ, bK, ek, el, bL, e, bM, em, bN, bO, E, bP, bQ, bR int32
	var ai, en, bS, F, eo, aj, ak, bT, bU, bV, bW, J, T, bX, bY, bZ int32
	var U, b0, b1, b2, b3, b4, b5, b6, V, ep, aL, G, eq, b7, aM, b8 int32
	var aN, b9, er, al, h, i, ca, cb, es, aO, et, W, cc, cd, eu, ev int32
	var ew, ce, aP, ex, ey, aQ, aR, cf, cg, u, ez, eA, K, L, ch, ci int32
	var aS, aT, cj, ck, v, H, am, an, cl, c, cm, cn, co, cp, cq, cr int32
	var eB, eC, eD, X, cs, ct, cu, cv, eE, cw, eF, cx, eG, eH, w, Y int32
	var cy, cz, cA, ao, aU, cB, cC, cD, cE, cF, cG, eI, cH, eJ, cI, eK int32
	var cJ, cK, cL, eL, eM, cM, eN, eO, eP, eQ, N, cN, cO, cP, cQ, ap int32
	var aq, cR, cS, j, I, ar, cT, cU, as, cV, cW, cX, O, P, Q, R int32
	var eR, cY, eS, eT, eU, cZ, eV, eW, eX, eY, k, c0, c1, c2, c3, eZ int32
	var e0, e1, e2, e3, aV, c4, c5, e4, aW, c6, at, c7, c8, c9, da, au int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, av, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, l, n, o, aw, dw, dx, ax, dy, dz, ay int32
	var dA, dB, dC, q, r, s, dD, dE, dF, dG, dH, dI, p, az, dJ, dK int32
	var dL, Z int32
	var e5 int64
	_, _ = dS, dX
	aX = 0
	dM = m.G0
	b = dM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	dN = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	if l3 == aX {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto b
	}
	if aA == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 21825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 95378
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ac+94797, b)
	a = m.M
b:
	dL = m.G1
	Fn9023(m, dL+21815, 444, dL+2340)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	aG = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	B = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	if B == a6 {
		goto S
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
as:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[140])))
	d = m.Env.PyObject_Vectorcall(m, d2, b+64|4, int32(-2147483647), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto T
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	if d == ba {
		goto S
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	if g == bb {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	d3 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[141])))
	C = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if C == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d4)+136))
	if bk != 0 {
		goto au
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		e = C
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bl + 1
	e = C
U:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	em = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[142])))
	E = m.Env.X_PyType_Lookup(m, bN, bO)
	a = m.M
	if E == bM {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+136))
	if bQ != 0 {
		goto aw
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bS = bP
	F = E
ay:
	eo = m.G21
	if bS == eo {
		goto az
	}
	J = 0
	T = F
	bX = a0
	bY = -2147483648
aA:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	U = Fn9033(m, T, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if J == bZ {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if U == b4 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = ep
aB:
	G = *(*int32)(unsafe.Add(a, uint32(aL)))
	if G == 0 {
		goto aC
	}
	eq = m.G5
	if G != eq {
		goto aD
	}
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if b7 != 0 {
		aL = b7
		goto aB
	}
	aM = 0
	al = aM
	h = aM
	i = aM
aE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[143])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	et = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, es, aO, et)
	a = m.M
	if W == ca {
		goto aF
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	u = W
aH:
	ez = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eA = m.G21
	if ez == eA {
		goto aI
	}
	v = 0
	H = u
	am = a0
	an = -2147483648
n:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn9033(m, H, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if v == cl {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	if c == cq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aK:
	eB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if X != 0 {
		goto aL
	}
	j = c
	I = 451
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	cX = m.G1
	Fn9023(m, cX+21815, I, cX+2340)
	a = m.M
	Fn9024(m, V, b+84, b+92, b+88)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if R == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eR)+64))
	if cY != 0 {
		goto aM
	}
	eS = m.Env.PyObject_Call(m, e, R, int32(0))
	a = m.M
	k = eS
Z:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if k == 0 {
		goto r
	}
	eZ = m.G12
	if k == eZ {
		goto ac
	}
	e0 = m.G11
	if k == e0 {
		goto ac
	}
	e1 = m.G5
	if k != e1 {
		goto aN
	}
ac:
	e2 = m.G12
	aV = base.B2i32(k == e2)
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if aV < 0 {
		goto r
	}
	if aV != 0 {
		goto aP
	}
	e4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9062(m, e4, O, P, Q)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
r:
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	at = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = al
	if at == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	au = 449
	if h == 0 {
		l = d
		n = j
		o = au
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		l = d
		n = j
		o = au
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		l = d
		n = j
		o = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	n = j
	o = au
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	dC = m.G1
	Fn9023(m, dC+21815, o, dC+2340)
	a = m.M
	q = l
	r = n
	s = 0
e:
	if q == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		p = s
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		p = s
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		p = s
		goto d
	}
	dH = r
	dI = s
aQ:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	p = dI
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		Z = p
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		Z = p
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		Z = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Z = p
	goto f
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
aS:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
aT:
	dY = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = dY
	g = aF
	goto R
aU:
	if x == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
y:
	a0 = b + 68
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aD = dT
aV:
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	if z == 0 {
		goto aW
	}
	dU = m.G5
	if z != dU {
		goto aR
	}
aW:
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if a1 != 0 {
		aD = a1
		goto aV
	}
	aE = 0
	A = aE
	f = aE
	g = aE
	goto R
P:
	if l2 != 1 {
		goto ar
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aC = ab
	goto y
Q:
	dO = m.G1
	dP = Fn9127(m, l3, l1+l2<<2, b+64, b+60, l2, aA, dO+21825)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dP < 0 {
		goto aU
	}
	if l2 != 0 {
		aC = x
		goto y
	}
	if x != 0 {
		aC = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 21825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 95378
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+94797, b+32)
	a = m.M
	goto b
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto Q
ae:
	l = d
	n = 0
	o = 449
	goto a
au:
	bL = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, C, d, bi)
	a = m.M
	if bL != 0 {
		e = bL
		goto U
	}
	goto ae
at:
	ek = m.G4
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	m.Env.PyErr_SetObject(m, el, bj)
	a = m.M
	goto ae
S:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	d5 = m.G67
	if S == ad {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d5)))
	if D != t {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	af = S
a0:
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	eg = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bu {
		goto a1
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bu + 1
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = A
	if ag == 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ei = m.G5
	if f == 0 {
		p = ei
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = m.G5
	if 1073741823 < bA {
		p = ej
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	bC = m.G5
	if bB == 0 {
		dH = f
		dI = bC
		goto aQ
	}
	p = bC
	goto d
g:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = A
	if ah == 0 {
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bE {
		goto C
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF
	if bF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bI = 0
	if f == bI {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	l = bI
	n = 0
	o = 446
	goto a
aZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+84))
	if bm&67108864 == 0 {
		goto a2
	}
	d7 = Fn9038(m, D, t)
	a = m.M
	aK = d7
af:
	if aK == 0 {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ae = ef
ag:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = br
	if ae == br {
		goto z
	}
	af = ae
	goto a0
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if -1 < d9 {
		goto h
	}
	if -1 < bm {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if ea&1073741824 == 0 {
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if eb&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aH == 0 {
		goto a3
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bn < 1 {
		goto g
	}
	aI = aH + 16
	bo = bn
a4:
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ec == t {
		ae = S
		goto ag
	}
	bp = bo + -1
	if bp == 0 {
		goto g
	}
	aI = aI + 4
	bo = bp
	goto a4
h:
	ee = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	aK = ee
	goto af
a3:
	aJ = D
a5:
	if aJ == 0 {
		goto a6
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if bq != t {
		aJ = bq
		goto a5
	}
	ae = S
	goto ag
a6:
	ed = m.G18
	aK = base.B2i32(t == ed)
	goto af
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		j = c
		I = aq
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		j = c
		I = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	j = c
	I = aq
	goto c
F:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if N != 0 {
		goto a7
	}
	l = d
	n = c
	o = 449
	goto a
a8:
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12646)
	a = m.M
	if eM != 0 {
		goto aj
	}
	cM = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, e, cH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM != 0 {
		N = cM
		goto F
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto aj
	}
	eO = m.G1
	eP = m.G14
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+45831)
	a = m.M
aj:
	N = 0
	goto F
ak:
	j = 0
	I = cL
	goto c
m:
	aQ = 0
	aR = 449
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		l = d
		n = aQ
		o = aR
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		l = d
		n = aQ
		o = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = d
	n = aQ
	o = aR
	goto a
av:
	ex = m.G4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetObject(m, ey, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto m
aw:
	ai = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, E, d, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	if ai == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bS = en
	F = ai
	goto ay
az:
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
a9:
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto al
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	J = aj
	T = ak
	bX = b + 64
	bY = 1
	goto aA
aD:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b8 + 1
bb:
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9 + 1
bc:
	er = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	al = G
	h = er
	i = aN
	goto aE
aF:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto am
	}
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cd, ev)
	a = m.M
	if ew != 0 {
		goto bd
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	j = ce
	I = 450
	goto c
am:
	aP = Fn9040(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP != 0 {
		u = aP
		goto aH
	}
	cL = 450
	goto ak
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aI:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ch + 1
be:
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ci + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aS = 1
	aT = b + 64
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		v = K
		H = L
		am = aT
		an = aS
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		v = K
		H = L
		am = aT
		an = aS
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = K
	H = L
	am = aT
	an = aS
	goto n
aJ:
	cJ = 450
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cK != 0 {
		ap = cK
		aq = cJ
		goto ah
	}
	cL = cJ
	goto ak
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto an
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	eE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[146])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cx == 0 {
		goto bg
	}
	eG = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	w = eG
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto bi
	}
	j = c
	I = 452
	goto c
bg:
	eH = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	w = eH
	goto bh
bi:
	Y = Fn9143(m, w, 1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		ap = w
		aq = 452
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ao
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(V)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	if ao == aU {
		goto G
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	eI = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[147])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eJ)+64))
	if cI != 0 {
		goto a8
	}
	eK = m.Env.PyObject_Call(m, e, cH, int32(0))
	a = m.M
	N = eK
	goto F
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		q = d
		r = c
		s = Y
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		q = d
		r = c
		s = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	q = d
	r = c
	s = Y
	goto e
aP:
	if O == 0 {
		goto J
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dd {
		goto J
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = de
	if de != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	if P == df {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	if Q == di {
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk
	if dk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = al
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	if av == dm {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	if i == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		q = d
		r = j
		s = dt
		goto e
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	q = d
	r = j
	s = dv
	goto e
aM:
	eT = m.G1
	eU = m.Env.Py_EnterRecursiveCall(m, eT+12646)
	a = m.M
	if eU != 0 {
		goto ap
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, e, R, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		k = cZ
		goto Z
	}
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV != 0 {
		goto ap
	}
	eW = m.G1
	eX = m.G14
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+45831)
	a = m.M
ap:
	k = 0
	goto Z
aN:
	e3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aV = e3
	goto aO
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, a4, dV, ad, a5, aH, a6, aI, a7, dW, a8, dX, aJ, a9, aK int32
	var ba, ae, dY, dZ, d0, d1, bb, d2, bc, aL, aM, bd, d3, be, bf, aN int32
	var H, I, d4, d5, d6, d7, bg, c, s, bh, bi, d8, bj, d9, bk, ea int32
	var eb, o, bl, ec, bm, ed, bn, ee, ef, t, bo, eg, bp, eh, bq, ei int32
	var ej, u, ek, el, l, br, bs, bt, bu, bv, bw, bx, by, v, em, bz int32
	var en, bA, eo, ep, n, eq, bB, bC, w, er, bD, bE, es, et, bF, d int32
	var eu, bG, bH, x, bI, bJ, bK, af, ev, bL, y, ew, ag, aO, bM, bN int32
	var bO, bP, J, T, bQ, bR, aP, U, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ah, ex, aQ, z, ey, b1, aR, b2, aS, b3, ez, A, g, h, eA int32
	var b4, eB, b5, eC, eD, b6, K, eE, b7, eF, b8, eG, eH, e, V, b9 int32
	var eI, eJ, ca, cb, cc, ai, eK, cd, eL, aT, aj, ak, al, ce, am, r int32
	var W, i, p, eM, eN, cf, eO, aU, cg, aV, ch, ci, aW, aX, cj, aY int32
	var ck, eP, eQ, eR, cl, aZ, cm, cn, co, cp, cq, cr, cs, ct, cu, eS int32
	var cv, eT, cw, eU, eV, eW, cx, eX, eY, eZ, e0, L, cy, cz, cA, cB int32
	var cC, j, an, cD, cE, cF, e1, e2, ao, cG, cH, cI, cJ, e3, e4, a0 int32
	var a1, cK, cL, ap, aq, a2, cM, cN, f, B, ar, cO, cP, cQ, N, O int32
	var q, P, e5, cR, e6, e7, e8, cS, e9, fa, fb, fc, k, cT, cU, cV int32
	var cW, fd, fe, ff, fg, fh, a3, cX, cY, fi, as, C, cZ, at, c0, c1 int32
	var c2, c3, au, av, c4, c5, c6, c7, c8, c9, da, db, dc, aw, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, D, do, dp, dq, X, Y, Z int32
	var aa, dr, ds, ax, E, F, G, ay, az, aA, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, aB, dE, dF, dG, Q, R, S, dH, dI, dJ, dK int32
	var aC, dL, dM, aD, dN, dO, ab, aE, fj, fk, fl, aF, dP, dQ, aG, dR int32
	var dS, dT, ac int32
	var fm int64
	_, _ = d0, fl
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a4 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fm = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto d
	}
	if ad == 0 {
		goto L
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto M
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 38140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 24961
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ae+94797, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	dT = m.G1
	Fn10076(m, dT+38022, 576, dT+4010)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 38140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 24961
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+94797, b+32)
	a = m.M
	goto d
at:
	ab = H + 2
	goto c
au:
	ab = H + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
av:
	d8 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[150])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bk == 0 {
		goto aw
	}
	ea = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	o = ea
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 582
	if o != 0 {
		goto ay
	}
	bo = 0
az:
	dr = bo
	ds = 0
aA:
	ax = 0
	E = s
	F = dr
	G = ds
	ay = 0
	az = bl
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	dB = ax
	dC = ay
	dD = az
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	dG = m.G1
	Fn10076(m, dG+38022, dD, dG+4010)
	a = m.M
	Q = dB
	R = 0
	S = dC
N:
	if S == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = R
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = R
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = R
	goto f
O:
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto aC
	}
	aL = l2
	aM = b + 56 + l2<<2
	bd = bc
aD:
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if d3 == 0 {
		ab = aL
		goto c
	}
	be = aL + 1
	bf = bd + -1
	if bf != 0 {
		aL = be
		aM = aM + 4
		bd = bf
		goto aD
	}
	aN = be
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	H = aN
	I = b + 56 + aN<<2
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d4 == 0 {
		ab = H
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if d5 != 0 {
		goto aF
	}
	ab = H + 1
	goto c
aq:
	d1 = m.G1
	bb = 0
	d2 = Fn10125(m, l3, a5, b+64, b+56, l2, ad, d1+38140, bb)
	a = m.M
	if d2 < bb {
		goto d
	}
	goto O
L:
	if l2 != 2 {
		goto as
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto g
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dW = m.G1
	a8 = 0
	dX = Fn10125(m, l3, a5, b+64, b+56, l2, ad, dW+38140, a8)
	a = m.M
	if dX < a8 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto M
aF:
	d6 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if d6 == 0 {
		goto at
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if d7 == 0 {
		goto au
	}
	bg = H + 4
	if bg != 2 {
		H = bg
		I = I + 16
		goto aE
	}
	goto g
aw:
	eb = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	o = eb
	goto ax
aK:
	eg = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[151])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bq == 0 {
		goto aL
	}
	ei = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	u = ei
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u == 0 {
		dr = o
		ds = t
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	l = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if l == v {
		ax = v
		E = v
		F = v
		G = v
		ay = v
		az = bl
		goto k
	}
	em = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[153])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bA == 0 {
		goto aN
	}
	eo = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	n = eo
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aP
	}
	dB = 0
	dC = l
	dD = 584
	goto aB
ay:
	ec = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[154])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bn == 0 {
		goto aQ
	}
	ee = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	t = ee
aR:
	if t != 0 {
		goto aK
	}
	bo = o
	goto az
aQ:
	ef = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	t = ef
	goto aR
aL:
	ej = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	u = ej
	goto aM
aN:
	ep = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	n = ep
	goto aO
aP:
	eq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[155])))
	w = m.Env.X_PyType_Lookup(m, bB, bC)
	a = m.M
	if w == 0 {
		goto aS
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(er)+136))
	if bD != 0 {
		goto aT
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		d = w
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	d = w
T:
	eu = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[156])))
	x = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if x == 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+136))
	if bJ != 0 {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bK + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	bL = bI
	y = x
aX:
	ew = m.G21
	if bL == ew {
		goto aY
	}
	J = 0
	T = y
	bQ = b + 68
	bR = -2147483648
aZ:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	U = Fn10068(m, T, bQ, bR, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if J == aP {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	if U == bW {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aQ = ex
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == 0 {
		goto a1
	}
	ey = m.G5
	if z != ey {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if b1 != 0 {
		aQ = b1
		goto a0
	}
	aR = 0
	A = aR
	g = aR
	h = aR
a3:
	eA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[157])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if b5 == 0 {
		goto a4
	}
	eC = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, l)
	a = m.M
	b6 = eC
a5:
	K = 0
	if K <= b6 {
		goto a6
	}
	f = K
	B = 585
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	cQ = m.G1
	Fn10076(m, cQ+38022, B, cQ+4010)
	a = m.M
	Fn10131(m, ah, b+84, b+92, b+88)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	P = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if P == 0 {
		C = q
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e5)+64))
	if cR != 0 {
		goto a7
	}
	e6 = m.Env.PyObject_Call(m, d, P, int32(0))
	a = m.M
	k = e6
X:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if k == 0 {
		C = q
		goto w
	}
	fd = m.G12
	if k == fd {
		goto aa
	}
	fe = m.G11
	if k == fe {
		goto aa
	}
	ff = m.G5
	if k != ff {
		goto a8
	}
aa:
	fg = m.G12
	a3 = base.B2i32(k == fg)
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if a3 < 0 {
		C = q
		goto w
	}
	if a3 != 0 {
		goto ba
	}
	fi = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, fi, N, O, q)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	C = as
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	at = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = A
	if at == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if h == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	au = 0
	av = 584
	if g != 0 {
		goto bb
	}
	X = f
	Y = C
	Z = au
	aa = av
h:
	ax = X
	E = 0
	F = Y
	G = Z
	ay = l
	az = aa
	goto k
b:
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		Q = D
		R = do
		S = l
		goto N
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	Q = D
	R = dq
	S = l
	goto N
ac:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	D = dm
	goto b
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		f = K
		B = V
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		f = K
		B = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = K
	B = V
	goto a
i:
	a2 = 0
	ax = a2
	E = a2
	F = ap
	G = a2
	ay = l
	az = aq
	goto k
ae:
	ap = 0
	aq = 584
	goto i
aT:
	bF = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, w, n, bB)
	a = m.M
	if bF != 0 {
		d = bF
		goto T
	}
	goto ae
aS:
	es = m.G4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetObject(m, et, bC)
	a = m.M
	goto ae
u:
	a0 = 584
	a1 = 0
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		ap = a1
		aq = a0
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		ap = a1
		aq = a0
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = a1
	aq = a0
	goto i
aU:
	e3 = m.G4
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetObject(m, e4, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto u
aV:
	af = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, x, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = ev
	y = af
	goto aX
aY:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
bc:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	J = aO
	T = ag
	bQ = b + 64
	bR = 1
	goto aZ
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
be:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
bf:
	ez = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	g = ez
	h = aS
	goto a3
a4:
	eD = m.Env.PyObject_SetAttr(m, c, b4, l)
	a = m.M
	b6 = eD
	goto a5
a6:
	eE = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[158])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b8 == 0 {
		goto bg
	}
	eG = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	e = eG
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	V = 588
	if e == 0 {
		f = K
		B = V
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eI = m.G30
	if b9 == eI {
		goto bi
	}
	eJ = m.G31
	if b9 != eJ {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bk
	}
	am = 0
	r = e
	W = 0
z:
	i = 0
	p = am
A:
	if W != 0 {
		goto bl
	}
	eM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eN = m.G30
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eM != eN {
		goto bm
	}
	if cf <= p {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(eO+p<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cg < 1073741824 {
		ci = cg
		aW = aU
		goto ah
	}
	aX = aU
ai:
	j = aX
	an = p + 1
bn:
	if i == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if ao != 0 {
		goto bp
	}
	f = j
	B = 589
	goto a
bg:
	eH = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	e = eH
	goto bh
ak:
	if 1073741823 < aT {
		am = aj
		r = ak
		W = al
		goto z
	}
	ce = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		am = aj
		r = ak
		W = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = aj
	r = ak
	W = al
	goto z
bj:
	ai = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	if ai == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if cd == 0 {
		goto ad
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = eL
	aj = -1
	ak = ai
	al = cd
	goto ak
bk:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cc = 0
	aT = cb
	aj = cc
	ak = e
	al = cc
	goto ak
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	if h == co {
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if A == 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto E
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	eS = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[160])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eT)+64))
	if cw != 0 {
		goto bq
	}
	eU = m.Env.PyObject_Call(m, d, cv, int32(0))
	a = m.M
	L = eU
am:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if L != 0 {
		goto br
	}
	cA = 0
	X = i
	Y = cA
	Z = cA
	aa = 584
	goto h
ag:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	goto C
bl:
	cj = m.T0[W].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cj != 0 {
		j = cj
		an = p
		goto bn
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == aY {
		goto C
	}
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn10135(m, ck, eQ)
	a = m.M
	if eR == 0 {
		f = i
		B = V
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ah:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ci + 1
	aX = aW
	goto ai
bm:
	if cf <= p {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+16+p<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ch {
		aX = aV
		goto ai
	}
	ci = ch
	aW = aV
	goto ah
bq:
	eV = m.G1
	eW = m.Env.Py_EnterRecursiveCall(m, eV+12646)
	a = m.M
	if eW != 0 {
		goto ao
	}
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, d, cv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cx != 0 {
		L = cx
		goto am
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX != 0 {
		goto ao
	}
	eY = m.G1
	eZ = m.G14
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+45831)
	a = m.M
ao:
	L = 0
	goto am
br:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		D = i
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		D = i
		goto b
	}
	dm = i
	dn = L
	goto ac
bp:
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		i = j
		p = an
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		i = j
		p = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	i = j
	p = an
	goto A
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = f
	Y = C
	Z = au
	aa = av
	goto h
ba:
	if N == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	if O == c6 {
		goto H
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	if q == c9 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	if aw == dd {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		D = f
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		D = f
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj == 0 {
		dm = f
		dn = g
		goto ac
	}
	D = f
	goto b
a7:
	e7 = m.G1
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+12646)
	a = m.M
	if e8 != 0 {
		goto ap
	}
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, d, P, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cS != 0 {
		k = cS
		goto X
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		goto ap
	}
	fa = m.G1
	fb = m.G14
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetString(m, fc, fa+45831)
	a = m.M
ap:
	k = 0
	goto X
a8:
	fh = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a3 = fh
	goto a9
}
