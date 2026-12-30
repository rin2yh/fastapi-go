//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p58"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ek, c, el, ba, bb, bF, em, en, S, aG, eo, ep, eq, aH, bG int32
	var u, bH, er, es, bI, ai, aI, et, eu, ev, bJ, bK, bL, ew, bc, bM int32
	var ex, ey, T, ez, bN, eA, eB, bd, j, bO, bP, eC, be, eD, aj, bQ int32
	var bR, eE, eF, eG, eH, eI, bS, z, eJ, eK, bf, bg, bT, bU, bV, bW int32
	var ac, ak, bX, bY, v, bZ, b0, b1, b2, eL, b3, b4, eM, eN, b5, b6 int32
	var b7, eO, b8, b9, aJ, ca, eP, cb, eQ, eR, bh, aK, aL, aM, cc, aN int32
	var i, al, eS, cd, d, g, h, l, b, eT, eU, ce, eV, bi, cf, bj int32
	var cg, ch, bk, bl, ci, cj, eW, eX, eY, ck, cl, cm, cn, t, eZ, bm int32
	var co, e0, bn, cp, e1, cq, cr, cs, A, e2, e3, e4, e5, e6, aO, ct int32
	var cu, e7, am, bo, cv, bp, cw, cx, cy, cz, an, cA, bq, br, bs, e8 int32
	var e9, bt, cB, fa, fb, ao, fc, fd, ap, cC, aP, x, cD, cE, cF, bu int32
	var fe, cG, cH, aq, ff, B, cI, cJ, cK, aQ, cL, fg, fh, fi, fj, fk int32
	var fl, fm, cM, cN, fn, fo, cO, k, y, cP, fp, fq, cQ, cR, aR, cS int32
	var fr, cT, bv, cU, cV, ar, fs, ft, fu, fv, cW, cX, cY, fw, fx, fy int32
	var aS, cZ, bw, c0, c1, bx, c2, as, at, c3, c4, w, c5, c6, fz, by int32
	var C, au, fA, fB, c7, c8, c9, da, db, e, f, dc, dd, de, df, fC int32
	var dg, fD, fE, fF, fG, av, bz, dh, di, fH, dj, fI, fJ, fK, fL, fM int32
	var dk, fN, dl, fO, aw, fP, dm, fQ, dn, fR, do, fS, dp, dq, dr, bA int32
	var fT, ds, fU, ax, fV, D, dt, du, dv, aT, dw, fW, fX, fY, fZ, f0 int32
	var f1, f2, dx, dy, dz, f3, f4, ad, bB, dA, dB, dC, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, dD, dE, gd, ae, ay, dF, dG, ge, dH, gf, dI, gg int32
	var dJ, dK, dL, dM, dN, dO, dP, gh, dQ, dR, gi, gj, gk, bC, aU, aV int32
	var bD, dS, dT, E, F, G, H, I, J, K, dU, dV, aW, aX, aY, aZ int32
	var a0, a1, L, N, O, P, Q, R, a2, a3, a4, a5, a6, a7, a8, U int32
	var V, W, X, Y, Z, af, aa, dW, dX, dY, dZ, d0, d1, d2, n, o int32
	var p, q, r, s, d3, az, aA, d4, aB, aC, aD, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ab, ag, a9, ef, eg, eh, aE, aF int32
	var gl, gm, gn, ei, ej int64
	var ah, gp float64
	_, _, _, _, _, _, _ = eq, ev, fm, fv, fy, f2, gk
	bE = 0
	ek = m.G0
	c = ek - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bE
	el = m.G1
	gl = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gl
	if l3 == bE {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aI + 22111
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aI + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aI + 95378
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aI+94797, c+80)
	a = m.M
f:
	eh = m.G1
	Fn481(m, eh+22099, 122, eh+2093)
	a = m.M
	aE = c
	aF = 0
h:
	m.G0 = aE + 144
	return aF
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+132))
	if a9 == 0 {
		aE = ab
		aF = ag
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ef {
		aE = ab
		aF = ag
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	if eg != 0 {
		aE = ab
		aF = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aE = ab
	aF = ag
	goto h
I:
	if aD == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if aC == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aB == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if aA == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	ab = c
	ag = d4
	goto q
a:
	d3 = m.G1
	Fn481(m, d3+22099, p, d3+2093)
	a = m.M
	az = n
	aA = o
	d4 = bH
	aB = q
	aC = r
	aD = s
	goto I
ap:
	if bI != 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		ab = c
		ag = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bL + 1
	ab = c
	ag = u
	goto q
ar:
	if S == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
w:
	bH = 0
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	bI = m.Env.PySequence_Contains(m, u, es)
	a = m.M
	if bH <= bI {
		goto ap
	}
	ai = 0
	n = ai
	o = ai
	p = 124
	q = ai
	r = ai
	s = ai
	goto a
G:
	if l2 != 1 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aH
	u = aH
	goto w
H:
	em = m.G1
	en = Fn569(m, l3, l1+l2<<2, c+136, c+132, l2, ba, em+22111)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if en < 0 {
		goto ar
	}
	if l2 != 0 {
		u = S
		goto w
	}
	if S != 0 {
		u = S
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aG + 22111
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aG + 95378
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aG+94797, c+112)
	a = m.M
	goto f
an:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bb
	goto H
aq:
	ew = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[2])))
	bM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bM {
		T = bc
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bM + 1
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[2])))
	T = ey
au:
	ez = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bN {
		goto av
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bN + 1
av:
	eB = m.G5
	bd = 0
	j = m.Env.PyList_New(m, bd)
	a = m.M
	if j == 0 {
		bO = 0
		n = bd
		o = bO
		p = 130
		q = bO
		r = eB
		s = T
		goto a
	}
	bP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	eD = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eC, be, eD)
	a = m.M
	if aj == 0 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		z = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ + 1
	z = aj
J:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eK = m.G21
	if eJ == eK {
		goto ax
	}
	ac = 0
	ak = z
	bX = c + 140
	bY = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ac
	v = Fn479(m, ak, bX, bY)
	a = m.M
	if ac == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	eL = m.G5
	if v != 0 {
		goto az
	}
	b3 = 0
	n = b3
	o = b3
	p = 131
	q = j
	r = eL
	s = T
	goto a
L:
	n = bd
	o = 0
	p = 131
	q = j
	r = d2
	s = T
	goto a
aw:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aA
	}
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.G5
	eH = m.Env.PyErr_GivenExceptionMatches(m, bR, eF)
	a = m.M
	if eH == 0 {
		d2 = eG
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	eI = m.G5
	bS = Fn484(m, be)
	a = m.M
	if bS == 0 {
		d2 = eI
		goto L
	}
	z = bS
	goto J
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bT + 1
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bU + 1
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	ac = bg
	ak = bf
	bX = c + 136
	bY = 2
	goto ay
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = m.G30
	if b4 == eM {
		goto aD
	}
	eN = m.G31
	if b4 != eN {
		goto aE
	}
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5 <= 1073741823 {
		goto aF
	}
	aN = 0
	i = v
	al = 0
y:
	eS = m.G5
	cd = 0
	d = eS
	g = cd
	h = cd
	l = aN
	b = T
b:
	if al != 0 {
		goto aG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = m.G30
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eT != eU {
		goto aH
	}
	if ce <= l {
		goto i
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(eV+l<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cf < 1073741824 {
		ch = cf
		bk = bi
		goto N
	}
	bl = bi
O:
	k = bl
	y = l + 1
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G31
	if cP == fp {
		goto aJ
	}
	fq = m.G30
	if cP != fq {
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cQ != 2 {
		ar = cQ
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cS {
		cT = cR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cS + 1
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = fr
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cU <= 1073741823 {
		c1 = aR
		bx = bv
		c2 = cU
		goto Q
	}
	as = aR
	at = bv
R:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		e = as
		f = at
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 == 0 {
		c9 = as
		da = at
		db = k
		goto S
	}
	e = as
	f = at
j:
	if g == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	fC = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	if f == dg {
		goto T
	}
	fD = m.G5
	if f == fD {
		g = e
		h = f
		l = y
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fF = m.G20
	if fE != fF {
		goto aM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fG != 1 {
		g = e
		h = f
		l = y
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = av & 32
	dh = int32(uint32(av)>>2) & 7
	if dh == 1 {
		goto aN
	}
	if dh != 2 {
		goto aO
	}
	if bz == 0 {
		goto aP
	}
	if av&64 != 0 {
		goto aQ
	}
	di = 28
aR:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f+di))))
	aw = fH
k:
	if aw != 34 {
		g = e
		h = f
		l = y
		goto b
	}
T:
	fQ = m.G5
	if d != fQ {
		goto aS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
aT:
	fR = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < do {
		d = e
		g = e
		h = f
		l = y
		goto b
	}
	fS = m.G5
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = dp
	if dp != 0 {
		d = e
		g = e
		h = f
		l = y
		goto b
	}
	dL = e
	dM = b
aU:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = dL
	g = e
	h = f
	l = y
	b = dM
	goto b
l:
	dW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if U == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if aa == 0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1
	if d1 != 0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	n = V
	o = W
	p = X
	q = j
	r = Y
	s = Z
	goto a
m:
	U = a2
	V = a3
	W = a4
	X = a5
	Y = a6
	Z = a7
	af = a8
	aa = 0
	goto l
d:
	if R != 0 {
		goto aV
	}
	n = L
	o = N
	p = O
	q = j
	r = P
	s = Q
	goto a
n:
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	goto d
e:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		aW = F
		aX = G
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto n
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		aW = F
		aX = G
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aW = F
	aX = G
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto n
V:
	if 1073741823 < bh {
		aN = aK
		i = aL
		al = aM
		goto y
	}
	cc = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		aN = aK
		i = aL
		al = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aN = aK
	i = aL
	al = aM
	goto y
aE:
	eO = m.G5
	b8 = 131
	b9 = 0
	aJ = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if aJ != 0 {
		goto aW
	}
	ca = 0
	E = v
	F = b9
	G = ca
	H = b8
	I = eO
	J = T
	K = ca
	goto e
aF:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	b7 = 0
	bh = b6
	aK = b7
	aL = v
	aM = b7
	goto V
aW:
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	eQ = m.G5
	if cb == 0 {
		E = v
		F = b9
		G = 0
		H = b8
		I = eQ
		J = T
		K = aJ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = eR
	aK = -1
	aL = aJ
	aM = cb
	goto V
aX:
	a2 = bC
	a3 = g
	a4 = h
	a5 = 131
	a6 = d
	a7 = b
	a8 = i
	goto m
W:
	bD = 131
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		U = aU
		V = g
		W = h
		X = bD
		Y = d
		Z = b
		af = i
		aa = aV
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		U = aU
		V = g
		W = h
		X = bD
		Y = d
		Z = b
		af = i
		aa = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	U = aU
	V = g
	W = h
	X = bD
	Y = d
	Z = b
	af = i
	aa = aV
	goto l
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	gh = Fn582(m)
	a = m.M
	if gh != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dN
	dQ = m.G1
	if C != 0 {
		goto a0
	}
	dR = 24961
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dQ + dR
	gi = m.G24
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dQ+48057, c+48)
	a = m.M
aZ:
	bC = 0
	if C == bC {
		goto aX
	}
	aU = bC
	aV = 0
	goto W
i:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cm = 141
	cn = m.Env.PyObject_Size(m, u)
	a = m.M
	if cn == -1 {
		n = g
		o = h
		p = cm
		q = j
		r = d
		s = b
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, cn)
	a = m.M
	if t == 0 {
		n = g
		o = h
		p = cm
		q = j
		r = d
		s = b
		goto a
	}
	eZ = m.G5
	if t == eZ {
		goto Z
	}
	bm = 0
	if b == t {
		x = bm
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G33
	if co != e0 {
		goto a2
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(bn) {
		goto a3
	}
	cp = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_lt(ah, base.F64_convert_i32_s(e1*(cp-bn&3))) != 0 {
		x = cp
		goto c
	}
C:
	x = 0
c:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if x == 0 {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	if bu == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if fe == 0 {
		goto ab
	}
	cG = 142
	cH = m.G5
	aq = m.Env.PySlice_New(m, b, cH, cH)
	a = m.M
	if aq == 0 {
		n = g
		o = h
		p = cG
		q = j
		r = d
		s = b
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	B = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, u, aq)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	if B == 0 {
		n = g
		o = h
		p = cG
		q = j
		r = d
		s = b
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cK <= aQ {
		goto ad
	}
	if aQ <= cK>>1 {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aQ + 1
	fg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aQ<<2))) = B
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[5])))
	cO = m.Env.PyUnicode_Join(m, fo, j)
	a = m.M
	if cO == 0 {
		goto a6
	}
	az = g
	aA = h
	d4 = cO
	aB = j
	aC = d
	aD = b
	goto I
aG:
	ci = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ci != 0 {
		k = ci
		y = l
		goto aI
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto i
	}
	eW = m.G25
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = Fn503(m, cj, eX)
	a = m.M
	if eY != 0 {
		goto a7
	}
	a2 = 0
	a3 = g
	a4 = h
	a5 = 131
	a6 = d
	a7 = b
	a8 = i
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(bk))) = ch + 1
	bl = bk
	goto O
aH:
	if ce <= l {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+16+l<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cg {
		bl = bj
		goto O
	}
	ch = cg
	bk = bj
	goto N
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ae:
	aW = g
	aX = h
	aY = 141
	aZ = d
	a0 = b
	a1 = t
	goto n
o:
	x = int32(uint32(aP) >> 31)
	goto c
E:
	if ap == 0 {
		x = bm
		goto c
	}
	if am&2 != 0 {
		goto a8
	}
	cC = ap
a9:
	aP = cC
	goto o
ba:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ap = fc - fd
	goto E
p:
	if ao < 0 {
		goto ae
	}
	x = ao
	goto c
Z:
	fa = m.Env.PyObject_RichCompare(m, b, t, int32(0))
	a = m.M
	fb = Fn586(m, fa)
	a = m.M
	ao = fb
	goto p
a2:
	e7 = m.G34
	if co != e7 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if am != bo {
		goto bb
	}
	an = int32(uint32(am) >> 3)
bc:
	if an == 0 {
		x = bm
		goto c
	}
	if an == 1 {
		goto ba
	}
	cA = an<<2 + 8
	bq = t + cA
	br = b + cA
	bs = an
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(br)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = e8 - e9
	if uint32(bs) < 2 {
		ap = bt
		goto E
	}
	cB = -4
	if bt == 0 {
		bq = bq + cB
		br = br + cB
		bs = bs + -1
		goto bd
	}
	ap = bt
	goto E
a3:
	if uint64(base.I64_reinterpret_f64(ah)<<1) < 18437736874454810624 {
		goto be
	}
	if base.F64_lt(ah, float64(0)) == 0 {
		goto C
	}
	x = 1
	goto c
be:
	cq = bn & 3
	if base.F64_ge(ah, float64(0)) == 0 {
		goto bf
	}
	cr = 1
	if uint32(cr) < uint32(cq) {
		goto C
	}
	if base.F64_lt(ah, float64(1.073741824e+09)) != 0 {
		x = cr
		goto c
	}
bg:
	cs = 0
	A = m.Env.PyObject_RichCompare(m, b, t, cs)
	a = m.M
	if A == cs {
		goto ae
	}
	e2 = m.G12
	if A == e2 {
		goto af
	}
	e3 = m.G11
	if A == e3 {
		goto af
	}
	e4 = m.G5
	if A != e4 {
		goto bh
	}
af:
	e5 = m.G12
	aO = base.B2i32(A == e5)
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		ao = aO
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		ao = aO
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ao = aO
	goto p
bf:
	if cq == 0 {
		x = 1
		goto c
	}
	if base.F64_gt(ah, float64(-1.073741824e+09)) != 0 {
		goto C
	}
	goto bg
bh:
	e6 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aO = e6
	goto bi
bb:
	cv = 3
	bp = am & cv
	cw = bo & cv
	if !(uint32(bp) <= uint32(cw)) {
		aP = -1
		goto o
	}
	if !(uint32(cw) <= uint32(bp)) {
		aP = 1
		goto o
	}
	cx = 3
	cy = int32(uint32(am) >> (uint(cx) % 32))
	cz = (cy - int32(uint32(bo)>>(uint(cx)%32))) * (1 - bp)
	if cz != 0 {
		aP = cz
		goto o
	}
	an = cy
	goto bc
a8:
	cC = 0 - ap
	goto a9
ab:
	fi = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fi
	fj = m.G1
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+58379, c+64)
	a = m.M
	n = g
	o = h
	p = 142
	q = j
	r = d
	s = b
	goto a
ad:
	fh = m.Env.PyList_Append(m, j, B)
	a = m.M
	if fh != -1 {
		goto a5
	}
	a2 = 0
	a3 = g
	a4 = h
	a5 = 142
	a6 = d
	a7 = b
	a8 = B
	goto m
a6:
	n = g
	o = h
	p = 144
	q = j
	r = d
	s = b
	goto a
ag:
	goto aY
S:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	e = c9
	f = da
	goto j
aK:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto bj
	}
	E = k
	F = g
	G = h
	H = 131
	I = d
	J = b
	K = i
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2 + 1
	as = c1
	at = bx
	goto R
bk:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cZ + 1
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= c0 {
		as = aS
		at = bw
		goto R
	}
	c1 = aS
	bx = bw
	c2 = c0
	goto Q
P:
	if ar < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	fs = m.G1
	ft = m.G24
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+94881, c+16)
	a = m.M
	E = k
	F = g
	G = h
	H = 131
	I = d
	J = b
	K = i
	goto e
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cV == 2 {
		goto bk
	}
	ar = cV
	goto P
bm:
	cW = 131
	if ar < 0 {
		E = k
		F = g
		G = h
		H = cW
		I = d
		J = b
		K = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	cX = m.G1
	if ar == 1 {
		goto bn
	}
	cY = 24961
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cX + cY
	fw = m.G24
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cX+48057, c+32)
	a = m.M
	E = k
	F = g
	G = h
	H = cW
	I = d
	J = b
	K = i
	goto e
bn:
	cY = 95378
	goto bo
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	C = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if C == 0 {
		dN = 0
		goto ag
	}
	au = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		dN = 1
		goto ag
	}
	fA = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	fB = Fn578(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		aU = au
		aV = w
		goto W
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		e = C
		f = au
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		e = C
		f = au
		goto j
	}
	c9 = C
	da = au
	db = w
	goto S
aM:
	fP = m.Env.PyObject_RichCompare(m, f, dg, int32(2))
	a = m.M
	dm = Fn586(m, fP)
	a = m.M
	if 0 <= dm {
		goto bp
	}
	L = e
	N = f
	O = 132
	P = d
	Q = b
	R = i
	goto d
aO:
	if bz == 0 {
		goto bq
	}
	if av&64 != 0 {
		goto br
	}
	dk = 28
bs:
	dl = f + dk
bt:
	fO = *(*int32)(unsafe.Add(a, uint32(dl)))
	aw = fO
	goto k
aP:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	aw = fM
	goto k
aN:
	if bz == 0 {
		goto bu
	}
	if av&64 != 0 {
		goto bv
	}
	dj = 28
bw:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f+dj))))
	aw = fI
	goto k
aQ:
	di = 20
	goto aR
bu:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	aw = fK
	goto k
bv:
	dj = 20
	goto bw
bq:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dl = fN
	goto bt
br:
	dk = 20
	goto bs
bp:
	if dm == 0 {
		g = e
		h = f
		l = y
		goto b
	}
	goto T
aS:
	dq = Fn589(m, b, d)
	a = m.M
	if !(0 <= dq) {
		L = e
		N = f
		O = 136
		P = d
		Q = b
		R = i
		goto d
	}
	if dq == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if bA == 0 {
		goto ai
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if fT == 0 {
		goto ai
	}
	ds = 137
	fU = m.G5
	ax = m.Env.PySlice_New(m, b, d, fU)
	a = m.M
	if ax == 0 {
		L = e
		N = f
		O = ds
		P = d
		Q = b
		R = i
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	D = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, u, ax)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	if D == 0 {
		L = e
		N = f
		O = ds
		P = d
		Q = b
		R = i
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv <= aT {
		goto ak
	}
	if aT <= dv>>1 {
		goto ak
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dw + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aT + 1
	fW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fW+aT<<2))) = D
