//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p86"
	"unsafe"
)

func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, dM, b, d, ay, dN, dO, bk, az, dP, dQ, dR, bl, h, dS, bm int32
	var dT, dU, dV, bn, dW, dX, bo, dY, bp, bq, br, bs, y, bt, bu, dZ int32
	var d0, aA, aB, bv, bw, d1, Z, aa, aC, J, aD, bx, by, bz, aE, d2 int32
	var d3, d4, bA, bB, bC, bD, aF, bE, bF, c, aG, aH, bG, d5, d6, d7 int32
	var d8, bH, d9, aI, bI, ea, bJ, aJ, bK, eb, bL, bM, ec, aK, ed, aL int32
	var bN, ee, aM, ef, eg, aN, bO, aO, bP, bQ, e, eh, ei, bR, aP, bS int32
	var aQ, bT, bU, bV, ej, ab, aR, aS, bW, ek, ac, el, bX, bY, ad, em int32
	var bZ, b0, aT, b1, en, aU, eo, K, b2, b3, ep, eq, er, b4, i, es int32
	var et, G, L, b5, b6, aV, aW, b7, b8, ae, z, af, ag, eu, ev, ah int32
	var b9, ca, cb, cc, cd, ce, A, ew, ex, ey, ez, cf, cg, eA, ai, ch int32
	var ci, cj, ck, cl, eB, aX, eC, N, cm, cn, eD, eE, eF, co, aY, B int32
	var eG, cp, eH, cq, eI, eJ, j, cr, cs, ct, cu, eK, eL, O, P, cv int32
	var cw, aZ, a0, cx, cy, l, C, aj, ak, eM, eN, eO, eP, cz, cA, cB int32
	var cC, al, cD, cE, H, eQ, eR, cF, a1, cG, cH, cI, cJ, cK, f, eS int32
	var k, am, cL, an, cM, cN, a2, eT, eU, eV, eW, eX, eY, eZ, a3, e0 int32
	var e1, cO, cP, cQ, cR, e2, a4, e3, e4, a5, cS, e5, e6, a6, g, a7 int32
	var cT, cU, cV, cW, e7, a8, e8, Q, cX, cY, e9, fa, fb, cZ, a9, n int32
	var I, fc, fd, c0, c1, D, fe, ff, ao, ba, c2, c3, c4, c5, R, c6 int32
	var E, c7, c8, fg, F, c9, fh, da, db, dc, dd, de, df, dg, dh, bb int32
	var di, dj, dk, dl, dm, dn, bc, do, dp, fi, dq, fj, ap, dr, ds, dt int32
	var du, dv, bd, o, p, q, dw, S, T, U, V, W, be, bf, dx, aq int32
	var ar, as, at, au, dy, dz, bg, bh, dA, r, s, t, u, av, dB, dC int32
	var X, v, w, x, aw, dD, dE, dF, dG, dH, dI, dJ, dK, bi, fk, dL int32
	var ax, bj int32
	_ = dV
	Y = 0
	dM = m.G0
	b = dM - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ay = b + 8
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		bj = Y
	}
C:
	m.G0 = b + 32
	return bj
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn267(m, l0)
	a = m.M
	bj = ax
	goto C
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bi = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fk == bi {
		ax = bi
		goto e
	}
	dL = m.G1
	Fn367(m)
	a = m.M
	Fn256(m, dL+17996, X, dL+3800)
	a = m.M
	ax = bi
	goto e
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = r
	v = s
	w = t
	x = u
	goto c
m:
	dA = 0
	r = bg
	s = bh
	t = dA
	u = dA
	goto d
D:
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = aq
	s = ar
	t = at
	u = au
	goto d
n:
	dx = 0
	aq = be
	ar = bf
	as = c
	at = dx
	au = dx
	goto D
f:
	if U == 0 {
		r = S
		s = T
		t = V
		u = W
		goto d
	}
	aq = S
	ar = T
	as = U
	at = V
	au = W
	goto D
a:
	dw = 0
	S = o
	T = dw
	U = p
	V = q
	W = dw
	goto f
E:
	o = 237
	p = c
	q = 0
	goto a
o:
	o = bd
	p = c
	q = 0
	goto a
F:
	o = 240
	p = du
	q = dv
	goto a
G:
	aH = bE
	bG = bF
H:
	switch aH {
	case 0:
		goto al
	default:
	}
	if aF == 0 {
		goto am
	}
	d5 = m.Env.PyDict_Size(m, c)
	a = m.M
	if aG == d5 {
		goto an
	}
	d6 = m.G1
	d7 = m.G6
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+48271)
	a = m.M
	ab = -1
p:
	aR = 0
	switch ab + 1 {
	case 0:
		S = 236
		T = aR
		U = c
		V = aR
		W = aR
		goto f
	case 1:
		goto q
	default:
	}
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = el
	if ac == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = em
	if ad == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[0])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	eo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, en, aU, eo)
	a = m.M
	if K == aT {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		i = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b2 + 1
	i = K
J:
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	et = m.G27
	if es == et {
		goto ap
	}
	ae = -2147483647
	z = i
	af = 0
	ag = ay
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = Fn246(m, z, ag, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	ce = 237
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == 0 {
		o = ce
		p = c
		q = cb
		goto a
	}
	ew = m.G22
	if A == ew {
		goto L
	}
	ex = m.G21
	if A == ex {
		goto L
	}
	ey = m.G5
	if A != ey {
		goto aq
	}
L:
	ez = m.G22
	ai = A
	ch = base.B2i32(A != ez)
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ch == ck {
		goto as
	}
	cl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[0])))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if N == 0 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	B = N
av:
	eG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[3])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cq == 0 {
		goto aw
	}
	eI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, B, cp)
	a = m.M
	j = eI
ax:
	cr = 238
	if j == 0 {
		bd = cr
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eL = m.G27
	if eK == eL {
		goto ay
	}
	l = cu
	C = j
	aj = -2147483646
	ak = ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = Fn246(m, C, ak, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eP
	if l == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto w
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		bd = cr
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	aH = 0
	bG = b + 16
	goto H
Q:
	aF = bA
	bE = 0
	bF = bB
	c = bC
	aG = bD
	goto G
R:
	bA = 0
	bB = b + 20
	bC = y
	bD = bs
	goto Q
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2
	if l2 == aE {
		du = bz
		dv = aE
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aF = d3
	bE = 1
	bF = Y
	c = bz
	aG = d4
	goto G
aj:
	dO = m.G5
	if l2 == dO {
		goto az
	}
	bk = 232
	az = 0
	if l2 == az {
		bg = bk
		bh = az
		goto m
	}
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+36199)
	a = m.M
	bg = bk
	bh = az
	goto m
az:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = m.G5
	if h == dS {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 19817
		dT = m.G4
		dU = *(*int32)(unsafe.Add(a, uint32(dT)))
		dV = m.Env.PyErr_Format(m, dU, bm+122409, b)
		a = m.M
		bg = 236
		bh = bl
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G9
	dX = m.G1
	if bn == dW {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[5])))
	dY = m.G33
	if bn != dY {
		goto aB
	}
aA:
	bp = m.Env.PyDict_Size(m, h)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		aC = 1
		J = h
		aD = bp
		goto S
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + br
	aC = br
	J = h
	aD = bp
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bA = aC
		bB = b + 20
		bC = J
		bD = aD
		goto Q
	}
	bx = 0
aC:
	by = 0
	X = 236
	v = by
	w = bx
	x = by
	goto c
aB:
	if bo == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+4, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto aE
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bx = bt
	goto aC
g:
	aC = 0
	J = Z
	aD = aa
	goto S
aD:
	d1 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = d1
	aa = 0
	goto g
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dZ = m.G29
	if bu == dZ {
		goto R
	}
	d0 = m.G28
	if bu == d0 {
		goto R
	}
	aA = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aB = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		Z = aA
		aa = aB
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		Z = aA
		aa = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	Z = aA
	aa = aB
	goto g
x:
	du = c
	dv = 0
	goto F
aF:
	eS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto aG
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if cL < 1073741824 {
		cN = cL
		a2 = k
		goto T
	}
	g = k
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
U:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[0])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[7])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a8, e8)
	a = m.M
	if Q == cV {
		goto aH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	n = Q
aJ:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G26
	if fc != fd {
		goto aK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		D = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c0 + 1
	D = I
V:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G27
	if fe == ff {
		goto aL
	}
	R = n
	c6 = ay
	E = 0
	c7 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	F = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[9])))
	if F == 0 {
		dj = E
		dk = D
		goto aN
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
aO:
	fh = m.Env.PyObject_Vectorcall(m, R, c6, c7, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	if E == 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if di != 0 {
		goto aP
	}
	dj = bb
	dk = bb
aN:
	S = 240
	T = dj
	U = c
	V = dk
	W = g
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	aH = 1
	goto H
Z:
	goto aF
q:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		ax = cI
		goto e
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	ax = cK
	goto e
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aQ
	}
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b4 = Fn259(m, aU)
	a = m.M
	if b4 == 0 {
		goto E
	}
	i = b4
	goto J
aR:
	be = 236
	bf = 0
	goto n
aS:
	ek = Fn397(m, e, b+20, b+16)
	a = m.M
	if ek != 0 {
		goto aR
	}
	goto I
aT:
	aS = 0
	bW = 236
	if bR < aS {
		be = bW
		bf = aS
		goto n
	}
	Fn396(m, e)
	a = m.M
	be = bW
	bf = aS
	goto n
am:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G29
	if bM != ec {
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ed <= aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c+aK<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bN < 1073741824 {
		aO = aL
		bP = bN
		goto ab
	}
	e = aL
z:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+87)))
	if ei&4 == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR != 2 {
		goto aT
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS + 1
aV:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT + 1
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto ac
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	goto I
an:
	bH = 0
	d9 = m.Env.PyDict_Next(m, c, b+24, b+4, b+28)
	a = m.M
	if d9 == bH {
		ab = bH
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		bJ = aI
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = ea
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		bL = aJ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = eb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	ab = 1
	goto p
aZ:
	ej = Fn384(m)
	a = m.M
	ab = ej
	goto p
a0:
	bQ = m.Env.PyIter_Next(m, c)
	a = m.M
	if bQ == 0 {
		goto aZ
	}
	e = bQ
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP + 1
	e = aO
	goto z
aU:
	ee = m.G28
	if bM != ee {
		goto a0
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ef <= aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(eg+aM<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bO {
		e = aN
		goto z
	}
	aO = aN
	bP = bO
	goto ab
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b5 + 1
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b6 + 1
a2:
	aV = 2
	aW = b + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ae = aV
	z = L
	af = G
	ag = aW
	goto t
aq:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cg < cf {
		o = ce
		p = c
		q = cf
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = eA
	ch = base.B2i32(cg == 0)
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = m.G26
	if eQ != eR {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	f = H
	goto Z
aw:
	eJ = m.Env.PyObject_GetAttr(m, B, cp)
	a = m.M
	j = eJ
	goto ax
a5:
	o = 238
	p = c
	q = 0
	goto a
at:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ad
	}
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cn, eE)
	a = m.M
	if eF != 0 {
		goto a6
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	o = 238
	p = c
	q = co
	goto a
ad:
	aY = Fn259(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	if aY == 0 {
		goto a5
	}
	B = aY
	goto av
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ay:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cv + 1
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a8:
	aZ = 3
	a0 = b + 4
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = P
	C = O
	aj = aZ
	ak = a0
	goto v
a3:
	a1 = m.Env.PyObject_Str(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if a1 != 0 {
		f = a1
		goto Z
	}
	goto x
a9:
	if am <= an^2147483647 {
		goto ba
	}
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+13639)
	a = m.M
	goto x
T:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cN + 1
	g = a2
	goto h
aG:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if an != 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cM {
		g = f
		goto h
	}
	cN = cM
	a2 = f
	goto T
ba:
	if f == k {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if eW != 1 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != -1 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G26
	if eY != eZ {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3&3 != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G26
	if e0 != e1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = 2
	cQ = 7
	if uint32(int32(uint32(a3)>>(uint(cP)%32))&cQ) < uint32(int32(uint32(cO)>>(uint(cP)%32))&cQ) {
		goto b
	}
	if a3&64 == 0 {
		goto bb
	}
	if cO&64 == 0 {
		goto b
	}
bb:
	cR = 240
	e2 = m.Env.PyUnicode_Resize(m, b+16, an+am)
	a = m.M
	if e2 != 0 {
		bd = cR
		goto o
	}
	a4 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = m.Env.PyUnicode_CopyCharacters(m, e3, am, k, a4, an)
	a = m.M
	if e4 < a4 {
		o = cR
		p = c
		q = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cS {
		g = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = e5
bc:
	if a6 == 0 {
		goto x
	}
	g = a6
	goto h
b:
	e6 = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	a6 = e6
	goto bc
ae:
	S = 240
	T = 0
	U = c
	V = dt
	W = g
	goto f
A:
	dt = 0
	goto ae
aH:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	e9 = m.G13
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cY, fa)
	a = m.M
	if fb != 0 {
		goto bd
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	dt = cZ
	goto ae
af:
	a9 = Fn259(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	if a9 == 0 {
		goto A
	}
	n = a9
	goto aJ
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aK:
	c1 = m.Env.PyObject_Str(m, I)
	a = m.M
	if c1 == 0 {
		goto A
	}
	D = c1
	goto V
aL:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c2 + 1
be:
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	R = ao
	c6 = b + 4
	E = ba
	c7 = 2
	goto aM
aP:
	dl = m.Env.PyNumber_Add(m, g, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	if dl == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fi
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == dq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = fj
	goto C
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, P, df, Q, at, au, bb, av, bc, aw, bd, ax, be, ay, bf int32
	var az, bg, dg, dh, bh, R, bi, s, bj, S, bk, t, di, aA, dj, aB int32
	var dk, aC, dl, aD, T, bl, bm, U, bn, aE, aF, aG, bo, aH, bp, aI int32
	var bq, aJ, br, V, bs, aK, W, bt, v, dm, bu, bv, dn, do, dp, f int32
	var j, aL, w, x, dq, bw, bx, dr, by, ds, aM, dt, y, bz, bA, du int32
	var dv, dw, dx, dy, bB, bC, z, dz, bD, dA, bE, dB, k, dC, bF, dD int32
	var aN, dE, A, bG, bH, dF, dG, dH, dI, dJ, bI, aO, dK, bJ, dL, bK int32
	var dM, u, bL, dN, aP, dO, B, bM, bN, dP, dQ, dR, bO, l, aQ, d int32
	var dS, dT, dU, dV, dW, bP, bQ, bR, dX, aR, dY, C, bS, bT, dZ, d0 int32
	var d1, bU, o, X, bV, bW, c, bX, bY, d2, d3, d4, d5, bZ, b0, b1 int32
	var p, b2, b3, d6, aS, d7, D, b4, b5, d8, d9, ea, b6, n, b7, b8 int32
	var e, eb, ec, ed, ee, ef, b9, ca, cb, eg, aT, eh, E, cc, cd, ei int32
	var ej, ek, ce, q, Y, cf, cg, g, ch, ci, F, aU, h, el, cj, em int32
	var en, i, ck, cl, cm, cn, co, cp, cq, eo, ep, cr, cs, ct, eq, cu int32
	var er, cv, cw, cx, cy, aV, aW, aX, cz, aY, aZ, G, a0, a1, cA, cB int32
	var a2, a3, a4, a5, H, I, J, K, cC, cD, Z, r, L, cE, cF, cG int32
	var a6, aa, ab, cH, cI, ac, cJ, a7, a8, a9, cK, ad, N, ae, cL, cM int32
	var cN, cO, af, cP, cQ, ag, cR, cS, ah, cT, cU, ai, cV, cW, aj, cX int32
	var cY, ak, cZ, c0, al, am, es, et, eu, an, c1, c2, ao, c3, c4, ap int32
	var c5, c6, aq, c7, c8, ar, c9, da, as, db, dc, dd, O int32
	var ba, ev, ew, ex int64
	_, _, _ = dm, dp, eu
	de = m.G0
	b = de - 128
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	ev = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	dm = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto am
	}
	bu = v + 6388
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 4 {
		goto ao
	}
	bv = 6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, v+122245, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dd = m.G1
	Fn1707(m, dd+85326, 453, dd+3009)
	a = m.M
	O = 0
d:
	m.G0 = b + 128
	return O
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27185
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, am+122245, b+32)
	a = m.M
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bw + 1
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
ar:
	dr = m.G5
	if j != dr {
		k = j
		goto o
	}
	by = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[14])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[18])))
	dt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aM, dt)
	a = m.M
	if y == 0 {
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		z = y
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bz + 1
	z = y
F:
	dz = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bD {
		k = z
		goto o
	}
	dA = m.G5
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = bE
	if bE != 0 {
		k = z
		goto o
	}
	dB = m.G5
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	k = z
o:
	dC = m.G5
	if f != dC {
		u = f
		goto at
	}
	bF = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[19])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if A == 0 {
		goto au
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		aO = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
	aO = A
G:
	dK = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bJ {
		goto H
	}
	dL = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = bK
	if bK != 0 {
		goto H
	}
	dM = m.G5
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
H:
	u = aO
at:
	bL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	dO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aP, dO)
	a = m.M
	if B == 0 {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		l = B
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bM + 1
	l = B
I:
	aQ = 467
	d = Fn1847(m, l, x)
	a = m.M
	if d != 0 {
		goto aw
	}
	aV = 0
	aW = l
	aX = aQ
J:
	cz = 0
	aY = aV
	aZ = cz
	G = aW
	a0 = aX
	a1 = cz
K:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	a2 = aY
	a3 = a0
	a4 = a1
	a5 = aZ
ax:
	if a2 == 0 {
		Z = a3
		r = a4
		L = a5
		goto p
	}
	H = a2
	I = a3
	J = a4
	K = a5
M:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		Z = I
		r = J
		L = K
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		Z = I
		r = J
		L = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Z = I
	r = J
	L = K
p:
	if r == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cG = m.G1
	Fn1707(m, cG+85326, Z, cG+3009)
	a = m.M
	a6 = 0
	if L == a6 {
		ac = a6
		goto r
	}
	aa = a6
	ab = L
ay:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		ac = aa
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		ac = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = aa
r:
	ad = k
	N = ac
	ae = u
az:
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto v
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		O = N
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		O = N
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0
	if c0 != 0 {
		O = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = N
	goto d
y:
	aD = 0
	switch l2 + -4 {
	case 0:
		aE = aD
		aF = aD
		goto P
	case 1:
		bm = aD
		goto Q
	case 2:
		goto aA
	default:
		goto al
	}
z:
	dg = m.G1
	dh = Fn1792(m, l3, l1+l2<<2, b+64, b+96, l2, at, dg+85687)
	a = m.M
	if dh < 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		s = bh
		goto aB
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	s = R
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		t = bj
		goto aD
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	t = S
aD:
	if 3 < uint32(l2) {
		f = t
		j = s
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if di != 0 {
		goto aF
	}
	al = l2
	goto e
A:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = be + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto B
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto D
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bb + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	goto E
aF:
	aA = l2 + 1
	if aA == 4 {
		f = t
		j = s
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+96+aA<<2)))
	if dj == 0 {
		al = aA
		goto e
	}
	aB = l2 + 2
	if aB == 4 {
		f = t
		j = s
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dk == 0 {
		al = aB
		goto e
	}
	aC = l2 + 3
	if aC == 4 {
		f = t
		j = s
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dl == 0 {
		al = aC
		goto e
	}
	f = t
	j = s
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	if aF != 0 {
		aK = aF
		goto aQ
	}
	V = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bs + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	aK = V
aQ:
	if aE != 0 {
		f = aE
		j = aK
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bt + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	f = W
	j = aK
	goto a
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aE = bm
	aF = U
	goto P
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bl {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bl + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	bm = T
	goto Q
am:
	bu = v + 6849
	goto an
ao:
	bv = 4
	goto ap
x:
	cK = m.G1
	Fn1707(m, cK+85326, a8, cK+3009)
	a = m.M
	ad = a7
	N = 0
	ae = a9
	goto az
as:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aV
	}
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.G5
	dx = m.Env.PyErr_GivenExceptionMatches(m, bA, dv)
	a = m.M
	if dx == 0 {
		bC = dw
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dy = m.G5
	bB = Fn1710(m, aM)
	a = m.M
	if bB != 0 {
		z = bB
		goto F
	}
	bC = dy
aW:
	a7 = bC
	a8 = 462
	a9 = f
	goto x
R:
	a7 = k
	a8 = 464
	a9 = cJ
	goto x
au:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aX
	}
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.G5
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dG)
	a = m.M
	if dI == 0 {
		cJ = dH
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	dJ = m.G5
	bI = Fn1710(m, aN)
	a = m.M
	if bI == 0 {
		cJ = dJ
		goto R
	}
	aO = bI
	goto G
f:
	a7 = k
	a8 = 467
	a9 = u
	goto x
av:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aY
	}
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bN, dQ)
	a = m.M
	if dR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bO = Fn1710(m, aP)
	a = m.M
	if bO == 0 {
		goto f
	}
	l = bO
	goto I
aw:
	dS = m.G22
	if d == dS {
		goto S
	}
	dT = m.G21
	if d == dT {
		goto S
	}
	dU = m.G5
	if d != dU {
		goto aZ
	}
S:
	dV = m.G22
	if d == dV {
		goto T
	}
	c = d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d2 = m.G22
	if c == d2 {
		goto V
	}
	d3 = m.G21
	if c == d3 {
		goto V
	}
	d4 = m.G5
	if c != d4 {
		goto a0
	}
V:
	d5 = m.G22
	b1 = base.B2i32(c == d5)
a1:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 == 0 {
		goto a2
	}
	if 1073741823 < p {
		goto W
	}
	b2 = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[14])))
	aS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[20])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aS, d7)
	a = m.M
	if D == 0 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		n = D
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b4 + 1
	n = D
X:
	b7 = 467
	b8 = 0
	e = Fn1847(m, n, w)
	a = m.M
	if e != 0 {
		goto a4
	}
	H = n
	I = b7
	J = 0
	K = b8
	goto M
Y:
	aV = d
	aW = l
	aX = aQ
	goto J
T:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	bR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[14])))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[16])))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aR, dY)
	a = m.M
	if C == 0 {
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bS {
		o = C
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bS + 1
	o = C
aa:
	X = Fn1848(m, x, o)
	a = m.M
	if X != 0 {
		goto a6
	}
	aY = 0
	aZ = 0
	G = l
	a0 = aQ
	a1 = o
	goto K
aZ:
	dW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dW == 0 {
		c = d
		goto g
	}
	goto T
a5:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a7
	}
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bT, d0)
	a = m.M
	if d1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bU = Fn1710(m, aR)
	a = m.M
	if bU == 0 {
		goto Y
	}
	o = bU
	goto aa