by:
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = m.G34
	f4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[6])))
	if dz != f3 {
		goto bz
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bB&1 == 0 {
		goto bA
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dA {
		ay = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA + 1
	ay = ad
al:
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	ge = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < dH {
		goto bB
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = dH + 1
bB:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	gg = m.G5
	if 1073741823 < dI {
		d = gg
		g = e
		h = f
		l = y
		b = ay
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	dK = m.G5
	if dJ != 0 {
		d = dK
		g = e
		h = f
		l = y
		b = ay
		goto b
	}
	dL = dK
	dM = ay
	goto aU
ai:
	fY = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	fZ = m.G1
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+58379, c)
	a = m.M
	L = e
	N = f
	O = 137
	P = d
	Q = b
	R = i
	goto d
ak:
	fX = m.Env.PyList_Append(m, j, D)
	a = m.M
	if fX != -1 {
		goto by
	}
	E = D
	F = e
	G = f
	H = 137
	I = d
	J = b
	K = i
	goto e
g:
	if ae != 0 {
		ay = ae
		goto al
	}
	L = e
	N = f
	O = 138
	P = d
	Q = b
	R = i
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bD
	}
	dE = dD
bE:
	gd = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	ae = gd
	goto g
bz:
	ga = m.G33
	if dz != ga {
		goto bF
	}
	gp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gb = m.Env.PyFloat_FromDouble(m, base.F64_add(gp, float64(1)))
	a = m.M
	ae = gb
	goto g
bA:
	dB = bB & 2
	dC = int32(uint32(bB) >> 3)
	if dC == 1 {
		goto bC
	}
	if dC != 2 {
		goto bG
	}
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ei = gm<<30 | gn
	if dB != 0 {
		goto bH
	}
	ej = ei
bI:
	f5 = m.Env.PyLong_FromLongLong(m, ej+1)
	a = m.M
	ae = f5
	goto g
bG:
	f6 = m.G34
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	ae = f9
	goto g
bH:
	ej = 0 - ei
	goto bI
bF:
	gc = m.Env.PyNumber_Add(m, e, ad)
	a = m.M
	ae = gc
	goto g
bD:
	dE = 0 - dD
	goto bE
a0:
	dR = 95378
	goto a1
aV:
	a2 = 0
	a3 = L
	a4 = N
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	goto m
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d1, b, c, d2, d3, bk, d4, d5, d6, bl, d7, aN, d8, T, bm int32
	var bn, d9, ea, eb, aO, bo, bp, bq, ec, ed, aP, aQ, aR, ee, br, ef int32
	var eg, bs, bt, bu, eh, U, ei, bv, bw, bx, z, by, ej, ek, el, em int32
	var en, C, bz, bA, bB, bC, bD, av, bE, bF, aS, bG, bH, bI, bJ, eo int32
	var j, aT, bK, ep, eq, er, bL, es, et, eu, V, ev, ew, ex, ey, aw int32
	var W, ez, aU, A, eA, bM, aV, bN, aW, bO, eB, X, Y, Z, B, bP int32
	var eC, eD, eE, eF, eG, aa, bQ, bR, bS, bT, bU, bV, aX, bW, bX, ab int32
	var ac, ad, bY, bZ, b0, b1, b2, b3, d, e, f, ax, eH, eI, eJ, b4 int32
	var ae, b5, b6, eK, eL, u, eM, eN, aY, aZ, b7, b8, b9, ca, af, a0 int32
	var cb, cc, eO, cd, ce, cf, ay, eP, cg, eQ, eR, D, eS, ch, ci, cj int32
	var eT, eU, eV, az, ag, eW, eX, i, eY, eZ, v, e0, e1, a1, a2, ck int32
	var cl, cm, cn, co, ah, a3, cp, e2, e3, ai, cq, cr, e4, e5, a4, a5 int32
	var cs, ct, cu, cv, aj, cw, a6, cx, e6, ak, cy, cz, cA, cB, a7, cC int32
	var cD, cE, e7, e8, e9, E, F, G, H, cF, fa, w, fb, fc, a8, a9 int32
	var cG, cH, cI, cJ, al, I, cK, cL, fd, fe, ff, am, cM, cN, cO, cP int32
	var ba, cQ, cR, cS, cT, bb, cU, cV, cW, an, ao, bc, cX, cY, cZ, aA int32
	var c0, c1, c2, aB, c3, c4, c5, aC, c6, c7, c8, aD, c9, da, db, dc int32
	var dd, de, df, fg, fh, fi, k, l, n, o, p, q, J, K, L, N int32
	var r, O, aE, dg, dh, di, dj, dk, s, bd, fj, dl, dm, be, dn, ap int32
	var do, bf, dp, aq, ar, dq, bg, dr, ds, dt, du, aF, dv, dw, dx, dy int32
	var dz, dA, P, aG, aH, fk, fl, aI, dB, dC, dD, dE, dF, dG, bh, Q int32
	var dH, as, at, au, dI, aJ, dJ, dK, dL, dM, dN, dO, g, h, aK, dP int32
	var dQ, x, y, aL, dR, dS, aM, dT, dU, fm, dV, dW, dX, dY, fn, R int32
	var S, fo, dZ, d0 int32
	var bi, bj int64
	_ = fl
	t = 0
	d1 = m.G0
	b = d1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
		dZ = b
		d0 = t
	}
aq:
	m.G0 = dZ + 48
	return d0
g:
	fo = *(*int32)(unsafe.Add(a, uint32(S)+44))
	dZ = S
	d0 = fo
	goto aq
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn662(m, l0)
	a = m.M
	S = R
	goto g
d:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		R = b
		goto e
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = dY + 1
	R = b
	goto e
H:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto d
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dR {
		goto i
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dS
	if dS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM == 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if fm == 0 {
		R = b
		goto e
	}
	dV = m.G1
	Fn758(m)
	a = m.M
	Fn649(m, dV+82336, y, dV+1288)
	a = m.M
	R = b
	goto e
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == 0 {
		x = g
		y = h
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		x = g
		y = h
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		x = g
		y = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	x = g
	y = h
	goto c
I:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aJ == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	if at == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	if au == 0 {
		g = Q
		h = as
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		g = Q
		h = as
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		g = Q
		h = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	g = Q
	h = as
	goto a
f:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	if r == aE {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	dk = *(*int32)(unsafe.Add(a, uint32(O)+92))
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = bd
	if s == bd {
		goto ar
	}
	fj = m.G5
	if s != fj {
		goto as
	}
ar:
	if s == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	dp = 0
	aq = dp
	ar = dp
	dq = bd
at:
	Fn759(m, O, b+28, b+24, b+20)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dq
	if aF == dt {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto p
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aH == 0 {
		goto K
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if fk == P {
		goto K
	}
	fl = m.Env.PyException_SetTraceback(m, aH, P)
	a = m.M
K:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = aH
	if aI == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	if P == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	Q = O
	dH = J
	as = K
	at = L
	au = N
	goto I
b:
	q = k
	J = l
	K = n
	L = o
	N = p
	r = 0
	goto f
au:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	fh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto g
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == cZ {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC == c5 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = cW
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	if aD == c9 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if ao == 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dW = ao
		goto H
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		w = E
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cF + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = fa
av:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = m.G21
	if fb == fc {
		goto aw
	}
	al = w
	I = 0
	cK = b | 4
	cL = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ff
	am = Fn679(m, al, cK, cL)
	a = m.M
	if I == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	ba = 0
	cQ = 101
	if am == ba {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	cR = Fn778(m, l0, am, b+44)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto O
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	if cR == 1 {
		goto au
	}
	if cR != 0 {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cW = F
	an = G
	ao = H
	goto L
C:
	ax = 0
	Fn632(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn632(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = Fn784(m, l1, eI)
	a = m.M
	if eJ != 0 {
		goto ay
	}
	Q = l1
	dH = d
	as = 95
	at = e
	au = f
	goto I
az:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y
	Fn672(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto g
Q:
	if ac == 0 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	if ab == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ad == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto d
	}
	dW = ad
	goto H
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j != 0 {
		goto aB
	}
	x = l1
	y = 88
	goto c
h:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		R = b
		goto e
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bJ + 1
	R = b
	goto e
R:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = m.Env.PySequence_Contains(m, ei, U)
	a = m.M
	if 0 <= bv {
		goto aC
	}
	g = l1
	h = 79
	goto a
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bj
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eh
	if l2 != 0 {
		cW = bs
		an = bt
		ao = bu
		goto L
	}
	k = 0
	l = bs
	n = 101
	o = bt
	p = bu
	goto b
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bi
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bi
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	if l2 != 0 {
		goto aD
	}
	k = 0
	l = aP
	n = 100
	o = aQ
	p = aR
	goto b
an:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 != 0 {
		ab = bo
		ac = bp
		ad = bq
		goto Q
	}
	d = bo
	e = bp
	f = bq
	goto C
am:
	if l2 != 0 {
		goto h
	}
	g = l1
	h = 80
	goto a
al:
	d3 = m.G5
	if l2 == d3 {
		goto aE
	}
	bk = 78
	if l2 == 0 {
		g = l1
		h = bk
		goto a
	}
	d4 = m.G1
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+56311)
	a = m.M
	g = l1
	h = bk
	goto a
aE:
	bl = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	aN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aN, d8)
	a = m.M
	if T == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = T
	goto R
aF:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto S
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bn, ea)
	a = m.M
	if eb != 0 {
		goto aH
	}
	x = l1
	y = 79
	goto c
S:
	aO = Fn652(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	if aO != 0 {
		U = aO
		goto R
	}
	x = l1
	y = 79
	goto c
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aD:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		E = l2
		F = aP
		G = aQ
		H = aR
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	E = l2
	F = aP
	G = aQ
	H = aR
	goto A
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if bv != 0 {
		goto aA
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = el
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	C = m.Env.PyObject_VectorcallMethod(m, en, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto U
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if C == 0 {
		g = l1
		h = 80
		goto a
	}
	bB = Fn778(m, l0, C, b+44)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if bB == 1 {
		goto aJ
	}
	if bB != 0 {
		x = l1
		y = 80
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto g
aB:
	aT = 88
	bK = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[10])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[11])))
	er = m.Env.PyDict_SetItem(m, j, ep, eq)
	a = m.M
	if er < 0 {
		g = l1
		h = aT
		goto a
	}
	bL = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[12])))
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[13])))
	eu = m.Env.PyDict_SetItem(m, j, es, et)
	a = m.M
	if eu < 0 {
		g = l1
		h = aT
		goto a
	}
	V = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	aw = Fn646(m, V+640884, 8, ev, c, ew, ex, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	if aw == 0 {
		g = l1
		h = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = j
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	if W == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aU = ez
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	if A == 0 {
		goto aL
	}
	eA = m.G5
	if A != eA {
		goto aM
	}
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bM != 0 {
		aU = bM
		goto aK
	}
	aV = 0
	X = aV
	Y = aV
	Z = aV
aN:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bP + 1
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	aa = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483644), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	if aa == bS {
		d = X
		e = Y
		f = Z
		goto C
	}
	bT = Fn778(m, l0, aa, b+44)
	a = m.M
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bT == 1 {
		goto az
	}
	if bT != 0 {
		d = X
		e = Y
		f = Z
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = X
	ac = Y
	ad = Z
	goto Q
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
aQ:
	eB = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	X = A
	Y = aW
	Z = eB
	goto aN
ay:
	b4 = m.G1
	Fn649(m, b4+82038, 95, b4+1288)
	a = m.M
	Fn759(m, l1, b+36, b+40, b+32)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	b6 = 97
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[17])))
	u = Fn643(m, eL)
	a = m.M
	if u == 0 {
		k = 0
		l = d
		n = b6
		o = e
		p = f
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G21
	if eM == eN {
		goto aS
	}
	af = u
	a0 = 0
	cb = b + 4
	cc = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	cd = Fn679(m, af, cb, cc)
	a = m.M
	Fn632(m, a0)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	ay = 0
	if cd != 0 {
		goto aU
	}
	q = 0
	J = d
	K = b6
	L = e
	N = f
	r = ay
	goto f
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b7 + 1
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8 + 1
aW:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aa
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	af = aY
	a0 = aZ
	cb = b
	cc = 2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	eP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eP != 0 {
		goto ab
	}
	cg = 98
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[18])))
	D = Fn643(m, eR)
	a = m.M
	if D != 0 {
		goto aX
	}
	q = 0
	J = d
	K = cg
	L = e
	N = f
	r = ay
	goto f
aY:
	ag = 100
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[19])))
	i = Fn643(m, eX)
	a = m.M
	if i != 0 {
		goto aZ
	}
	q = 0
	J = d
	K = ag
	L = e
	N = f
	r = ay
	goto f
ab:
	eT = m.Env.PyThreadState_Get(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn680(m, eT, eU, ae, eV)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	k = az
	l = d
	n = 99
	o = e
	p = f
	goto b
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = m.Env.PyObject_IsInstance(m, eS, D)
	a = m.M
	if ch == -1 {
		q = 0
		J = d
		K = cg
		L = e
		N = f
		r = D
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if ch != 0 {
		goto aY
	}
	goto ab
aZ:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[20])))
	v = Fn643(m, eZ)
	a = m.M
	if v == 0 {
		q = i
		J = d
		K = ag
		L = e
		N = f
		r = ay
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e1 = m.G21
	if e0 == e1 {
		goto a0
	}
	co = b + 4
	ah = v
	a3 = 0
	cp = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e3
	ai = Fn679(m, ah, co, cp)
	a = m.M
	Fn632(m, a3)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if ai == 0 {
		k = i
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e5 = m.G21
	if e4 == e5 {
		goto a2
	}
	aj = i
	cw = b + 4
	a6 = 0
	cx = -2147483646
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	ak = Fn679(m, aj, cw, cx)
	a = m.M
	Fn632(m, a6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cA {
		goto af
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB
	if cB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	a7 = 0
	if ak == a7 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	cC = Fn778(m, l0, ak, b+44)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	if cC == 1 {
		goto a4
	}
	if cC != 0 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = e7
	F = d
	G = e
	H = f
	goto A
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ck + 1
a5:
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + 1
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	co = b
	ah = a1
	a3 = a2
	cp = 3
	goto a1
a2:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	aj = a4
	cw = b
	a6 = a5
	cx = 3
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto g
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cH {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cH + 1
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	al = a8
	I = a9
	cK = b
	cL = 4
	goto ax
as:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dn + 1
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ap != 0 {
		goto bc
	}
	bf = 0
ak:
	aq = bf
	ar = be
	dq = s
	goto at
bc:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		bf = ap
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = do + 1
	bf = ap
	goto ak
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, dg, b, aE, aF, dh, di, dj, aT, dk, aU, dl, aV, S, aW, dm int32
	var aX, dn, aY, B, d, do, X, aG, aZ, dp, dq, dr, ds, dt, Y, a0 int32
	var a1, aH, du, dv, dw, dx, a2, dy, a3, dz, dA, dB, dC, dD, a4, a5 int32
	var dE, al, dF, dG, dH, a6, dI, a7, dJ, aI, dK, Z, a8, a9, dL, dM int32
	var dN, dO, dP, ba, w, dQ, dR, aJ, aK, bb, bc, bd, be, aa, T, bf int32
	var bg, bh, t, bi, bj, bk, bl, dS, dT, dU, dV, dW, bm, bn, dX, bo int32
	var bp, bq, br, bs, bt, bu, dY, aL, bv, dZ, d0, bw, d1, d2, am, aM int32
	var d3, bx, d4, c, d5, d6, by, d7, bz, d8, d9, o, ea, ab, eb, ac int32
	var ec, ed, aN, ee, ef, eg, bA, eh, x, ei, ej, ek, el, em, aO, bB int32
	var bC, en, eo, ad, bD, bE, ep, an, eq, bF, er, es, k, et, bG, eu int32
	var ev, ew, ex, bH, ey, ez, bI, eA, eB, l, eC, bJ, eD, eE, eF, eG int32
	var bK, eH, bL, E, bM, eI, bN, eJ, bO, eK, eL, y, eM, ae, bP, bQ int32
	var bR, bS, F, bT, eN, bU, eO, bV, eP, eQ, z, eR, af, ag, p, eS int32
	var bW, eT, bX, eU, e, eV, eW, eX, eY, bY, bZ, b0, b1, eZ, b2, e0 int32
	var b3, e1, e2, u, ah, G, s, b4, b5, b6, b7, b8, e3, e4, e5, e6 int32
	var q, ao, b9, ca, cb, e7, e8, j, cc, aP, cd, ce, cf, e9, fa, cg int32
	var fb, ch, fc, ci, fd, fe, A, ff, cj, fg, ck, fh, fi, n, cl, cm int32
	var fj, fk, fl, fm, cn, co, cp, cq, cr, H, cs, ct, cu, fn, fo, C int32
	var cv, cw, fp, cx, fq, cy, fr, fs, v, cz, cA, ft, cB, fu, cC, fv int32
	var fw, cD, fx, fy, fz, fA, cE, D, cF, cG, ai, aQ, r, fB, fC, fD int32
	var ap, cH, cI, cJ, cK, I, J, K, L, cL, cM, N, O, P, Q, R int32
	var cN, cO, aq, ar, as, at, au, aR, f, g, h, i, cP, U, V, W int32
	var aj, cQ, cR, cS, cT, cU, cV, av, cW, cX, aw, cY, cZ, ax, c0, c1 int32
	var ay, c2, c3, az, c4, c5, aA, c6, c7, aB, c8, c9, aC, da, db, aD int32
	var dc, dd, de, ak int32
	var df, fE, fF, fG int64
	_, _, _ = dt, dx, dH
	aS = 0
	dg = m.G0
	b = dg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	aE = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == aS {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto d
	}
	if aF == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	dh = m.G1
	di = Fn1066(m, l3, l1+l2<<2, b+64, b+96, 0, aF, dh+62918)
	a = m.M
	if -1 < di {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Y = dj
an:
	if Y == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	de = m.G1
	Fn969(m, de+62899, 281, de+4316)
	a = m.M
	ak = 0
h:
	m.G0 = b + 128
	return ak
s:
	if V == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto t
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto E
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		ak = W
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c4 {
		ak = W
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c5
	if c5 != 0 {
		ak = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ak = W
	goto h
a:
	cP = m.G1
	Fn969(m, cP+62899, i, cP+4316)
	a = m.M
	U = f
	V = g
	W = 0
	aj = h
	goto s
F:
	dI = m.G5
	if a6 != 0 {
		c = dI
		goto i
	}
	a7 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[25])))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	dK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aI, dK)
	a = m.M
	if Z == 0 {
		goto ao
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		w = Z
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
	w = Z
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dR = m.G21
	if dQ == dR {
		goto ap
	}
	aa = w
	T = 0
	bf = b + 68
	bg = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bh = 0
	t = Fn965(m, aa, bf, bg, bh)
	a = m.M
	if T == bh {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	dS = m.G5
	if t == 0 {
		aR = dS
		goto A
	}
	dT = m.G12
	if t == dT {
		goto I
	}
	dU = m.G11
	if t == dU {
		goto I
	}
	dV = m.G5
	if t != dV {
		goto ar
	}
I:
	dW = m.G12
	bo = base.B2i32(t == dW)
as:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if bo == 0 {
		goto at
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		c = br
		goto i
	}
	bt = m.G5
	bu = bs + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	am = bt
	aM = bu
au:
	if 1073741823 < aM {
		c = am
		goto i
	}
	d3 = m.G5
	bx = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = bx
	if bx != 0 {
		c = am
		goto i
	}
	d4 = m.G5
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	c = am
i:
	d5 = m.G5
	if B != d5 {
		e = B
		goto K
	}
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto av
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	o = d8
aw:
	ea = m.G5
	ab = 0
	if o != 0 {
		goto ax
	}
	f = ab
	g = c
	h = ea
	i = 297
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 62918
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 24961
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, al+94797, b+16)
	a = m.M
	goto d
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
az:
	dy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < a3 {
		goto aA
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = a3 + 1
aA:
	dA = m.G12
	if S == dA {
		goto L
	}
	dB = m.G11
	if S == dB {
		goto L
	}
	dC = m.G5
	if S != dC {
		goto aB
	}
L:
	dD = m.G12
	a6 = base.B2i32(S == dD)
	goto F
C:
	if l2 != 0 {
		goto D
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 62918
	du = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, aH+84514, b)
	a = m.M
	goto d
am:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		S = aT
		goto aC
	}
	dk = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aU {
		goto aD
	}
	dl = m.G12
	*(*int32)(unsafe.Add(a, uint32(dl))) = aU + 1
aD:
	aV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	S = aV
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 0 {
		B = aW
		goto aE
	}
	dm = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aX {
		goto aF
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aX + 1
aF:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	B = aY
aE:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d != 0 {
		goto aG
	}
	aG = b + 64
M:
	aZ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aG)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 62918
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, aZ+84514, b+48)
	a = m.M
	Y = d
	goto an
aG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if do == 0 {
		aG = b + 64 | 4
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		goto ay
	}
	aG = b + 64 | 8
	goto M
aB:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dE = m.G5
	if a4 <= a5 {
		a6 = a5
		goto F
	}
	f = a4
	g = dE
	h = B
	i = 292
	goto a
A:
	f = 0
	g = aR
	h = B
	i = 293
	goto a
j:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = aq
	g = ar
	h = at
	i = au
	goto a
e:
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		f = N
		g = O
		h = Q
		i = R
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if cO != 0 {
		f = N
		g = O
		h = Q
		i = R
		goto a
	}
	aq = N
	ar = O
	as = P
	at = Q
	au = R
	goto j
ao:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.G5
	dO = m.Env.PyErr_GivenExceptionMatches(m, a9, dM)
	a = m.M
	if dO == 0 {
		aR = dN
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	dP = m.G5
	ba = Fn972(m, aI)
	a = m.M
	if ba == 0 {
		aR = dP
		goto A
	}
	w = ba
	goto G
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	aa = aJ
	T = aK
	bf = b + 64
	bg = 2
	goto aq
ar:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	dX = m.G5
	if bm <= bn {
		bo = bn
		goto as
	}
	N = bm
	O = dX
	P = t
	Q = B
	R = 293
	goto e
at:
	dY = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[28])))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		bw = aL
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28])))
	bw = d0
aK:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	am = bw
	aM = d2
	goto au
f:
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cL {
		f = I
		g = c
		h = K
		i = L
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	if cM == 0 {
		aq = I
		ar = c
		as = J
		at = K
		au = L
		goto j
	}
	f = I
	g = c
	h = K
	i = L
	goto a
K:
	eV = m.G12
	if c == eV {
		goto O
	}
	eW = m.G11
	if c == eW {
		goto O
	}
	eX = m.G5
	if c != eX {
		goto aL
	}
O:
	eY = m.G12
	b0 = base.B2i32(c == eY)
aM:
	if b0 == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		G = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	G = c
g:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto aO
	}
	I = 0
	J = G
	K = e
	L = 302
	goto f
av:
	d9 = m.Env.PyObject_GetAttr(m, d, by)
	a = m.M
	o = d9
	goto aw
ax:
	eb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[28])))
	ec = m.G5
	if ac != ec {
		goto aP
	}
	ed = m.G5
	if o != ed {
		goto k
	}
	ad = 1
l:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if ad == 0 {
		goto aQ
	}
	eq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[29])))
	if an == 0 {
		goto aR
	}
	er = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	k = er
aS:
	et = m.G5
	bG = 296
	if k == 0 {
		f = ab
		g = c
		h = et
		i = bG
		goto a
	}
	eu = m.G12
	if k == eu {
		goto Q
	}
	ev = m.G11
	if k == ev {
		goto Q
	}
	ew = m.G5
	if k != ew {
		goto aT
	}
Q:
	ex = m.G12
	bS = base.B2i32(k == ex)
aU:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS != 0 {
		goto aV
	}
	if 1073741823 < F {
		goto R
	}
	bT = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	eN = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[30])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bV == 0 {
		goto aW
	}
	eP = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	z = eP
aX:
	eR = m.G5
	if z == 0 {
		f = ab
		g = c
		h = eR
		i = bG
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	if af == 1073741823 {
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af == 0 {
		ag = z
		goto m
	}
	p = z
b:
	eS = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bW {
		goto S
	}
	eT = m.G5
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = bX
	if bX != 0 {
		goto S
	}
	eU = m.G5
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
S:
	e = p
	goto K
aY:
	eo = m.Env.PyUnicode_Equal(m, o, ac)
	a = m.M
	ad = base.B2i32(eo != 0)
	goto l
k:
	bA = 297
	eh = m.G5
	x = m.Env.PyObject_RichCompare(m, o, ac, int32(2))
	a = m.M
	if x != 0 {
		goto aZ
	}
	N = 0
	O = c
	P = o
	Q = eh
	R = bA
	goto e
aP:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ee = m.G33
	if aN == ee {
		goto k
	}
	ef = m.G34
	if aN != ef {
		goto a0
	}
	if o != ac {
		goto k
	}
	ad = 1
	goto l
a0:
	eg = m.G20
	if aN != eg {
		goto k
	}
	if o != ac {
		goto aY
	}
	ad = 1
	goto l
aZ:
	ei = m.G12
	if x == ei {
		goto T
	}
	ej = m.G11
	if x == ej {
		goto T
	}
	ek = m.G5
	if x != ek {
		goto a1
	}
T:
	el = m.G12
	aO = base.B2i32(x == el)
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	en = m.G5
	if 0 <= aO {
		ad = aO
		goto l
	}
	N = 0
	O = c
	P = o
	Q = en
	R = bA
	goto e
a1:
	em = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aO = em
	goto a2
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	p = ag
	goto b
V:
	I = 0
	J = bP
	K = bQ
	L = bR
	goto f
aQ:
	ez = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[31])))
	if an == 0 {
		goto a3
	}
	eA = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	l = eA
a4:
	eC = m.G5
	bJ = 298
	if l == 0 {
		f = ab
		g = c
		h = eC
		i = bJ
		goto a
	}
	eD = m.G12
	if l == eD {
		goto W
	}
	eE = m.G11
	if l == eE {
		goto W
	}
	eF = m.G5
	if l != eF {
		goto a5
	}
W:
	eG = m.G12
	bL = base.B2i32(l == eG)
a6:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if bL != 0 {
		goto a7
	}
	if 1073741823 < E {
		goto X
	}
	bM = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eI = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[30])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bO == 0 {
		goto a8
	}
	eK = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	y = eK
a9:
	eM = m.G5
	if y == 0 {
		f = ab
		g = c
		h = eM
		i = bJ
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		p = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
	if ae == 1073741823 {
		p = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae == 0 {
		ag = y
		goto m
	}
	p = y
	goto b
aR:
	es = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	k = es
	goto aS
aT:
	bH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ey = m.G5
	if 0 <= bH {
		bS = bH
		goto aU
	}
	bP = k
	bQ = ey
	bR = 296
	goto V
a3:
	eB = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	l = eB
	goto a4
a5:
	bK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	eH = m.G5
	if 0 <= bK {
		bL = bK
		goto a6
	}
	bP = l
	bQ = eH
	bR = 298
	goto V
a7:
	if 1073741823 < E {
		p = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	if E == 1073741823 {
		p = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		p = l
		goto b
	}
	ag = l
	goto m
a8:
	eL = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	y = eL
	goto a9
aV:
	if 1073741823 < F {
		p = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	if F == 1073741823 {
		p = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		p = k
		goto b
	}
	ag = k
	goto m
aW:
	eQ = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	z = eQ
	goto aX
aL:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aM
	}
	f = bY
	g = c
	h = e
	i = 302
	goto a
Y:
	f = 0
	g = c
	h = e
	i = 302
	goto a
aN:
	eZ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[27])))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if b3 == 0 {
		goto ba
	}
	e1 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	u = e1
bb:
	if u == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		G = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	if ah == 1073741823 {
		G = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		G = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	G = u
	goto g
ba:
	e2 = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	u = e2
	goto bb
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if b7 == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto Z
	}
	e3 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, X, s)
	a = m.M
	q = e3
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if q == 0 {
		goto bd
	}
	if 1073741823 < ao {
		goto ab
	}
	b9 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ca + 1
be:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	j = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto B
	}
	aP = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		ce = aP
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd
bf:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if j != 0 {
		goto bg
	}
	f = 0
	g = c
	h = e
	i = 302
	goto a
Z:
	if b6 == 0 {
		goto bh
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if e4 != 0 {
		e5 = Fn977(m, X, s)
		a = m.M
		q = e5
		goto aa
	}
bh:
	e6 = Fn978(m, X, s)
	a = m.M
	q = e6
	goto aa
bi:
	if ap <= 1073741823 {
		goto bj
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
n:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if cI <= 1073741823 {
		goto bk
	}
	U = j
	V = c
	W = j
	aj = e
	goto s
ac:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if cr != 0 {
		goto bl
	}
	if 1073741823 < H {
		goto ad
	}
	cs = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ct + 1
bm:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483647), cu)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if C != 0 {
		goto bn
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
bd:
	if 1073741823 < ao {
		goto Y
	}
	co = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	cp = 0
	cq = 302
	if co != 0 {
		f = cp
		g = c
		h = e
		i = cq
		goto a
	}
	aq = cp
	ar = c
	as = s
	at = e
	au = cq
	goto j
bg:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[34])))
	cg = m.Env.PySequence_Contains(m, j, fa)
	a = m.M
	if !(0 <= cg) {
		f = j
		g = c
		h = e
		i = 303
		goto a
	}
	if cg != 0 {
		goto n
	}
	fb = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[35])))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if ci == 0 {
		goto bo
	}
	fd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, d, ch)
	a = m.M
	A = fd
bp:
	if A != 0 {
		goto bq
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
bo:
	fe = m.Env.PyObject_GetAttr(m, d, ch)
	a = m.M
	A = fe
	goto bp
bq:
	ff = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[33])))
	fg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ck == 0 {
		goto br
	}
	fh = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, A, cj)
	a = m.M
	n = fh
bs:
	if n != 0 {
		goto bt
	}
	I = j
	J = A
	K = e
	L = 306
	goto f
br:
	fi = m.Env.PyObject_GetAttr(m, A, cj)
	a = m.M
	n = fi
	goto bs
bt:
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	fj = m.G12
	if n == fj {
		goto ag
	}
	fk = m.G11
	if n == fk {
		goto ag
	}
	fl = m.G5
	if n != fl {
		goto bu
	}
ag:
	fm = m.G12
	cr = base.B2i32(n == fm)
	goto ac
bu:
	cn = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cn {
		cr = cn
		goto ac
	}
	N = j
	O = c
	P = n
	Q = e
	R = 306
	goto e
c:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[33])))
	fD = m.Env.PyObject_SetItem(m, j, fC, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if fD < 0 {
		goto bi
	}
	if 1073741823 < ap {
		goto n
	}
	cH = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto n
ah:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aQ
	goto c
bn:
	fp = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[36])))
	fq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cy == 0 {
		goto bv
	}
	fr = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, C, cx)
	a = m.M
	v = fr
bw:
	if v != 0 {
		goto bx
	}
	N = j
	O = c
	P = C
	Q = e
	R = 306
	goto e
bl:
	if 1073741823 < H {
		r = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	if H == 1073741823 {
		r = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H == 0 {
		aQ = n
		goto ah
	}
	r = n
	goto c
bv:
	fs = m.Env.PyObject_GetAttr(m, C, cx)
	a = m.M
	v = fs
	goto bw
bx:
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto ai
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	ft = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[37])))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fu)+64))
	if cC == 0 {
		goto by
	}
	fv = m.G1
	fw = m.Env.Py_EnterRecursiveCall(m, fv+12646)
	a = m.M
	if fw != 0 {
		goto aj
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, v, cB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		D = cD
		goto ak
	}
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto aj
	}
	fy = m.G1
	fz = m.G14
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+45831)
	a = m.M
aj:
	I = j
	J = v
	K = e
	L = 306
	goto f
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		r = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
	if ai == 1073741823 {
		r = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	if ai != 0 {
		r = D
		goto c
	}
	aQ = D
	goto ah
by:
	cE = m.Env.PyObject_Call(m, v, cB, int32(0))
	a = m.M
	if cE != 0 {
		D = cE
		goto ak
	}
	I = j
	J = v
	K = e
	L = 306
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = cI + 1
	U = j
	V = c
	W = j
	aj = e
	goto s
bj:
	cJ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	cK = 306
	if cJ == 0 {
		aq = j
		ar = c
		as = r
		at = e
		au = cK
		goto j
	}
	f = j
	g = c
	h = e
	i = cK
	goto a
}
func Fn1396(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1395(m, l0, l1, 0)
	return a
}
func Fn2307(m *base.Module, l0 int32) int32 {
	a := m.M
	var dw, b, dx, aV, dy, dz, dA, aW, aX, ab, ap, aY, aZ, a0, a1, a2 int32
	var a3, aq, dB, dC, dD, dE, ar, a4, as, a5, dF, a6, at, dG, a7, dH int32
	var a8, a9, ba, bb, bc, bd, be, au, h, Q, bf, bg, av, dI, dJ, D int32
	var ac, w, dK, dL, bh, bi, dM, bj, bk, aw, R, dN, dO, ax, ad, ay int32
	var az, ae, af, aA, ag, aB, aC, dP, dQ, bl, bm, ah, dR, ai, bn, bo int32
	var dS, bp, bq, dT, aD, br, dU, bs, bt, dV, bu, bv, bw, aE, bx, by int32
	var dW, dX, dY, bz, dZ, bA, d0, bB, S, bC, bD, bE, bF, d1, d2, aF int32
	var d3, d4, d5, bG, bH, bI, bJ, bK, bL, bM, d6, d7, d8, d9, ea, aG int32
	var eb, ec, ed, ee, aH, ef, eg, bN, eh, ei, s, aI, ej, ek, el, em int32
	var en, eo, bO, ep, bP, eq, x, bQ, er, bR, E, es, et, eu, bS, bT int32
	var bU, bV, aJ, ev, ew, bW, ex, l, bX, bY, aj, bZ, F, ey, ez, eA int32
	var b0, b1, G, eB, eC, eD, b2, b3, b4, b5, b6, eE, b7, eF, y, b8 int32
	var eG, b9, H, eH, eI, eJ, ca, cb, cc, cd, ce, eK, cf, eL, z, cg int32
	var eM, ch, I, eN, eO, eP, ci, cj, ck, cl, cm, eQ, cn, eR, A, co int32
	var eS, cp, J, eT, eU, eV, cq, cr, cs, ct, cu, eW, aK, eX, B, cv int32
	var eY, cw, K, eZ, e0, e1, cx, cy, cz, cA, aL, e2, e3, e4, n, cB int32
	var cC, ak, cD, L, e5, e6, e7, cE, cF, N, e8, e9, fa, cG, cH, cI int32
	var cJ, cK, fb, T, fc, C, cL, fd, cM, O, fe, ff, fg, cN, cO, cP int32
	var cQ, i, cR, al, cS, fh, fi, fj, cT, cU, fk, fl, fm, aM, cV, fn int32
	var fo, fp, U, fq, fr, fs, ft, t, fu, V, cW, fv, fw, fx, cX, cY int32
	var j, am, cZ, fy, fz, fA, c0, fB, fC, fD, c1, fE, fF, fG, W, fH int32
	var fI, fJ, fK, u, fL, X, c2, c3, fM, fN, fO, c4, c5, k, c6, an int32
	var c7, fP, fQ, fR, c8, c9, fS, fT, fU, aN, da, fV, fW, fX, Y, fY int32
	var fZ, f0, f1, v, f2, Z, db, f3, f4, f5, dc, dd, P, de, f6, f7 int32
	var f8, df, dg, o, p, e, f, g, dh, di, q, r, aO, dj, dk, aa int32
	var aP, aQ, dl, dm, f9, ga, gb, aR, aS, dn, do, dp, dq, c, d, gc int32
	var dr, gd, ge, aT, ds, ao, gf, dt, du, gg, gh, gi, gj, gk, gl, dv int32
	var aU int32
	_, _, _, _ = dF, fu, fL, f2
	dw = m.G0
	b = dw - 256
	m.G0 = b
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[38])))
	if aV == 0 {
		goto N
	}
	if aV != l0 {
		goto O
	}
	aU = 0
l:
	m.G0 = b + 256
	return aU
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
P:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39]))) = ab
	ap = 0
	if ab != 0 {
		goto Q
	}
	c = ap
	d = 1
a:
	gc = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[38])))
	if dr == 0 {
		goto R
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[39])))
	if c^1|base.B2i32(ge == 0) != 0 {
		ao = dr
		goto S
	}
	aT = m.G1
	Fn2318(m, aT+16655, d, aT+1651)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[38])))
	if ds == 0 {
		goto e
	}
	ao = ds
S:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[38]))) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[38])))
	if gl != 0 {
		goto T
	}
	dv = -1
U:
	aU = dv
	goto l
O:
	dy = m.G1
	dz = m.G6
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+88904)
	a = m.M
	aU = -1
	goto l
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
V:
	aZ = m.G1
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40]))) = a0
	if a0 == 0 {
		c = ap
		d = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41]))) = a2
	if a2 == 0 {
		c = ap
		d = 1
		goto a
	}
	a3 = 0
	aq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[38])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	dD = m.Env.PyObject_SetAttrString(m, dB, aq+76223, dC)
	a = m.M
	if !(a3 <= dD) {
		c = a3
		d = 1
		goto a
	}
	dE = m.G7
	ar = *(*int32)(unsafe.Add(a, uint32(dE)))
	if ar&-65536 == 51314688 {
		goto W
	}
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ar) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ar)>>(uint(a4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 16660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 49329
	a5 = b + 48
	dF = m.Env.PyOS_snprintf(m, a5, int32(200), as+66380, b+a4)
	a = m.M
	a6 = 1
	at = 0
	dG = m.Env.PyErr_WarnEx(m, at, a5, a6)
	a = m.M
	if dG < at {
		c = at
		d = a6
		goto a
	}
W:
	a7 = 0
	dH = m.G1
	a8 = m.Env.PyTuple_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[42]))) = a8
	if a8 == 0 {
		c = a7
		d = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+95378, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43]))) = bb
	if bb == 0 {
		c = a9
		d = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+95378, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44]))) = be
	if be == 0 {
		c = bc
		d = 1
		goto a
	}
	au = 0
	h = m.Env.PyBytes_FromStringAndSize(m, au, int32(800))
	a = m.M
	if h == au {
		c = au
		d = 1
		goto a
	}
	Q = h + 16
	bf = 0
	bg = bf
	av = bf
X:
	dI = m.G1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+156592+av))))
	D = bg
	ac = dJ | 65280
	w = av + 1
Y:
	if ac&1 == 0 {
		goto Z
	}
	dK = m.G1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+156592+w))))
	*(*uint8)(unsafe.Add(a, uint32(Q+D))) = uint8(dL)
	bh = 1
	ae = D + bh
	af = w + bh
aa:
	if 800 <= uint32(ae) {
		goto ab
	}
	if ac&512 == 0 {
		bg = ae
		av = af
		goto X
	}
	D = ae
	ac = int32(uint32(ac) >> 1)
	w = af
	goto Y
ab:
	if af != 525 {
		goto ac
	}
	aA = 0
	ag = aA
	aB = aA
	aC = aA
ad:
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+156336+ag))))
	bl = dQ & 63
	bm = 0
	ah = m.Env.PyUnicode_DecodeUTF8(m, Q+aB, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	if ah == bm {
		ai = ah
		goto m
	}
	if uint32(aC) < 7 {
		ai = ah
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = dR
m:
	if ai != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	c = 0
	d = 1
	goto a
Z:
	bi = w + 2
	dM = m.G1
	bj = dM + 156592 + w
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	aw = bk & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if bk <= -1 {
		goto af
	}
	ax = bi
	ad = R
	ay = aw
o:
	az = ad + 3
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, Q+D, Q+(D-(ay+ad))+-3, az)
ag:
	ae = az + D
	af = ax
	goto aa
af:
	if !(base.I32_extend8_s(R) < 0) {
		ax = bi
		ad = R & 31
		ay = R<<2&384 + aw
		goto o
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+156592+w+2))))
	ax = w + 3
	ad = dO
	ay = R<<7&16256 + aw
	goto o
p:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = dp
	d = dq
	goto a
ac:
	f9 = m.G1
	ga = m.G6
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetString(m, gb, f9+64509)
	a = m.M
	aR = 0
	aS = 1
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		c = aR
		d = aS
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		c = aR
		d = aS
		goto a
	}
	dp = aR
	dq = aS
	goto p
ah:
	dT = m.G1
	aD = Q + bp
	br = m.Env.PyBytes_FromStringAndSize(m, aD, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[45]))) = br
	if br == 0 {
		goto h
	}
	dU = m.G1
	bs = 10
	bt = m.Env.PyBytes_FromStringAndSize(m, aD+bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[46]))) = bt
	if bt == 0 {
		goto h
	}
	dV = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, aD+20, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47]))) = bu
	if bu == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aE = 132
ai:
	bx = 0
	by = 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW+832148+aE)))
	dY = m.Env.PyObject_Hash(m, dX)
	a = m.M
	if dY == -1 {
		c = bx
		d = by
		goto a
	}
	bz = aE + 4
	if bz != 392 {
		aE = bz
		goto ai
	}
	dZ = m.G1
	bA = m.Env.PyLong_FromLong(m, int32(422))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[48]))) = bA
	if bA == 0 {
		c = bx
		d = by
		goto a
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bB = 1
	S = m.Env.PyTuple_Pack(m, bB, b)
	a = m.M
	if S == 0 {
		goto aj
	}
	bC = m.G1
	bD = Fn2308(m, 0, bC+667408, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		aF = bD
		goto ak
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[49])))
	aF = d2
ak:
	if aF != 0 {
		bG = aF
		goto am
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		aa = bB
		goto g
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[49])))
	bG = d5
am:
	bH = m.G1
	bI = 0
	bJ = Fn2308(m, bG, bH+667496, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[50]))) = bJ
	if bJ == bI {
		goto an
	}
	bK = m.G1
	bL = 0
	bM = Fn2308(m, bL, bK+667516, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51]))) = bM
	if bM != 0 {
		goto ao
	}
an:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 != 0 {
		goto c
	}
ao:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		goto c
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		goto c
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[52])))
	if ea == 0 {
		goto ap
	}
	aG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[38])))
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[54])))
	ee = m.Env.PyObject_SetAttr(m, eb, ec, ed)
	a = m.M
	if ee < 0 {
		goto c
	}
ap:
	aH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aH == 0 {
		goto c
	}
	ef = m.G1
	eg = m.Env.PyDict_GetItemString(m, aH, ef+16660)
	a = m.M
	if eg != 0 {
		goto aq
	}
	bN = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[38])))
	ei = m.Env.PyDict_SetItemString(m, aH, bN+16660, eh)
	a = m.M
	if ei < 0 {
		goto c
	}
aq:
	s = m.G1
	aI = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = s + 832516
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59]))) = s + 832460
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60]))) = s + 832448
	ej = Fn2309(m)
	a = m.M
	if ej < 0 {
		goto c
	}
	ek = Fn2310(m)
	a = m.M
	if ek < 0 {
		goto c
	}
	el = Fn2311(m)
	a = m.M
	if el < 0 {
		goto c
	}
	em = Fn2312(m)
	a = m.M
	if em < 0 {
		goto c
	}
	en = Fn2313(m)
	a = m.M
	if en < 0 {
		goto c
	}
	eo = Fn2314(m)
	a = m.M
	if eo < 0 {
		goto c
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	bP = 1
	eq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[62])))
	x = Fn2315(m, eq, b+48, bP)
	a = m.M
	if x == 0 {
		aa = bP
		goto g
	}
	bQ = 1
	er = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[61])))
	E = Fn2316(m, x, bR)
	a = m.M
	if E == 0 {
		o = x
		p = bQ
		goto d
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[39])))
	eu = m.Env.PyDict_SetItem(m, et, bR, E)
	a = m.M
	if eu < 0 {
		e = x
		f = bQ
		g = E
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aJ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	bW = 2
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65])))
	l = Fn2315(m, ex, b+48, bW)
	a = m.M
	if l == 0 {
		aa = bW
		goto g
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[64])))
	aj = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
	F = Fn2316(m, l, bZ)
	a = m.M
	if F == 0 {
		o = l
		p = aj
		goto d
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[39])))
	eA = m.Env.PyDict_SetItem(m, ez, bZ, F)
	a = m.M
	if eA < 0 {
		e = l
		f = aj
		g = F
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = Fn2316(m, l, bY)
	a = m.M
	if G == 0 {
		o = l
		p = aj
		goto d
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[39])))
	eD = m.Env.PyDict_SetItem(m, eC, bY, G)
	a = m.M
	if eD < 0 {
		e = l
		f = aj
		g = G
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	b6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	b7 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[67])))
	y = Fn2315(m, eF, b+48, b7)
	a = m.M
	if y != 0 {
		goto ar
	}
	c = b7
	d = 3
	goto a
ae:
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(dS+832148+ag+132))) = ai
	bp = aB + bl
	bq = aC + 1
	if bq != 62 {
		ag = ag + 4
		aB = bp
		aC = bq
		goto ad
	}
	goto ah
h:
	aP = 0
	aQ = 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		c = aP
		d = aQ
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm == 0 {
		dp = aP
		dq = aQ
		goto p
	}
	c = aP
	d = aQ
	goto a
g:
	c = 1
	d = aa
	goto a
c:
	aa = 1
	goto g
f:
	aO = 1
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		c = aO
		d = q
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		c = aO
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aO
	d = q
	goto a
b:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if g == 0 {
		aa = f
		goto g
	}
	q = f
	r = g
	goto f
d:
	e = o
	f = p
	g = 0
	goto b
ar:
	b8 = 3
	eG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[66])))
	H = Fn2316(m, y, b9)
	a = m.M
	if H == 0 {
		o = y
		p = b8
		goto d
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[39])))
	eJ = m.Env.PyDict_SetItem(m, eI, b9, H)
	a = m.M
	if eJ < 0 {
		e = y
		f = b8
		g = H
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	cf = 1
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[69])))
	z = Fn2315(m, eL, b+48, cf)
	a = m.M
	if z == 0 {
		c = cf
		d = 4
		goto a
	}
	cg = 4
	eM = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[68])))
	I = Fn2316(m, z, ch)
	a = m.M
	if I == 0 {
		o = z
		p = cg
		goto d
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[39])))
	eP = m.Env.PyDict_SetItem(m, eO, ch, I)
	a = m.M
	if eP < 0 {
		e = z
		f = cg
		g = I
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cm = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	cn = 1
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[71])))
	A = Fn2315(m, eR, b+48, cn)
	a = m.M
	if A == 0 {
		c = cn
		d = 5
		goto a
	}
	co = 5
	eS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[70])))
	J = Fn2316(m, A, cp)
	a = m.M
	if J == 0 {
		o = A
		p = co
		goto d
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[39])))
	eV = m.Env.PyDict_SetItem(m, eU, cp, J)
	a = m.M
	if eV < 0 {
		e = A
		f = co
		g = J
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	cu = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	aK = 1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[73])))
	B = Fn2315(m, eX, b+48, aK)
	a = m.M
	if B == 0 {
		c = aK
		d = 6
		goto a
	}
	cv = 6
	eY = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[72])))
	K = Fn2316(m, B, cw)
	a = m.M
	if K == 0 {
		o = B
		p = cv
		goto d
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[39])))
	e1 = m.Env.PyDict_SetItem(m, e0, cw, K)
	a = m.M
	if e1 < 0 {
		e = B
		f = cv
		g = K
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto D
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[76])))
	n = Fn2315(m, e4, b+48, 2)
	a = m.M
	if n == 0 {
		c = aK
		d = 7
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[75])))
	ak = 7
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[74])))
	L = Fn2316(m, n, cD)
	a = m.M
	if L == 0 {
		o = n
		p = ak
		goto d
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[39])))
	e7 = m.Env.PyDict_SetItem(m, e6, cD, L)
	a = m.M
	if e7 < 0 {
		e = n
		f = ak
		g = L
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	N = Fn2316(m, n, cC)
	a = m.M
	if N == 0 {
		o = n
		p = ak
		goto d
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[39])))
	fa = m.Env.PyDict_SetItem(m, e9, cC, N)
	a = m.M
	if fa < 0 {
		e = n
		f = ak
		g = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	T = 1
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[78])))
	C = Fn2315(m, fc, b+48, T)
	a = m.M
	if C == 0 {
		c = T
		d = 8
		goto a
	}
	cL = 8
	fd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[77])))
	O = Fn2316(m, C, cM)
	a = m.M
	if O == 0 {
		o = C
		p = cL
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[39])))
	fg = m.Env.PyDict_SetItem(m, ff, cM, O)
	a = m.M
	if fg < 0 {
		e = C
		f = cL
		g = O
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = T
		d = 11
		goto a
	}
	cR = 0
	al = 11
	cS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[79])))
	fi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[72])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cR {
		e = i
		f = al
		g = cR
		goto b
	}
	cT = 0
	cU = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[80])))
	fl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	fm = m.Env.PyDict_SetItem(m, i, fk, fl)
	a = m.M
	if fm < cT {
		e = i
		f = al
		g = cT
		goto b
	}
	aM = 0
	cV = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[81])))
	fo = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[75])))
	fp = m.Env.PyDict_SetItem(m, i, fn, fo)
	a = m.M
	if fp < aM {
		e = i
		f = al
		g = aM
		goto b
	}
	U = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[84])))
	t = Fn2317(m, U+667360, fq, fr, fs, ft)
	a = m.M
	if t == 0 {
		e = i
		f = al
		g = aM
		goto b
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	cW = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	fw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[82])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, t)
	a = m.M
	if !(0 <= fx) {
		q = 11
		r = t
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = T
		d = 20
		goto a
	}
	am = 20
	cZ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[72])))
	fA = m.Env.PyDict_SetItem(m, j, fy, fz)
	a = m.M
	if fA < 0 {
		q = am
		r = j
		goto f
	}
	c0 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[80])))
	fC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[63])))
	fD = m.Env.PyDict_SetItem(m, j, fB, fC)
	a = m.M
	if fD < 0 {
		q = am
		r = j
		goto f
	}
	c1 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[81])))
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[74])))
	fG = m.Env.PyDict_SetItem(m, j, fE, fF)
	a = m.M
	if fG < 0 {
		q = am
		r = j
		goto f
	}
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	u = Fn2317(m, W+667376, fH, fI, fJ, fK)
	a = m.M
	if u == 0 {
		q = am
		r = j
		goto f
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	c2 = 0
	c3 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[39])))
	fN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[85])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, u)
	a = m.M
	if !(c2 <= fO) {
		e = u
		f = 20
		g = c2
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = T
		d = 29
		goto a
	}
	c6 = 0
	an = 29
	c7 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[87])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
	fR = m.Env.PyDict_SetItem(m, k, fP, fQ)
	a = m.M
	if fR < c6 {
		e = k
		f = an
		g = c6
		goto b
	}
	c8 = 0
	c9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[80])))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[64])))
	fU = m.Env.PyDict_SetItem(m, k, fS, fT)
	a = m.M
	if fU < c8 {
		e = k
		f = an
		g = c8
		goto b
	}
	aN = 0
	da = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[81])))
	fW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[88])))
	fX = m.Env.PyDict_SetItem(m, k, fV, fW)
	a = m.M
	if fX < aN {
		e = k
		f = an
		g = aN
		goto b
	}
	Y = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[89])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	v = Fn2317(m, Y+667392, fY, fZ, f0, f1)
	a = m.M
	if v == 0 {
		e = k
		f = an
		g = aN
		goto b
	}
	f2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	db = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[39])))
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	f5 = m.Env.PyDict_SetItem(m, f3, f4, v)
	a = m.M
	if !(0 <= f5) {
		q = 29
		r = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto c
	}
	de = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[39])))
	f7 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[91])))
	f8 = m.Env.PyDict_SetItem(m, f6, f7, P)
	a = m.M
	if !(0 <= f8) {
		q = 1
		r = P
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto e
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
R:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto e
	}
	gh = m.G1
	gi = m.G3
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+16655)
	a = m.M
	goto e