a6:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		c = X
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		c = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = X
	goto g
a0:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a1
	}
	a2 = c
	a3 = 467
	a4 = 0
	a5 = bZ
	goto ax
ab:
	aV = n
	aW = e
	aX = 467
	goto J
b:
	el = m.G29
	cj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cj {
		goto a8
	}
	em = m.G29
	*(*int32)(unsafe.Add(a, uint32(em))) = cj + 1
a8:
	en = m.G29
	i = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if i != 0 {
		goto a9
	}
	ck = 0
	aY = ck
	aZ = h
	G = en
	a0 = 472
	a1 = ck
	goto K
ac:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = aU
	goto b
a2:
	if 1073741823 < p {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		aU = c
		goto ac
	}
	h = c
	goto b
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn1710(m, aS)
	a = m.M
	if b6 == 0 {
		goto f
	}
	n = b6
	goto X
a4:
	eb = m.G22
	if e == eb {
		goto ad
	}
	ec = m.G21
	if e == ec {
		goto ad
	}
	ed = m.G5
	if e != ed {
		goto bb
	}
ad:
	ee = m.G22
	if e == ee {
		goto ae
	}
	g = e
h:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		h = g
		goto b
	}
	aU = g
	goto ac
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	cb = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[14])))
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[21])))
	eh = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aT, eh)
	a = m.M
	if E == 0 {
		goto bc
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		q = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	q = E
ah:
	Y = Fn1848(m, w, q)
	a = m.M
	if Y != 0 {
		goto bd
	}
	H = n
	I = b7
	J = q
	K = b8
	goto M
bb:
	ef = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ef != 0 {
		goto ae
	}
	g = e
	goto h
bc:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto be
	}
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cd, ej)
	a = m.M
	if ek == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ce = Fn1710(m, aT)
	a = m.M
	if ce == 0 {
		goto ab
	}
	q = ce
	goto ah
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		g = Y
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		g = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = Y
	goto h
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cl + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cm + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aL
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cp + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cq + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[17])))
	cr = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483645), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ct {
		goto ai
	}
	eq = m.G29
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = cu
	if cu != 0 {
		goto ai
	}
	er = m.G29
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto aj
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if cs != 0 {
		cy = cs
		goto bl
	}
	cx = m.G1
	Fn1707(m, cx+85326, 470, cx+3009)
	a = m.M
	cy = 0
bl:
	aa = cy
	ab = h
	goto ay
}
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, Z, cX, aa, ab, aB, ac, aC, ad, aD, ae, aE, cY, cZ, aF int32
	var c0, aG, c1, aH, L, aI, c2, aJ, c3, aK, N, c4, af, c5, ag, O int32
	var aL, aM, P, aN, ah, ai, aj, aO, ak, aP, c6, aQ, c7, aR, al, c8 int32
	var aS, c9, aT, z, da, aU, aV, db, dc, dd, e, t, aW, de, d, df int32
	var am, dg, A, aX, aY, dh, di, dj, aZ, g, dk, dl, an, ao, a0, a1 int32
	var a2, a3, a4, B, u, a5, n, a6, a7, a8, a9, dm, ba, dn, bb, do int32
	var dp, bc, bd, be, dq, dr, ds, dt, bf, bg, bh, bi, du, ap, dv, C int32
	var bj, bk, dw, dx, dy, bl, h, dz, dA, aq, ar, bm, bn, bo, bp, v int32
	var D, bq, br, bs, i, bt, bu, bv, bw, E, f, dB, bx, dC, by, dD int32
	var dE, bz, bA, bB, dF, bC, dG, bD, dH, dI, bE, bF, dJ, as, dK, F int32
	var bG, bH, dL, dM, dN, bI, j, dO, dP, at, au, bJ, bK, bL, bM, bN int32
	var w, bO, G, bP, o, bQ, bR, bS, bT, dQ, bU, dR, bV, dS, dT, bW int32
	var bX, bY, bZ, dU, av, dV, H, b0, b1, dW, dX, dY, b2, k, dZ, d0 int32
	var aw, ax, b3, b4, b5, b6, b7, x, b8, I, b9, p, ca, cb, cc, cd int32
	var d1, ce, d2, cf, d3, d4, cg, ch, ci, cj, d5, d6, l, d7, d8, ay int32
	var az, ck, cl, cm, cn, co, aA, J, cp, q, cq, cr, d9, cs, ea, ct int32
	var eb, ec, cu, cv, cw, cx, cy, cz, r, s, cA, cB, c, cC, y, Q int32
	var cD, cE, R, cF, cG, S, cH, cI, T, cJ, cK, cL, U, ed, ee, ef int32
	var V, cM, cN, W, cO, cP, X, cQ, cR, Y, cS, cT, cU, K int32
	var cV, eg, eh int64
	_, _, _ = da, dd, ef
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Z = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	eg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aU = z + 6388
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ac
	}
	aV = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, z+122245, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cU = m.G1
	Fn4944(m, cU+92163, 408, cU+3579)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, U+122245, b+32)
	a = m.M
	goto g
b:
	aW = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, df, am, dg)
	a = m.M
	if A == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		g = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	g = A
x:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G27
	if dk == dl {
		goto af
	}
	a4 = b + 68
	B = g
	u = 0
	a5 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	n = Fn4931(m, B, a4, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n != 0 {
		goto ah
	}
	c = 415
a:
	cC = m.G1
	Fn4944(m, cC+92163, c, cC+3579)
	a = m.M
	y = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		K = y
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		K = y
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = y
	goto e
r:
	ag = 0
	switch l2 + -2 {
	case 0:
		ah = ag
		ai = ag
		goto A
	case 1:
		aM = ag
		goto B
	case 2:
		goto ai
	default:
		goto Z
	}
s:
	cY = m.G1
	cZ = Fn5146(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cY+92332)
	a = m.M
	if cZ < 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		L = aF
		goto aj
	}
	c0 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aG {
		goto ak
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	L = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI != 0 {
		N = aI
		goto al
	}
	c2 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aJ {
		goto am
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	N = aK
al:
	if 1 < uint32(l2) {
		e = L
		t = N
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c4 == 0 {
		cL = l2
		goto w
	}
	af = l2 + 1
	if af == 2 {
		e = L
		t = N
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if c5 == 0 {
		cL = af
		goto w
	}
	e = L
	t = N
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto s
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto t
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto u
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto v
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ah != 0 {
		al = ah
		goto at
	}
	c6 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aQ {
		goto au
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	al = aR
at:
	if ai != 0 {
		e = al
		t = ai
		goto b
	}
	c8 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto av
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	e = al
	t = aT
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	ah = P
	ai = aM
	goto A
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aM = O
	goto B
aa:
	aU = z + 6849
	goto ab
ac:
	aV = 2
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto C
	}
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, aY, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	c = 415
	goto a
C:
	aZ = Fn4947(m, am)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto x
	}
	c = 415
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
af:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	a4 = b + 64
	B = an
	u = ao
	a5 = 2
	goto ag
ah:
	dm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[27])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bb == 0 {
		goto aB
	}
	do = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, n)
	a = m.M
	bc = do
aC:
	if 0 <= bc {
		goto aD
	}
	r = n
	s = 415
f:
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		c = s
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
aB:
	dp = m.Env.PyObject_SetAttr(m, d, ba, n)
	a = m.M
	bc = dp
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	dq = m.G22
	if e == dq {
		goto F
	}
	dr = m.G21
	if e == dr {
		goto F
	}
	ds = m.G5
	if e != ds {
		goto aE
	}
F:
	dt = m.G22
	bg = base.B2i32(e == dt)
aF:
	if bg == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	f = e
c:
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[29])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if by == 0 {
		goto aH
	}
	dD = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, f)
	a = m.M
	bz = dD
aI:
	if 0 <= bz {
		goto aJ
	}
	r = f
	s = 416
	goto f
aE:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aF
	}
	c = 416
	goto a
aG:
	bi = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[28])))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, du, ap, dv)
	a = m.M
	if C == 0 {
		goto aK
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
	h = C
G:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G27
	if dz == dA {
		goto aL
	}
	v = 0
	D = h
	bq = -2147483648
	br = b + 68
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn4931(m, D, br, bq)
	a = m.M
	if v == bs {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if i != 0 {
		goto aN
	}
	c = 416
	goto a
aK:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto I
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bk, dx)
	a = m.M
	if dy != 0 {
		goto aO
	}
	c = 416
	goto a
I:
	bl = Fn4947(m, ap)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	c = 416
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aL:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	v = ar
	D = aq
	bq = 1
	br = b + 64
	goto aM
aN:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	if E == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aH:
	dE = m.Env.PyObject_SetAttr(m, d, bx, f)
	a = m.M
	bz = dE
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dF = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[30])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bD == 0 {
		goto aR
	}
	dH = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, d, bC, t)
	a = m.M
	bE = dH