T:
	dv = 0
	goto U
}
func Fn2849(m *base.Module) int32 {
	a := m.M
	var S, b, u, f, o, T, U, V, W, X, v, p, Y, Z, aa, ab int32
	var ac, w, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao int32
	var ap, aq, ar, y, h, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int32
	var i, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, B, l, bi int32
	var bj, bk, bl, bm, bn, bo, C, n, bp, bq, br, bs, bt, bu, D, k int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, E, c, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl, cm, cn, co, cp, G, H, cq, cr int32
	var cs, ct, I, q, cu, cv, cw, cx, cy, J, j, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, K, d, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, L int32
	var N, O, s, P, t, Q, R, r int32
	var dn, do int64
	S = m.G0
	b = S - 288
	m.G0 = b
	u = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		r = u
		goto b
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	v = Fn2864(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	w = Fn2864(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	y = Fn2864(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	z = Fn2864(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn2864(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	B = Fn2864(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	C = Fn2864(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	D = Fn2864(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn2864(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn2864(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	J = Fn2864(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	K = Fn2864(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn2864(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		r = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	r = s
b:
	m.G0 = b + 288
	return r
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = t
		goto b
	}
	R = t
	goto c
}
func Fn3213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, dh, b, di, aq, ar, aW, dj, dk, D, ae, dl, dm, dn, af, aX int32
	var d, do, aY, dp, aZ, dq, ag, dr, ds, dt, a0, a1, du, i, a2, dv int32
	var N, dw, dx, as, dy, dz, dA, a3, q, dB, dC, dD, dE, dF, at, a4 int32
	var a5, a6, dG, O, a7, a8, dH, a9, dI, ba, dJ, dK, k, dL, dM, dN int32
	var dO, bb, bc, bd, be, bf, bg, dP, dQ, bh, dR, dS, P, bi, bj, bk int32
	var dT, bl, dU, bm, dV, dW, F, bn, bo, dX, dY, G, bp, dZ, bq, d0 int32
	var d1, ah, br, bs, bt, bu, bv, bw, bx, d2, by, d3, bz, d4, d5, H int32
	var bA, d6, bB, bC, d7, d8, bD, d9, bE, ea, eb, h, ec, r, ed, au int32
	var bF, ee, av, bG, ef, bH, bI, bJ, s, eg, eh, ei, ej, ek, ai, bK int32
	var bL, el, Q, aw, bM, ax, bN, bO, bP, bQ, R, bR, ay, az, aA, em int32
	var en, aB, bS, eo, ep, S, bT, eq, er, T, bU, aj, o, bV, bW, bX int32
	var es, et, bY, eu, ev, U, bZ, b0, b1, ew, b2, ex, b3, ey, ez, I int32
	var b4, b5, eA, eB, b6, eC, b7, eD, eE, t, eF, b8, eG, b9, eH, eI int32
	var e, ca, cb, eJ, cc, eK, cd, eL, eM, c, V, eN, ce, eO, eP, aC int32
	var cf, eQ, aD, cg, aE, u, eR, eS, eT, eU, eV, ak, ch, ci, eW, cj int32
	var eX, al, aF, ck, cl, cm, cn, co, W, cp, aG, aH, aI, eY, eZ, aJ int32
	var cq, e0, aK, cr, e1, aL, cs, aM, v, e2, e3, e4, e5, e6, am, ct int32
	var cu, e7, e8, e9, fa, fb, cv, fc, fd, fe, ff, fg, cw, fh, fi, fj int32
	var fk, w, fl, fm, fn, fo, fp, an, cx, cy, aN, aO, z, fq, fr, aP int32
	var f, cz, cA, cB, cC, fs, x, cD, cE, ft, aQ, fu, X, cF, cG, fv int32
	var fw, fx, cH, p, fy, cI, fz, cJ, fA, fB, J, cK, fC, fD, aR, aS int32
	var cL, cM, cN, cO, Y, K, cP, cQ, Z, cR, cS, cT, cU, cV, cW, cX int32
	var fE, fF, ao, cY, cZ, c0, c1, c2, c3, c4, c5, c6, l, j, n, c7 int32
	var c8, E, A, B, c9, da, db, dc, aT, aU, g, dd, C, y, ap, de int32
	var df, dg, aa, ab int32
	var fG int64
	var L, fH, fI, ac, ad float64
	_, _ = dn, dt
	aV = 0
	dh = m.G0
	b = dh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	di = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == aV {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 69252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 95378
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ag+94797, b)
	a = m.M
g:
	dg = m.G1
	Fn3123(m, dg+69185, 804, dg+1898)
	a = m.M
	aa = 0
	ab = b
j:
	m.G0 = ab + 80
	return aa
z:
	a2 = 805
	if i == 0 {
		g = a2
		goto b
	}
	dv = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[264])))
	dw = m.G5
	if N != dw {
		goto ag
	}
	dx = m.G5
	if i != dx {
		goto k
	}
	O = 1
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	dH = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[265])))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if ba == 0 {
		goto ah
	}
	dJ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	k = dJ
ai:
	if k == 0 {
		g = a2
		goto b
	}
	dL = m.G12
	if k == dL {
		goto C
	}
	dM = m.G11
	if k == dM {
		goto C
	}
	dN = m.G5
	if k != dN {
		goto aj
	}
C:
	dO = m.G12
	bd = base.B2i32(k == dO)
ak:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if bd != 0 {
		goto B
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	bh = 806
	dR = m.G24
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	P = Fn3120(m, dS, b+68, -2147483647)
	a = m.M
	if P == bg {
		g = bh
		goto b
	}
	Fn3205(m, P, 0)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		g = bh
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	bk = 806
	if bj == 0 {
		aT = P
		aU = bk
		goto q
	}
	g = bk
b:
	dd = m.G1
	Fn3123(m, dd+69185, g, dd+1898)
	a = m.M
	C = 0
	y = b
m:
	ap = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if ap == 0 {
		aa = C
		ab = y
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		aa = C
		ab = y
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		aa = C
		ab = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aa = C
	ab = y
	goto j
al:
	du = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	i = du
	goto z
am:
	if D == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
r:
	do = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[267])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aZ == 0 {
		goto al
	}
	dq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	i = dq
	goto z
x:
	if l2 != 1 {
		goto af
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	d = af
	goto r
y:
	dj = m.G1
	dk = Fn3180(m, l3, l1+l2<<2, b+64, b+60, l2, aq, dj+69252)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk < 0 {
		goto am
	}
	if l2 != 0 {
		d = D
		goto r
	}
	if D != 0 {
		d = D
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 69252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 95378
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, ae+94797, b+32)
	a = m.M
	goto g
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto y
q:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	g = aU
	goto b
i:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if A == 0 {
		g = B
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		g = B
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		g = B
		goto b
	}
	aT = A
	aU = B
	goto q
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if l != 0 {
		goto ap
	}
	g = n
	goto b
aq:
	dG = m.Env.PyUnicode_Equal(m, i, N)
	a = m.M
	O = base.B2i32(dG != 0)
	goto l
k:
	a3 = 805
	q = m.Env.PyObject_RichCompare(m, i, N, int32(2))
	a = m.M
	if q != 0 {
		goto ar
	}
	l = 0
	j = i
	n = a3
	goto c
ag:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = m.G33
	if as == dy {
		goto k
	}
	dz = m.G34
	if as != dz {
		goto as
	}
	if i != N {
		goto k
	}
	O = 1
	goto l
as:
	dA = m.G20
	if as != dA {
		goto k
	}
	if i != N {
		goto aq
	}
	O = 1
	goto l
ar:
	dB = m.G12
	if q == dB {
		goto G
	}
	dC = m.G11
	if q == dC {
		goto G
	}
	dD = m.G5
	if q != dD {
		goto at
	}
G:
	dE = m.G12
	at = base.B2i32(q == dE)
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	a6 = 0
	if at < a6 {
		l = a6
		j = i
		n = a3
		goto c
	}
	O = at
	goto l
at:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = dF
	goto au
B:
	dT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[268])))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bm == 0 {
		goto av
	}
	dV = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	F = dV
aw:
	if F != 0 {
		goto ax
	}
	g = 807
	goto b
ah:
	dK = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	k = dK
	goto ai
aj:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bb <= bc {
		bd = bc
		goto ak
	}
	l = bb
	j = k
	n = 805
	goto c
av:
	dW = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	F = dW
	goto aw
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	dX = m.G5
	if F != dX {
		goto ay
	}
	dY = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[269])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	bq = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	ah = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483644), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if ah != 0 {
		goto aA
	}
	g = 808
	goto b
ay:
	d2 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[268])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bz == 0 {
		goto aB
	}
	d4 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	H = d4
aC:
	bA = 810
	if H == 0 {
		g = bA
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	d7 = m.G34
	if d6 != d7 {
		goto aD
	}
	d8 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[268])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bE == 0 {
		goto aE
	}
	ea = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	h = ea
aF:
	if h == 0 {
		g = bA
		goto b
	}
	ec = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[272])))
	ed = m.G5
	if r == ed {
		goto L
	}
	au = 0
	if h == r {
		o = au
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = m.G33
	if bF != ee {
		goto aG
	}
	L = *(*float64)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(av) {
		goto aH
	}
	bG = 1
	ef = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(ef*(bG-av&3))) != 0 {
		o = bG
		goto d
	}
s:
	o = 0
d:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if o == 0 {
		goto aI
	}
aD:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	bY = 811
	eu = m.G24
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	U = Fn3120(m, ev, b+68, -2147483647)
	a = m.M
	if U == bX {
		g = bY
		goto b
	}
	Fn3205(m, U, 0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		g = bY
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	b1 = 811
	if b0 == 0 {
		aT = U
		aU = b1
		goto q
	}
	g = b1
	goto b
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		C = bv
		y = b
		goto m
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	C = bx
	y = b
	goto m
aB:
	d5 = m.Env.PyObject_GetAttr(m, d, by)
	a = m.M
	H = d5
	goto aC
aI:
	ew = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[270])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b3 == 0 {
		goto aJ
	}
	ey = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	I = ey
aK:
	if I != 0 {
		goto aL
	}
	g = 814
	goto b
aE:
	eb = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	h = eb
	goto aF
n:
	o = int32(uint32(aj) >> 31)
	goto d
t:
	if T == 0 {
		o = au
		goto d
	}
	if Q&2 != 0 {
		goto aM
	}
	bU = T
aN:
	aj = bU
	goto n
aO:
	eq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = *(*int32)(unsafe.Add(a, uint32(r)+12))
	T = eq - er
	goto t
o:
	bT = 0
	if bT <= S {
		o = S
		goto d
	}
	l = bT
	j = h
	n = 810
	goto c
L:
	eo = m.Env.PyObject_RichCompare(m, h, r, int32(0))
	a = m.M
	ep = Fn3197(m, eo)
	a = m.M
	S = ep
	goto o
aG:
	el = m.G34
	if bF != el {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if Q != aw {
		goto aP
	}
	R = int32(uint32(Q) >> 3)
aQ:
	if R == 0 {
		o = au
		goto d
	}
	if R == 1 {
		goto aO
	}
	bR = R<<2 + 8
	ay = R
	az = h + bR
	aA = r + bR
aR:
	em = *(*int32)(unsafe.Add(a, uint32(az)))
	en = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = em - en
	if uint32(ay) < 2 {
		T = aB
		goto t
	}
	bS = -4
	if aB == 0 {
		ay = ay + -1
		az = az + bS
		aA = aA + bS
		goto aR
	}
	T = aB
	goto t
aH:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto aS
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto s
	}
	o = 1
	goto d
aS:
	bH = av & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aT
	}
	bI = 1
	if uint32(bI) < uint32(bH) {
		goto s
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		o = bI
		goto d
	}
aU:
	bJ = 0
	s = m.Env.PyObject_RichCompare(m, h, r, bJ)
	a = m.M
	if s != 0 {
		goto aV
	}
	l = bJ
	j = h
	n = 810
	goto c
aT:
	if bH == 0 {
		o = 1
		goto d
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto s
	}
	goto aU
aV:
	eg = m.G12
	if s == eg {
		goto O
	}
	eh = m.G11
	if s == eh {
		goto O
	}
	ei = m.G5
	if s != ei {
		goto aW
	}
O:
	ej = m.G12
	ai = base.B2i32(s == ej)
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		S = ai
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		S = ai
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = ai
	goto o
aW:
	ek = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ai = ek
	goto aX
aP:
	bM = 3
	ax = Q & bM
	bN = aw & bM
	if !(uint32(ax) <= uint32(bN)) {
		aj = -1
		goto n
	}
	if !(uint32(bN) <= uint32(ax)) {
		aj = 1
		goto n
	}
	bO = 3
	bP = int32(uint32(Q) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(aw)>>(uint(bO)%32))) * (1 - ax)
	if bQ != 0 {
		aj = bQ
		goto n
	}
	R = bP
	goto aQ
aM:
	bU = 0 - T
	goto aN
aJ:
	ez = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	I = ez
	goto aK
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	eA = m.G5
	if I == eA {
		goto Q
	}
	eB = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[270])))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if b7 == 0 {
		goto aY
	}
	eD = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	t = eD
aZ:
	if t != 0 {
		goto a0
	}
	g = 815
	goto b
R:
	E = x
	A = 0
	B = 818
	goto i
p:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		C = c4
		y = b
		goto m
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	C = c6
	y = b
	goto m
Q:
	fs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[269])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cD + 1
a1:
	cE = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[274])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[275])))
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aQ, fu)
	a = m.M
	if X == 0 {
		goto a2
	}
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cF {
		p = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cF + 1
	p = X
S:
	fy = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[268])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cJ == 0 {
		goto a3
	}
	fA = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	J = fA
a4:
	cK = 818
	if J == 0 {
		E = x
		A = p
		B = cK
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fD = m.G21
	if fC == fD {
		goto a5
	}
	Y = p
	K = 0
	cP = b + 68
	cQ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	Z = Fn3120(m, Y, cP, cQ)
	a = m.M
	if K == 0 {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto U
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if Z != 0 {
		goto a7
	}
	E = x
	A = 0
	B = cK
	goto i
aY:
	eE = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	t = eE
	goto aZ
a0:
	eF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[268])))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b9 == 0 {
		goto a8
	}
	eH = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, t, b8)
	a = m.M
	e = eH
a9:
	if e != 0 {
		goto ba
	}
	l = 0
	j = t
	n = 815
	goto c
a8:
	eI = m.Env.PyObject_GetAttr(m, t, b8)
	a = m.M
	e = eI
	goto a9
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	eJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[268])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cd == 0 {
		goto bb
	}
	eL = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	c = eL
bc:
	if c != 0 {
		goto bd
	}
	E = e
	A = 0
	B = 815
	goto i
bb:
	eM = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	c = eM
	goto bc
bd:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G33
	if V != eN {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G33
	if ce != eO {
		goto bf
	}
	fH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	fI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(fH, fI) != 0 {
		goto e
	}
	f = 1
a:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if f == 0 {
		goto p
	}
	goto Q
v:
	f = base.B2i32(aP != 0)
	goto a
e:
	f = 0
	goto a
bg:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = fq - fr
	goto v
f:
	if 0 <= z {
		f = z
		goto a
	}
	l = e
	j = c
	n = 815
	goto c
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	z = aO
	goto f
h:
	w = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if w != 0 {
		goto bh
	}
	l = e
	j = c
	n = 815
	goto c
be:
	eW = m.G34
	if V != eW {
		goto bi
	}
	if e == c {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G34
	if cj != eX {
		goto bj
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al != aF {
		goto bk
	}
	W = int32(uint32(al) >> 3)
bl:
	if W != 0 {
		goto bm
	}
	f = 0
	goto a
bf:
	eP = m.G34
	if ce != eP {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto bn
	}
	cf = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(ac, base.F64_convert_i32_s(eQ*(cf-aC&3))) != 0 {
		goto e
	}
	f = cf
	goto a
bn:
	aD = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ac)<<1) {
		f = aD
		goto a
	}
	cg = aC & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bo
	}
	aE = 1
	if uint32(aE) < uint32(cg) {
		f = aE
		goto a
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		f = aE
		goto a
	}
bp:
	u = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if u != 0 {
		goto bq
	}
	l = e
	j = c
	n = 815
	goto c
bo:
	if cg == 0 {
		f = aD
		goto a
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		f = aD
		goto a
	}
	goto bp
bq:
	eR = m.G12
	if u == eR {
		goto Y
	}
	eS = m.G11
	if u == eS {
		goto Y
	}
	eT = m.G5
	if u != eT {
		goto br
	}
Y:
	eU = m.G12
	ak = base.B2i32(u == eU)
bs:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		z = ak
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci == 0 {
		aN = u
		aO = ak
		goto w
	}
	z = ak
	goto f
br:
	eV = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ak = eV
	goto bs
bi:
	e7 = m.G20
	if V != e7 {
		goto bt
	}
	if e == c {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G20
	if e8 != e9 {
		goto h
	}
	fa = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(fa == 0)
	goto a
bj:
	e0 = m.G33
	if cj != e0 {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aK) {
		goto bu
	}
	cr = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(ad, base.F64_convert_i32_s(e1*(cr-aK&3))) != 0 {
		f = cr
		goto a
	}
	goto e
bk:
	ck = 3
	cl = al & ck
	if cl != aF&ck {
		f = 1
		goto a
	}
	cm = 1
	cn = 3
	co = int32(uint32(al) >> (uint(cn) % 32))
	if base.B2i32(co-int32(uint32(aF)>>(uint(cn)%32)) != 0)&base.B2i32(cl != cm) != 0 {
		f = cm
		goto a
	}
	W = co
	goto bl
bm:
	if W == 1 {
		goto bg
	}
	cp = W<<2 + 8
	aG = W
	aH = e + cp
	aI = c + cp
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = eY - eZ
	if uint32(aG) < 2 {
		aP = aJ
		goto v
	}
	cq = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + cq
		aI = aI + cq
		goto bv
	}
	aP = aJ
	goto v
bu:
	aL = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ad)<<1) {
		f = aL
		goto a
	}
	cs = aK & 3
	if base.F64_ge(ad, float64(0)) == 0 {
		goto bw
	}
	aM = 1
	if uint32(aM) < uint32(cs) {
		f = aM
		goto a
	}
	if base.F64_lt(ad, float64(1.073741824e+09)) != 0 {
		f = aM
		goto a
	}
bx:
	v = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if v != 0 {
		goto by
	}
	l = e
	j = c
	n = 815
	goto c
bw:
	if cs == 0 {
		f = aL
		goto a
	}
	if base.F64_gt(ad, float64(-1.073741824e+09)) != 0 {
		f = aL
		goto a
	}
	goto bx
by:
	e2 = m.G12
	if v == e2 {
		goto Z
	}
	e3 = m.G11
	if v == e3 {
		goto Z
	}
	e4 = m.G5
	if v != e4 {
		goto bz
	}
Z:
	e5 = m.G12
	am = base.B2i32(v == e5)
bA:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		z = am
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu == 0 {
		aN = v
		aO = am
		goto w
	}
	z = am
	goto f
bz:
	e6 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	am = e6
	goto bA
bt:
	fb = m.G35
	if V != fb {
		goto bB
	}
	if e == c {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G35
	if cv != fc {
		goto bC
	}
	fd = Fn3214(m, e, c)
	a = m.M
	f = fd
	goto a
bB:
	fg = m.G36
	if V != fg {
		goto h
	}
	if e == c {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G36
	if cw != fh {
		goto bD
	}
	fi = Fn3216(m, e, c)
	a = m.M
	f = fi
	goto a
bC:
	fe = m.G36
	if cv != fe {
		goto h
	}
	ff = Fn3215(m, e, c)
	a = m.M
	f = ff
	goto a
bD:
	fj = m.G35
	if cw != fj {
		goto h
	}
	fk = Fn3217(m, e, c)
	a = m.M
	f = fk
	goto a
bh:
	fl = m.G12
	if w == fl {
		goto aa
	}
	fm = m.G11
	if w == fm {
		goto aa
	}
	fn = m.G5
	if w != fn {
		goto bE
	}
aa:
	fo = m.G12
	an = base.B2i32(w == fo)
bF:
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		z = an
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		z = an
		goto f
	}
	aN = w
	aO = an
	goto w
bE:
	fp = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	an = fp
	goto bF
a2:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bG
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cG, fw)
	a = m.M
	if fx == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn3126(m, aQ)
	a = m.M
	if cH == 0 {
		goto R
	}
	p = cH
	goto S
a3:
	fB = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	J = fB
	goto a4
a5:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cL + 1
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cM + 1
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	Y = aR
	K = aS
	cP = b + 64
	cQ = 2
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	cX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ao = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto ad
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if ao == 0 {
		g = 817
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto p
ap:
	E = l
	A = 0
	B = n
	goto i
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d4, b, bf, d5, aL, aM, bg, aN, bh, aO, d6, d7, bi, d8, ae, bj int32
	var aP, d9, af, ea, eb, ec, ag, bk, bl, ah, bm, aQ, aR, bn, ed, ai int32
	var bo, F, v, R, S, ee, aS, G, ef, bp, aT, N, eg, bq, br, bs int32
	var eh, ei, ej, aj, bt, bu, bv, bw, aU, bx, ek, aV, w, x, by, bz int32
	var el, em, H, bA, bB, en, bC, ak, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var eo, bL, ep, al, am, I, A, eq, bM, er, es, et, eu, ev, aW, ew int32
	var bN, aX, bO, ex, bP, aY, bQ, ey, ez, aZ, eA, c, bR, bS, eB, an int32
	var bT, eC, bU, bV, eD, eE, a0, d, bW, eF, ao, bX, eG, bY, bZ, eH int32
	var eI, a1, b0, e, eJ, b1, eK, b2, eL, eM, f, a2, eN, b3, eO, b4 int32
	var eP, eQ, g, eR, b5, eS, b6, eT, eU, J, s, a3, K, b7, b8, eV int32
	var a4, ap, eW, eX, eY, b9, h, ca, cb, eZ, cc, e0, cd, e1, e2, t int32
	var L, ce, cf, cg, e3, ch, e4, ci, e5, e6, y, cj, a5, e7, e8, T int32
	var e9, O, ck, cl, cm, cn, co, cp, U, fa, fb, u, cq, cr, cs, ct int32
	var fc, aq, fd, fe, ff, cu, B, a6, fg, fh, fi, cv, cw, fj, fk, fl int32
	var a7, a8, a9, ba, cx, V, cy, cz, cA, cB, cC, cD, cE, fm, fn, fo int32
	var ar, bb, fp, fq, cF, cG, fr, fs, P, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, as, W, ft, cR, cS, X, Y, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, at, au, av, aw, ax, ay int32
	var az, c9, fu, fv, fw, fx, fy, da, i, j, k, l, n, o, p, q int32
	var r, Z, aA, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, z, bc, fz, ds, dt, bd, du, aa, dv, be, dw, ab int32
	var dx, ac, dy, dz, dA, aB, dB, dC, dD, dE, dF, dG, Q, aC, aD, fA int32
	var fB, aE, dH, dI, dJ, dK, fC, fD, dL, dM, fE, fF, C, D, dN, aF int32
	var dO, dP, dQ, dR, dS, dT, aG, dU, dV, aH, dW, dX, aI, dY, dZ, fG int32
	var E, aJ, d0, d1, aK, d2, d3, ad int32
	var fH int64
	_, _, _, _, _ = ec, eg, ej, fy, fB
	d4 = m.G0
	b = d4 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bf = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	fH = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fH
	if l3 == 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto j
	}
	if aL == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 60105
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bq = N + 7248
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	if l2 < 1 {
		goto at
	}
	br = 2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	if l2 < 1 {
		goto av
	}
	bs = N + 24961
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, N+94797, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	bv = m.G1
	Fn6298(m, bv+60093, 173, bv+1266)
	a = m.M
	ad = 0
e:
	m.G0 = b + 176
	return ad
M:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
ax:
	bz = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	H = m.Env.PyObject_VectorcallMethod(m, em, b+128, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	en = m.G1
	if H == 0 {
		goto ay
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aV
	if ak == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		E = H
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		E = H
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		E = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	E = H
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		ad = E
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		ad = E
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		ad = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ad = E
	goto e
az:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aB:
	ek = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aV = G
	w = aU
	x = ek
	goto M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aS = ee
aC:
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	if G == 0 {
		goto aD
	}
	ef = m.G5
	if G != ef {
		goto az
	}
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bp != 0 {
		aS = bp
		goto aC
	}
	aT = 0
	aV = aT
	w = aT
	x = aT
	goto M
J:
	switch l2 + -1 {
	case 0:
		aQ = 0
		goto O
	case 1:
		goto aE
	default:
		goto aq
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
K:
	aO = 0
	d6 = m.G1
	d7 = Fn6398(m, l3, l1+l2<<2, b+128, aO, b+72, l2, aL, d6+60105, aO)
	a = m.M
	if d7 < aO {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi != 0 {
		aP = bi
		goto aF
	}
	d8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[280])))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	aP = ae
aF:
	if l2 != 0 {
		F = aP
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 != 0 {
		F = aP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 60105
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 95378
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, af+94797, b+48)
	a = m.M
	goto j
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	goto K
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto L
O:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bn + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	if aQ != 0 {
		F = aQ
		goto g
	}
	ed = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[280])))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	F = ai
	goto g
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	aQ = ah
	goto O
ar:
	bq = N + 7675
	goto as
at:
	br = 1
	goto au
av:
	bs = N + 95378
	goto aw
ay:
	bJ = 176
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eo = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(S)+88))
	ep = m.G40
	if bL != 0 {
		goto aM
	}
	C = bJ
	D = eo + 1266
b:
	dN = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aV
	if aF == 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto o
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto p
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aG == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aH == 0 {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dX
	if dX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aI == 0 {
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto t
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	fG = m.G1
	Fn6298(m, fG+60093, C, D)
	a = m.M
	E = 0
	goto f
aM:
	if H != 0 {
		goto aN
	}
	al = 176
aO:
	if H != 0 {
		goto aP
	}
	am = en + 1266
aQ:
	I = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	if I == A {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if bM&67108864 == 0 {
		goto aR
	}
	er = Fn6309(m, I, A)
	a = m.M
	aZ = er
P:
	if aZ != 0 {
		goto h
	}
	C = al
	D = am
	goto b
aN:
	al = 0
	goto aO
aP:
	am = 0
	goto aQ
h:
	eA = m.G1
	Fn6298(m, eA+60093, al, am)
	a = m.M
	Fn6399(m, S, b+172, b+168, b+164)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G40
	if bS != eB {
		goto aT
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bT {
		d = an
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bT + 1
	d = an
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = m.G40
	if bW != eF {
		goto aU
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bX {
		e = ao
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX + 1
	e = ao
R:
	eJ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[281])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b2 == 0 {
		goto aV
	}
	eL = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	f = eL
aW:
	a2 = 0
	if f != 0 {
		goto aX
	}
	cY = 181
	cZ = a2
	c0 = 0
	c1 = d
	c2 = e
aY:
	c3 = cY
	c4 = cZ
	c5 = c0
	c6 = 0
	c7 = c1
	c8 = c2
aZ:
	at = c3
	au = c4
	av = c5
	aw = c6
	ax = 0
	ay = c7
	az = c8
u:
	c9 = 0
	i = c9
	j = at
	k = au
	l = av
	n = aw
	o = ax
	p = ay
	q = az
	r = c9
a:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if p == aA {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto v
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		goto x
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if r == 0 {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc
	if z == bc {
		goto a0
	}
	fz = m.G5
	if z != fz {
		goto a1
	}
a0:
	if z == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	dw = 0
	ab = dw
	dx = bc
	ac = dw
a2:
	Fn6399(m, Z, b+124, b+120, b+116)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto S
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dx
	if aB == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	if ac == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if ab == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if fA == Q {
		goto T
	}
	fB = m.Env.PyException_SetTraceback(m, aD, Q)
	a = m.M
T:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = aD
	if aE == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aC == 0 {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dJ {
		goto I
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dK
	if dK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
I:
	fC = m.G1
	if Q != 0 {
		goto a3
	}
	C = j
	D = fC + 1266
	goto b
aR:
	es = *(*int32)(unsafe.Add(a, uint32(I)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if -1 < et {
		goto i
	}
	if -1 < bM {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if eu&1073741824 == 0 {
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ev&64 == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aW == 0 {
		goto a4
	}
	ew = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= bN {
		goto a5
	}
	C = bJ
	D = ew + 1266
	goto b
i:
	ez = m.Env.PyErr_GivenExceptionMatches(m, I, A)
	a = m.M
	aZ = ez
	goto P
a4:
	aY = I
a6:
	if aY == 0 {
		goto a7
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if bQ == A {
		goto h
	}
	aY = bQ
	goto a6
a5:
	aX = aW + 16
	bO = bN
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ex == A {
		goto h
	}
	bP = bO + -1
	if bP != 0 {
		aX = aX + 4
		bO = bP
		goto a8
	}
	C = al
	D = am
	goto b
a7:
	ey = m.G18
	aZ = base.B2i32(A == ey)
	goto P
U:
	da = 0
	i = h
	j = s
	k = da
	l = da
	n = f
	o = g
	p = d
	q = e
	r = O
	goto a
V:
	fu = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	fv = m.G1
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+58379, b+32)
	a = m.M
	i = h
	j = s
	k = t
	l = y
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
W:
	cY = cU
	cZ = cV
	c0 = cW
	c1 = cX
	c2 = 0
	goto aY
c:
	cT = 0
	cU = X
	cV = Y
	cW = cT
	cX = cT
	goto W
aT:
	eC = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[282])))
	bV = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if bV == 0 {
		goto a9
	}
	eD = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	a0 = eD
ba:
	if a0 != 0 {
		d = a0
		goto Q
	}
	X = 179
	Y = 0
	goto c
a9:
	eE = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	a0 = eE
	goto ba
aU:
	eG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[283])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if bZ == 0 {
		goto bb
	}
	eH = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	a1 = eH
bc:
	if a1 != 0 {
		e = a1
		goto R
	}
	b0 = 0
	cU = 180
	cV = b0
	cW = b0
	cX = d
	goto W
bb:
	eI = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	a1 = eI
	goto bc
aV:
	eM = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	f = eM
	goto aW
aX:
	eN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[284])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b4 == 0 {
		goto bd
	}
	eP = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eP
be:
	if g != 0 {
		goto bf
	}
	c3 = 182
	c4 = a2
	c5 = 0
	c6 = f
	c7 = d
	c8 = e
	goto aZ
bd:
	eQ = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eQ
	goto be
bf:
	eR = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[285])))
	eS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b6 == 0 {
		goto bg
	}
	eT = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, F, b5)
	a = m.M
	J = eT
bh:
	s = 185
	if J != 0 {
		goto bi
	}
	at = s
	au = a2
	av = 0
	aw = f
	ax = g
	ay = d
	az = e
	goto u
bg:
	eU = m.Env.PyObject_GetAttr(m, F, b5)
	a = m.M
	J = eU
	goto bh
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = 0
	K = Fn6282(m, J, b+128|4, -2147483648, a3)
	a = m.M
	if K == a3 {
		ce = J
		cf = a3
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	eV = m.G1
	a4 = 0
	ap = m.Env.PyObject_Str(m, K)
	a = m.M
	if ap == a4 {
		at = s
		au = K
		av = a4
		aw = f
		ax = g
		ay = d
		az = e
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[286])))
	eX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eY = m.G20
	if eX == eY {
		h = ap
		goto bk
	}
	b9 = Fn6400(m, ap, eW)
	a = m.M
	if b9 == 0 {
		at = s
		au = K
		av = a4
		aw = f
		ax = g
		ay = d
		az = e
		goto u
	}
	h = b9
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	eZ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[281])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cd == 0 {
		goto bl
	}
	e1 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	t = e1
bm:
	L = 0
	if t != 0 {
		goto bn
	}
	ce = h
	cf = L
bj:
	cg = 0
	i = ce
	j = s
	k = cg
	l = cg
	n = f
	o = g
	p = d
	q = e
	r = cf
	goto a
bn:
	e3 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[284])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if ci == 0 {
		goto bo
	}
	e5 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	y = e5
bp:
	if y != 0 {
		goto bq
	}
	i = h
	j = s
	k = t
	l = 0
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
bl:
	e2 = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	t = e2
	goto bm
bo:
	e6 = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	y = e6
	goto bp
bq:
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	if a5 == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if e7 == 0 {
		goto V
	}
	e8 = m.G5
	T = m.Env.PySlice_New(m, t, y, e8)
	a = m.M
	if T == 0 {
		i = h
		j = s
		k = t
		l = y
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	O = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, v, T)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if O == 0 {
		i = h
		j = s
		k = t
		l = y
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	U = m.Env.PyObject_Repr(m, O)
	a = m.M
	if U == 0 {
		goto U
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[287])))
	u = m.Env.PyObject_Format(m, U, fb)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ac:
	if u == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	fc = m.G1
	aq = m.Env.PyObject_Str(m, F)
	a = m.M
	if aq == 0 {
		i = h
		j = s
		k = 0
		l = u
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[286])))
	fe = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ff = m.G20
	if fe == ff {
		B = aq
		goto ae
	}
	cu = Fn6400(m, aq, fd)
	a = m.M
	if cu != 0 {
		B = cu
		goto ae
	}
	i = h
	j = s
	k = 0
	l = u
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
ae:
	a6 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	cv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a7 = 25
	a8 = 31
	a9 = 2
	ba = 7
	cx = *(*int32)(unsafe.Add(a, uint32(B)+16))
	V = Fn6401(m, b+128, 6, fj+fk+fl+87, cw<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cw)>>(uint(a9)%32))&ba|(cv<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cv)>>(uint(a9)%32))&ba)|(cx<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cx)>>(uint(a9)%32))&ba))
	a = m.M
	if V == 0 {
		i = h
		j = 183
		k = 0
		l = u
		n = f
		o = g
		p = d
		q = e
		r = B
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = b + 80 | 4
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[291])))
	fo = m.G40
	ar = *(*int32)(unsafe.Add(a, uint32(fo)))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fn != bb {
		goto br
	}
	cF = 24
bs:
	cG = *(*int32)(unsafe.Add(a, uint32(ar+cF)))
	if cG == 0 {
		goto ai
	}
	fr = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, cE, -2147483643, 0)
	a = m.M
	P = fr
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto al
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	as = 178
	if P != 0 {
		goto bu
	}
	X = as
	Y = 0
	goto c
ai:
	fs = m.Env.PyObject_VectorcallDict(m, ar, cE, int32(-2147483643), int32(0))
	a = m.M
	P = fs
	goto bt
br:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+85)))
	if fp&8 == 0 {
		goto ai
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	cF = fq
	goto bs
bu:
	W = 0
	ft = m.G5
	Fn6335(m, P, W, W, ft)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		X = as
		Y = W
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		X = as
		Y = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	X = as
	Y = W
	goto c
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < du {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = du + 1
bv:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aa != 0 {
		goto bw
	}
	be = 0
ao:
	ab = be
	dx = z
	ac = bd
	goto a2
bw:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		be = aa
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv + 1
	be = aa
	goto ao
a3:
	fD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(dL <= 1073741823) {
		C = j
		D = fD + 1266
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dM
	fE = m.G1
	if dM != 0 {
		C = j
		D = fE + 1266
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	fF = m.G1
	C = j
	D = fF + 1266
	goto b
}
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e8, b, bO, e9, aS, aT, bP, aU, bQ, fa, fb, bR, fc, bS, fd, bT int32
	var aV, fe, at, ff, fg, fh, au, bU, bV, av, bW, aW, aX, bX, fi, bY int32
	var fj, bZ, R, aY, b0, q, fk, aZ, H, fl, b1, a0, J, fm, b2, b3 int32
	var b4, fn, fo, fp, aw, b5, b6, b7, b8, a1, b9, fq, ax, i, j, ca int32
	var cb, fr, a2, fs, S, cc, cd, ft, fu, fv, ce, y, fw, fx, ay, a3 int32
	var cf, cg, ch, ci, cj, T, ck, cl, U, az, cm, cn, co, cp, cq, aA int32
	var cr, cs, ct, cu, cv, cw, aB, cx, cy, F, cz, cA, V, cB, K, cC int32
	var c, z, cD, fy, a4, fz, W, cE, cF, fA, fB, fC, cG, g, cH, fD int32
	var a5, fE, X, cI, cJ, fF, fG, fH, cK, e, a6, fI, fJ, fK, Y, a7 int32
	var a8, cL, cM, a9, ba, cN, bb, fL, bc, cO, fM, cP, bd, cQ, be, bf int32
	var cR, cS, bg, cT, fN, n, aC, fO, fP, Z, cU, cV, cW, cX, fQ, fR int32
	var aD, cY, cZ, c0, c1, c2, c3, bh, c4, aE, c5, c6, c7, c8, aF, c9 int32
	var da, db, dc, dd, de, r, fS, bi, I, fT, df, bj, dg, bk, dh, fU int32
	var aG, k, l, di, fV, bl, fW, aa, dj, dk, fX, fY, fZ, dl, A, f0 int32
	var f1, bm, bn, dm, dn, do, dp, L, ab, dq, dr, f2, ds, dt, du, dv int32
	var ac, dw, aH, dx, dy, dz, dA, dB, dC, G, dD, dE, N, dF, ad, dG int32
	var s, d, dH, f3, bo, f4, ae, dI, dJ, f5, f6, f7, dK, h, dL, f8 int32
	var bp, f9, af, dM, dN, ga, gb, gc, dO, f, bq, gd, ge, gf, ag, br int32
	var bs, dP, dQ, bt, bu, dR, bv, gg, bw, dS, gh, dT, bx, dU, by, bz int32
	var dV, dW, bA, dX, gi, o, aI, gj, gk, ah, dY, dZ, d0, d1, gl, gm int32
	var aJ, d2, d3, d4, d5, d6, d7, bB, d8, aK, d9, ea, eb, ec, aL, ed int32
	var ee, ef, eg, eh, ei, gn, aM, gp, gq, gr, ej, bC, gs, gt, ai, bD int32
	var bE, ek, el, bF, gu, gv, aj, em, en, eo, O, ep, eq, er, P, bG int32
	var ak, al, am, an, es, aN, et, eu, ev, ew, bH, ex, ey, ez, bI, ao int32
	var ap, aq, ar, eA, aO, eB, eC, eD, eE, bJ, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, t, u, v, w, x, eO, eP, eQ, eR, eS, eT, eU, bK int32
	var bL, bM, bN, B, C, D, E, aP, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var Q, e3, p, aQ, e4, e5, aR, e6, e7, as int32
	var gw int64
	_, _, _, _, _ = fh, fm, fp, fR, gm
	e8 = m.G0
	b = e8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bO = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	gw = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	if l3 == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 47676
	fm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aB
	}
	b2 = J + 7248
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 1 {
		goto aD
	}
	b3 = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	if l2 < 1 {
		goto aF
	}
	b4 = J + 24961
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b4
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, J+94797, b)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	b7 = m.G1
	Fn8063(m, b7+47666, 54, b7+1558)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
aa:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cb = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[294])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[295])))
	fs = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a2, fs)
	a = m.M
	if S == ca {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		y = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cc + 1
	y = S
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fx = m.G21
	if fw == fx {
		goto aI
	}
	cj = 0
	T = y
	ck = b0
	cl = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	U = Fn8056(m, T, ck, cl)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	if U == 0 {
		goto aK
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ax
	if aA == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		p = U
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		p = U
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		as = p
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		as = p
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	as = p
	goto i
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b8 + 1
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
aN:
	fq = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ax = H
	i = fq
	j = a1
	goto aa
j:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b0 = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aZ = fk
aO:
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if H == 0 {
		goto aP
	}
	fl = m.G5
	if H != fl {
		goto aL
	}
aP:
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if b1 != 0 {
		aZ = b1
		goto aO
	}
	a0 = 0
	ax = a0
	i = a0
	j = a0
	goto aa
X:
	switch l2 + -1 {
	case 0:
		aW = 0
		goto ad
	case 1:
		goto aQ
	default:
		goto aA
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto h
Y:
	fa = m.G1
	fb = Fn8248(m, l3, l1+l2<<2, b+64, b+56, l2, aS, fa+47676)
	a = m.M
	if fb < 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR != 0 {
		aV = bR
		goto aR
	}
	fc = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bS {
		goto aS
	}
	fd = m.G12
	*(*int32)(unsafe.Add(a, uint32(fd))) = bS + 1
aS:
	bT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	aV = bT
aR:
	if l2 != 0 {
		R = aV
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fe != 0 {
		R = aV
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 47676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 95378
	ff = m.G10
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, at+94797, b+32)
	a = m.M
	goto m
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	goto Y
az:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto Z
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if aW != 0 {
		R = aW
		goto j
	}
	fi = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bY {
		goto aW
	}
	fj = m.G12
	*(*int32)(unsafe.Add(a, uint32(fj))) = bY + 1
aW:
	bZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	R = bZ
	goto j
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aW = av
	goto ad
aB:
	b2 = J + 7675
	goto aC
aD:
	b3 = 1
	goto aE
aF:
	b4 = J + 95378
	goto aG
d:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	if F != 0 {
		goto aY
	}
	cA = 0
	c = cA
	z = cA
s:
	cD = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[294])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[296])))
	fz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a4, fz)
	a = m.M
	if W == 0 {
		goto aZ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		g = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cE + 1
	g = W
ae:
	cH = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[294])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[297])))
	fE = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a5, fE)
	a = m.M
	if X == 0 {
		goto a0
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		e = X
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cI + 1
	e = X
af:
	a6 = 0
	if c == g {
		Z = a6
		goto k
	}
	if c == e {
		Z = a6
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if -1 < fJ {
		goto ag
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fK&64 == 0 {
		goto ag
	}
	if g == 0 {
		goto a1
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a7 != 0 {
		goto a2
	}
	a8 = c
a3:
	if a8 == 0 {
		goto a4
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cL != g {
		a8 = cL
		goto a3
	}
	n = Y
a:
	aC = n
t:
	Z = base.B2i32(aC == 0)
k:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if F == 0 {
		goto aj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fQ == z {
		goto aj
	}
	fR = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aD == 0 {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if z == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if Z == bh {
		goto a5
	}
	c4 = 0
	ao = c4
	ap = bh
	aq = 71
	ar = c4
a6:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ax
	if aO == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bJ = 0
	if i == bJ {
		t = ao
		u = ap
		v = bJ
		w = aq
		x = ar
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		t = ao
		u = ap
		v = bJ
		w = aq
		x = ar
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	eH = 0
	if eG != 0 {
		t = ao
		u = ap
		v = eH
		w = aq
		x = ar
		goto e
	}
	eI = ao
	eJ = ap
	eK = eH
	eL = i
	eM = aq
	eN = ar
a7:
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	t = eI
	u = eJ
	v = eK
	w = eM
	x = eN
e:
	if u == 0 {
		bK = t
		bL = v
		bM = w
		bN = x
		goto ak
	}
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eO {
		bK = t
		bL = v
		bM = w
		bN = x
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eP
	if eP != 0 {
		B = v
		C = t
		D = w
		E = x
		goto f
	}
	eQ = t
	eR = u
	eS = v
	eT = w
	eU = x
a8:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	bK = eQ
	bL = eS
	bM = eT
	bN = eU
ak:
	B = bL
	C = bK
	D = bM
	E = bN
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP == 0 {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		goto B
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if B == 0 {
		Q = D
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		Q = D
		goto g
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		Q = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = D
g:
	e3 = m.G1
	Fn8063(m, e3+47666, Q, e3+1558)
	a = m.M
	p = 0
	goto c
aH:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a9
	}
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cd, fu)
	a = m.M
	if fv == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ce = Fn8070(m, a2)
	a = m.M
	if ce == 0 {
		goto d
	}
	y = ce
	goto ab
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf + 1
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cg + 1
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ch {
		goto al
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	if ci != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	cj = ay
	T = a3
	ck = b + 64
	cl = 3
	goto aJ
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto d
aY:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cB + 1
bc:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		c = V
		z = K
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cC + 1
	c = V
	z = K
	goto s
C:
	ao = F
	ap = c
	aq = 72
	ar = bI
	goto a6
am:
	bI = 0
	goto C
aZ:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bd
	}
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cF, fB)
	a = m.M
	if fC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cG = Fn8070(m, a4)
	a = m.M
	if cG == 0 {
		goto am
	}
	g = cG
	goto ae
a0:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto be
	}
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cJ, fG)
	a = m.M
	if fH == 0 {
		bI = g
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cK = Fn8070(m, a5)
	a = m.M
	if cK == 0 {
		bI = g
		goto C
	}
	e = cK
	goto af
ag:
	fO = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fO != 0 {
		Z = a6
		goto k
	}
	fP = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fP == 0)
	goto k
a1:
	cP = 1
	if c == e {
		n = cP
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bd == 0 {
		goto bf
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 1 <= cQ {
		goto bg
	}
	aC = 0
	goto t
a4:
	fL = m.G18
	if g == fL {
		n = Y
		goto a
	}
	bc = c
bh:
	if bc == 0 {
		goto bi
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cO != e {
		bc = cO
		goto bh
	}
	n = Y
	goto a
a2:
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if !(1 <= cM) {
		aC = 0
		goto t
	}
	a9 = a7 + 16
	ba = cM + -1
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = base.B2i32(cN == g) | base.B2i32(cN == e)
	if bb != 0 {
		n = bb
		goto a
	}
	if ba != 0 {
		a9 = a9 + 4
		ba = ba + -1
		goto bj
	}
	n = bb
	goto a
bi:
	fM = m.G18
	aC = base.B2i32(e == fM)
	goto t
bf:
	bg = c
bk:
	if bg == 0 {
		goto bl
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cT != e {
		bg = cT
		goto bk
	}
	n = cP
	goto a
bg:
	be = bd + 16
	bf = cQ + -1
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	cS = base.B2i32(cR == e)
	if cR == e {
		n = cS
		goto a
	}
	if bf != 0 {
		be = be + 4
		bf = bf + -1
		goto bm
	}
	n = cS
	goto a
bl:
	fN = m.G18
	n = base.B2i32(e == fN)
	goto a
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = c5
	if aE == c5 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ax
	if aF == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bi = fS
bn:
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	if I == 0 {
		goto bo
	}
	fT = m.G5
	if I != fT {
		goto bp
	}
bo:
	df = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if df != 0 {
		bi = df
		goto bn
	}
	bj = 0
	aG = bj
	k = bj
	l = bj
bq:
	di = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[294])))
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[298])))
	fW = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bl, fW)
	a = m.M
	if aa == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dj {
		A = aa
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj + 1
	A = aa
an:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f1 = m.G21
	if f0 == f1 {
		goto bs
	}
	L = 0
	ab = A
	dq = -2147483646
	dr = b0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f2 = Fn8056(m, ab, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f2
	if L == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aG
	if aH == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if k == 0 {
		p = ac
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		p = ac
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dg + 1
bu:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dh {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dh + 1
bv:
	fU = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aG = I
	k = fU
	l = bk
	goto bq
I:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	if G != 0 {
		goto bw
	}
	dE = 0
	s = dE
	d = dE
L:
	dH = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[294])))
	bo = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[296])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bo, f4)
	a = m.M
	if ae == 0 {
		goto bx
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		h = ae
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI + 1
	h = ae
ap:
	dL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[294])))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[297])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bp, f9)
	a = m.M
	if af == 0 {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		f = af
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	f = af
aq:
	bq = 0
	if d == h {
		ah = bq
		goto l
	}
	if d == f {
		ah = bq
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto ar
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gf&64 == 0 {
		goto ar
	}
	if h == 0 {
		goto bz
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if br != 0 {
		goto bA
	}
	bs = d
bB:
	if bs == 0 {
		goto bC
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dP != h {
		bs = dP
		goto bB
	}
	o = ag
b:
	aI = o
M:
	ah = base.B2i32(aI == 0)
l:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if G == 0 {
		goto au
	}
	gl = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if gl == s {
		goto au
	}
	gm = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aJ == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if s == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	if ah == bB {
		goto bD
	}
	d8 = 0
	ak = d8
	al = bB
	am = d8
	an = 76
bE:
	es = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aG
	if aN == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if l == 0 {
		goto R
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bH = 0
	if k == bH {
		t = ak
		u = al
		v = am
		w = an
		x = bH
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		t = ak
		u = al
		v = am
		w = an
		x = bH
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	ez = 0
	if ey != 0 {
		t = ak
		u = al
		v = am
		w = an
		x = ez
		goto e
	}
	eI = ak
	eJ = al
	eK = am
	eL = k
	eM = an
	eN = ez
	goto a7
br:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bF
	}
	fX = m.G15
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dk, fY)
	a = m.M
	if fZ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dl = Fn8070(m, bl)
	a = m.M
	if dl == 0 {
		goto I
	}
	A = dl
	goto an
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dm {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dm + 1
bG:
	dn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dn {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dn + 1
bH:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto av
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	L = bn
	ab = bm
	dq = 3
	dr = b + 64
	goto bt
bw:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dF + 1
bI:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		s = ad
		d = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG + 1
	s = ad
	d = N
	goto L
S:
	ak = s
	al = G
	am = bG
	an = 77
	goto bE
aw:
	bG = 0
	goto S
bx:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bJ
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, f6)
	a = m.M
	if f7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dK = Fn8070(m, bo)
	a = m.M
	if dK == 0 {
		goto aw
	}
	h = dK
	goto ap
by:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bK
	}
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dN, gb)
	a = m.M
	if gc == 0 {
		bG = h
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dO = Fn8070(m, bp)
	a = m.M
	if dO == 0 {
		bG = h
		goto S
	}
	f = dO
	goto aq
ar:
	gj = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if gj != 0 {
		ah = bq
		goto l
	}
	gk = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(gk == 0)
	goto l
bz:
	dT = 1
	if d == f {
		o = dT
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bx == 0 {
		goto bL
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= dU {
		goto bM
	}
	aI = 0
	goto M
bC:
	gg = m.G18
	if h == gg {
		o = ag
		goto b
	}
	bw = d
bN:
	if bw == 0 {
		goto bO
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dS != f {
		bw = dS
		goto bN
	}
	o = ag
	goto b
bA:
	dQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= dQ) {
		aI = 0
		goto M
	}
	bt = br + 16
	bu = dQ + -1
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(dR == h) | base.B2i32(dR == f)
	if bv != 0 {
		o = bv
		goto b
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bP
	}
	o = bv
	goto b
bO:
	gh = m.G18
	aI = base.B2i32(f == gh)
	goto M
bL:
	bA = d
bQ:
	if bA == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dX != f {
		bA = dX
		goto bQ
	}
	o = dT
	goto b
bM:
	by = bx + 16
	bz = dU + -1
bS:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	dW = base.B2i32(dV == f)
	if dV == f {
		o = dW
		goto b
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bS
	}
	o = dW
	goto b
bR:
	gi = m.G18
	o = base.B2i32(f == gi)
	goto b
bD:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+88))
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = d9
	if aK == d9 {
		goto T
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aG
	if aL == 0 {
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	if l == 0 {
		goto V
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto V
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if k == 0 {
		goto W
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	gn = m.G1
	aM = m.Env.PyObject_Repr(m, aY)
	a = m.M
	if aM == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 80
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[299])))
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gr = m.G20
	if gq != gr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
bU:
	bC = 80
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[300])))
	ai = Fn8250(m, b+76, gt)
	a = m.M
	if ai != 0 {
		goto bV
	}
	bD = 0
	B = bD
	C = bD
	D = bC
	E = bD
	goto f
bT:
	ej = Fn8249(m, aM, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	if ej != 0 {
		goto bU
	}
	Q = 80
	goto g
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ek = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ax:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	gu = m.G24
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aj = Fn8056(m, gv, b+68, -2147483647)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto ay
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	if aj == 0 {
		eo = 0
		B = bF
		C = eo
		D = bC
		E = eo
		goto f
	}
	O = 0
	Fn8097(m, aj, O, O, O)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		B = O
		C = O
		D = bC
		E = O
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	er = 80
	P = 0
	if eq != 0 {
		B = P
		C = P
		D = er
		E = P
		goto f
	}
	eQ = P
	eR = aj
	eS = P
	eT = er
	eU = P
	goto a8
}
func Fn8988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, aV, dK, am, aW, aA, aX, aB, aY, dL, dM, aC, aZ, aD, a0 int32
	var an, dN, dO, dP, dQ, dR, a1, aE, aF, a2, dS, a3, a4, aG, R, S int32
	var dT, dU, dV, dW, a5, n, e, a6, a7, dX, dY, a8, ao, a9, dZ, d0 int32
	var T, ba, bb, bc, aH, d1, aI, bd, be, Y, d2, ap, bf, bg, bh, bi int32
	var f, bj, d3, aJ, d4, Z, bk, bl, d5, d6, d7, bm, x, d8, bn, d9 int32
	var bo, ea, eb, y, bp, bq, ec, ed, aK, aL, br, bs, bt, bu, bv, aa int32
	var U, bw, g, bx, by, bz, bA, bB, ee, aM, ef, ab, bC, bD, eg, eh int32
	var ei, bE, ej, ek, el, em, en, z, eo, bF, ep, bG, eq, er, A, bH int32
	var bI, es, bJ, et, bK, eu, ev, k, bL, bM, bN, bO, bP, ew, ex, ac int32
	var bQ, bR, ey, ez, c, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, eA, eB, d, b5, b6, b7, b8, b9, eC, aN, eD, ad, ca, cb int32
	var eE, eF, eG, cc, K, cd, ce, cf, cg, eH, aO, eI, ae, ch, ci, eJ int32
	var eK, eL, cj, t, ck, cl, cm, cn, eM, eN, eO, eP, V, co, cp, cq int32
	var cr, eQ, cs, eR, ct, eS, eT, o, eU, cu, eV, cv, cw, eW, eX, cx int32
	var cy, eY, eZ, e0, e1, cz, cA, p, cB, cC, cD, cE, e2, cF, e3, cG int32
	var e4, e5, q, e6, cH, e7, cI, cJ, e8, e9, cK, fa, fb, fc, fd, cL int32
	var l, cM, cN, cO, cP, cQ, fe, aP, ff, af, cR, cS, fg, fh, fi, cT int32
	var L, aQ, cU, cV, cW, cX, fj, aR, fk, ag, cY, cZ, fl, fm, fn, c0 int32
	var u, c1, c2, c3, c4, fo, fp, fq, fr, W, c5, c6, c7, c8, c9, da int32
	var v, r, fs, ft, X, aq, db, dc, ah, ai, aj, dd, ar, de, df, dg int32
	var dh, di, as, at, au, dj, dk, h, i, j, dl, aS, aT, dm, B, C int32
	var w, D, s, E, dn, do, dp, dq, dr, aU, F, G, H, I, ds, dt int32
	var N, O, P, du, dv, dw, dx, J, Q, dy, dz, av, dA, dB, aw, dC int32
	var dD, ak, ax, fu, fv, fw, ay, dE, dF, az, dG, dH, dI, al int32
	var fx int64
	_, _, _ = dP, en, fw
	dJ = m.G0
	b = dJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	fx = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fx
	if l3 == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto g
	}
	if am == 0 {
		goto u
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto v
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 50781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 24961
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, an+94797, b+16)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	dI = m.G1
	Fn8838(m, dI+50774, 352, dI+3178)
	a = m.M
	al = 0
i:
	m.G0 = b + 96
	return al
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dE {
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dF
	if dF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 50781
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 24961
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ax+94797, b+48)
	a = m.M
	goto g
au:
	ak = R + 2
	goto e
av:
	ak = R + 3
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 + 1
aw:
	a7 = 0
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[303])))
	a8 = m.Env.PySequence_Contains(m, n, dY)
	a = m.M
	if a7 <= a8 {
		goto ax
	}
	dw = 353