aS:
	if 0 <= bE {
		goto aT
	}
	c = 417
	goto a
aR:
	dI = m.Env.PyObject_SetAttr(m, d, bC, t)
	a = m.M
	bE = dI
	goto aS
aT:
	bF = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, as, dK)
	a = m.M
	if F == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	j = F
L:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dP = m.G27
	if dO == dP {
		goto aV
	}
	bN = b + 68
	w = 0
	bO = -2147483648
	G = j
aW:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	o = Fn4931(m, G, bN, bO)
	a = m.M
	if w == bP {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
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
	if o != 0 {
		goto aX
	}
	c = 418
	goto a
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN != 0 {
		goto aY
	}
	c = 418
	goto a
N:
	bI = Fn4947(m, as)
	a = m.M
	if bI != 0 {
		j = bI
		goto L
	}
	c = 418
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aV:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bN = b + 64
	w = au
	bO = 1
	G = at
	goto aW
aX:
	dQ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[32])))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if bV == 0 {
		goto a1
	}
	dS = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, bU, o)
	a = m.M
	bW = dS
a2:
	if 0 <= bW {
		goto a3
	}
	r = o
	s = 418
	goto f
a1:
	dT = m.Env.PyObject_SetAttr(m, d, bU, o)
	a = m.M
	bW = dT
	goto a2
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dU, av, dV)
	a = m.M
	if H == 0 {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b0 + 1
	k = H
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G27
	if dZ == d0 {
		goto a5
	}
	b7 = b + 68
	x = 0
	b8 = -2147483648
	I = k
a6:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	p = Fn4931(m, I, b7, b8)
	a = m.M
	if x == b9 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p != 0 {
		goto a7
	}
	c = 419
	goto a
a4:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto S
	}
	dW = m.G13
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, b1, dX)
	a = m.M
	if dY != 0 {
		goto a8
	}
	c = 419
	goto a
S:
	b2 = Fn4947(m, av)
	a = m.M
	if b2 != 0 {
		k = b2
		goto Q
	}
	c = 419
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	b7 = b + 64
	x = ax
	b8 = 1
	I = aw
	goto a6
a7:
	d1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[34])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if cf == 0 {
		goto bb
	}
	d3 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, p)
	a = m.M
	cg = d3
bc:
	if 0 <= cg {
		goto bd
	}
	r = p
	s = 419
	goto f
bb:
	d4 = m.Env.PyObject_SetAttr(m, d, ce, p)
	a = m.M
	cg = d4
	goto bc
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	cj = 420
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[35])))
	l = Fn4925(m, d6)
	a = m.M
	if l == 0 {
		c = cj
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = m.G27
	if d7 == d8 {
		goto be
	}
	co = b + 68
	aA = 0
	J = l
	cp = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	q = Fn4931(m, J, co, cp)
	a = m.M
	Fn4894(m, aA)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if q == 0 {
		c = cj
		goto a
	}
	d9 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if ct == 0 {
		goto bg
	}
	eb = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, d, cs, q)
	a = m.M
	cu = eb
bh:
	if 0 <= cu {
		goto bi
	}
	r = q
	s = 420
	goto f
be:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	co = b + 64
	aA = az
	J = ay
	cp = 1
	goto bf
bg:
	ec = m.Env.PyObject_SetAttr(m, d, cs, q)
	a = m.M
	cu = ec
	goto bh
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		y = cx
		goto z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	y = cz
	goto z
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 63942
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 122704
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+122245, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn7159(m, a8+63884, 202, a8+2508)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn7159(m, dh+63884, S, dh+2508)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 219
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn7169(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+52540, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 219
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn7159(m, cH+63884, J, cH+2508)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 226
	goto b
u:
	cv = m.G1
	Fn7159(m, cv+63884, 219, cv+2508)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[41])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[42])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn7164(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn7287(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+63942)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 63942
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 122704
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+122245, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[41])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[44])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[41])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[45])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G27
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn7152(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G29
	if bJ == ec {
		goto aE
	}
	ed = m.G28
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[41])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 221
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27185
	aQ = b4
	goto t
X:
	aR = 0
	aS = 219
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+122329, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 219
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27185
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+52540, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 122704
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 122704
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27185
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn7311(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G22
	if t == eF {
		goto aW
	}
	eG = m.G21
	if t != eG {
		goto aX
	}
aW:
	eH = m.G22
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[46])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 221
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 222
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 224
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 224
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 225
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 229
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 226
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn7750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, cj, b, d, ck, c, n, o, p, aR, cl, cm, cn, q, aS, co int32
	var r, aT, cp, s, aU, cq, t, aV, cr, u, aW, cs, v, aX, ct, w int32
	var aY, cu, x, aZ, cv, y, a0, cw, z, a1, cx, A, a2, cy, B, a3 int32
	var cz, C, a4, cA, D, a5, cB, E, a6, cC, F, a7, cD, G, a8, cE int32
	var H, a9, cF, I, ba, cG, J, bb, cH, K, bc, cI, L, bd, cJ, N int32
	var be, cK, O, bf, cL, P, bg, cM, Q, bh, cN, R, bi, cO, S, bj int32
	var cP, T, bk, cQ, U, bl, cR, V, bm, cS, W, bn, cT, X, bo, cU int32
	var Y, bp, cV, Z, bq, br, i, bs, aa, bt, ab, bu, ac, bv, ad, cW int32
	var ae, bw, cX, af, bx, cY, ag, by, cZ, ah, bz, c0, ai, bA, c1, aj int32
	var bB, c2, ak, bC, c3, al, bD, c4, am, bE, c5, an, bF, c6, ao, bG int32
	var c7, ap, bH, c8, aq, bI, c9, ar, bJ, da, as, bK, db, at, bL, dc int32
	var au, bM, dd, av, bN, de, aw, bO, df, ax, bP, dg, ay, bQ, dh, az int32
	var bR, di, aA, bS, dj, aB, bT, dk, aC, bU, dl, aD, bV, dm, aE, bW int32
	var dn, aF, bX, do, aG, bY, dp, aH, bZ, dq, aI, b0, dr, aJ, b1, ds int32
	var aK, b2, dt, aL, b3, b4, j, b5, e, du, b6, b7, dv, dw, dx, aM int32
	var aN, k, b8, b9, ca, cb, cc, cd, f, aO, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aP, aQ, l int32
	var ce, cf, cg, ch, ci, g int32
	_ = dx
	h = 0
	cj = m.G0
	b = cj - 336
	m.G0 = b
	base.MemoryFill(m, b+192, h, int32(144))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == h {
		g = h
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+32, ck+844144, int32(148))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < n {
		aM = n
		goto h
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 69320
	du = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = du
	if -1 < l2 {
		goto n
	}
	b6 = e + 6849
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if -1 < l2 {
		goto p
	}
	b7 = e + 27185
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, e+122245, b)
	a = m.M
	aM = 0
h:
	aN = aM
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+192+aN)))
	if k == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	ca = aN + 4
	if ca != 144 {
		aN = ca
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	cd = m.G1
	Fn7562(m, cd+69279, 1327, cd+2283)
	a = m.M
	g = h
a:
	m.G0 = b + 336
	return g
d:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aP = Fn7751(m, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aO, d)
	a = m.M
	aQ = 0
s:
	l = *(*int32)(unsafe.Add(a, uint32(b+192+aQ)))
	if l == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	cg = aQ + 4
	if cg != 144 {
		aQ = cg
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		g = aP
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	aO = f
	goto d
g:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto m
	}
i:
	cl = m.G1
	cm = Fn7687(m, l3, l1+l2<<2, b+32, d, b+192, l2, o, cl+69320, 1)
	a = m.M
	if cm < 0 {
		aM = n
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cn != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
v:
	co = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if co != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
x:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp != 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
z:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cq != 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cr != 0 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
D:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
F:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ct != 0 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aY + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
H:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cu != 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cv != 0 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
L:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cw != 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
N:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cx != 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
P:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = B
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cz != 0 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
T:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cA != 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = D
V:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cB != 0 {
		goto X
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
X:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cC != 0 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
Z:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto ab
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ad
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = H
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cF != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
af:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cG != 0 {
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = J
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cH != 0 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cI != 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cJ != 0 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+96))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cK != 0 {
		goto ap
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cL != 0 {
		goto ar
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cM != 0 {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cN != 0 {
		goto av
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
av:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cO != 0 {
		goto ax
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cP != 0 {
		goto az
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cQ != 0 {
		goto aB
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cR != 0 {
		goto aD
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cS != 0 {
		goto aF
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cT != 0 {
		goto aH
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cU != 0 {
		goto aJ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cV != 0 {
		goto aL
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
aL:
	br = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if br != 0 {
		aO = br
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
	f = i
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ad
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aO
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aQ
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aS
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto aW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto aY
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a0
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bC + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a2
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a4
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto a6
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto a8
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto ba
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
ba:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bc
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto be
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
be:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
bg:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bi
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
bk:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bm
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
bm:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bo
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
bo:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bq
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bs
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
bu:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto by
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
by:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
bA:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bC
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
bC:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bE
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
bE:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bG
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
bG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto bI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
bI:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dp != 0 {
		goto bK
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dq != 0 {
		goto bM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dr != 0 {
		goto bO
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ds != 0 {
		goto bQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dt != 0 {
		goto bS
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b3 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
bS:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if b4 != 0 {
		aO = b4
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b5 + 1
	f = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 1
	ad = ac
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		ad = ab
		goto f
	}
	ac = ab
	bv = bu
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bt < 1073741824 {
		ac = aa
		bv = bt
		goto k
	}
	ad = aa
	goto f
n:
	b6 = e + 6388
	goto o
p:
	b7 = e + 122704
	goto q
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, bv, dQ, ab, bw, aV, bx, aW, by, dR, dS, aX, bz, aY, bA int32
	var ac, dT, dU, dV, dW, dX, bB, aZ, a0, bC, dY, bD, bE, a1, D, E int32
	var dZ, d0, d1, d2, bF, f, bG, s, bH, d3, d4, bI, bJ, bK, bL, a2 int32
	var d5, d6, c, bM, bN, bO, bP, bQ, bR, d7, a3, d8, K, bS, bT, d9 int32
	var ea, eb, bU, k, bV, ec, ed, bW, ee, ef, eg, F, bX, eh, ei, a4 int32
	var a5, bY, bZ, b0, b1, L, G, b2, b3, N, b4, b5, b6, b7, b8, b9 int32
	var ej, ek, h, ca, cb, cc, cd, ce, el, ad, em, en, a6, eo, ep, i int32
	var cf, cg, ae, af, ag, ah, eq, er, es, ch, ci, cj, ai, et, a7, l int32
	var ck, O, g, eu, cl, aj, t, u, a8, cm, ev, d, cn, co, ew, ex int32
	var cp, cq, ak, cr, ey, cs, a9, ct, cu, P, ez, eA, eB, eC, ba, cv int32
	var cw, cx, eD, eE, eF, al, cy, bb, cz, cA, bc, cB, Q, R, cC, cD int32
	var am, j, cE, cF, eG, bd, q, S, cG, eH, eI, cH, cI, cJ, cK, cL int32
	var e, n, cM, cN, cO, cP, eJ, T, eK, eL, be, eM, eN, eO, eP, cQ int32
	var o, eQ, eR, eS, eT, eU, bf, cR, cS, cT, cU, bg, bh, cV, cW, cX int32
	var cY, cZ, eV, eW, eX, eY, r, c0, c1, c2, c3, c4, c5, eZ, U, V int32
	var c6, e0, an, ao, c7, c8, v, ap, aq, ar, c9, da, db, dc, dd, e1 int32
	var de, df, e2, e3, e4, H, I, J, bi, bj, bk, bl, bm, bn, dg, as int32
	var at, au, av, aw, ax, W, ay, dh, di, dj, bo, bp, X, az, aA, aB int32
	var aC, aD, aE, aF, aG, dk, dl, w, x, aH, aI, aJ, aK, y, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bq, br, bs, bt, bu, aL int32
	var aM, aN, aO, aP, dy, dz, z, A, p, B, C, dA, dB, dC, dD, dE int32
	var dF, aQ, dG, dH, aR, dI, dJ, Y, aS, e5, e6, e7, aT, dK, dL, aU int32
	var dM, dN, dO, Z, aa int32
	var e8 int64
	_, _, _, _, _ = dV, eC, eF, e4, e7
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	e8 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	if l3 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto D
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto E
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 25171
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 27185
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ac+122245, b+48)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	dO = m.G1
	Fn8000(m, dO+25131, 2502, dO+3548)
	a = m.M
	Z = b
	aa = 0
g:
	m.G0 = Z + 128
	return aa
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 25171
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 27185
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aS+122245, b+80)
	a = m.M
	goto e
am:
	Y = D + 2
	goto c
an:
	Y = D + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
ao:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bH = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[49])))
	bI = m.Env.PySequence_Contains(m, f, d4)
	a = m.M
	if bH <= bI {
		goto ap
	}
	bJ = 0
	ae = f
	af = bJ
	ag = bJ
	ah = 2511
o:
	ds = ae
	dt = af
	du = 0
	dv = ag
	dw = ah
aq:
	dx = m.G1
	Fn8000(m, dx+25131, dw, dx+3548)
	a = m.M
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = bH
ar:
	if bt == 0 {
		z = bq
		A = br
		p = b
		B = bs
		C = bu
		goto p
	}
	aL = bq
	aM = br
	aN = bs
	aO = bt
	aP = bu
as:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz != 0 {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = aL
	A = aM
	p = b
	B = aN
	C = aP
p:
	if A == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto r
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if aQ == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if aR == 0 {
		Z = p
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		Z = p
		aa = C
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		Z = p
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Z = p
	aa = C
	goto g
F:
	bB = (2 - l2) & 3
	if bB == 0 {
		a1 = l2
		goto at
	}
	aZ = l2
	a0 = b + 120 + l2<<2
	bC = bB
au:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dY == 0 {
		Y = aZ
		goto c
	}
	bD = aZ + 1
	bE = bC + -1
	if bE != 0 {
		aZ = bD
		a0 = a0 + 4
		bC = bE
		goto au
	}
	a1 = bD
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = a1
	E = b + 120 + a1<<2
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dZ == 0 {
		Y = D
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d0 != 0 {
		goto aw
	}
	Y = D + 1
	goto c
aj:
	dW = m.G1
	dX = Fn8137(m, l3, bw, b+104, b+120, l2, ab, dW+25171)
	a = m.M
	if dX < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	dR = m.G1
	dS = Fn8137(m, l3, bw, b+104, b+120, l2, ab, dR+25171)
	a = m.M
	if dS < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	goto E
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d1 == 0 {
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if d2 == 0 {
		goto an
	}
	bF = D + 4
	if bF != 2 {
		D = bF
		E = E + 16
		goto av
	}
	goto h
i:
	if w == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ds = c
	dt = aK
	du = aI
	dv = aH
	dw = aJ
	goto aq
G:
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = az
	x = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	y = aG
	goto i
x:
	X = 0
	az = X
	aA = s
	aB = bo
	aC = X
	aD = X
	aE = bp
	aF = X
	aG = X
	goto G
H:
	bo = 0
	bp = 2515
	goto x
I:
	aL = c
	aM = 0
	aN = 0
	aO = dj
	aP = c
	goto as
y:
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if at == 0 {
		w = as
		x = au
		aH = h
		aI = av
		aJ = aw
		aK = ax
		y = ay
		goto i
	}
	az = as
	aA = at
	aB = au
	aC = h
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto G
z:
	dg = 0
	as = bi
	at = bj
	au = dg
	av = bk
	aw = bl
	ax = bm
	W = bn
	ay = dg
	goto y
a:
	bi = H
	bj = I
	bk = u
	bl = J
	bm = t
	bn = g
	goto z
K:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	dd = 0
	e1 = Fn8160(m)
	a = m.M
	if e1 != 0 {
		H = dd
		I = q
		J = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	de = m.G1
	if q != 0 {
		goto aB
	}
	df = 27185
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, de+52540, b+32)
	a = m.M
	H = dd
	I = q
	J = am
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
aD:
	bq = v
	br = ap
	bs = aq
	bt = ar
	bu = v
	goto ar
aE:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	er = m.G28
	if eq != er {
		goto M
	}
	es = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if es == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if ch <= 1073741823 {
		goto aF
	}
	g = i
k:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= eu {
		goto aG
	}
	cl = 0
	an = cl
	ao = cl
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = c
	ap = an
	aq = ao
	ar = h
	goto j
ap:
	if bI != 1 {
		bK = 0
		v = f
		ap = bK
		aq = 0
		ar = bK
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
aI:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, d6, b+104, int32(-2147483647), a2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if c == 0 {
		ae = f
		af = 0
		ag = a2
		ah = 2513
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ + 1
aJ:
	bR = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[51])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[52])))
	d8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, a3, d8)
	a = m.M
	if K == 0 {
		goto aK
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		k = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	k = K
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G9
	ed = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[49])))
	if bV == ec {
		goto aL
	}
	ee = m.G33
	if bV != ee {
		goto aM
	}
aL:
	ef = Fn8158(m, c, bW)
	a = m.M
	F = ef
aN:
	bX = 2515
	if F == 0 {
		bo = k
		bp = bX
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = m.G27
	if eh == ei {
		goto aO
	}
	L = k
	G = 0
	b2 = b + 108
	b3 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	N = Fn7993(m, L, b2, b3)
	a = m.M
	if G == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N != 0 {
		goto aQ
	}
	bo = 0
	bp = bX
	goto x
aK:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aR
	}
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bT, ea)
	a = m.M
	if eb == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bU = Fn8003(m, a3)
	a = m.M
	if bU == 0 {
		goto H
	}
	k = bU
	goto P
aM:
	eg = m.Env.PyObject_GetItem(m, c, bW)
	a = m.M
	F = eg
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = a4
	G = a5
	b2 = b + 104
	b3 = 2
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	h = m.Env.PyObject_VectorcallMethod(m, ek, b+104, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if h == 0 {
		ce = 0
		ae = c
		af = ce
		ag = ce
		ah = 2515
		goto o
	}
	el = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != el {
		goto aU
	}
	em = m.G5
	if 1073741823 < ad {
		dj = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	en = m.G5
	dj = en
	goto I
aU:
	if 1073741823 < ad {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), a6)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if i != 0 {
		goto aE
	}
	ae = c
	af = a6
	ag = h
	ah = 2521
	goto o
W:
	if 1073741823 < a7 {
		goto X
	}
	ck = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	if O == 1073741823 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = l
	goto k
M:
	cj = m.Env.PySequence_List(m, i)
	a = m.M
	if cj != 0 {
		goto aW
	}
	ai = 0
	bi = ai
	bj = ai
	bk = ai
	bl = 2521
	bm = ai
	bn = i
	goto z
aF:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	a7 = ci
	l = i
	goto W
aW:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = et
	l = cj
	goto W
aG:
	aj = 0
	t = aj
	u = aj
	a8 = aj
	cm = aj
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ev+a8)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G29
	if co == ew {
		goto aZ
	}
	ex = m.G28
	if co != ex {
		goto a0
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		P = cp
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		cs = cq
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = ey
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ct <= 1073741823 {
		cA = ak
		bc = a9
		cB = ct
		goto Z
	}
	Q = ak
	R = a9
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		e = Q
		n = R
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD == 0 {
		cJ = d
		cK = Q
		cL = R
		goto ab
	}
	e = Q
	n = R
l:
	if t == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[49])))
	eK = m.G5
	if T != eK {
		goto a2
	}
	eL = m.G5
	if e != eL {
		goto m
	}
b:
	c6 = cm + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 < e0 {
		t = e
		u = n
		a8 = a8 + 4
		cm = c6
		goto aX
	}
	an = e
	ao = n
	goto aH
ab:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	e = cK
	n = cL
	goto l
a0:
	am = 2521
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto a3
	}
	H = d
	I = 0
	J = am
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cB + 1
	Q = cA
	R = bc
	goto aa
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
a5:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cz {
		Q = al
		R = bb
		goto aa
	}
	cA = al
	bc = bb
	cB = cz
	goto Z
Y:
	if P < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G17
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+122329, b)
	a = m.M
	H = d
	I = 0
	J = 2521
	goto a
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto a4
	}
	P = cu
	goto Y
a6:
	ba = 0
	cv = 2521
	if P < ba {
		H = d
		I = ba
		J = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cw = m.G1
	if P == 1 {
		goto a7
	}
	cx = 27185
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eD = m.G17
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cw+52540, b+16)
	a = m.M
	H = d
	I = ba
	J = cv
	goto a
a7:
	cx = 122704
	goto a8
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	q = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		da = 0
		goto K
	}
	S = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		da = 1
		goto K
	}
	cG = 0
	eH = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eI = Fn8164(m, eH, 2)
	a = m.M
	if !(cG <= eI) {
		as = cG
		at = q
		au = S
		av = u
		aw = am
		ax = t
		W = g
		ay = j
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		e = q
		n = S
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		e = q
		n = S
		goto l
	}
	cJ = j
	cK = q
	cL = S
	goto ab
d:
	bi = U
	bj = 0
	bk = n
	bl = V
	bm = e
	bn = g
	goto z
ad:
	if cU != 0 {
		goto b
	}
	bg = 0
	bh = 2524
	cV = m.Env.PySequence_Contains(m, h, e)
	a = m.M
	if cV < bg {
		U = bg
		V = bh
		goto d
	}
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ae
	}
	eV = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	r = eV
af:
	if r == 0 {
		U = bg
		V = bh
		goto d
	}
	c0 = 0
	c1 = Fn8138(m, r, n)
	a = m.M
	if c0 <= c1 {
		goto a9
	}
	c2 = 0
	as = r
	at = c2
	au = c2
	av = n
	aw = bh
	ax = e
	W = g
	ay = c0
	goto y
m:
	cQ = 2522
	o = m.Env.PyObject_RichCompare(m, e, T, int32(2))
	a = m.M
	if o != 0 {
		goto ba
	}
	U = 0
	V = cQ
	goto d
a2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G25
	if be == eM {
		goto m
	}
	eN = m.G24
	if be != eN {
		goto bb
	}
	if e == T {
		goto b
	}
	goto m
bb:
	eO = m.G26
	if be != eO {
		goto m
	}
	if e == T {
		goto b
	}
	eP = m.Env.PyUnicode_Equal(m, e, T)
	a = m.M
	cU = base.B2i32(eP != 0)
	goto ad
ba:
	eQ = m.G22
	if o == eQ {
		goto ag
	}
	eR = m.G21
	if o == eR {
		goto ag
	}
	eS = m.G5
	if o != eS {
		goto bc
	}
ag:
	eT = m.G22
	bf = base.B2i32(o == eT)
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ah
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cT = 0
	if bf < cT {
		U = cT
		V = cQ
		goto d
	}
	cU = bf
	goto ad
bc:
	eU = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bf = eU
	goto bd
ae:
	if cX == 0 {
		goto be
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if eW != 0 {
		eX = Fn8004(m, h, e)
		a = m.M
		r = eX
		goto af
	}
be:
	eY = Fn8005(m, h, e)
	a = m.M
	r = eY
	goto af
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if c1 == 0 {
		goto b
	}
	c5 = 0
	eZ = m.Env.PyObject_DelItem(m, c, e)
	a = m.M
	if c5 <= eZ {
		goto b
	}
	U = c5
	V = 2525
	goto d
aB:
	df = 122704
	goto aC
}
func Fn8557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27185
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+122245, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn8389(m, dc+85371, 1227, dc+1881)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+122245, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[57])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[58])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G27
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn8382(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn8446(m, l3, aY, b+56, b+72, l2, O, dk+85687)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn8446(m, l3, aY, b+56, b+72, l2, O, df+85687)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G17
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G27
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn8382(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn8392(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn8389(m, c3+85371, w, c3+1881)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1230
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1230
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn8540(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G15
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G17
	af = 1235
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn8540(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn8389(m, ag+85371, 1235, ag+1881)
	a = m.M
	Fn8541(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[61])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1237
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12537)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn8392(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G15
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1237
	goto a
W:
	cC = Fn8392(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1237
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn8458(m, K, ah)
	a = m.M
	aW = 1237
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1237
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+50997)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27185
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+122245, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn8389(m, dc+85653, 1266, dc+1881)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+122245, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[57])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G27
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn8382(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn8446(m, l3, aY, b+56, b+72, l2, O, dk+85687)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn8446(m, l3, aY, b+56, b+72, l2, O, df+85687)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G17
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[63])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G27
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn8382(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn8392(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn8389(m, c3+85653, w, c3+1881)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1269
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1269
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn8540(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G15
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G17
	af = 1274
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn8540(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn8389(m, ag+85653, 1274, ag+1881)
	a = m.M
	Fn8541(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[64])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1276
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12537)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn8392(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G15
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1276
	goto a
W:
	cC = Fn8392(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1276
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn8458(m, K, ah)
	a = m.M
	aW = 1276
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1276
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+50997)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27185
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+122245, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn8389(m, dc+85513, 1305, dc+1881)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+122245, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[57])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[65])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G27
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn8382(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn8446(m, l3, aY, b+56, b+72, l2, O, dk+85687)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn8446(m, l3, aY, b+56, b+72, l2, O, df+85687)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G17
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[66])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G27
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn8382(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn8392(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn8389(m, c3+85513, w, c3+1881)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1310
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1310
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn8540(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G15
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G17
	af = 1315
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn8540(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn8389(m, ag+85513, 1315, ag+1881)
	a = m.M
	Fn8541(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[67])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1317
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12537)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn8392(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G15
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1317
	goto a
W:
	cC = Fn8392(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1317
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn8458(m, K, ah)
	a = m.M
	aW = 1317
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1317
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+50997)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27185
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+122245, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn8890(m, dm+105635, 2594, dm+2197)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27185
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+122245, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G27
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn8876(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G9
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[72])))
	if bv == dI {
		goto am
	}
	dK = m.G33
	if bv != dK {
		goto an
	}
am:
	dL = Fn9022(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2596
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn8890(m, c7+105635, g, c7+2197)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn8994(m, l3, a5, b+80, b+64, l2, ab, dt+107534)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn8994(m, l3, a5, b+80, b+64, l2, ab, do+107534)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn8890(m, bu+105635, 2595, bu+2197)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2596
	goto a
E:
	bt = Fn8893(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2596
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2600
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[73])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[74])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G27
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn8876(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2596
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[77])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2597
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2597
	goto a
O:
	b0 = Fn8893(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2597
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[78])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2598
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2600
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn8893(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[80])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G27
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[81])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G27
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[82])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2597
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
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
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2597
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn9135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27185
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+122245, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn8890(m, dm+105819, 2693, dm+2197)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27185
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+122245, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G27
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn8876(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G9
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[72])))
	if bv == dI {
		goto am
	}
	dK = m.G33
	if bv != dK {
		goto an
	}
am:
	dL = Fn9022(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2695
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn8890(m, c7+105819, g, c7+2197)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn8994(m, l3, a5, b+80, b+64, l2, ab, dt+107534)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn8994(m, l3, a5, b+80, b+64, l2, ab, do+107534)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn8890(m, bu+105819, 2694, bu+2197)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2695
	goto a
E:
	bt = Fn8893(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2695
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2699
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[73])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[74])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G27
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn8876(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2695
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[77])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2696
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2696
	goto a
O:
	b0 = Fn8893(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2696
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[84])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2697
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2699
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn8893(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[85])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G27
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[81])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G27
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[82])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2696
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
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
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2696
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 63942
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 122704
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+122245, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn9512(m, a8+63918, 164, a8+2533)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn9512(m, dh+63918, S, dh+2533)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 176
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn9522(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+52540, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 176
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn9512(m, cH+63918, J, cH+2533)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 183
	goto b
u:
	cv = m.G1
	Fn9512(m, cv+63918, 176, cv+2533)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[90])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[91])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn9515(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn9645(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+63942)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 63942
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 122704
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+122245, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[90])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[93])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[90])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[94])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G27
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn9505(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G29
	if bJ == ec {
		goto aE
	}
	ed = m.G28
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[90])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 178
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27185
	aQ = b4
	goto t
X:
	aR = 0
	aS = 176
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+122329, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 176
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27185
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+52540, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 122704
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 122704
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27185
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn9669(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G22
	if t == eF {
		goto aW
	}
	eG = m.G21
	if t != eG {
		goto aX
	}
aW:
	eH = m.G22
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[95])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 178
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 179
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 181
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 181
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 182
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 186
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 183
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn11330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cw, b, ah, ai, aj, aB, ak, cx, cy, aC, cz, aD, cA, aE, al int32
	var aF, cB, aG, cC, aH, am, aI, cD, aJ, cE, aK, an, aL, cF, aM, cG int32
	var aN, ao, cH, O, cI, cJ, cK, P, aO, aP, ap, aQ, cL, B, cM, aR int32
	var cN, aS, cO, cP, cQ, aT, cR, aU, aq, ar, e, as, at, f, aV, au int32
	var cS, p, Q, cT, cU, cV, R, aW, aX, S, aY, aZ, T, a0, a1, U int32
	var a2, a3, a4, a5, cW, cX, j, a6, a7, a8, a9, ba, bb, cY, cZ, c0 int32
	var bc, c1, bd, be, bf, bg, h, D, g, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, V, bh, bi, bj, bk, av, da, W, bl, bm, bn, i, db, C, bo int32
	var bp, bq, br, bs, dc, bt, bu, bv, dd, X, de, Y, df, dg, c, E int32
	var bw, bx, dh, di, d, by, bz, dj, dk, bA, dl, bB, dm, bC, bD, bE int32
	var dn, bF, bG, do, dp, bH, dq, bI, bJ, dr, bK, bL, ds, bM, dt, bN int32
	var du, bO, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, F, aw, dF, dG int32
	var dH, q, Z, bP, bQ, bR, bS, bT, G, bU, bV, ax, ay, aa, bW, r int32
	var bX, bY, bZ, b0, k, b1, dI, s, b2, dJ, dK, b3, b4, b5, b6, b7 int32
	var l, n, b8, b9, ca, cb, t, u, v, w, x, cc, cd, y, ab, H int32
	var I, ce, cf, cg, az, J, K, L, ch, ci, z, A, cj, ck, o, ac int32
	var cl, cm, ad, cn, co, ae, cp, cq, af, cr, cs, ag, ct, cu, N int32
	var cv, dL, dM, dN int64
	_, _, _ = cK, cV, dD
	aA = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	ah = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	if l3 == aA {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto n
	}
	if ai == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 122704
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+122245, b+16)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	a4 = m.G1
	Fn11121(m, a4+1004, 650, a4+2982)
	a = m.M
	N = 0