ay:
	dx = m.G1
	Fn8838(m, dx+50774, dw, dx+3178)
	a = m.M
	J = a7
	Q = e
k:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		al = J
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		al = J
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		al = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	al = J
	goto i
x:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		aG = l2
		goto az
	}
	aE = l2
	aF = b + 72 + l2<<2
	a2 = a1
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dS == 0 {
		ak = aE
		goto e
	}
	a3 = aE + 1
	a4 = a2 + -1
	if a4 != 0 {
		aE = a3
		aF = aF + 4
		a2 = a4
		goto aA
	}
	aG = a3
az:
	if uint32(l2+1) < 3 {
		goto j
	}
	R = aG
	S = b + 72 + aG<<2
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if dT == 0 {
		ak = R
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if dU != 0 {
		goto aC
	}
	ak = R + 1
	goto e
ar:
	dQ = m.G1
	dR = Fn8934(m, l3, aW, b+80, b+72, l2, am, dQ+50781)
	a = m.M
	if dR < 0 {
		goto g
	}
	goto x
u:
	if l2 != 2 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto j
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	dL = m.G1
	dM = Fn8934(m, l3, aW, b+80, b+72, l2, am, dL+50781)
	a = m.M
	if dM < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto x
as:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto v
aC:
	dV = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if dV == 0 {
		goto au
	}
	dW = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if dW == 0 {
		goto av
	}
	a5 = R + 4
	if a5 != 2 {
		R = a5
		S = S + 16
		goto aB
	}
	goto j
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 != 1 {
		goto aH
	}
	if 1073741823 < ao {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
aI:
	a9 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if T != 0 {
		goto aJ
	}
	dw = 354
	goto ay
l:
	if N == 0 {
		J = O
		Q = P
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		J = O
		Q = P
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dv
	if dv != 0 {
		J = O
		Q = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	J = O
	Q = P
	goto k
c:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		N = G
		O = H
		P = I
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		N = G
		O = H
		P = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	N = G
	O = H
	P = I
	goto l
b:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if s == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dr = m.G1
	Fn8838(m, dr+50774, E, dr+3178)
	a = m.M
	aU = 0
	if B == aU {
		N = C
		O = aU
		P = D
		goto l
	}
	F = B
	G = C
	H = aU
	I = D
	goto c
q:
	dm = 0
	B = dm
	C = dm
	w = T
	D = e
	s = aS
	E = aT
	goto b
a:
	dl = m.G1
	Fn8838(m, dl+50774, i, dl+3178)
	a = m.M
	F = f
	G = h
	H = 0
	I = j
	goto c
r:
	h = 0
	i = 358
	j = e
	goto a
A:
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		h = as
		i = at
		j = e
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		h = as
		i = at
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	h = as
	i = at
	j = e
	goto a
s:
	eo = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[305])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bG == 0 {
		goto aK
	}
	eq = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, z, bF)
	a = m.M
	A = eq
aL:
	if A != 0 {
		goto aM
	}
	B = f
	C = g
	w = z
	D = e
	s = 0
	E = 360
	goto b
B:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	ek = m.G1
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+58379, b)
	a = m.M
	aS = 0
	aT = 354
	goto q
f:
	bj = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[306])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[307])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aJ, d4)
	a = m.M
	if Z == 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		x = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
	x = Z
C:
	d8 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[308])))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bo == 0 {
		goto aO
	}
	ea = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, x, bn)
	a = m.M
	y = ea
aP:
	if y != 0 {
		goto aQ
	}
	as = 0
	at = 358
	au = x
	goto A
aH:
	if 1073741823 < ao {
		f = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	f = n
	goto f
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if aH == 0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if d1 == 0 {
		goto B
	}
	aI = 0
	bd = 354
	be = m.G5
	Y = m.Env.PySlice_New(m, be, T, be)
	a = m.M
	if Y == aI {
		aS = aI
		aT = bd
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ap = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, n, Y)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if ap == 0 {
		aS = aI
		aT = bd
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		f = ap
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		f = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	f = ap
	goto f
aN:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aR
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bl, d6)
	a = m.M
	if d7 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bm = Fn8858(m, aJ)
	a = m.M
	if bm == 0 {
		goto r
	}
	x = bm
	goto C
aO:
	eb = m.Env.PyObject_GetAttr(m, x, bn)
	a = m.M
	y = eb
	goto aP
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = m.G21
	if ec == ed {
		goto aS
	}
	bv = b + 84
	aa = y
	U = 0
	bw = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	g = Fn8842(m, aa, bv, bw)
	a = m.M
	if U == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if g == 0 {
		goto r
	}
	bB = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[306])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[307])))
	ef = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aM, ef)
	a = m.M
	if ab == 0 {
		goto aU
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		z = ab
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
	z = ab
	goto s
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aV:
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bv = b + 80
	aa = aK
	U = aL
	bw = 2
	goto aT
aU:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto H
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bD, eh)
	a = m.M
	if ei != 0 {
		goto aX
	}
	h = g
	i = 360
	j = e
	goto a
H:
	bE = Fn8858(m, aM)
	a = m.M
	if bE != 0 {
		z = bE
		goto s
	}
	h = g
	i = 360
	j = e
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aK:
	er = m.Env.PyObject_GetAttr(m, z, bF)
	a = m.M
	A = er
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	es = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[305])))
	et = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bK == 0 {
		goto aY
	}
	eu = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, A, bJ)
	a = m.M
	k = eu
aZ:
	if k != 0 {
		goto a0
	}
	as = g
	at = 360
	au = A
	goto A
aY:
	ev = m.Env.PyObject_GetAttr(m, A, bJ)
	a = m.M
	k = ev
	goto aZ
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
a1:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bO + 1
a2:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	ac = m.Env.PyObject_VectorcallMethod(m, ex, b+80, int32(-2147483647), bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if ac == 0 {
		B = f
		C = g
		w = k
		D = e
		s = k
		E = 360
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c = m.Env.PyObject_VectorcallMethod(m, ez, b+80, int32(-2147483645), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if c == 0 {
		h = g
		i = 360
		j = e
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
a4:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, eB, b+80, int32(-2147483647), b4)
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
	if d == 0 {
		h = c
		i = 364
		j = c
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b9 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[306])))
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[311])))
	eD = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aN, eD)
	a = m.M
	if ad == 0 {
		goto a5
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		K = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca + 1
	K = ad
S:
	cd = m.Env.PySequence_Contains(m, K, d)
	a = m.M
	if 0 <= cd {
		goto a6
	}
	ah = d
	ai = K
	aj = 365
m:
	dd = ah
	ar = ai
	de = c
	df = aj
a7:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	di = m.G1
	Fn8838(m, di+50774, df, di+3178)
	a = m.M
	F = f
	G = dd
	H = 0
	I = de
	goto c
U:
	h = d
	i = 365
	j = c
	goto a
a5:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto a8
	}
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, cb, eF)
	a = m.M
	if eG == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cc = Fn8858(m, aN)
	a = m.M
	if cc == 0 {
		goto U
	}
	K = cc
	goto S
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	if cd != 1 {
		goto a9
	}
	cg = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[306])))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[311])))
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aO, eI)
	a = m.M
	if ae == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		t = ae
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
	t = ae
W:
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	if cm == 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto X
	}
	eM = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, t, d)
	a = m.M
	V = eM
Y:
	if V != 0 {
		goto bb
	}
	ah = d
	ai = t
	aj = 366
	goto m
Z:
	h = d
	i = 366
	j = c
	goto a
aa:
	ah = p
	ai = q
	aj = cJ
	goto m
ab:
	h = l
	i = 370
	j = c
	goto a
ac:
	h = l
	i = 371
	j = c
	goto a
d:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[303])))
	X = m.Env.PyNumber_Add(m, f, ft)
	a = m.M
	if X != 0 {
		goto bc
	}
	h = v
	i = 373
	j = r
	goto a
ad:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = c9
	r = da
	goto d
a9:
	eQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[312])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if ct == 0 {
		goto bd
	}
	eS = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	o = eS
be:
	if o != 0 {
		goto bf
	}
	h = d
	i = 368
	j = c
	goto a
ba:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bg
	}
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, ci, eK)
	a = m.M
	if eL == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cj = Fn8858(m, aO)
	a = m.M
	if cj == 0 {
		goto Z
	}
	t = cj
	goto W
X:
	if cl == 0 {
		goto bh
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if eN != 0 {
		eO = Fn8964(m, t, d)
		a = m.M
		V = eO
		goto Y
	}
bh:
	eP = Fn8965(m, t, d)
	a = m.M
	V = eP
	goto Y
bb:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		v = d
		r = V
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr == 0 {
		c9 = d
		da = V
		goto ad
	}
	v = d
	r = V
	goto d
bd:
	eT = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	o = eT
	goto be
bf:
	eU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[313])))
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cv == 0 {
		goto bi
	}
	cw = 368
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+12646)
	a = m.M
	if eX == 0 {
		goto bj
	}
	B = f
	C = d
	w = o
	D = c
	s = 0
	E = cw
	goto b
af:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	e2 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[312])))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cG == 0 {
		goto bk
	}
	e4 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, p, cF)
	a = m.M
	q = e4
bl:
	if q != 0 {
		goto bm
	}
	h = p
	i = 369
	j = c
	goto a
bi:
	cz = 0
	cA = m.Env.PyObject_Call(m, o, cu, cz)
	a = m.M
	if cA != 0 {
		p = cA
		goto af
	}
	B = f
	C = d
	w = o
	D = c
	s = cz
	E = 368
	goto b
bj:
	cx = 0
	cy = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, o, cu, cx)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		p = cy
		goto af
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto bn
	}
	eZ = m.G1
	e0 = m.G14
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+45831)
	a = m.M
bn:
	B = f
	C = d
	w = o
	D = c
	s = cx
	E = cw
	goto b
bk:
	e5 = m.Env.PyObject_GetAttr(m, p, cF)
	a = m.M
	q = e5
	goto bl
bm:
	e6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[314])))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(e7)+64))
	if cI == 0 {
		goto bo
	}
	cJ = 369
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+12646)
	a = m.M
	if e9 != 0 {
		goto aa
	}
	cK = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, q, cH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cK != 0 {
		l = cK
		goto ai
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto aa
	}
	fb = m.G1
	fc = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+45831)
	a = m.M
	ah = p
	ai = q
	aj = cJ
	goto m
ai:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	cQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[306])))
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[311])))
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fe, aP, ff)
	a = m.M
	if af == 0 {
		goto bp
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		L = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	L = af
al:
	aQ = 0
	cU = m.Env.PySequence_Contains(m, L, l)
	a = m.M
	if aQ <= cU {
		goto bq
	}
	B = f
	C = l
	w = L
	D = c
	s = aQ
	E = 370
	goto b
bo:
	cL = m.Env.PyObject_Call(m, q, cH, int32(0))
	a = m.M
	if cL != 0 {
		l = cL
		goto ai
	}
	ah = p
	ai = q
	aj = 369
	goto m
bp:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto br
	}
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cS, fh)
	a = m.M
	if fi == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cT = Fn8858(m, aP)
	a = m.M
	if cT == 0 {
		goto ab
	}
	L = cT
	goto al
bq:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	if cU != 1 {
		v = l
		r = c
		goto d
	}
	cX = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[306])))
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[311])))
	fk = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fj, aR, fk)
	a = m.M
	if ag == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		u = ag
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY + 1
	u = ag
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	if c3 == 0 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 == 0 {
		goto ao
	}
	fo = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, u, l)
	a = m.M
	W = fo
ap:
	if W != 0 {
		goto bt
	}
	B = f
	C = l
	w = u
	D = c
	s = aQ
	E = 371
	goto b
bs:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bu
	}
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, cZ, fm)
	a = m.M
	if fn == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	c0 = Fn8858(m, aR)
	a = m.M
	if c0 == 0 {
		goto ac
	}
	u = c0
	goto an
ao:
	if c2 == 0 {
		goto bv
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if fp != 0 {
		fq = Fn8964(m, u, l)
		a = m.M
		W = fq
		goto ap
	}
bv:
	fr = Fn8965(m, u, l)
	a = m.M
	W = fr
	goto ap
bt:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		v = l
		r = W
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		v = l
		r = W
		goto d
	}
	c9 = l
	da = W
	goto ad
bc:
	aq = Fn8967(m, X, r, 0)
	a = m.M
	if aq == 0 {
		dd = v
		ar = X
		de = r
		df = 373
		goto a7
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		F = f
		G = v
		H = aq
		I = r
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		F = f
		G = v
		H = aq
		I = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = f
	G = v
	H = aq
	I = r
	goto c
}
func Fn8995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, fI, b, fJ, bb, bc, co, fK, fL, S, fM, bd, cp, fN, be, cq int32
	var T, fO, cr, cs, fP, fQ, fR, ct, cu, bf, cv, bg, az, ac, U, cw int32
	var E, fS, bh, F, fT, cx, bi, cy, bj, cz, fU, i, aA, j, bk, fV int32
	var fW, k, cA, cB, fX, fY, e, cC, cD, z, cE, fZ, f0, cF, cG, aB int32
	var cH, f1, cI, bl, cJ, cK, ad, f2, f3, f4, f5, cL, cM, f6, f7, f8 int32
	var aC, cN, bm, cO, cP, cQ, bn, ae, af, cR, cS, l, cT, cU, f9, bo int32
	var s, ag, ga, gb, cV, cW, cX, cY, cZ, t, u, aD, c0, c1, c2, aE int32
	var c3, c4, c5, c6, c7, c8, c9, bp, da, db, dc, gc, dd, de, gd, ge int32
	var gf, bq, ah, ai, df, dg, dh, di, dj, dk, dl, dm, dn, v, do, gg int32
	var h, gh, G, gi, p, gj, gk, gl, aj, br, bs, dp, dq, bt, bu, dr int32
	var bv, gm, bw, ds, gn, dt, bx, du, by, bz, dv, dw, bA, dx, gp, n int32
	var aF, gq, gr, dy, dz, aG, dA, dB, dC, dD, aH, dE, dF, dG, dH, dI int32
	var dJ, aI, gs, gt, o, dK, gu, dL, gv, dM, gw, gx, w, aJ, gy, dN int32
	var gz, dO, gA, gB, f, bB, dP, dQ, dR, gC, gD, dS, dT, aK, aL, gE int32
	var dU, d, bC, dV, dW, r, q, H, gF, gG, dX, gH, bD, dY, bE, dZ int32
	var d0, bF, bG, d1, d2, gI, gJ, gK, d3, d4, gL, bH, d5, gM, gN, ak int32
	var d6, d7, g, d8, d9, ea, eb, gO, gP, al, am, ec, ed, bI, bJ, ee int32
	var ef, I, aM, A, aN, gQ, c, eg, eh, ei, ej, ek, el, gR, gS, gT int32
	var gU, em, en, gV, an, gW, gX, bK, gY, gZ, g0, g1, eo, ep, x, g2 int32
	var g3, g4, g5, g6, bL, eq, er, es, et, eu, g7, g8, V, ev, ew, ex int32
	var aO, ey, ez, eA, eB, W, eC, eD, eE, eF, eG, J, B, eH, g9, bM int32
	var ha, ao, eI, eJ, hb, hc, hd, eK, y, he, hf, bN, bO, eL, eM, eN int32
	var eO, ap, X, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, aP, bQ, bR int32
	var bS, bT, eY, eZ, e0, aq, ar, as, at, Y, Z, aa, ab, e1, e2, e3 int32
	var aQ, au, av, aw, e4, aR, e5, e6, e7, e8, bU, e9, fa, C, fb, fc int32
	var fd, fe, ff, fg, fh, fi, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, fj, fk, fl, fm, fn, fo, fp, b9, ca, cb, cc, cd int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, fq, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, a1, a2, a3, a4, a5, a6, a7, a8, a9, fr, fs, K, D int32
	var L, N, O, P, Q, R, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, ba, fF, fG, fH, ax, ay int32
	var hg int64
	_, _, _, _ = fR, f5, f8, gf
	cn = 0
	fI = m.G0
	b = fI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	fJ = m.G1
	hg = *(*int64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	if l3 == cn {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb <= -1 {
		goto d
	}
	if bb == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 58541
	fO = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	if -1 < l2 {
		goto aA
	}
	cr = T + 7675
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	if -1 < l2 {
		goto aC
	}
	cs = T + 24961
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, T+94797, b)
	a = m.M
d:
	fH = m.G1
	Fn8838(m, fH+58534, 565, fH+3178)
	a = m.M
	ax = b
	ay = 0
f:
	m.G0 = ax + 96
	return ay
R:
	cw = b + 84
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bh = fS
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	if F == 0 {
		goto aF
	}
	fT = m.G5
	if F != fT {
		goto aG
	}
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cx != 0 {
		bh = cx
		goto aE
	}
	bi = 0
	i = bi
	aA = bi
	j = bi
aH:
	bk = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[316])))
	k = Fn8831(m, fW, bk, bk)
	a = m.M
	if k != 0 {
		goto aI
	}
	v = 568