h:
	m.G0 = b + 144
	return N
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto v
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		N = o
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		N = o
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = o
	goto h
i:
	if A == 0 {
		o = z
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		o = z
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		o = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = z
	goto c
w:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		z = J
		A = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		z = J
		A = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = J
	A = L
	goto i
j:
	if y == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cg = m.G1
	Fn11121(m, cg+1004, ab, cg+2982)
	a = m.M
	az = 0
	if H == az {
		z = az
		A = I
		goto i
	}
	J = az
	K = H
	L = I
	goto w
W:
	cY = m.G5
	cZ = m.G21
	c0 = m.G22
	bc = base.B2i32(e == c0) | (base.B2i32(e == cZ) | base.B2i32(e == cY))
	if bc != 1 {
		goto X
	}
	c1 = m.G22
	bf = base.B2i32(e == c1)
Y:
	if bf == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
	g = e
d:
	c2 = m.G5
	if g != c2 {
		goto aa
	}
	c3 = m.G1
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+61584)
	a = m.M
	c6 = m.G5
	bh = c6
ab:
	bi = 0
	t = bh
	u = j
	v = 671
	w = bi
	x = bi
k:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	ab = v
	H = w
	I = x
	goto j
D:
	bb = 0
	y = ba
	ab = 670
	H = bb
	I = bb
	goto j
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
ad:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[99])))
	j = m.Env.PyObject_VectorcallMethod(m, cX, b+112, int32(-2147483647), p)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if j != 0 {
		goto W
	}
	ba = 0
	goto D
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
ae:
	au = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[100])))
	if p != 0 {
		goto ac
	}
	ba = f
	goto D
B:
	if l2 != 1 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	if B < 1073741824 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
ah:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
G:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	cQ = m.G21
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aT {
		goto ai
	}
	cR = m.G21
	*(*int32)(unsafe.Add(a, uint32(cR))) = aT + 1
ai:
	aU = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aq = m.G5
	ar = aq
	e = aq
	as = aq
	at = aU
	goto y
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
C:
	ak = 0
	cx = m.G1
	cy = Fn11252(m, l3, l1+l2<<2, b+112, ak, b+80, l2, ai, cx+1082, ak)
	a = m.M
	if cy < ak {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aC != 0 {
		al = aC
		goto aj
	}
	cz = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD {
		goto ak
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aD + 1
ak:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	al = aE
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		am = aF
		goto al
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto am
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
am:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	am = aH
al:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 0 {
		an = aI
		goto an
	}
	cD = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	an = aK
an:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL != 0 {
		ao = aL
		goto ap
	}
	cF = m.G21
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aq
	}
	cG = m.G21
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aq:
	aN = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	ao = aN
ap:
	if l2 != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cH != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 122704
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, O+122245, b+48)
	a = m.M
	goto n
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	goto C
as:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if 1073741821 < B {
		goto G
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = B + 3
	goto G
ag:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if B != 1073741823 {
		goto as
	}
	goto ah
H:
	cb = 0
	t = cb
	u = j
	v = b9
	w = ca
	x = cb
	goto k
X:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bd <= be {
		bf = be
		goto Y
	}
	b9 = 671
	ca = bd
	goto H
Z:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = 671
		ca = 0
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	db = m.G9
	C = m.Env.PyObject_VectorcallDict(m, db, b+116, int32(-2147483647), i)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if C != 0 {
		goto at
	}
	bs = m.G1
	Fn11121(m, bs+1004, 669, bs+2982)
	a = m.M
	o = 0
	goto c
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = bn
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	da = m.G9
	W = Fn11107(m, da, b+116, -2147483647, av)
	a = m.M
	if W != 0 {
		goto av
	}
	t = g
	u = j
	v = 669
	w = av
	x = 0
	goto k
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		i = V
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk == 0 {
		bn = V
		goto K
	}
	i = V
	goto b
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G9
	if c7 != c8 {
		goto au
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c9 == 1 {
		i = g
		goto b
	}
	V = m.Env.PyDict_Copy(m, g)
	a = m.M
	if V != 0 {
		goto aw
	}
	bh = g
	goto ab
av:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		i = W
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		i = W
		goto b
	}
	bn = W
	goto K
at:
	if bc == 0 {
		goto ax
	}
	dc = m.G22
	bv = base.B2i32(e == dc)
ay:
	dd = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[101])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bv == 0 {
		goto az
	}
	if Y == 0 {
		goto aA
	}
	df = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	c = df
aB:
	E = 676
	if c != 0 {
		goto aC
	}
	l = 0
	n = E
a:
	b8 = m.G1
	Fn11121(m, b8+1004, n, b8+2982)
	a = m.M
	J = 0
	K = C
	L = l
	goto w
ax:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bt <= bu {
		bv = bu
		goto ay
	}
	l = bt
	n = 675
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[102])))
	if s == 0 {
		goto aE
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aF:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[103])))
	b3 = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483645), s)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if b3 != 0 {
		J = b3
		K = C
		L = k
		goto w
	}
	l = k
	n = 680
	goto a
N:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	k = b0
	goto e
f:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		k = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		k = r
		goto e
	}
	bZ = d
	b0 = r
	goto N
O:
	if 1073741823 < ay {
		r = aa
		goto f
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		r = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = aa
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
	aa = c
	goto O
z:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	G = 0
	if d == G {
		l = G
		n = E
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		l = G
		n = E
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		l = G
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = G
	n = E
	goto a
az:
	if Y == 0 {
		goto aG
	}
	dG = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	q = dG
aH:
	if q != 0 {
		goto aI
	}
	l = 0
	n = 678
	goto a
aA:
	dg = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	c = dg
	goto aB
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aJ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if d == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G24
	if dj != dk {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G24
	if bA != dl {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bB) {
		goto aL
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dm * (1 - bB&3)
	if bC != 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		aw = d
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
	aw = d
S:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = dF
	aa = aw
	goto O
l:
	if F == 0 {
		goto z
	}
	aw = F
	goto S
aK:
	dE = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	F = dE
	goto l
A:
	bK = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if bK == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+60))
	if bL == 0 {
		goto m
	}
	ds = m.G32
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ds != bM {
		F = bM
		goto l
	}
	dt = m.G32
	bN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bN {
		goto m
	}
	du = m.G32
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bO
	if bO != 0 {
		goto m
	}
	dv = m.G32
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 124
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, dA+122549, b)
	a = m.M
	goto z
T:
	dq = m.G24
	bI = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if bI == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	if bJ == 0 {
		goto A
	}
	dr = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	F = dr
	goto l
aL:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dp&1 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto aN
	}
	r = c
	goto f
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = dn * (1 - bE&3)
	if bF != 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG <= 1073741823 {
		goto aP
	}
	r = c
	goto f
aO:
	do = m.Env.PyLong_FromSsize_t(m, bF|bC)
	a = m.M
	F = do
	goto l
aP:
	ax = bG + 1
	goto P
aN:
	ax = bH + 1
	goto P
aG:
	dH = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	q = dH
	goto aH
aI:
	Z = m.Env.PySet_New(m, q)
	a = m.M
	if Z == 0 {
		bP = 0
		t = bP
		u = q
		v = 678
		w = C
		x = bP
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		k = Z
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		k = Z
		goto e
	}
	bZ = q
	b0 = Z
	goto N
aE:
	t = 0
	u = f
	v = 680
	w = C
	x = k
	goto k
}
func Fn11338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cL, b, c, cM, cN, aC, cO, cP, cQ, cR, aq, aD, cS, cT, t, u int32
	var aE, cU, cV, cW, aF, cX, cY, aG, aH, aI, af, cZ, aJ, aK, aL, c0 int32
	var c1, ag, e, E, ah, d, s, c2, c3, aM, c4, ar, aN, as, aO, aP int32
	var at, au, aQ, aR, c5, c6, c7, aS, aT, aU, aV, aW, aX, aY, ai, aZ int32
	var aj, a0, a1, a2, ak, a3, a4, a5, c8, c9, F, av, a6, a7, a8, da int32
	var db, dc, dd, de, df, dg, dh, a9, ba, di, G, g, bb, bc, aw, H int32
	var bd, dj, dk, dl, dm, dn, do, dp, be, bf, bg, bh, v, bi, dq, dr int32
	var ds, bj, dt, du, dv, j, bk, bl, bm, dw, dx, dy, dz, bn, bo, bp int32
	var bq, br, dA, ax, U, I, bs, dB, dC, dD, dE, dF, dG, dH, bt, bu int32
	var bv, bw, w, bx, dI, dJ, dK, by, dL, dM, dN, k, bz, bA, bB, dO int32
	var dP, dQ, dR, bC, bD, bE, bF, bG, dS, al, h, bH, dT, dU, dV, bI int32
	var dW, J, dX, bJ, dY, dZ, d0, d1, bK, d2, d3, d4, d5, bL, d6, d7 int32
	var d8, d9, bM, ea, eb, ec, K, bN, ed, ee, ef, eg, eh, ei, ej, bO int32
	var bP, L, N, O, o, bQ, ek, l, bR, el, em, bS, en, eo, ep, bT int32
	var eq, er, es, bU, p, bV, bW, V, f, et, P, bX, eu, ev, ew, ex int32
	var ey, ez, eA, bY, bZ, b0, eB, n, b1, eC, eD, b2, eE, eF, eG, b3 int32
	var eH, eI, eJ, b4, q, b5, b6, W, i, Q, eK, b7, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, x, b8, eV, eW, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ay, ci, cj, ck, am, cl, cm, an, ao, X, Y, cn, co int32
	var cp, cq, cr, cs, R, S, ct, cu, cv, az, y, r, z, A, B, C int32
	var D, cw, cx, Z, aa, ab, ac, ad, ae, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, T, aA, eX, cI, ap, aB int32
	var eY, eZ, cJ, cK int64
	var e0 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, dl, ds, dD, dK, dV, d0, d4, d8, ec, ef, ep, ew, eG, eN
	cL = m.G0
	b = cL - 288
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cM {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		aB = 0
	}
w:
	m.G0 = b + 288
	return aB
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11132(m, l0)
	a = m.M
	aB = ap
	goto w
b:
	aA = 0
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eX == aA {
		ap = aA
		goto i
	}
	cI = m.G1
	Fn11292(m)
	a = m.M
	Fn11121(m, cI+35496, T, cI+2982)
	a = m.M
	ap = aA
	goto i
x:
	if ab == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	if ac == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	if ad == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	if Z == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if ae == 0 {
		T = aa
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		T = aa
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		T = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = aa
	goto b
a:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	Z = D
	aa = z
	ab = A
	ac = y
	ad = B
	ae = C
	goto x
z:
	az = 0
	y = az
	r = ct
	z = cu
	A = e
	B = az
	C = cv
	D = az
	goto a
c:
	ct = g
	cu = R
	cv = S
	goto z
A:
	R = cs
	S = 0
	goto c
B:
	cr = 0
	y = co
	r = g
	z = cp
	A = e
	B = cr
	C = cq
	D = cr
	goto a
d:
	cn = 0
	y = cn
	r = g
	z = X
	A = e
	B = h
	C = Y
	D = cn
	goto a
j:
	X = 807
	Y = ao
	goto d
C:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(ek)+36))
	if bQ != 0 {
		goto af
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if bR <= 1073741823 {
		goto ag
	}
	f = l
e:
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(et)+32))
	if P != 0 {
		goto ah
	}
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX + 65629
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bX+61685, b+176)
	a = m.M
	an = 0