b:
	do = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if do == 0 {
		h = bk
		goto aJ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(do)+4))
	h = gg
aJ:
	gh = m.G3
	G = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = m.G4
	if h == G {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(gi)))
	if h == p {
		goto g
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gl&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aK
	}
	aj = 1
	if h == G {
		n = aj
		goto a
	}
	if h == p {
		n = aj
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if br != 0 {
		goto aL
	}
	bs = h
aM:
	if bs == 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dp != G {
		bs = dp
		goto aM
	}
	n = aj
a:
	aF = n
p:
	dy = aF
aO:
	if dy != 0 {
		goto g
	}
	dz = 0
	au = dz
	av = v
	aw = dz
aP:
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = aA
	if aR == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto q
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bU = 0
	if j == bU {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	C = 0
	if fa != 0 {
		aS = C
		aT = b
		aU = au
		aV = C
		aW = C
		aX = k
		aY = av
		aZ = aw
		a0 = C
		goto t
	}
	fb = C
	fc = C
	fd = au
	fe = j
	ff = C
	fg = av
	fh = aw
	fi = C
aQ:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	bV = fb
	bW = fc
	bX = fd
	bY = ff
	bZ = fg
	b0 = fh
	b1 = fi
T:
	b2 = bW
	b3 = bX
	b4 = bV
	b5 = bY
	b6 = bZ
	b7 = b0
	b8 = b1
U:
	fj = b2
	fk = b3
	fl = b4
	fm = b5
	fn = b6
	fo = b7
	fp = b8
aR:
	aS = fj
	aT = b
	aU = fk
	aV = fl
	aW = fm
	aX = k
	aY = fn
	aZ = fo
	a0 = fp
t:
	fq = m.G1
	Fn8838(m, fq+58534, aY, fq+3178)
	a = m.M
	ce = aS
	cf = aT
	cg = aU
	ch = aV
	ci = 0
	cj = aW
	ck = aX
	cl = aZ
	cm = a0
aS:
	if ck == 0 {
		K = ce
		D = cf
		L = cg
		N = ch
		O = ci
		P = cj
		Q = cl
		R = cm
		goto u
	}
	a1 = ce
	a2 = cf
	a3 = cg
	a4 = ch
	a5 = ci
	a6 = cj
	a7 = ck
	a8 = cl
	a9 = cm
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fr {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fs
	if fs != 0 {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	K = a1
	D = a2
	L = a3
	N = a4
	O = a5
	P = a6
	Q = a8
	R = a9
u:
	if L == 0 {
		goto v
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto v
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto w
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if K == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	fB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fB {
		goto z
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	if fC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if P == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if ba == 0 {
		ax = D
		ay = O
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fF {
		ax = D
		ay = O
		goto f
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fG
	if fG != 0 {
		ax = D
		ay = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	ax = D
	ay = O
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	U = ac
	goto R
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
	ac = az
	goto h
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cv {
		ac = bf
		goto h
	}
	bg = cv
	az = bf
	goto B
aV:
	if S == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto aU
	default:
		goto az
	}
Q:
	fK = m.G1
	fL = Fn8934(m, l3, l1+l2<<2, b+80, b+76, l2, bb, fK+58541)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fL < 0 {
		goto aV
	}
	if S != 0 {
		U = S
		goto R
	}
	fM = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[317])))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cp < 1073741824 {
		bg = cp
		az = bd
		goto B
	}
	ac = bd
	goto h
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < co {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = co + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto Q
aW:
	fN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[317])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if cq < 1073741824 {
		bg = cq
		az = be
		goto B
	}
	ac = be
	goto h
aA:
	cr = T + 7248
	goto aB
aC:
	cs = T + 95378
	goto aD
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cy + 1
aY:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
aZ:
	fU = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	i = bj
	aA = F
	j = fU
	goto aH
s:
	cd = 0
	aS = cd
	aT = b
	aU = b9
	aV = cd
	aW = ca
	aX = k
	aY = cb
	aZ = cc
	a0 = cd
	goto t
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
a0:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, fY, b+80, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	z = 569
	if e == 0 {
		v = z
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G31
	if cE == fZ {
		goto a1
	}
	f0 = m.G30
	if cE != f0 {
		goto a2
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ad = cF
		goto W
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cH {
		cI = cG
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cH + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = f1
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cJ <= 1073741823 {
		cP = aB
		cQ = cJ
		bn = bl
		goto X
	}
	ae = aB
	af = bl
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		t = ae
		u = af
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cX = e
		cY = ae
		cZ = af
		goto Z
	}
	t = ae
	u = af
i:
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD != 0 {
		goto a4
	}
	au = t
	av = 575
	aw = u
	goto aP
aa:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	v = z
	goto b
j:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		v = z
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		v = z
		goto b
	}
	dn = e
	goto aa
ab:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if ai == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if ah == 0 {
		v = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		v = z
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		v = z
		goto b
	}
	dn = ah
	goto aa
ad:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	gc = Fn8845(m)
	a = m.M
	if gc != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	dd = m.G1
	if s != 0 {
		goto a6
	}
	de = 24961
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd + de
	gd = m.G24
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, dd+48057, b+64)
	a = m.M
a5:
	bq = 0
	if s == bq {
		v = z
		goto b
	}
	ah = bq
	ai = bq
	goto ab
Z:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	t = cY
	u = cZ
	goto i
a2:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	s = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s != 0 {
		goto a8
	}
	da = 0
	goto ad
X:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cQ + 1
	ae = cP
	af = bn
	goto Y
a9:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN + 1
ba:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cO {
		ae = aC
		af = bm
		goto Y
	}
	cP = aC
	cQ = cO
	bn = bm
	goto X
W:
	if ad < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f2 = m.G1
	f3 = m.G24
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+94881, b+32)
	a = m.M
	goto j
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto a9
	}
	ad = cK
	goto W
bb:
	if ad < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	cL = m.G1
	if ad == 1 {
		goto bc
	}
	cM = 24961
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL + cM
	f6 = m.G24
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, cL+48057, b+48)
	a = m.M
	goto j
bc:
	cM = 95378
	goto bd
a8:
	ag = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ag == 0 {
		da = 1
		goto ad
	}
	ga = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gb = Fn8846(m, ga, 2)
	a = m.M
	if !(0 <= gb) {
		ah = l
		ai = ag
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		t = s
		u = ag
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		t = s
		u = ag
		goto i
	}
	cX = l
	cY = s
	cZ = ag
	goto Z
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = t
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = u
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA
	if aE == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	c7 = 0
	if j == c7 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bp = 0
	a1 = bp
	a2 = b
	a3 = t
	a4 = bp
	a5 = aD
	a6 = bp
	a7 = k
	a8 = u
	a9 = c7
	goto aT
a6:
	de = 95378
	goto a7
g:
	aG = *(*int32)(unsafe.Add(a, uint32(E)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = dA
	if aG == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aA
	if aH == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	aI = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[319])))
	o = Fn8831(m, gt, aI, aI)
	a = m.M
	if o != 0 {
		goto bg
	}
	dK = 0
	b9 = aI
	ca = dK
	cb = 578
	cc = dK
	goto s
S:
	gq = m.Env.PyErr_GivenExceptionMatches(m, h, G)
	a = m.M
	if gq != 0 {
		goto g
	}
	gr = m.Env.PyErr_GivenExceptionMatches(m, h, p)
	a = m.M
	dy = gr
	goto aO
aK:
	dt = 1
	if h == p {
		n = dt
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bx == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= du {
		goto bi
	}
	aF = 0
	goto p
aN:
	gm = m.G18
	if G == gm {
		n = aj
		goto a
	}
	bw = h
bj:
	if bw == 0 {
		goto bk
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ds != p {
		bw = ds
		goto bj
	}
	n = aj
	goto a
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= dq) {
		aF = 0
		goto p
	}
	bt = br + 16
	bu = dq + -1
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(dr == G) | base.B2i32(dr == p)
	if bv != 0 {
		n = bv
		goto a
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bl
	}
	n = bv
	goto a
bk:
	gn = m.G18
	aF = base.B2i32(p == gn)
	goto p
bh:
	bA = h
bm:
	if bA == 0 {
		goto bn
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dx != p {
		bA = dx
		goto bm
	}
	n = dt
	goto a
bi:
	by = bx + 16
	bz = du + -1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	dw = base.B2i32(dv == p)
	if dv == p {
		n = dw
		goto a
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bo
	}
	n = dw
	goto a
bn:
	gp = m.G18
	n = base.B2i32(p == gp)
	goto a
bg:
	gu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[320])))
	gv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dM == 0 {
		goto bp
	}
	gw = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, o, dL)
	a = m.M
	w = gw
bq:
	if w != 0 {
		goto br
	}
	aJ = 0
	fj = aJ
	fk = aI
	fl = aJ
	fm = aJ
	fn = 579
	fo = aJ
	fp = o
	goto aR
bp:
	gx = m.Env.PyObject_GetAttr(m, o, dL)
	a = m.M
	w = gx
	goto bq
br:
	gy = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[310])))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dO == 0 {
		goto bs
	}
	gA = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, w, dN)
	a = m.M
	f = gA
bt:
	if f != 0 {
		goto bu
	}
	bB = 0
	aP = w
	bQ = bB
	bR = bB
	bS = bB
	bT = 579
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto ag
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	if bS != 0 {
		aq = bQ
		ar = bR
		as = bS
		at = bT
		goto e
	}
	e0 = 0
	b2 = f
	b3 = e0
	b4 = bR
	b5 = bQ
	b6 = bT
	b7 = e0
	b8 = o
	goto U
bs:
	gB = m.Env.PyObject_GetAttr(m, w, dN)
	a = m.M
	f = gB
	goto bt
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e1 <= 1073741823 {
		goto bw
	}
	e2 = 0
	bV = Y
	bW = f
	bX = e2
	bY = aa
	bZ = ab
	b0 = e2
	b1 = o
	goto T
e:
	Y = ar
	Z = as
	aa = aq
	ab = at
	goto k
bu:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gC = m.G30
	if dR == gC {
		goto bx
	}
	gD = m.G31
	if dR != gD {
		goto by
	}
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		dT = 0
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dS + 1
	dT = 0
bz:
	d = U
	bC = dT
	dV = 0
bA:
	dW = 0
	r = dW
	q = dW
	H = dV
bB:
	if bC != 0 {
		goto bC
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G30
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gF != gG {
		goto bD
	}
	if dX <= H {
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gH+H<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dY < 1073741824 {
		d0 = dY
		bF = bD
		goto ai
	}
	bG = bD
aj:
	g = bG
	d8 = H + 1
bE:
	if r == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eb + 1
bF:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G21
	if gO == gP {
		goto bG
	}
	I = f
	aM = -2147483646
	A = 0
	aN = cw
L:
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = Fn8842(m, I, aN, aM)
	a = m.M
	if A == 0 {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto M
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto ak
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if c != 0 {
		goto bH
	}
	Y = g
	Z = d
	aa = q
	ab = 581
	goto k
c:
	eH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[306])))
	bM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[321])))
	ha = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bM, ha)
	a = m.M
	if ao == 0 {
		goto bI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eI {
		y = ao
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI + 1
	y = ao
al:
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hf = m.G21
	if he == hf {
		goto bJ
	}
	ap = y
	X = 0
	eP = -2147483647
	eQ = cw
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	eR = Fn8842(m, ap, eQ, eP)
	a = m.M
	if X == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	bP = 0
	if eR == bP {
		goto bL
	}
	ce = f
	cf = b
	cg = bP
	ch = J
	ci = eR
	cj = B
	ck = k
	cl = 0
	cm = o
	goto aS
an:
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	J = eE
	B = eF
	goto c
m:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if eC <= 1073741823 {
		goto bM
	}
	J = g
	B = W
	goto c
n:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bN:
	eu = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g8, b+80, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if V != 0 {
		goto bO
	}
	aq = c
	ar = g
	as = d
	at = 584
	goto e
ap:
	if es != 0 {
		goto n
	}
	W = c
	goto m
o:
	ep = 583
	x = m.Env.PyObject_RichCompare(m, g, an, int32(2))
	a = m.M
	if x == 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	g2 = m.G12
	if x == g2 {
		goto aq
	}
	g3 = m.G11
	if x == g3 {
		goto aq
	}
	g4 = m.G5
	if x != g4 {
		goto bP
	}
aq:
	g5 = m.G12
	bL = base.B2i32(x == g5)
bQ:
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if bL < 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	es = bL
	goto ap
bR:
	eo = 0
	Y = eo
	Z = aK
	aa = eo
	ab = 580
	goto k
by:
	aK = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aK == 0 {
		aL = 0
		b2 = f
		b3 = aL
		b4 = aL
		b5 = aL
		b6 = 580
		b7 = aL
		b8 = o
		goto U
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	if dU == 0 {
		goto bR
	}
	d = aK
	bC = dU
	dV = -1
	goto bA
bS:
	gV = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[324])))
	gW = m.G5
	if an != gW {
		goto bT
	}
	gX = m.G5
	if g != gX {
		goto o
	}
	goto n
l:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[325])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d5 {
		ak = bH
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d5 + 1
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[325])))
	ak = gN
bU:
	if q == 0 {
		J = r
		B = ak
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		J = r
		B = ak
		goto c
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 == 0 {
		eE = r
		eF = ak
		eG = q
		goto an
	}
	J = r
	B = ak
	goto c
bC:
	d1 = m.T0[bC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if d1 != 0 {
		g = d1
		d8 = H
		goto bE
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto l
	}
	gI = m.G25
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn8859(m, d2, gJ)
	a = m.M
	if gK != 0 {
		goto bV
	}
	Y = r
	Z = d
	aa = q
	ab = 580
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
	bG = bF
	goto aj
bD:
	if dX <= H {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dZ {
		bG = bE
		goto aj
	}
	d0 = dZ
	bF = bE
	goto ai
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bG:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ec + 1
bW:
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ed + 1
bX:
	bI = 3
	bJ = b + 80
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = al
	aM = bI
	A = am
	aN = bJ
	goto L
bH:
	if q == 0 {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	gR = m.G12
	if c == gR {
		goto at
	}
	gS = m.G11
	if c == gS {
		goto at
	}
	gT = m.G5
	if c != gT {
		goto bY
	}
at:
	gU = m.G12
	en = base.B2i32(c == gU)
bZ:
	if en == 0 {
		r = g
		q = c
		H = d8
		goto bB
	}
	goto bS
bY:
	em = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= em {
		en = em
		goto bZ
	}
	aq = c
	ar = g
	as = d
	at = 582
	goto e
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = m.G33
	if bK == gY {
		goto o
	}
	gZ = m.G34
	if bK != gZ {
		goto b0
	}
	if g == an {
		goto n
	}
	goto o
b0:
	g0 = m.G20
	if bK != g0 {
		goto o
	}
	if g == an {
		goto n
	}
	g1 = m.Env.PyUnicode_Equal(m, g, an)
	a = m.M
	es = base.B2i32(g1 != 0)
	goto ap
bP:
	g6 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bL = g6
	goto bQ
bO:
	ex = 0
	aO = Fn8966(m, V, ex, ex)
	a = m.M
	if aO == 0 {
		aP = V
		bQ = c
		bR = g
		bS = d
		bT = 584
		goto bv
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		W = aO
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	if eB != 0 {
		W = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = aO
	goto m
bM:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		J = g
		B = W
		goto c
	}
	eE = g
	eF = W
	eG = d
	goto an
av:
	bV = J
	bW = f
	bX = eW
	bY = B
	bZ = eX
	b0 = 0
	b1 = o
	goto T
aw:
	eW = 0
	eX = 588
	goto av
bI:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b1
	}
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, eJ, hc)
	a = m.M
	if hd == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eK = Fn8858(m, bM)
	a = m.M
	if eK == 0 {
		goto aw
	}
	y = eK
	goto al
bJ:
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eL {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eL + 1
b2:
	eM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eM + 1
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ap = bN
	X = bO
	eP = 2
	eQ = b + 80
	goto bK
bL:
	eW = bP
	eX = 588
	goto av
bw:
	e3 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e3
	aQ = 0
	if e3 != 0 {
		aS = f
		aT = b
		aU = aQ
		aV = Y
		aW = aa
		aX = k
		aY = ab
		aZ = aQ
		a0 = o
		goto t
	}
	fb = Y
	fc = f
	fd = aQ
	fe = Z
	ff = aa
	fg = ab
	fh = aQ
	fi = o
	goto aQ
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, d6, b, br, aG, aH, bs, aI, bt, aJ, bu, d7, d8, bv, d9, bw int32
	var ea, bx, ak, eb, aK, ec, al, by, aL, aM, bz, aN, bA, ed, bB, ee int32
	var bC, Y, ef, bD, bE, eg, eh, ei, R, g, B, bF, bG, ej, ek, aO int32
	var l, aP, el, em, C, bH, en, eo, aQ, h, bI, bJ, bK, bL, Z, bM int32
	var bN, ep, bO, eq, bP, er, es, i, bQ, et, eu, aa, d, bR, aR, bS int32
	var bT, bU, bV, ab, ev, bW, ew, bX, ex, ey, j, bY, ez, eA, eB, eC int32
	var bZ, b0, b1, b2, b3, eD, b4, eE, b5, eF, eG, O, b6, b7, b8, eH int32
	var b9, eI, ca, eJ, eK, e, eL, cb, eM, cc, eN, eO, c, aS, cd, ce int32
	var eP, ac, eQ, eR, aT, eS, eT, eU, eV, w, eW, eX, eY, eZ, e0, aU int32
	var cf, cg, ch, ci, aV, e1, e2, x, cj, e3, ck, e4, cl, e5, e6, S int32
	var e7, e8, cm, cn, co, cp, cq, aW, cr, cs, ct, cu, cv, cw, cx, e9 int32
	var fa, cy, f, cz, cA, fb, y, fc, cB, fd, aX, fe, cC, aY, z, ff int32
	var fg, fh, fi, fj, am, cD, cE, fk, ad, aZ, cF, a0, cG, cH, cI, cJ int32
	var ae, cK, a1, a2, a3, fl, fm, a4, cL, fn, fo, af, cM, fp, fq, ag int32
	var cN, an, cO, fr, a5, cP, fs, ft, cQ, cR, cS, ao, ap, aq, cT, cU int32
	var a6, fu, fv, fw, cV, n, cW, cX, cY, cZ, c0, c1, c2, fx, fy, c3 int32
	var ar, c4, as, c5, A, a7, c6, fz, fA, c7, fB, fC, c8, fD, a8, c9 int32
	var fE, fF, at, da, db, D, au, dc, fG, dd, fH, fI, av, de, df, dg int32
	var ah, a9, dh, ba, fJ, P, di, fK, fL, dj, dk, dl, dm, dn, bb, do int32
	var dp, dq, aw, bc, bd, be, bf, bg, bh, bi, T, U, V, W, dr, ds int32
	var dt, du, dv, dw, dx, dy, bj, ax, bk, bl, bm, bn, bo, bp, bq, o int32
	var p, q, r, s, t, u, v, dz, E, F, G, H, I, J, K, L int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var Q, k, N, dQ, dR, ay, dS, dT, az, dU, dV, aA, dW, dX, dY, aB int32
	var fM, fN, fO, aC, dZ, d0, aD, d1, d2, aE, d3, d4, d5, ai, aj int32
	var fP, fQ int64
	var X float64
	_, _, _ = ef, ei, fO
	aF = 0
	d6 = m.G0
	b = d6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	if l3 == aF {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto n
	}
	if aG == 0 {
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
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 55037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24961
	ef = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ar
	}
	bD = Y + 7248
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 2 {
		goto at
	}
	bE = 3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, Y+94797, b)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	d5 = m.G1
	Fn9023(m, d5+55017, 120, d5+2340)
	a = m.M
	ai = b
	aj = 0
g:
	m.G0 = ai + 112
	return aj
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 55037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 24961
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aB+94797, b+32)
	a = m.M
	goto n
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
av:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[328])))
	aO = 0
	l = Fn9019(m, ek, aO, aO)
	a = m.M
	if l == aO {
		goto aw
	}
	aP = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[329])))
	C = Fn9019(m, em, aP, aP)
	a = m.M
	if C != 0 {
		goto ax
	}
	bK = 0
	bL = 141
ay:
	Z = 0
	o = B
	p = Z
	q = Z
	r = bK
	s = Z
	t = bL
	u = Z
	v = Z
a:
	dz = m.G1
	Fn9023(m, dz+55017, t, dz+2340)
	a = m.M
	E = o
	F = p
	G = q
	H = r
	I = s
	J = aP
	K = u
	L = v
h:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if C == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if G == 0 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		Q = E
		k = b
		N = J
		goto i
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = E
	k = b
	N = J
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		goto M
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if ay == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if az == 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto x
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if aA == 0 {
		ai = k
		aj = N
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		ai = k
		aj = N
		goto g
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		ai = k
		aj = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ai = k
	aj = N
	goto g
G:
	switch l2 + -2 {
	case 0:
		aL = aF
		goto N
	case 1:
		goto az
	default:
		goto aq
	}
H:
	d7 = m.G1
	d8 = Fn9127(m, l3, l1+l2<<2, b+80, b+64, l2, aG, d7+55037)
	a = m.M
	if d8 < 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != 0 {
		ak = bv
		goto aA
	}
	d9 = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto aB
	}
	ea = m.G12
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
aB:
	bx = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ak = bx
aA:
	if 1 < uint32(l2) {
		R = ak
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eb == 0 {
		dY = l2
		goto K
	}
	aK = l2 + 1
	if aK == 2 {
		R = ak
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b+64+aK<<2)))
	if ec == 0 {
		dY = aK
		goto K
	}
	R = ak
	goto d
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto I
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	goto J
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aL != 0 {
		R = aL
		goto d
	}
	ed = m.G12
	bB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bB {
		goto aH
	}
	ee = m.G12
	*(*int32)(unsafe.Add(a, uint32(ee))) = bB + 1
aH:
	bC = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	R = bC
	goto d
az:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aL = al
	goto N
ar:
	bD = Y + 7675
	goto as
at:
	bE = 2
	goto au
y:
	o = h
	p = bk
	q = bl
	r = bm
	s = bn
	t = bo
	u = bp
	v = bq
	goto a
z:
	ax = 0
	bk = d
	bl = ax
	bm = aa
	bn = ax
	bo = bj
	bp = ax
	bq = ax
	goto y
O:
	dy = 0
	E = dt
	F = d
	G = dy
	H = dy
	I = du
	J = dv
	K = dw
	L = dx
	goto h
c:
	dr = m.G1
	Fn9023(m, dr+55017, U, dr+2340)
	a = m.M
	ds = 0
	dt = T
	du = ds
	dv = ds
	dw = V
	dx = W
	goto O
A:
	T = h
	U = bh
	V = 0
	W = bi
	goto c
B:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	T = bc
	U = bd
	V = bf
	W = bg
	goto c
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		ba = a9
		goto aJ
	}
	dh = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	ba = dh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	fJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[330])))
	if P == 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = di + 1
aL:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[331])))
	dj = m.Env.PyObject_VectorcallMethod(m, fL, b+80, int32(-2147483646), P)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	bb = 0
	if dj == bb {
		goto aM
	}
	do = 0
	dt = h
	du = do
	dv = dj
	dw = do
	dx = bb
	goto O
S:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de <= 1073741823 {
		goto aN
	}
	bh = 146
	bi = 0
	goto A
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if b1 == 0 {
		goto P
	}
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[332])))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	O = eF
aP:
	if O == 0 {
		bj = bY
		goto z
	}
	b6 = m.Env.PyObject_Size(m, O)
	a = m.M
	if b6 != -1 {
		goto aQ
	}
	av = O
	goto S
aw:
	b0 = m.G1
	Fn9023(m, b0+55017, 140, b0+2340)
	a = m.M
	Q = B
	k = b
	N = 0
	goto i
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ep = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[333])))
	eq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bP == 0 {
		goto aS
	}
	er = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, C, bO)
	a = m.M
	i = er