q:
	y = 0
	r = g
	z = 808
	A = e
	B = h
	C = an
	D = f
	goto a
f:
	o = 0
	if L == o {
		Z = o
		aa = N
		ab = O
		ac = o
		ad = o
		ae = o
		goto x
	}
	y = o
	r = L
	z = N
	A = O
	B = o
	C = o
	D = o
	goto a
k:
	d = ag
	s = ah
D:
	if E != 0 {
		goto ai
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G28
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c2 != c3 {
		goto aj
	}
	if aM <= s {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c4+s<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aN < 1073741824 {
		aP = aN
		at = ar
		goto E
	}
	au = ar
F:
	ai = s + 1
	aZ = au
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ
	if aj == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
al:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	if ak == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G24
	c9 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[105])))
	if a5 != c8 {
		goto am
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		g = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	g = F
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if H != 0 {
		goto ao
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 65629
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bd+61685, b+16)
	a = m.M
	ax = 0
I:
	R = 812
	S = ax
	goto c
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		goto ap
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = aL
	e = aK
	E = c0
	ah = c1
	goto k
ad:
	cN = m.G5
	if l2 == cN {
		goto aq
	}
	aC = 801
	if l2 == 0 {
		T = aC
		goto b
	}
	cO = m.G1
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetString(m, cQ, cO+36199)
	a = m.M
	T = aC
	goto b
aq:
	cR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[106])))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		t = aq
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[106])))
	t = cT
ar:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aE + 115234
		cU = m.G41
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		cW = m.Env.PyErr_Format(m, cV, aE+8717, b)
		a = m.M
		L = t
		N = 811
		O = 0
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = m.G28
	if aF == cX {
		goto as
	}
	cY = m.G29
	if aF != cY {
		goto at
	}
as:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG <= 1073741823 {
		goto au
	}
	ag = t
	e = u
	E = 0
	ah = 0
	goto k
at:
	aI = 811
	af = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if af != 0 {
		goto av
	}
	L = t
	N = aI
	O = 0
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	aH = 0
	ag = t
	e = u
	E = aH
	ah = aH
	goto k
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	if aJ == 0 {
		L = t
		N = aI
		O = af
		goto f
	}
	ag = t
	e = af
	E = aJ
	ah = -1
	goto k
ap:
	L = aL
	N = 801
	O = aK
	goto f
t:
	h = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if h != 0 {
		goto aw
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 20686
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bH+61685, b+80)
	a = m.M
	R = 801
	S = 0
	goto c
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = dS
	goto t
l:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto K
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		ap = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	ap = aY
	goto i
ai:
	aQ = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aQ != 0 {
		ai = s
		aZ = aQ
		goto ak
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto l
	}
	c5 = m.G18
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn11145(m, aR, c6)
	a = m.M
	if c7 != 0 {
		goto ay
	}
	L = d
	N = 811
	O = e
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
	au = at
	goto F
aj:
	if aM <= s {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		au = as
		goto F
	}
	aP = aO
	at = as
	goto E
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
g:
	if G != 0 {
		g = G
		goto G
	}
	ct = d
	cu = 811
	cv = 0
	goto z
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 != 0 {
		goto aA
	}
	ba = a9
aB:
	di = m.Env.PyLong_FromLong(m, ba+1)
	a = m.M
	G = di
	goto g
am:
	df = m.G25
	if a5 != df {
		goto aC
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dg = m.Env.PyFloat_FromDouble(m, base.F64_add(e0, float64(1)))
	a = m.M
	G = dg
	goto g
an:
	a7 = av & 2
	a8 = int32(uint32(av) >> 3)
	if a8 == 1 {
		goto az
	}
	if a8 != 2 {
		goto aD
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	cJ = eY<<30 | eZ
	if a7 != 0 {
		goto aE
	}
	cK = cJ
aF:
	da = m.Env.PyLong_FromLongLong(m, cK+1)
	a = m.M
	G = da
	goto g
aD:
	db = m.G24
	dc = *(*int32)(unsafe.Add(a, uint32(db)+48))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	G = de
	goto g
aE:
	cK = 0 - cJ
	goto aF
aC:
	dh = m.Env.PyNumber_Add(m, d, F)
	a = m.M
	G = dh
	goto g
aA:
	ba = 0 - a9
	goto aB
u:
	I = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if I != 0 {
		goto aG
	}
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 65643
	dB = m.G11
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bs+61685, b+48)
	a = m.M
	R = 813
	S = 0
	goto c
ao:
	dm = m.G22
	if H == dm {
		goto L
	}
	dn = m.G21
	if H == dn {
		goto L
	}
	do = m.G5
	if H != do {
		goto aH
	}
L:
	dp = m.G22
	if H == dp {
		bh = aw
		goto M
	}
	U = aw
	goto u
M:
	v = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if v != 0 {
		goto aI
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 65629
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bi+61685, b+32)
	a = m.M
	ax = 0
	goto I
aH:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if bf < be {
		ax = be
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == 0 {
		U = bg
		goto u
	}
	bh = bg
	goto M
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	j = m.Env.PyObject_VectorcallMethod(m, dv, b+240, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bm = 812
	if j == 0 {
		cs = bm
		goto A
	}
	dw = m.G22
	if j == dw {
		goto O
	}
	dx = m.G21
	if j == dx {
		goto O
	}
	dy = m.G5
	if j != dy {
		goto aK
	}
O:
	dz = m.G22
	bp = base.B2i32(j == dz)
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if bp != 0 {
		d = g
		s = ai
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = dA
	goto u
aK:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bo < bn {
		co = j
		cp = bm
		cq = bn
		goto B
	}
	bp = bo
	goto aL
aG:
	dE = m.G22
	if I == dE {
		goto Q
	}
	dF = m.G21
	if I == dF {
		goto Q
	}
	dG = m.G5
	if I != dG {
		goto aM
	}
Q:
	dH = m.G22
	if I == dH {
		bw = U
		goto R
	}
	al = U
	goto t
R:
	w = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	if w != 0 {
		goto aN
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx + 65643
	dI = m.G11
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, bx+61685, b+64)
	a = m.M
	R = 813
	S = 0
	goto c
aM:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if !(bt <= bu) {
		R = 813
		S = bt
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == 0 {
		al = bv
		goto t
	}
	bw = bv
	goto R
aN:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	k = m.Env.PyObject_VectorcallMethod(m, dN, b+240, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bB = 813
	if k == 0 {
		cs = bB
		goto A
	}
	dO = m.G22
	if k == dO {
		goto T
	}
	dP = m.G21
	if k == dP {
		goto T
	}
	dQ = m.G5
	if k != dQ {
		goto aP
	}
T:
	dR = m.G22
	bE = base.B2i32(k == dR)
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if bE == 0 {
		d = g
		s = ai
		goto D
	}
	goto ax
aP:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bD < bC {
		co = k
		cp = bB
		cq = bC
		goto B
	}
	bE = bD
	goto aQ
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		J = al
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = dW
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if dX == 0 {
		bJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ + 12015
		dY = m.G11
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bJ+61685, b+96)
		a = m.M
		X = 803
		Y = 0
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d1 == 0 {
		bK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK + 26862
		d2 = m.G11
		d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
		d4 = m.Env.PyErr_Format(m, d3, bK+61685, b+112)
		a = m.M
		X = 804
		Y = 0
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if d5 == 0 {
		bL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL + 10547
		d6 = m.G11
		d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
		d8 = m.Env.PyErr_Format(m, d7, bL+61685, b+128)
		a = m.M
		X = 805
		Y = 0
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if d9 == 0 {
		bM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM + 15673
		ea = m.G11
		eb = *(*int32)(unsafe.Add(a, uint32(ea)))
		ec = m.Env.PyErr_Format(m, eb, bM+61685, b+144)
		a = m.M
		X = 806
		Y = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K == 0 {
		bN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN + 65643
		ed = m.G11
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, bN+61685, b+160)
		a = m.M
		ao = 0
		goto j
	}
	eg = m.G22
	if K == eg {
		goto V
	}
	eh = m.G21
	if K == eh {
		goto V
	}
	ei = m.G5
	if K != ei {
		goto aS
	}
V:
	ej = m.G22
	bQ = base.B2i32(K == ej)
	goto C
aS:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto C
	}
	ao = bO
	goto j
af:
	if l != 0 {
		goto aT
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bS + 65643
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bS+61685, b+224)
	a = m.M
	ao = 0
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	em = *(*int32)(unsafe.Add(a, uint32(el)+36))
	f = em
	goto e
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
aU:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eq
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	bU = 0
	p = m.Env.PyObject_VectorcallMethod(m, es, b+240, int32(-2147483646), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if p == 0 {
		ao = bU
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	if V == 1073741823 {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		f = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = p
	goto e
ah:
	ex = m.G22
	if P == ex {
		goto X
	}
	ey = m.G21
	if P == ey {
		goto X
	}
	ez = m.G5
	if P != ez {
		goto aV
	}
X:
	eA = m.G22
	b0 = base.B2i32(P == eA)
aW:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(eB)+32))
	if b0 != 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 <= 1073741823 {
		goto aY
	}
	i = n
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if eK != 0 {
		goto aZ
	}
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7 + 61946
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, b7+61685, b+192)
	a = m.M
	y = 0
	r = g
	z = 809
	A = e
	B = h
	C = i
	D = f
	goto a
aV:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bZ < bY {
		an = bY
		goto q
	}
	b0 = bZ
	goto aW
aX:
	if n != 0 {
		goto a0
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2 + 65629
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, b2+61685, b+208)
	a = m.M
	an = 0
	goto q
aY:
	*(*int32)(unsafe.Add(a, uint32(n))) = b1 + 1
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+32))
	i = eD
	goto h
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eH
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n
	b4 = 0
	q = m.Env.PyObject_VectorcallMethod(m, eJ, b+240, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if q == 0 {
		an = b4
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		i = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	if W == 1073741823 {
		i = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		i = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = q
	goto h
aZ:
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eT
	eU = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[110])))
	if x != 0 {
		goto a2
	}
	ci = h
	cj = i
	ck = f
a3:
	y = 0
	r = g
	z = 801
	A = e
	B = ci
	C = cj
	D = ck
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = b9
	goto w
a2:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + 1
a5:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[111])))
	b9 = m.Env.PyObject_VectorcallMethod(m, eW, b+240, int32(-2147483646), x)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if b9 != 0 {
		goto a4
	}
	ay = 0
	ci = ay
	cj = ay
	ck = ay
	goto a3
}