aT:
	if i == 0 {
		bV = aQ
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aa = 0
	d = m.Env.PyObject_VectorcallMethod(m, eu, b+80, int32(-2147483646), aa)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto C
	}
	aR = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		bT = aR
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS
aW:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if d != 0 {
		goto aX
	}
	bV = aa
aU:
	ab = 0
	bk = ab
	bl = ab
	bm = bV
	bn = ab
	bo = 145
	bp = ab
	bq = ab
	goto y
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aQ = 0
	h = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), aQ)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if h != 0 {
		goto aR
	}
	bK = aQ
	bL = 144
	goto ay
aS:
	es = m.Env.PyObject_GetAttr(m, C, bO)
	a = m.M
	i = es
	goto aT
aX:
	ev = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[332])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bX == 0 {
		goto aZ
	}
	ex = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, d, bW)
	a = m.M
	j = ex
a0:
	bY = 146
	if j == 0 {
		bj = bY
		goto z
	}
	ez = m.G12
	if j == ez {
		goto X
	}
	eA = m.G11
	if j == eA {
		goto X
	}
	eB = m.G5
	if j != eB {
		goto a1
	}
X:
	eC = m.G12
	b1 = base.B2i32(j == eC)
	goto T
aZ:
	ey = m.Env.PyObject_GetAttr(m, d, bW)
	a = m.M
	j = ey
	goto a0
a1:
	bZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bZ {
		b1 = bZ
		goto T
	}
	av = j
	goto S
aO:
	eG = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	O = eG
	goto aP
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if b6 < 2 {
		goto P
	}
	eH = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[332])))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if ca == 0 {
		goto a2
	}
	eJ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	e = eJ
a3:
	if e != 0 {
		goto a4
	}
	bj = 147
	goto z
a2:
	eK = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	e = eK
	goto a3
a4:
	eL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[336])))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cc == 0 {
		goto a5
	}
	eN = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, d, cb)
	a = m.M
	c = eN
a6:
	if c != 0 {
		goto a7
	}
	aS = 0
	bk = d
	bl = aS
	bm = aa
	bn = aS
	bo = 148
	bp = aS
	bq = e
	goto y
a5:
	eO = m.Env.PyObject_GetAttr(m, d, cb)
	a = m.M
	c = eO
	goto a6
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[337])))
	eQ = m.G5
	if ac != eQ {
		goto a8
	}
	eR = m.G5
	if e != eR {
		goto j
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cw + 1
a9:
	cx = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cy = 0
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+80, int32(-2147483646), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if f != 0 {
		goto ba
	}
	ao = cy
	ap = 0
	aq = 158
E:
	cT = 0
	o = c
	p = d
	q = ao
	r = ap
	s = cT
	t = aq
	u = cT
	v = e
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c2 = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[340])))
	c3 = Fn9148(m, n, fy)
	a = m.M
	if c2 <= c3 {
		goto bc
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 163
	u = c2
	v = e
	goto a
ab:
	c1 = 0
	o = c
	p = d
	q = c1
	r = cY
	s = c1
	t = cZ
	u = c0
	v = e
	goto a
b:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	a6 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cV = 0
	n = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483644), cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if n != 0 {
		goto bb
	}
	cY = f
	cZ = 162
	c0 = cV
	goto ab
ad:
	ao = 0
	ap = cv
	aq = 151
	goto E
ae:
	if ci != 0 {
		goto D
	}
	aV = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[342])))
	x = Fn9019(m, e2, aV, aV)
	a = m.M
	if x != 0 {
		goto be
	}
	ao = 0
	ap = aV
	aq = 172
	goto E
j:
	w = m.Env.PyObject_RichCompare(m, e, ac, int32(2))
	a = m.M
	if w == 0 {
		cv = aa
		goto ad
	}
	eW = m.G12
	if w == eW {
		goto af
	}
	eX = m.G11
	if w == eX {
		goto af
	}
	eY = m.G5
	if w != eY {
		goto bf
	}
af:
	eZ = m.G12
	aU = base.B2i32(w == eZ)
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	ch = 0
	if aU < ch {
		cv = ch
		goto ad
	}
	ci = aU
	goto ae
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = m.G33
	if aT == eS {
		goto j
	}
	eT = m.G34
	if aT != eT {
		goto bh
	}
	if e == ac {
		goto D
	}
	goto j
bh:
	eU = m.G20
	if aT != eU {
		goto j
	}
	if e == ac {
		goto D
	}
	eV = m.Env.PyUnicode_Equal(m, e, ac)
	a = m.M
	ci = base.B2i32(eV != 0)
	goto ae
bf:
	e0 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aU = e0
	goto bg
be:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cj + 1
bi:
	e3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[343])))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cl == 0 {
		goto bj
	}
	e5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, x, ck)
	a = m.M
	S = e5
bk:
	if S == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cm = m.Env.PyObject_VectorcallMethod(m, e8, b+80, int32(-2147483644), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	aW = 0
	if cm == aW {
		goto bm
	}
	cr = 0
	E = c
	F = d
	G = cr
	H = aW
	I = cr
	J = cm
	K = x
	L = e
	goto h
bj:
	e6 = m.Env.PyObject_GetAttr(m, x, ck)
	a = m.M
	S = e6
	goto bk
bl:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs <= 1073741823 {
		goto bn
	}
	T = c
	U = 174
	V = x
	W = e
	goto c
bm:
	cY = aW
	cZ = 174
	c0 = x
	goto ab
bn:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	cu = 174
	if ct == 0 {
		bc = c
		bd = cu
		be = g
		bf = x
		bg = e
		goto B
	}
	T = c
	U = cu
	V = x
	W = e
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	fb = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[340])))
	fc = m.G5
	if y == fc {
		goto aj
	}
	if f == y {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G33
	if cB != fd {
		goto bo
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 15 < uint32(aX) {
		goto bp
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if base.F64_lt(X, base.F64_convert_i32_s(fe*(1-aX&3))) != 0 {
		goto e
	}
	goto b
ak:
	ao = cS
	ap = f
	aq = 159
	goto E
e:
	fr = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[345])))
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		cQ = a5
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[345])))
	cQ = ft
bq:
	cR = 0
	E = c
	F = d
	G = cR
	H = f
	I = 0
	J = cQ
	K = cR
	L = e
	goto h
al:
	if cO == 0 {
		goto b
	}
	goto e
k:
	cO = int32(uint32(an) >> 31)
	goto al
F:
	if ag == 0 {
		goto b
	}
	if ad&2 != 0 {
		goto br
	}
	cN = ag
bs:
	an = cN
	goto k
bt:
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ag = fp - fq
	goto F
l:
	cM = 0
	if af < cM {
		cS = cM
		goto ak
	}
	cO = af
	goto al
aj:
	fn = m.Env.PyObject_RichCompare(m, f, y, int32(0))
	a = m.M
	fo = Fn9125(m, fn)
	a = m.M
	af = fo
	goto l
bo:
	fk = m.G34
	if cB != fk {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ad != aZ {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto b
	}
	if ae == 1 {
		goto bt
	}
	cK = ae<<2 + 8
	a1 = ae
	a2 = f + cK
	a3 = y + cK
bw:
	fl = *(*int32)(unsafe.Add(a, uint32(a2)))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = fl - fm
	if uint32(a1) < 2 {
		ag = a4
		goto F
	}
	cL = -4
	if a4 == 0 {
		a1 = a1 + -1
		a2 = a2 + cL
		a3 = a3 + cL
		goto bw
	}
	ag = a4
	goto F
bp:
	if uint64(base.I64_reinterpret_f64(X)<<1) < 18437736874454810624 {
		goto bx
	}
	if base.F64_lt(X, float64(0)) == 0 {
		goto b
	}
	goto e
bx:
	cC = aX & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto by
	}
	if 1 < uint32(cC) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) != 0 {
		goto e
	}
bz:
	aY = 0
	z = m.Env.PyObject_RichCompare(m, f, y, aY)
	a = m.M
	if z == aY {
		cS = aY
		goto ak
	}
	ff = m.G12
	if z == ff {
		goto am
	}
	fg = m.G11
	if z == fg {
		goto am
	}
	fh = m.G5
	if z != fh {
		goto bA
	}
am:
	fi = m.G12
	am = base.B2i32(z == fi)
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		af = am
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		af = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	af = am
	goto l
by:
	if cC == 0 {
		goto e
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bz
bA:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	am = fj
	goto bB
bu:
	cF = 3
	a0 = ad & cF
	cG = aZ & cF
	if !(uint32(a0) <= uint32(cG)) {
		an = -1
		goto k
	}
	if !(uint32(cG) <= uint32(a0)) {
		an = 1
		goto k
	}
	cH = 3
	cI = int32(uint32(ad) >> (uint(cH) % 32))
	cJ = (cI - int32(uint32(aZ)>>(uint(cH)%32))) * (1 - a0)
	if cJ != 0 {
		an = cJ
		goto k
	}
	ae = cI
	goto bv
br:
	cN = 0 - ag
	goto bs
bc:
	if c3 == 0 {
		goto bC
	}
	ar = 0
	c4 = Fn9149(m, c, ar, b+104, ar, ar)
	a = m.M
	if c4 != 0 {
		A = c4
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 164
	u = ar
	v = e
	goto a
an:
	a7 = 0
	c6 = 167
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[346])))
	c7 = m.Env.PySequence_Contains(m, A, fA)
	a = m.M
	if a7 <= c7 {
		goto bD
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = a7
	v = e
	goto a
bC:
	as = 0
	c5 = Fn9149(m, c, as, b+108, as, as)
	a = m.M
	if c5 != 0 {
		A = c5
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 166
	u = as
	v = e
	goto a
bD:
	if c7 == 1 {
		goto ao
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[347])))
	c8 = m.Env.PySequence_Contains(m, A, fC)
	a = m.M
	if 0 <= c8 {
		goto bE
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = 0
	v = e
	goto a
m:
	au = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if au != 0 {
		goto bF
	}
	o = c
	p = d
	q = n
	r = f
	s = D
	t = 169
	u = a7
	v = e
	goto a
ao:
	fD = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[348])))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		at = a8
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[348])))
	at = fF
bG:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		D = at
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		D = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = at
	goto m
bE:
	if c8 == 0 {
		goto ao
	}
	D = A
	goto m
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = D
	fG = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < dd {
		goto bI
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = dd + 1
bI:
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = fI
	E = c
	F = d
	G = n
	H = f
	I = D
	J = au
	K = 0
	L = e
	goto h
aN:
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	dg = 146
	ah = 0
	if df == ah {
		bc = h
		bd = dg
		be = av
		bf = ah
		bg = ah
		goto B
	}
	T = h
	U = dg
	V = ah
	W = ah
	goto c
aK:
	if ba <= 1073741823 {
		goto bJ
	}
	bh = 150
	bi = 0
	goto A
aM:
	bh = 150
	bi = bb
	goto A
bJ:
	dp = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	dq = 150
	aw = 0
	if dp != 0 {
		T = h
		U = dq
		V = aw
		W = aw
		goto c
	}
	bc = h
	bd = dq
	be = g
	bf = aw
	bg = aw
	goto B
}
func Fn9777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, er, b, bs, es, aY, et, Q, bt, bu, eu, ev, ew, aZ, a0, bv int32
	var y, ex, bw, ey, bx, ez, eA, d, by, as, bz, bA, bB, bC, eB, a1 int32
	var eC, R, bD, bE, eD, eE, eF, bF, a2, S, T, U, bG, V, eG, eH int32
	var e, bH, bI, bJ, bK, bL, bM, bN, W, eI, eJ, eK, eL, bO, bP, bQ int32
	var bR, bS, eM, a3, eN, X, bT, bU, eO, eP, eQ, bV, a4, bW, eR, eS int32
	var z, eT, eU, c, a5, Y, bX, bY, at, K, eV, a6, A, eW, bZ, a7 int32
	var b0, a8, b1, eX, au, f, g, b2, b3, eY, eZ, Z, aa, b4, b5, a9 int32
	var ba, b6, b7, i, h, av, aw, b8, e0, B, b9, r, ca, cb, cc, cd int32
	var ce, cf, C, cg, ch, ci, cj, j, ck, cl, cm, cn, e1, e2, n, co int32
	var bb, cp, cq, cr, e3, e4, L, N, cs, ct, bc, bd, cu, cv, s, ax int32
	var D, ay, cw, ab, cx, cy, cz, cA, cB, cC, az, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, e5, e6, e7, e8, e9, E, cP, cQ, aA int32
	var cR, cS, F, aB, cT, cU, cV, cW, fa, aC, G, t, fb, cX, fc, fd int32
	var fe, ff, fg, be, cY, bf, cZ, fh, c0, bg, c1, fi, fj, bh, aD, fk int32
	var bi, fl, ac, c2, c3, fm, fn, fo, c4, o, fp, c5, fq, c6, fr, fs int32
	var p, c7, c8, c9, ft, fu, bj, bk, da, db, dc, dd, O, ad, de, df int32
	var fv, fw, aE, dg, dh, di, dj, aF, dk, dl, dm, fx, bl, fy, ae, dn int32
	var do, fz, fA, fB, dp, q, fC, fD, af, ag, dq, dr, bm, bn, ds, dt int32
	var u, aG, H, aH, du, ah, dv, dw, dx, dy, bo, dz, dA, bp, dB, dC int32
	var bq, dD, dE, dF, aI, dG, dH, dI, dJ, dK, dL, dM, dN, k, l, dO int32
	var aJ, dP, dQ, dR, dS, dT, dU, dV, v, fE, fF, aK, aL, dW, dX, dY int32
	var dZ, d0, ai, d1, P, d2, br, d3, d4, d5, d6, d7, d8, w, x, aj int32
	var ak, d9, al, am, an, ao, ap, ea, aM, aN, aO, aP, aQ, aR, eb, ec int32
	var I, aS, J, aT, aU, ed, ee, aV, ef, eg, aW, eh, ei, ej, ek, el int32
	var em, aq, ar, en, eo, ep, eq int32
	_ = e9
	aX = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	bs = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[349])))
	aY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[350])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if Q == aX {
		goto aq
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	y = Q
as:
	ex = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[351])))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bx == 0 {
		goto at
	}
	ez = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, y, bw)
	a = m.M
	d = ez
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	by = 0
	as = 25
	if d != 0 {
		goto av
	}
	S = 0
	T = by
	U = as
e:
	bG = 0
	al = S
	am = bG
	an = T
	ao = U
	ap = bG
h:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ea == 0 {
		I = al
		aS = am
		J = an
		aT = ao
		aU = ap
		goto i
	}
	aM = al
	aN = am
	aO = an
	aP = ao
	aQ = ap
	aR = ea
aw:
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		I = aM
		aS = aN
		J = aO
		aT = aP
		aU = aQ
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		I = aM
		aS = aN
		J = aO
		aT = aP
		aU = aQ
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	I = aM
	aS = aN
	J = aO
	aT = aP
	aU = aQ
i:
	if I == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV == 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aW == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	el = m.G1
	Fn9738(m, el+6381, aT, el+3532)
	a = m.M
	em = 0
	aq = aS
	ar = aU
ax:
	if aq == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	if ar == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	m.G0 = b + 32
	return em
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eH, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if e == W {
		al = W
		am = W
		an = bL
		ao = as
		ap = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eI = m.G12
	if e == eI {
		goto N
	}
	eJ = m.G11
	if e == eJ {
		goto N
	}
	eK = m.G5
	if e != eK {
		goto ay
	}
N:
	eL = m.G12
	bQ = base.B2i32(e == eL)
az:
	if bQ != 0 {
		goto aA
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	bS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[349])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[353])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if X == bR {
		goto aB
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	v = X
aD:
	fE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fF = m.G21
	if fE == fF {
		goto aE
	}
	d0 = b + 12
	ai = v
	d1 = -2147483648
	P = 0
aF:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	br = Fn9735(m, ai, d0, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	if P == d2 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if br != 0 {
		goto aG
	}
	aj = d5
	ak = 27
f:
	d9 = 0
	al = d9
	am = e
	an = aj
	ao = ak
	ap = d9
	goto h
aq:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto P
	}
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bu, ev)
	a = m.M
	if ew != 0 {
		goto aH
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	S = aZ
	T = aZ
	U = 25
	goto e
P:
	a0 = Fn9740(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	if a0 != 0 {
		y = a0
		goto as
	}
	bv = 0
	S = bv
	T = bv
	U = 25
	goto e
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
at:
	eA = m.Env.PyObject_GetAttr(m, y, bw)
	a = m.M
	d = eA
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aI:
	bC = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[349])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[354])))
	eC = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eB, a1, eC)
	a = m.M
	if R == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	V = R
	goto J
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto R
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bE, eE)
	a = m.M
	if eF != 0 {
		goto aL
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	S = d
	T = bF
	U = as
	goto e
R:
	a2 = Fn9740(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	if a2 != 0 {
		V = a2
		goto J
	}
	S = d
	T = by
	U = as
	goto e
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ay:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto az
	}
	aj = bO
	ak = 26
	goto f
b:
	em = w
	aq = e
	ar = x
	goto ax
aA:
	bW = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[356])))
	z = Fn9732(m, eS, b+8, 1)
	a = m.M
	if z != 0 {
		goto aM
	}
	aj = 0
	ak = 30
	goto f
aB:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto S
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bU, eP)
	a = m.M
	if eQ != 0 {
		goto aN
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bV
	aj = bV
	ak = 27
	goto f
S:
	a4 = Fn9740(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	if a4 != 0 {
		v = a4
		goto aD
	}
	aj = 0
	ak = 27
	goto f
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[355])))
	c = Fn9733(m, z, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		a5 = 0
		aM = a5
		aN = e
		aO = a5
		aP = 30
		aQ = a5
		aR = z
		goto aw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	at = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a6 = eV
aO:
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	if A == 0 {
		goto aP
	}
	eW = m.G5
	if A != eW {
		goto aQ
	}
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bZ != 0 {
		a6 = bZ
		goto aO
	}
	a7 = 0
	au = a7
	f = a7
	g = a7
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aS:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = m.G21
	if eY != eZ {
		i = c
		h = b2
		av = at
		aw = -2147483648
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
aU:
	a9 = 1
	ba = b + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		i = Z
		h = aa
		av = ba
		aw = a9
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		i = Z
		h = aa
		av = ba
		aw = a9
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = Z
	h = aa
	av = ba
	aw = a9
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	b8 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e0
	B = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[358])))
	if B == 0 {
		goto aV
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b9 + 1
aW:
	r = m.Env.PyObject_Vectorcall(m, i, av, aw, B)
	a = m.M
	if h == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto s
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if r != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aB == F {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fa = m.G15
	aC = 35
	if cW == cV {
		k = F
		l = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fa)))
	if G == t {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if cX&67108864 == 0 {
		goto aY
	}
	fc = Fn9779(m, G, t)
	a = m.M
	bh = fc
W:
	if bh == 0 {
		k = F
		l = aC
		goto a
	}
v:
	aD = m.G1
	Fn9738(m, aD+6381, 35, aD+3532)
	a = m.M
	Fn9780(m, K, b+28, b+20, b+24)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[349])))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[359])))
	fl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bi, fl)
	a = m.M
	if ac == 0 {
		goto aZ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		o = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2 + 1
	o = ac
X:
	fp = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[360])))
	fq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if c6 == 0 {
		goto a0
	}
	fr = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, o, c5)
	a = m.M
	p = fr
a1:
	c7 = 37
	if p != 0 {
		goto a2
	}
	k = o
	l = c7
a:
	dO = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = au
	if aJ == 0 {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dT = 0
	if g == dT {
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	al = dT
	am = e
	an = k
	ao = l
	ap = c
	goto h
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b0 + 1
a3:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b1 + 1
a4:
	eX = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	au = A
	f = a8
	g = eX
	goto aR
Y:
	k = F
	l = 37
	goto a
Z:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = dN
	x = c
	goto b
d:
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cP {
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cQ
	if cQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = C
	goto d
a5:
	e5 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = m.G1
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+32630, b)
	a = m.M
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
aV:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cM
	if h == cM {
		E = i
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		E = i
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		E = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = i
	goto d
aX:
	C = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if C == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	if cj == 0 {
		goto a5
	}
	j = m.T0[cj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if j != 0 {
		goto a7
	}
	Fn9778(m)
	a = m.M
	goto aa
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
a8:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.Env.PyObject_VectorcallMethod(m, e2, b+8, int32(-2147483647), cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto z
	}
	bb = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		cq = bb
		goto a9
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp
a9:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if n == 0 {
		goto ab
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G21
	if e3 == e4 {
		goto ba
	}
	s = 0
	ax = -2147483648
	D = n
	ay = at
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	ab = Fn9735(m, D, ay, ax)
	a = m.M
	if s == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	if ab == cB {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = au
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	if az == cD {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g == 0 {
		w = ab
		x = c
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		w = ab
		x = c
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ == 0 {
		dN = ab
		goto Z
	}
	w = ab
	x = c
	goto b
ba:
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cs + 1
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ct + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	bc = 1
	bd = b + 8
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		s = L
		ax = bc
		D = N
		ay = bd
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		s = L
		ax = bc
		D = N
		ay = bd
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = L
	ax = bc
	D = N
	ay = bd
	goto A
aY:
	fd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto g
	}
	if -1 < cX {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if ff&1073741824 == 0 {
		goto g
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fg&64 == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if be == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cY < 1 {
		k = F
		l = aC
		goto a
	}
	bf = be + 16
	cZ = cY
be:
	fh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fh == t {
		goto v
	}
	c0 = cZ + -1
	if c0 == 0 {
		k = F
		l = aC
		goto a
	}
	bf = bf + 4
	cZ = c0
	goto be
g:
	fj = m.Env.PyErr_GivenExceptionMatches(m, G, t)
	a = m.M
	bh = fj
	goto W
bd:
	bg = G
bf:
	if bg == 0 {
		goto bg
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if c1 != t {
		bg = c1
		goto bf
	}
	goto v
bg:
	fi = m.G18
	bh = base.B2i32(t == fi)
	goto W
aZ:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bh
	}
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, c3, fn)
	a = m.M
	if fo == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c4 = Fn9740(m, bi)
	a = m.M
	if c4 == 0 {
		goto Y
	}
	o = c4
	goto X
a0:
	fs = m.Env.PyObject_GetAttr(m, o, c5)
	a = m.M
	p = fs
	goto a1
a2:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fu = m.G21
	if ft == fu {
		goto bi
	}
	O = 0
	ad = p
	de = -2147483646
	df = at
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fw
	aE = Fn9735(m, ad, df, de)
	a = m.M
	if O == 0 {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	aF = 0
	if aE == aF {
		k = aF
		l = c7
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ah:
	dm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[349])))
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[353])))
	fy = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fx, bl, fy)
	a = m.M
	if ae == 0 {
		goto bk
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dn {
		q = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn + 1
	q = ae
ai:
	fC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fD = m.G21
	if fC == fD {
		goto bl
	}
	u = 0
	aG = -2147483648
	H = q
	aH = at
F:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ah = Fn9735(m, H, aH, aG)
	a = m.M
	if u == du {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if ah != 0 {
		goto bm
	}
	k = 0
	l = 41
	goto a
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = da + 1
bn:
	db = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < db {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = db + 1
bo:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	O = bk
	ad = bj
	de = 3
	df = b + 8
	goto bj
bk:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto al
	}
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, do, fA)
	a = m.M
	if fB != 0 {
		goto bp
	}
	k = aF
	l = 41
	goto a
al:
	dp = Fn9740(m, bl)
	a = m.M
	if dp != 0 {
		q = dp
		goto ai
	}
	k = aF
	l = 41
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bl:
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq + 1
bq:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
br:
	bm = 1
	bn = b + 8
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		u = ag
		aG = bm
		H = af
		aH = bn
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		u = ag
		aG = bm
		H = af
		aH = bn
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = ag
	aG = bm
	H = af
	aH = bn
	goto F
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = au
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	if aI == dG {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto I
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if g == 0 {
		w = ah
		x = c
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		w = ah
		x = c
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		w = ah
		x = c
		goto b
	}
	dN = ah
	goto Z
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW + 1
bs:
	dX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	d0 = b + 8
	ai = aL
	d1 = 1
	P = aK
	goto aF
aG:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d8
	w = br
	x = d8
	goto b
}
