//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p93"
	"unsafe"
)

func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, ab, cj, ac, ad, as, ae, at, af, au, ag, av, ck, cl, aw int32
	var cm, ax, cn, ay, A, co, ah, cp, ai, cq, H, az, aj, ak, aA, al int32
	var aB, am, aC, cr, aD, cs, aE, B, ct, aF, aG, cu, cv, cw, l, cx int32
	var x, y, d, cy, cz, cA, aH, aI, aJ, aK, aL, cB, cC, aM, o, aN int32
	var aO, cD, cE, cF, cG, aP, aQ, aR, aS, aT, aU, cH, cI, z, aV, cJ int32
	var cK, e, C, aW, aX, k, aY, cL, cM, cN, cO, aZ, cP, a0, an, cQ int32
	var cR, a1, cS, cT, cU, cV, a2, I, a3, a4, a5, a6, c, cW, cX, cY int32
	var cZ, a7, a8, a9, ba, bb, bc, bd, c0, be, c1, bf, c2, c3, p, bg int32
	var bh, bi, bj, c4, c5, c6, c7, t, bk, bl, c8, bm, bn, c9, bo, da int32
	var bp, db, dc, n, bq, J, br, bs, bt, bu, dd, de, df, dg, i, K int32
	var bv, bw, D, dh, di, j, bx, by, bz, bA, bB, bC, bD, dj, dk, bE int32
	var L, bF, dl, dm, dn, do, N, bG, bH, bI, bJ, bK, bL, bM, E, O int32
	var F, bN, bO, P, bP, bQ, q, r, s, bR, bS, bT, ao, ap, aq, Q int32
	var R, bU, f, g, h, bV, u, v, w, bW, bX, bY, bZ, S, b0, b1 int32
	var T, b2, b3, U, b4, b5, V, b6, b7, ar, W, dp, dq, dr, X, b8 int32
	var b9, Y, ca, cb, Z, cc, cd, aa, ce, cf, cg, G int32
	var ch, ds, dt int64
	_, _, _ = ct, cw, dr
	ci = m.G0
	b = ci - 112
	m.G0 = b
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	ab = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	ds = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto j
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 61881
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	ct = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Y
	}
	aF = B + 6718
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 3 {
		goto aa
	}
	aG = 4
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, B+124398, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	cg = m.G1
	Fn433(m, cg+61861, 89, cg+2336)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 61881
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 27538
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+124398, b+32)
	a = m.M
	goto j
c:
	cx = m.G18
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cx == d {
		goto A
	}
	cy = m.G17
	if d == cy {
		goto A
	}
	cz = m.G5
	if d != cz {
		goto ac
	}
A:
	cA = m.G18
	aJ = base.B2i32(d == cA)
ad:
	if aJ != 0 {
		goto ae
	}
	c = 0
g:
	cW = m.G18
	if x == cW {
		goto B
	}
	cX = m.G17
	if x == cX {
		goto B
	}
	cY = m.G5
	if x != cY {
		goto af
	}
B:
	cZ = m.G18
	a9 = base.B2i32(x == cZ)
ag:
	if a9 != 0 {
		goto ah
	}
	ba = 0
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		u = bb
		v = ba
		w = c
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	u = bd
	v = ba
	w = c
h:
	if w == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		G = u
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		G = u
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		G = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = u
	goto f
v:
	switch l2 + -3 {
	case 0:
		aj = 0
		goto C
	case 1:
		goto ai
	default:
		goto X
	}
w:
	ck = m.G1
	cl = Fn537(m, l3, l1+l2<<2, b+64, b+96, l2, ac, ck+61881)
	a = m.M
	if cl < 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		A = aw
		goto aj
	}
	cm = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ax {
		goto ak
	}
	cn = m.G18
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax + 1
ak:
	ay = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	A = ay
aj:
	if 2 < uint32(l2) {
		l = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if co != 0 {
		goto al
	}
	ar = l2
	goto n
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto w
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto x
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto y
W:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	goto z
al:
	ah = l2 + 1
	if ah == 3 {
		l = A
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+96+ah<<2)))
	if cp == 0 {
		ar = ah
		goto n
	}
	ai = l2 + 2
	if ai == 3 {
		l = A
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+96+ai<<2)))
	if cq == 0 {
		ar = ai
		goto n
	}
	l = A
	goto c
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	if aj != 0 {
		l = aj
		goto c
	}
	cr = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aD {
		goto at
	}
	cs = m.G18
	*(*int32)(unsafe.Add(a, uint32(cs))) = aD + 1
at:
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	l = aE
	goto c
ai:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	aj = H
	goto C
Y:
	aF = B + 7192
	goto Z
aa:
	aG = 3
	goto ab
a:
	bV = m.G1
	Fn433(m, bV+61861, h, bV+2336)
	a = m.M
	u = 0
	v = f
	w = g
	goto h
D:
	f = bU
	g = 0
	h = 103
	goto a
ac:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aI < aH {
		bU = aH
		goto D
	}
	aJ = aI
	goto ad
i:
	f = 0
	g = Q
	h = R
	goto a
t:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Q = ap
	R = aq
	goto i
b:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		f = bR
		g = r
		h = s
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		f = bR
		g = r
		h = s
		goto a
	}
	ao = q
	ap = r
	aq = s
	goto t
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
av:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aM = 0
	o = m.Env.PyObject_VectorcallMethod(m, cC, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if o == 0 {
		bU = aM
		goto D
	}
	cD = m.G18
	if o == cD {
		goto F
	}
	cE = m.G17
	if o == cE {
		goto F
	}
	cF = m.G5
	if o != cF {
		goto aw
	}
F:
	cG = m.G18
	aR = base.B2i32(o == cG)
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if aR == 0 {
		goto ay
	}
	c = 0
	goto g
aw:
	aP = 0
	aQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if aP <= aQ {
		aR = aQ
		goto ax
	}
	q = o
	r = aP
	s = 103
	goto b
ay:
	aU = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	z = Fn429(m, cI, b+64, 1)
	a = m.M
	if z == 0 {
		aV = 0
		f = aV
		g = aV
		h = 104
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5])))
	e = Fn431(m, z, cK)
	a = m.M
	if e == 0 {
		q = z
		r = 0
		s = 104
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	if C == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		Q = e
		R = 110
		goto i
	}
	aY = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	cN = m.Env.PyDict_SetItem(m, k, cL, cM)
	a = m.M
	if !(0 <= cN) {
		q = k
		r = e
		s = 110
		goto b
	}
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[9])))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if a0 == 0 {
		goto az
	}
	an = 106
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+12755)
	a = m.M
	if cR != 0 {
		q = k
		r = e
		s = an
		goto b
	}
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto I
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		q = k
		r = e
		s = an
		goto b
	}
	cT = m.G1
	cU = m.G20
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+51292)
	a = m.M
	q = k
	r = e
	s = an
	goto b
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		c = e
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		c = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = e
	goto g
az:
	a2 = m.Env.PyObject_Call(m, e, aZ, k)
	a = m.M
	if a2 != 0 {
		I = a2
		goto I
	}
	q = k
	r = e
	s = 106
	goto b
af:
	a7 = 0
	a8 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if a7 <= a8 {
		a9 = a8
		goto ag
	}
	f = a7
	g = c
	h = 113
	goto a
ah:
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bf == 0 {
		goto aA
	}
	c2 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, y, be)
	a = m.M
	p = c2
aB:
	if p != 0 {
		goto aC
	}
	Q = c
	R = 115
	goto i
aA:
	c3 = m.Env.PyObject_GetAttr(m, y, be)
	a = m.M
	p = c3
	goto aB
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj == 0 {
		goto K
	}
	c4 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, p, l)
	a = m.M
	t = c4
L:
	if t != 0 {
		goto aD
	}
	E = 0
	O = p
	F = 115
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = 0
	if E == P {
		f = P
		g = c
		h = F
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		f = P
		g = c
		h = F
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ == 0 {
		ao = E
		ap = c
		aq = F
		goto t
	}
	f = P
	g = c
	h = F
	goto a
K:
	if bh == 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if c5 != 0 {
		c6 = Fn549(m, p, l)
		a = m.M
		t = c6
		goto L
	}
aF:
	c7 = Fn550(m, p, l)
	a = m.M
	t = c7
	goto L
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	c8 = m.Env.PyObject_SetItem(m, t, d, x)
	a = m.M
	if !(0 <= c8) {
		q = t
		r = c
		s = 115
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto O
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	c9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[11])))
	da = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bp == 0 {
		goto aG
	}
	db = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, y, bo)
	a = m.M
	n = db
aH:
	bq = 116
	J = 0
	if n == J {
		f = J
		g = c
		h = bq
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bt == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto P
	}
	dd = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, n, l)
	a = m.M
	i = dd
Q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto aI
	}
	if 1073741823 < K {
		goto R
	}
	bv = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aJ:
	D = m.Env.PyList_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aK
	}
	E = i
	O = i
	F = 116
	goto aE
aG:
	dc = m.Env.PyObject_GetAttr(m, y, bo)
	a = m.M
	n = dc
	goto aH
P:
	if bs == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if de != 0 {
		df = Fn549(m, n, l)
		a = m.M
		i = df
		goto Q
	}
aL:
	dg = Fn550(m, n, l)
	a = m.M
	i = dg
	goto Q
aI:
	if 1073741823 < K {
		f = J
		g = c
		h = bq
		goto a
	}
	bL = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	bM = 116
	if bL != 0 {
		f = J
		g = c
		h = bM
		goto a
	}
	ao = n
	ap = c
	aq = bM
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	j = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483645), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if j == 0 {
		Q = c
		R = 116
		goto i
	}
	bD = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= bD) {
		f = j
		g = c
		h = 117
		goto a
	}
	if bD != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G14
	if dj != dk {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bE <= L {
		goto V
	}
	if L <= bE>>1 {
		goto V
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L + 1
	dl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+L<<2))) = d
d:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		u = bI
		v = j
		w = c
		goto h
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	u = bK
	v = j
	w = c
	goto h
aM:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	N = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483646), int32(0))
	a = m.M
	if N != 0 {
		goto aO
	}
	f = j
	g = c
	h = 118
	goto a
V:
	dm = m.Env.PyList_Append(m, j, d)
	a = m.M
	if 0 <= dm {
		goto d
	}
	f = j
	g = c
	h = 118
	goto a
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, cX, b, cY, ay, az, a2, cZ, c0, v, ab, c1, c2, c3, ac, a3 int32
	var t, a4, a5, c4, c5, f, a6, a7, a8, ad, c6, c7, c8, a9, ba, bb int32
	var c9, da, bc, bd, ae, be, db, aA, af, bf, dc, bg, aB, bh, bi, J int32
	var dd, de, df, dg, bj, bk, dh, di, dj, ag, bl, ah, bm, aC, bn, bo int32
	var bp, bq, aD, K, L, N, br, bs, l, bt, bu, dk, dl, ai, w, bv int32
	var dm, B, dn, O, bw, do, dp, bx, by, bz, bA, bB, bC, bD, c, e int32
	var d, bE, dq, aE, dr, P, bF, bG, ds, dt, du, bH, o, bI, bJ, dv int32
	var dw, bK, Q, bL, bM, bN, dx, dy, aF, aG, bO, bP, bQ, bR, bS, R int32
	var C, bT, g, bU, bV, bW, bX, bY, bZ, dz, dA, dB, dC, b0, b1, b2 int32
	var x, b3, dD, dE, dF, dG, b4, b5, b6, b7, b8, b9, dH, aH, dI, S int32
	var ca, cb, dJ, dK, dL, cc, q, dM, cd, dN, ce, dO, dP, p, cf, cg int32
	var ch, ci, dQ, dR, cj, T, ck, cl, dS, dT, aI, aJ, cm, cn, co, cp int32
	var D, cq, U, cr, r, cs, ct, cu, cv, cw, cx, V, cy, aK, aL, aj int32
	var cz, cA, dU, dV, dW, dX, dY, cB, n, aM, W, aN, aO, aP, aQ, aR int32
	var aS, cC, cD, aT, aU, aV, aW, aX, aY, aZ, ak, al, am, an, ao, ap int32
	var aq, cE, cF, E, F, u, G, H, I, cG, cH, ar, as, at, au, av int32
	var cI, cJ, X, Y, Z, aw, cK, a0, h, i, j, k, cL, cM, y, z int32
	var A, cN, cO, cP, cQ, cR, cS, cT, s, ax, cU, cV, cW, aa int32
	var dZ int64
	_, _, _, _, _ = c3, c8, dg, dj, dY
	a1 = 0
	cX = m.G0
	b = cX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	cY = m.G1
	dZ = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	if l3 == a1 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto c
	}
	if ay == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 140
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + 124857
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ad+124398, b+48)
	a = m.M
c:
	cW = m.G1
	Fn907(m, cW+118, 105, cW+4337)
	a = m.M
	aa = 0
e:
	m.G0 = b + 112
	return aa
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		aa = s
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		aa = s
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		aa = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aa = s
	goto e
S:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G13
	if bb == c9 {
		goto T
	}
	da = m.G14
	if bb != da {
		goto U
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bc != 3 {
		J = bc
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		aA = bd
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = db
V:
	af = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		bg = aA
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = dc
W:
	aB = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bh <= 1073741823 {
		bo = ae
		bp = bh
		bq = af
		aD = aB
		goto t
	}
	K = ae
	L = af
	N = aB
u:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		c = K
		e = L
		d = N
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs == 0 {
		bA = K
		bB = f
		bC = L
		bD = N
		goto v
	}
	c = K
	e = L
	d = N
f:
	bE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	dr = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aE, dr)
	a = m.M
	if P == 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		o = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bF + 1
	o = P
w:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
Y:
	bJ = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bK = 0
	Q = m.Env.PyObject_VectorcallMethod(m, dw, b+104, int32(-2147483646), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if Q != 0 {
		goto Z
	}
	bN = 0
	aM = bK
	W = o
	aN = bN
	aO = bN
	aP = d
	aQ = 107
	aR = e
	aS = c
y:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aT = aS
	aU = aN
	aV = aM
	aW = aR
	aX = aP
	aY = aO
	aZ = aQ
aa:
	if aY == 0 {
		E = aT
		F = aU
		u = aV
		G = aW
		H = aX
		I = aZ
		goto g
	}
	ak = aT
	al = aU
	am = aV
	an = aW
	ao = aX
	ap = aY
	aq = aZ
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		E = ak
		F = al
		u = am
		G = an
		H = ao
		I = aq
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		E = ak
		F = al
		u = am
		G = an
		H = ao
		I = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = ak
	F = al
	u = am
	G = an
	H = ao
	I = aq
g:
	if u == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if F == 0 {
		X = E
		Y = G
		Z = H
		aw = I
		goto j
	}
	ar = E
	as = F
	at = G
	au = H
	av = I
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cI {
		X = ar
		Y = at
		Z = au
		aw = av
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ
	if cJ != 0 {
		X = ar
		Y = at
		Z = au
		aw = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = ar
	Y = at
	Z = au
	aw = av
j:
	cK = m.G1
	Fn907(m, cK+118, aw, cK+4337)
	a = m.M
	a0 = 0
	if X == a0 {
		y = a0
		z = Y
		A = Z
		goto k
	}
	h = X
	i = a0
	j = Y
	k = Z
a:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		y = i
		z = j
		A = k
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		y = i
		z = j
		A = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = i
	z = j
	A = k
k:
	if z == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if A == 0 {
		s = y
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		s = y
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		s = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = y
	goto d
ad:
	if v == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
ae:
	a5 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	f = m.Env.PyObject_VectorcallMethod(m, c5, b+104, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if f != 0 {
		goto S
	}
	a8 = m.G1
	Fn907(m, a8+118, 106, a8+4337)
	a = m.M
	s = 0
	goto d
q:
	if l2 != 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	t = ac
	goto m
r:
	cZ = m.G1
	c0 = Fn946(m, l3, l1+l2<<2, b+104, b+100, l2, ay, cZ+140)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 < 0 {
		goto ad
	}
	if l2 != 0 {
		t = v
		goto m
	}
	if v != 0 {
		t = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 140
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab + 124857
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, ab+124398, b+80)
	a = m.M
	goto c
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	goto r
h:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cT = m.G1
	Fn907(m, cT+118, 106, cT+4337)
	a = m.M
	s = 0
	goto d
n:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	dU = Fn959(m)
	a = m.M
	if dU != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	dV = m.G1
	dW = m.G9
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+52812, b+32)
	a = m.M
ah:
	cB = 106
	n = 0
	if w == n {
		aT = n
		aU = n
		aV = n
		aW = n
		aX = n
		aY = aj
		aZ = cB
		goto aa
	}
	aM = n
	W = w
	aN = n
	aO = aj
	aP = n
	aQ = cB
	aR = n
	aS = n
	goto y
v:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	c = bA
	e = bC
	d = bD
	goto f
U:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dl)+112))
	w = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if w != 0 {
		goto ai
	}
	bv = 0
	aK = bv
	aL = dk + 27538
	aj = bv
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp + 1
	K = bo
	L = bq
	N = aD
	goto u
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bn {
		K = ag
		L = ah
		N = aC
		goto u
	}
	bo = ag
	bp = bn
	bq = ah
	aD = aC
	goto t
s:
	if J < 4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dd = m.G1
	de = m.G9
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+124482, b)
	a = m.M
	goto h
T:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi == 3 {
		goto aj
	}
	J = bi
	goto s
am:
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bj = m.G1
	if J == 1 {
		goto an
	}
	bk = 27538
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + bk
	dh = m.G9
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bj+52812, b+16)
	a = m.M
	goto h
an:
	bk = 124857
	goto ao
ai:
	dm = m.G1
	B = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if B == 0 {
		aK = 1
		aL = dm + 124857
		aj = 0
		goto n
	}
	dn = m.G1
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if O == 0 {
		aK = 2
		aL = dn + 27538
		aj = B
		goto n
	}
	bw = 0
	do = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dp = Fn958(m, do)
	a = m.M
	if !(bw <= dp) {
		bx = 0
		aM = O
		W = w
		aN = l
		aO = B
		aP = bw
		aQ = 106
		aR = bx
		aS = bx
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(by <= 1073741823) {
		c = w
		e = B
		d = O
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		c = w
		e = B
		d = O
		goto f
	}
	bA = w
	bB = l
	bC = B
	bD = O
	goto v
b:
	cy = m.G1
	Fn907(m, cy+118, 107, cy+4337)
	a = m.M
	h = c
	i = 0
	j = e
	k = d
	goto a
X:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto ap
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bG, dt)
	a = m.M
	if du == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bH = Fn904(m, aE)
	a = m.M
	if bH == 0 {
		goto b
	}
	o = bH
	goto w
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dy = m.G12
	if dx == dy {
		goto aq
	}
	bS = b + 108
	R = o
	C = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	g = Fn902(m, R, bS, bT)
	a = m.M
	if C == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
F:
	if g == 0 {
		goto b
	}
	dz = m.G18
	if g == dz {
		goto G
	}
	dA = m.G17
	if g == dA {
		goto G
	}
	dB = m.G5
	if g != dB {
		goto as
	}
G:
	dC = m.G18
	b2 = base.B2i32(g == dC)
at:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2 == 0 {
		goto au
	}
	if 1073741823 < x {
		goto H
	}
	b3 = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	dD = m.G18
	if e == dD {
		goto I
	}
	dE = m.G17
	if e == dE {
		goto I
	}
	dF = m.G5
	if e != dF {
		goto av
	}
I:
	dG = m.G18
	b5 = base.B2i32(e == dG)
aw:
	if b5 != 0 {
		goto ax
	}
	b6 = m.G18
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		h = c
		i = b6
		j = e
		k = d
		goto a
	}
	b8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	h = c
	i = b8
	j = e
	k = d
	goto a
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bO + 1
ay:
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bP + 1
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bS = b + 104
	R = aF
	C = aG
	bT = 2
	goto ar
as:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b0 <= b1 {
		b2 = b1
		goto at
	}
	E = c
	F = b0
	u = g
	G = e
	H = d
	I = 107
	goto g
av:
	b4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if b4 < 0 {
		goto b
	}
	b5 = b4
	goto aw
au:
	if 1073741823 < x {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	if x == 1073741823 {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = c
	i = g
	j = e
	k = d
	goto a
ax:
	b9 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aH, dI)
	a = m.M
	if S == 0 {
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		q = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ca + 1
	q = S
K:
	dM = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[22])))
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if ce == 0 {
		goto aB
	}
	dO = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, q, cd)
	a = m.M
	p = dO
aC:
	if p != 0 {
		goto aD
	}
	ar = c
	as = q
	at = e
	au = d
	av = 107
	goto ac
aA:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aE
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, cb, dK)
	a = m.M
	if dL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	cc = Fn904(m, aH)
	a = m.M
	if cc == 0 {
		goto b
	}
	q = cc
	goto K
aB:
	dP = m.Env.PyObject_GetAttr(m, q, cd)
	a = m.M
	p = dP
	goto aC
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto L
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
aF:
	ci = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	cj = 0
	T = m.Env.PyObject_VectorcallMethod(m, dR, b+104, int32(-2147483646), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if T == 0 {
		ak = c
		al = cj
		am = 0
		an = e
		ao = d
		ap = p
		aq = 107
		goto ab
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dT = m.G12
	if dS == dT {
		goto aG
	}
	D = 0
	cq = b + 108
	U = p
	cr = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	r = Fn902(m, U, cq, cr)
	a = m.M
	if D == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if r == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	if V == 1073741823 {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = c
	i = r
	j = e
	k = d
	goto a
aG:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cm + 1
aI:
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cn + 1
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	D = aJ
	cq = b + 104
	U = aI
	cr = 2
	goto aH
}
func Fn1352(m *base.Module, l0 int32) int32 {
	a := m.M
	var ca, i, cb, av, cc, cd, ce, aw, ax, E, F, ay, az, aA, aB, aC int32
	var aD, T, cf, cg, ch, ci, U, aE, V, aF, cj, aG, W, ck, X, cl int32
	var aH, Y, aI, aJ, Z, aK, aL, y, aM, cm, aN, cn, G, aa, aO, co int32
	var aP, aQ, aR, aS, cp, aT, e, f, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ab, dk, dl, dm, dn, ac, do, dp, aU, dq, dr, h, aV, ds, aW, dt int32
	var aX, du, aY, dv, aZ, dw, a0, dx, a1, dy, a2, dz, a3, dA, a4, dB int32
	var a5, dC, a6, dD, a7, dE, a8, dF, a9, dG, ba, dH, bb, dI, bc, dJ int32
	var dK, dL, u, bd, dM, dN, dO, be, bf, v, bg, dP, dQ, dR, bh, bi int32
	var H, I, bj, bk, k, c, b, dS, dT, dU, dV, dW, z, A, dX, J int32
	var bl, dY, K, ad, B, ae, af, ag, dZ, d0, d1, d2, d3, bm, bn, ah int32
	var bo, d4, L, bp, l, ai, p, bq, j, br, bs, aj, bt, bu, bv, bw int32
	var bx, by, d5, d6, bz, bA, bB, w, d, x, N, bC, bD, bE, bF, bG int32
	var bH, d7, q, O, bI, bJ, d8, n, bK, d9, P, ak, C, al, am, an int32
	var ea, bL, bM, D, ao, eb, ap, bN, bO, bP, r, ec, ed, bQ, aq, ar int32
	var ee, o, Q, as, R, bR, bS, at, s, bT, bU, bV, bW, bX, ef, eg int32
	var bY, eh, bZ, b0, g, ei, ej, b1, t, ek, b2, b3, b4, b5, b6, el int32
	var S, em, b7, b8, en, eo, b9, au int32
	var ep, eq, er, es, et int64
	_, _, _ = cj, d6, ek
	ca = m.G0
	i = ca - 240
	m.G0 = i
	cb = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[23])))
	if av == 0 {
		goto u
	}
	if av != l0 {
		goto v
	}
	au = 0
m:
	m.G0 = i + 240
	return au
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw + 1
w:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[24]))) = E
	F = 0
	if E == F {
		k = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
x:
	az = m.G1
	aA = m.Env.PyImport_AddModuleRef(m, az+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))) = aA
	if aA == 0 {
		k = F
		goto b
	}
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))) = aC
	if aC == 0 {
		k = F
		goto b
	}
	aD = 0
	T = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	cg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	ch = m.Env.PyObject_SetAttrString(m, cf, T+95542, cg)
	a = m.M
	if ch < aD {
		k = aD
		goto b
	}
	ci = m.G7
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	if U&-65536 == 51314688 {
		goto y
	}
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(i+aE))) = int32(uint32(U) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(U)>>(uint(aE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V + 25092
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 54148
	aF = i + 32
	cj = m.Env.PyOS_snprintf(m, aF, int32(200), V+72410, i)
	a = m.M
	aG = 1
	W = 0
	ck = m.Env.PyErr_WarnEx(m, W, aF, aG)
	a = m.M
	if ck < W {
		c = W
		b = aG
		goto a
	}
y:
	X = 0
	cl = m.G1
	aH = m.Env.PyTuple_New(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[27]))) = aH
	if aH == X {
		k = X
		goto b
	}
	Y = 0
	aI = m.G1
	aJ = m.Env.PyBytes_FromStringAndSize(m, aI+124857, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[28]))) = aJ
	if aJ == Y {
		k = Y
		goto b
	}
	Z = 0
	aK = m.G1
	aL = m.Env.PyUnicode_FromStringAndSize(m, aK+124857, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29]))) = aL
	if aL == Z {
		c = Z
		b = 1
		goto a
	}
	y = 0
	aM = 1
	cm = m.G1
	aN = m.Env.PyUnicode_DecodeUTF8(m, cm+185728, aM, y)
	a = m.M
	if aN == y {
		k = y
		goto b
	}
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30]))) = aN
	G = 28
	aa = aM
z:
	aO = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aO+185648+G+-24))))
	aP = co & 31
	aQ = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, aO+185728+aa, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aR
	if aR == aQ {
		k = y
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aS == 0 {
		k = y
		goto b
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp+957140+G))) = aS
	aT = G + 4
	if aT != 96 {
		G = aT
		aa = aa + aP
		goto z
	}
	e = 1
	f = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[30])))
	cs = m.Env.PyObject_Hash(m, cr)
	a = m.M
	if cs == -1 {
		c = f
		b = e
		goto a
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[31])))
	cv = m.Env.PyObject_Hash(m, cu)
	a = m.M
	if cv == -1 {
		c = f
		b = e
		goto a
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[32])))
	cy = m.Env.PyObject_Hash(m, cx)
	a = m.M
	if cy == -1 {
		c = f
		b = e
		goto a
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[33])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		c = f
		b = e
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[34])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		c = f
		b = e
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		c = f
		b = e
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		c = f
		b = e
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[37])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		c = f
		b = e
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		c = f
		b = e
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[39])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		c = f
		b = e
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[40])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		c = f
		b = e
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		c = f
		b = e
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[42])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		c = f
		b = e
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		c = f
		b = e
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[44])))
	c8 = m.Env.PyObject_Hash(m, c7)
	a = m.M
	if c8 == -1 {
		c = f
		b = e
		goto a
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[45])))
	db = m.Env.PyObject_Hash(m, da)
	a = m.M
	if db == -1 {
		c = f
		b = e
		goto a
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[46])))
	de = m.Env.PyObject_Hash(m, dd)
	a = m.M
	if de == -1 {
		c = f
		b = e
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[47])))
	dh = m.Env.PyObject_Hash(m, dg)
	a = m.M
	if dh == -1 {
		c = f
		b = e
		goto a
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[48])))
	if dj == 0 {
		goto A
	}
	ab = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	dn = m.Env.PyObject_SetAttr(m, dk, dl, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
A:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	do = m.G1
	dp = m.Env.PyDict_GetItemString(m, ac, do+25092)
	a = m.M
	if dp != 0 {
		goto B
	}
	aU = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[23])))
	dr = m.Env.PyDict_SetItemString(m, ac, aU+25092, dq)
	a = m.M
	if dr < 0 {
		goto f
	}
B:
	h = 1
	aV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[31])))
	dt = m.Env.PyDict_SetItem(m, ds, aW, aW)
	a = m.M
	if 0 <= dt {
		goto C
	}
	c = h
	b = 4
a:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[23])))
	if dT == 0 {
		goto D
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[24])))
	if c^1|base.B2i32(dV == 0) != 0 {
		goto d
	}
	dW = m.G1
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[49])))
	if A == 0 {
		goto g
	}
	dX = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[50])))
	if J < 1 {
		goto n
	}
	bl = J + -1
	dY = *(*int32)(unsafe.Add(a, uint32(A+bl<<3)+4))
	if dY < b {
		goto g
	}
	if J == 1 {
		goto n
	}
	K = 0
	ad = bl
E:
	B = int32(uint32(ad-K)>>1) + K
	ae = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+4))
	if b < ae {
		af = K
		ag = B
		goto F
	}
	if b <= ae {
		ah = B
		goto G
	}
	af = B + 1
	ag = ad
F:
	if af < ag {
		K = af
		ad = ag
		goto E
	}
	bm = B
	bn = ae
H:
	ah = bm + base.B2i32(bn < b)
G:
	if J <= ah {
		goto g
	}
	bo = A + ah<<3
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if d4 != b {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		g = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	g = L
c:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[24])))
	b1 = 0
	t = m.Env.PyFrame_New(m, z, g, ej, b1)
	a = m.M
	if t == b1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	ek = m.Env.PyTraceBack_Here(m, t)
	a = m.M
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if t == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto d
	}
	b6 = t
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
d:
	el = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[23])))
	if S == 0 {
		goto e
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[23]))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[23])))
	if eo != 0 {
		goto K
	}
	b9 = -1
L:
	au = b9
	goto m
v:
	cc = m.G1
	cd = m.G6
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+120601)
	a = m.M
	au = -1
	goto m
b:
	c = k
	b = 1
	goto a
f:
	k = 1
	goto b
C:
	aX = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
	dv = m.Env.PyDict_SetItem(m, du, aY, aY)
	a = m.M
	if !(0 <= dv) {
		c = h
		b = 10
		goto a
	}
	aZ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	dx = m.Env.PyDict_SetItem(m, dw, a0, a0)
	a = m.M
	if !(0 <= dx) {
		c = h
		b = 39
		goto a
	}
	a1 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[24])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34])))
	dz = m.Env.PyDict_SetItem(m, dy, a2, a2)
	a = m.M
	if !(0 <= dz) {
		c = h
		b = 44
		goto a
	}
	a3 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[35])))
	dB = m.Env.PyDict_SetItem(m, dA, a4, a4)
	a = m.M
	if !(0 <= dB) {
		c = h
		b = 49
		goto a
	}
	a5 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
	dD = m.Env.PyDict_SetItem(m, dC, a6, a6)
	a = m.M
	if !(0 <= dD) {
		c = h
		b = 54
		goto a
	}
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[38])))
	dF = m.Env.PyDict_SetItem(m, dE, a8, a8)
	a = m.M
	if !(0 <= dF) {
		c = h
		b = 59
		goto a
	}
	a9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	dH = m.Env.PyDict_SetItem(m, dG, ba, ba)
	a = m.M
	if !(0 <= dH) {
		c = h
		b = 64
		goto a
	}
	bb = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	dJ = m.Env.PyDict_SetItem(m, dI, bc, bc)
	a = m.M
	if !(0 <= dJ) {
		c = h
		b = 69
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[36])))
	u = Fn1353(m, dL)
	a = m.M
	if u == 0 {
		c = h
		b = 74
		goto a
	}
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, u)
	a = m.M
	if 0 <= dO {
		goto M
	}
	H = 74
	I = u
N:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		c = h
		b = H
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		c = h
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = h
	b = H
	goto a
M:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto f
	}
	bg = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[24])))
	dQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	dR = m.Env.PyDict_SetItem(m, dP, dQ, v)
	a = m.M
	if !(0 <= dR) {
		H = 1
		I = v
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(z)+88))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = ai
	if l == ai {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
P:
	j = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if j == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
q:
	bs = m.G1
	aj = m.Env.PyCode_NewEmpty(m, bs+3960, bs+25087, b)
	a = m.M
	if aj != 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if j == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by == 0 {
		b6 = j
		goto J
	}
	goto d
n:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = 0
	bn = d3
	goto H
D:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.G3
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	m.Env.PyErr_SetString(m, d2, d0+25087)
	a = m.M
	goto e
h:
	N = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = l
	if N == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	d7 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[49])))
	if q != 0 {
		goto R
	}
	O = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if O == 0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[49]))) = O
	*(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[50]))) = 274877906945
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	g = d
	goto c
O:
	bz = 0
	bA = m.G1
	bB = m.Env.PyCode_NewEmpty(m, bA+3960, bA+25087, b)
	a = m.M
	if bB == bz {
		goto d
	}
	w = bz
	d = bB
	x = ai
	goto h
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d5 == j {
		w = j
		d = aj
		x = p
		goto h
	}
	d6 = m.Env.PyException_SetTraceback(m, l, j)
	a = m.M
	w = j
	d = aj
	x = p
	goto h
R:
	d8 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[50])))
	if n < 1 {
		goto t
	}
	bK = n + -1
	d9 = *(*int32)(unsafe.Add(a, uint32(q+bK<<3)+4))
	if d9 < b {
		r = n
		goto l
	}
	if n == 1 {
		goto t
	}
	P = 0
	ak = bK
S:
	C = int32(uint32(ak-P)>>1) + P
	al = *(*int32)(unsafe.Add(a, uint32(q+C<<3)+4))
	if b < al {
		am = P
		an = C
		goto T
	}
	if b <= al {
		D = C
		goto U
	}
	am = C + 1
	an = ak
T:
	if am < an {
		P = am
		ak = an
		goto S
	}
	bL = C
	bM = al
V:
	D = bL + base.B2i32(bM < b)
U:
	if n <= D {
		r = D
		goto l
	}
	ao = q + D<<3
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if eb != b {
		r = D
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
W:
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		g = d
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP
	if bP != 0 {
		g = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = d
	goto c
l:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[51])))
	if n != ed {
		o = n
		Q = q
		goto X
	}
	bQ = n + 64
	aq = m.Env.PyMem_Realloc(m, q, bQ<<3)
	a = m.M
	if aq == 0 {
		g = d
		goto c
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49]))) = aq
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
	o = ee
	Q = aq
X:
	if o <= r {
		bY = o
		goto Y
	}
	as = (o - r) & 3
	if as == 0 {
		at = o
		goto Z
	}
	R = o<<3 + Q + -8
	bR = as
aa:
	ep = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = ep
	bS = bR + -1
	if bS != 0 {
		R = R + -8
		bR = bS
		goto aa
	}
	at = o - as
Z:
	if 4294967292 < uint32(r-o) {
		goto ab
	}
	s = at<<3 + Q + -32
	bT = at
ac:
	bU = s + 24
	eq = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(s+32))) = eq
	bV = s + 16
	er = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = s + 8
	es = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = es
	*(*int64)(unsafe.Add(a, uint32(bU))) = er
	et = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = et
	bX = bT + -4
	if r < bX {
		s = s + -32
		bT = bX
		goto ac
	}
ab:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[50])))
	bY = eg
Y:
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[50]))) = bY + 1
	bZ = Q + r<<3
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	g = d
	goto c
t:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = 0
	bM = ea
	goto V
K:
	b9 = 0
	goto L
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, b, f, a8, a9, ba, bb, bc, bd, k, X, g, be, Y, Z, w int32
	var s, D, E, bf, n, c, x, F, bg, bh, G, aa, y, ab, ac, o int32
	var ad, ae, bi, bj, h, af, ag, bk, bl, bm, bn, ah, ai, aj, ak, al int32
	var am, an, ao, ap, p, aq, ar, bo, bp, i, as, at, bq, br, bs, bt int32
	var au, av, aw, ax, H, ay, bu, az, z, aA, aB, l, j, aC, aD, aE int32
	var aF, bv, aG, aH, bw, d, bx, e, by, bz, bA, bB, aI, bC, aJ, I int32
	var aK, J, K, aL, aM, L, aN, bD, t, aO, N, O, aP, bE, aQ, P int32
	var q, bF, bG, bH, A, Q, aR, R, aS, bI, aT, S, aU, bJ, aV, u int32
	var T, bK, U, B, aW, aX, C, aY, aZ, a0, bL, bM, r, v, a1, a2 int32
	var bN, bO, a3, a4, a5, a6, V, W int32
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		W = 0
	}
n:
	m.G0 = b + 32
	return W
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4133(m, l0)
	a = m.M
	W = V
	goto n
a:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == 0 {
		goto F
	}
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if aH != 0 {
		goto G
	}
	d = 0
H:
	bx = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d == e {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bA&64 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if -1 < aI {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bC&64 == 0 {
		goto o
	}
	aJ = 1
	if d == e {
		t = aJ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= aK {
		goto K
	}
	aO = 0
L:
	U = aO
p:
	if U == 0 {
		goto b
	}
I:
	Fn4107(m, aG, b+16, b+28, b+24)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 48525
	bL = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = m.Env.PyObject_CallFunction(m, bM, a0+27538, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto M
	}
	if v == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 == 0 {
		a5 = v
		goto q
	}
b:
	a6 = m.G1
	Fn4106(m, a6+35791, 189, a6+3479)
	a = m.M
F:
	V = 0
	goto h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	x = n
	F = n << 2
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= x {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(bh+F)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if y == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	h = m.Env.PyObject_VectorcallMethod(m, bj, b+16, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	bk = m.G18
	if h == bk {
		goto u
	}
	bl = m.G17
	if h == bl {
		goto u
	}
	bm = m.G5
	if h != bm {
		goto R
	}
u:
	bn = m.G18
	an = base.B2i32(h == bn)
S:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
T:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+16, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if i == 0 {
		goto t
	}
	bq = m.G18
	if i == bq {
		goto y
	}
	br = m.G17
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto U
	}
y:
	bt = m.G18
	av = base.B2i32(i == bt)
V:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if av != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		az = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = bu
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = az
	goto n
E:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if l2 == E {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = bf
	c = D
	goto e
D:
	a9 = m.G5
	if l2 == a9 {
		goto Y
	}
	if l2 == 0 {
		goto a
	}
	ba = m.G1
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+36494)
	a = m.M
	goto a
Y:
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
Z:
	g = m.Env.PyDict_Keys(m, k)
	a = m.M
	if g == 0 {
		l = k
		j = 0
		goto c
	}
	be = m.Env.PyList_Sort(m, g)
	a = m.M
	if be < 0 {
		l = k
		j = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	w = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		n = w
		c = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = w
	c = g
	goto e
X:
	if D == 0 {
		goto a
	}
	l = D
	j = E
	goto c
t:
	l = c
	j = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		V = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	V = am
	goto h
R:
	ah = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ah {
		an = ah
		goto S
	}
	l = c
	j = h
	goto c
w:
	x = x + 1
	F = F + 4
	goto N
U:
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= au {
		av = au
		goto V
	}
	l = c
	j = i
	goto c
G:
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bw
	goto H
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bK
	goto p
o:
	if aI&67108864 == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto aa
	}
	T = 0
C:
	U = T
	goto p
d:
	aO = t
	goto L
J:
	L = d
ab:
	if L == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aN != e {
		L = aN
		goto ab
	}
	t = aJ
	goto d
K:
	J = I + 16
	K = aK + -1
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	aM = base.B2i32(aL == e)
	if aL == e {
		t = aM
		goto d
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto ad
	}
	t = aM
	goto d
ac:
	bD = m.G24
	t = base.B2i32(e == bD)
	goto d
aa:
	O = e + 16
	aP = N
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bE {
		goto af
	}
	aQ = aP + -1
	if aQ != 0 {
		O = O + 4
		aP = aQ
		goto ae
	}
	P = 0
ag:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bH&64 == 0 {
		goto f
	}
	A = 1
	if d == q {
		u = A
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aR < 1 {
		goto f
	}
	R = Q + 16
	aS = aR
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if bI == q {
		u = A
		goto g
	}
	aT = aS + -1
	if aT == 0 {
		goto f
	}
	R = R + 4
	aS = aT
	goto ai
af:
	T = 1
	goto C
g:
	T = u
	goto C
aj:
	u = 0
	goto g
f:
	aV = P + 1
	if aV != N {
		P = aV
		goto ag
	}
	goto aj
ah:
	S = d
ak:
	if S == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aU != q {
		S = aU
		goto ak
	}
	u = A
	goto g
al:
	bJ = m.G24
	if q == bJ {
		u = A
		goto g
	}
	goto f
q:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
M:
	m.Env.PyException_SetCause(m, r, v)
	a = m.M
	bN = m.G6
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetObject(m, bO, r)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto b
	}
	a5 = r
	goto q
}
func Fn4378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cf, b, az, G, aA, ac, aB, ad, aC, ae, aD, cg, ch, af, aE int32
	var ag, aF, ah, aG, H, ci, cj, ck, cl, cm, aH, aI, ai, aj, cn, ak int32
	var al, p, q, co, cp, cq, cr, aJ, c, k, f, g, cs, ct, cu, cv int32
	var aK, aL, aM, cw, cx, cy, cz, cA, I, cB, am, l, cC, aN, an, aO int32
	var ao, aP, cD, r, s, t, cE, cF, aQ, aR, aS, j, cG, aT, cH, cI int32
	var aU, cJ, cK, cL, cM, aV, aW, y, aX, aY, ap, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cN, cO, aq, a7, a8, d, cP, cQ, a9, J, ba, cR, cS int32
	var cT, cU, K, bb, bc, bd, be, bf, bg, bh, ar, cV, cW, cX, bi, e int32
	var bj, cY, bk, cZ, bl, c0, c1, n, c2, L, c3, c4, c5, bm, h, bn int32
	var bo, c6, c7, bp, bq, i, br, c8, c9, bs, z, da, db, bt, bu, bv int32
	var bw, bx, u, by, bz, bA, bB, A, bC, dc, dd, B, bD, bE, bF, bG int32
	var bH, v, bI, bJ, N, O, bK, bL, bM, bN, bO, as, at, au, av, P int32
	var w, bP, bQ, de, df, dg, dh, di, dj, x, bR, C, D, Q, bS, bT int32
	var aw, bU, R, bV, bW, S, bX, bY, bZ, ax, T, U, b0, b1, o, V int32
	var b2, b3, W, b4, b5, X, b6, b7, E, Y, dk, dl, dm, Z, b8, b9 int32
	var aa, ca, cb, ab, cc, cd, ce, F int32
	var dn, do int64
	_, _ = ck, dm
	ay = 0
	cf = m.G0
	b = cf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	if l3 == ay {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto u
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 59919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27538
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+124398, b)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ce = m.G1
	Fn4106(m, ce+59901, 1623, ce+3479)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 59919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 27538
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+124398, b+32)
	a = m.M
	goto c
U:
	E = q + 2
	goto a
V:
	E = q + 3
	goto a
W:
	E = l2 + aj
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cs = m.G18
	if f == cs {
		goto x
	}
	ct = m.G17
	if f == ct {
		goto x
	}
	cu = m.G5
	if f != cu {
		goto X
	}
x:
	cv = m.G18
	aM = base.B2i32(f == cv)
Y:
	if aM != 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if -1 < cx {
		goto y
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[58])))
	cA = m.Env.PyObject_HasAttrWithError(m, c, cz)
	a = m.M
	switch cA + 1 {
	case 0:
		C = 0
		D = 1625
		goto g
	case 1:
		goto Z
	default:
	}
y:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(I)+92))
	am = cB
aa:
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	if l == 0 {
		goto ab
	}
	cC = m.G5
	if l != cC {
		goto ac
	}
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aN != 0 {
		am = aN
		goto aa
	}
	an = 0
	r = an
	s = an
	t = an
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G13
	if cE != cF {
		goto ae
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		j = f
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
	j = f
z:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if aT == 0 {
		goto af
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+12755)
	a = m.M
	if cI != 0 {
		goto l
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		y = aU
		goto A
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto l
	}
	cK = m.G1
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+51292)
	a = m.M
l:
	bh = j
ag:
	Fn4091(m, bh)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn4105(m, I, cW)
	a = m.M
	if cX != 0 {
		goto ah
	}
	bR = 1627
ai:
	Fn4108(m, I, s, r, t)
	a = m.M
	C = ar
	D = bR
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	aw = C
	bU = D
aj:
	R = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if R == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bZ = m.G1
	Fn4106(m, bZ+59901, bU, bZ+3479)
	a = m.M
	ax = 0
	if aw == ax {
		o = ax
		goto p
	}
	T = aw
	U = ax
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		o = U
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		o = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		F = o
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		F = o
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = o
	goto e
B:
	aH = 3
	aI = l2 & aH
	if aI == aH {
		al = l2
		goto al
	}
	ai = b + 64 + l2<<2
	aj = 0
am:
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cn == 0 {
		goto W
	}
	ak = aj + 1
	if aI^ak != 3 {
		ai = ai + 4
		aj = ak
		goto am
	}
	al = l2 + ak
al:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 64 + al<<2
	q = al
an:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if co == 0 {
		E = q
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cp != 0 {
		goto ao
	}
	E = q + 1
	goto a
R:
	cl = m.G1
	cm = Fn4198(m, l3, aA, b+112, b+64, l2, G, cl+59919)
	a = m.M
	if cm < 0 {
		goto c
	}
	goto B
u:
	if l2 != 3 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto f
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cg = m.G1
	ch = Fn4198(m, l3, aA, b+112, b+64, l2, G, cg+59919)
	a = m.M
	if ch < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto B
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto v
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto w
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cq == 0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cr == 0 {
		goto V
	}
	aJ = q + 4
	if aJ != 3 {
		p = p + 16
		q = aJ
		goto an
	}
	goto f
X:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aK <= aL {
		aM = aL
		goto Y
	}
	C = aK
	D = 1624
	goto g
b:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = m.G14
	if cP != cQ {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a9 <= J {
		goto C
	}
	if J <= a9>>1 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J + 1
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cR+J<<2))) = d
h:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		bg = bd
		goto ax
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	bg = bf
ax:
	T = d
	U = bg
	goto ak
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	a6 = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[59])))
	aq = m.Env.PyObject_VectorcallMethod(m, cO, b+112, int32(-2147483646), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if aq != 0 {
		goto az
	}
	aw = a6
	bU = 1632
	goto aj
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
aB:
	cD = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	r = l
	s = ao
	t = cD
	goto ad
ae:
	aR = 0
	aS = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if aS == aR {
		bh = aR
		goto ag
	}
	j = aS
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	if s == ap {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if t == 0 {
		d = y
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		d = y
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		d = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = y
	goto b
af:
	aV = 0
	aW = m.Env.PyObject_Call(m, c, j, aV)
	a = m.M
	if aW == aV {
		goto l
	}
	y = aW
	goto A
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = aq
	goto b
av:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	K = m.Env.PyObject_VectorcallMethod(m, cU, b+112, int32(-2147483646), int32(0))
	a = m.M
	if K != 0 {
		goto aC
	}
	C = d
	D = 1633
	goto g
C:
	cS = m.Env.PyList_Append(m, k, d)
	a = m.M
	if 0 <= cS {
		goto h
	}
	C = d
	D = 1633
	goto g
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
ah:
	bi = m.G1
	Fn4106(m, bi+59901, 1627, bi+3479)
	a = m.M
	Fn4107(m, I, b+136, b+140, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj + 1
aD:
	cY = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bl == 0 {
		goto aE
	}
	c0 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	n = c0
aF:
	if n == 0 {
		bH = 1630
		goto F
	}
	c2 = m.G1
	L = m.Env.PyObject_Str(m, n)
	a = m.M
	if L == 0 {
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[62])))
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c5 = m.G27
	if c4 == c5 {
		h = L
		goto aG
	}
	bm = Fn4241(m, L, c3)
	a = m.M
	if bm == 0 {
		goto G
	}
	h = bm
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = m.G27
	if c6 != c7 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		i = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	i = e
I:
	br = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	z = 1629
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	db = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = 25
	bv = 31
	bw = 2
	bx = 7
	u = Fn4245(m, b+112, 4, da+db+21, bt<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(bt)>>(uint(bw)%32))&bx|(bs<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(bs)>>(uint(bw)%32))&bx))
	a = m.M
	if u == 0 {
		bK = i
		bL = h
		bM = z
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	A = Fn4379(m, e)
	a = m.M
	if A != 0 {
		goto aI
	}
	bC = 0
	as = bC
	at = bC
	au = u
	av = 1630
M:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	Fn4091(m, as)
	a = m.M
	Fn4091(m, at)
	a = m.M
	Fn4091(m, au)
	a = m.M
	Fn4251(m, P, b+96, b+92, b+88)
	a = m.M
	Fn4107(m, P, b+108, b+104, b+100)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4108(m, P, de, df, dg)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4145(m, P, dh, di, dj)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	bR = av
	goto ai
aE:
	c1 = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	n = c1
	goto aF
O:
	as = bN
	at = bO
	au = 0
	av = 1630
	goto M
G:
	bN = n
	bO = 0
	goto O
J:
	as = bK
	at = bL
	au = 0
	av = bM
	goto M
i:
	bK = N
	bL = 0
	bM = O
	goto J
aJ:
	v = 0
	Fn4154(m, B, v, v, v)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		N = v
		O = z
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		N = v
		O = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = v
	O = z
	goto i
F:
	N = 0
	O = bH
	goto i
aH:
	bq = m.Env.PyObject_Str(m, e)
	a = m.M
	if bq != 0 {
		i = bq
		goto I
	}
	bN = 0
	bO = h
	goto O
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	B = Fn4115(m, dd, b+80, -2147483646)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if B != 0 {
		goto aJ
	}
	bH = z
	goto F
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, co, b, cp, ac, ad, aC, cq, cr, o, I, cs, ct, cu, J, aD int32
	var c, ae, aE, cv, af, cw, B, aF, K, cx, cy, cz, aG, aH, aI, cA int32
	var cB, cC, aJ, ag, aK, aL, l, aM, aN, cD, cE, aO, r, aP, aQ, i int32
	var cF, cG, L, ah, aR, aS, aT, aU, C, s, aV, aW, cH, cI, e, aX int32
	var aY, aZ, a0, N, a1, a2, a3, a4, cJ, cK, a5, cL, ai, a6, a7, aj int32
	var cM, cN, cO, cP, a8, a9, ba, cQ, cR, cS, ak, bb, bc, al, D, bd int32
	var be, g, bf, bg, am, cT, bh, an, ao, cU, cV, bi, bj, d, O, cW int32
	var ap, p, cX, bk, aq, bl, bm, bn, cY, bo, bp, cZ, c0, c1, bq, ar int32
	var br, c2, t, u, v, c3, bs, c4, bt, c5, c6, h, w, bu, bv, bw int32
	var bx, c7, c8, c9, da, f, db, by, bz, bA, dc, dd, bB, P, bC, de int32
	var bD, df, dg, dh, bE, Q, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, R, S, as, di, dj, dk, dl, bU, at, dm, bV int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, T, q, dy, dz, au int32
	var bW, bX, dA, dB, n, dC, dD, av, aw, bY, bZ, b0, b1, b2, E, ax int32
	var b3, F, b4, b5, G, dE, b6, b7, U, V, W, X, j, k, b8, ay int32
	var az, x, aA, Y, b9, ca, cb, cc, Z, cd, ce, aa, cf, cg, ch, y int32
	var z, A, ci, cj, ck, cl, ab, cm, cn, H int32
	var dF int64
	_, _, _, _, _ = cu, cz, cP, cS, c1
	aB = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	cp = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aB {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 11547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 124857
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124398, b+48)
	a = m.M
b:
	aL = m.G1
	Fn4106(m, aL+11529, 1768, aL+3479)
	a = m.M
	H = 0
c:
	m.G0 = b + 128
	return H
e:
	if A == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		H = y
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		H = y
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		H = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = y
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ch = m.G1
	Fn4106(m, ch+11529, aA, ch+3479)
	a = m.M
	y = 0
	z = ay
	A = az
	goto e
a:
	b8 = 0
	ay = b8
	az = b8
	x = j
	aA = k
	goto h
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
V:
	aN = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aO = 0
	r = m.Env.PyObject_VectorcallMethod(m, cE, b+104, int32(-2147483646), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	i = 1769
	if r == 0 {
		j = aO
		k = i
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cG = m.G12
	if cF == cG {
		goto W
	}
	C = l
	s = 0
	aV = b + 108
	aW = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	e = Fn4115(m, C, aV, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if s == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if e == a3 {
		j = N
		k = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G13
	if a4 == cJ {
		goto Y
	}
	cK = m.G14
	if a4 != cK {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 != 1 {
		aj = a5
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a6 <= 1073741823 {
		bc = a6
		al = ai
		goto C
	}
	D = ai
D:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		d = D
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		d = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = D
n:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ap = cW
aa:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ab
	}
	cX = m.G5
	if p != cX {
		goto ac
	}
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bk != 0 {
		ap = bk
		goto aa
	}
	aq = 0
	t = aq
	u = aq
	v = aq
ad:
	c3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[69])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bt == 0 {
		goto ae
	}
	c5 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	h = c5
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	w = 0
	if h == w {
		R = w
		S = w
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	if bw == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if bx == 0 {
		goto E
	}
	c7 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	f = c7
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = 0
	S = db
o:
	Fn4091(m, S)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	Fn4091(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4091(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	dj = m.G36
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = Fn4105(m, O, dk)
	a = m.M
	if dl != 0 {
		goto ah
	}
	V = w
	W = 0
	X = 1771
p:
	Fn4108(m, O, u, t, v)
	a = m.M
	ay = V
	az = d
	x = W
	aA = X
	goto h
ai:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto G
	}
	cA = m.G22
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aI, cB)
	a = m.M
	if cC != 0 {
		goto aj
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = aJ
ak:
	j = aK
	k = 1769
	goto a
al:
	if o == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	aE = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[55])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[70])))
	cw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, af, cw)
	a = m.M
	if B == ae {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	l = B
	goto x
v:
	if l2 != 1 {
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	c = J
	goto q
w:
	cq = m.G1
	cr = Fn4198(m, l3, l1+l2<<2, b+104, b+100, l2, ac, cq+11547)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cr < 0 {
		goto al
	}
	if l2 != 0 {
		c = o
		goto q
	}
	if o != 0 {
		c = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 11547
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 124857
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+124398, b+80)
	a = m.M
	goto b
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
G:
	ag = Fn4119(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	if ag != 0 {
		l = ag
		goto x
	}
	aK = 0
	goto ak
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
W:
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	C = L
	s = ah
	aV = b + 104
	aW = 3
	goto X
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
as:
	c2 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	t = p
	u = ar
	v = c2
	goto ad
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	cY = Fn4247(m)
	a = m.M
	if cY != 0 {
		j = bn
		k = i
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 27538
	cZ = m.G9
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, bp+52812, b+32)
	a = m.M
	j = bo
	k = i
	goto a
Z:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if g == 0 {
		j = N
		k = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	an = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an == am {
		goto at
	}
	ao = 0
	cU = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cV = Fn4252(m, cU, 1)
	a = m.M
	if cV < ao {
		ay = ao
		az = ao
		x = am
		aA = i
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = an
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	D = al
	goto D
au:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= bb {
		D = ak
		goto D
	}
	bc = bb
	al = ak
	goto C
B:
	if aj < 2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cM = m.G1
	cN = m.G9
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+124482, b)
	a = m.M
	j = N
	k = i
	goto a
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 1 {
		goto au
	}
	aj = a7
	goto B
av:
	a8 = 0
	if aj < a8 {
		j = a8
		k = i
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 27538
	cQ = m.G9
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ba+52812, b+16)
	a = m.M
	j = a9
	k = i
	goto a
ae:
	c6 = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	h = c6
	goto af
E:
	if bv == 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if c8 != 0 {
		c9 = Fn4243(m, h, d)
		a = m.M
		f = c9
		goto F
	}
aw:
	da = Fn4244(m, h, d)
	a = m.M
	f = da
	goto F
ag:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = m.G14
	if dc != dd {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB <= P {
		goto M
	}
	if P <= bB>>1 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(de+P<<2))) = f
d:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if u == bJ {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		y = bR
		z = bQ
		A = d
		goto e
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	y = bT
	z = bQ
	A = d
	goto e
ax:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483646), bE)
	a = m.M
	if Q == bE {
		R = f
		S = bA
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
M:
	bD = 0
	df = m.Env.PyList_Append(m, c, f)
	a = m.M
	if df < bD {
		R = f
		S = bD
		goto o
	}
	goto d
ah:
	bU = m.G1
	Fn4106(m, bU+11529, 1771, bU+3479)
	a = m.M
	Fn4107(m, O, b+120, b+124, b+116)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G27
	if at != dm {
		goto az
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		q = d
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	q = d
O:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[71])))
	au = m.Env.PyUnicode_Concat(m, dz, q)
	a = m.M
	if au != 0 {
		goto aA
	}
	V = w
	W = q
	X = 1773
	goto p
az:
	dn = m.G26
	if at != dn {
		goto aB
	}
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = dq
P:
	if T != 0 {
		q = T
		goto O
	}
	V = w
	W = 0
	X = 1773
	goto p
aB:
	dr = m.G10
	if at == dr {
		ds = m.G10
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = du
		goto P
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[62])))
	dx = m.Env.PyObject_Format(m, d, dw)
	a = m.M
	T = dx
	goto P
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[72])))
	n = Fn4103(m, dB)
	a = m.M
	if n == 0 {
		goto aC
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = m.G12
	if dC == dD {
		goto aD
	}
	b2 = -2147483647
	E = n
	ax = 0
	b3 = b + 108
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	F = Fn4115(m, E, b3, b2)
	a = m.M
	Fn4091(m, ax)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F != 0 {
		goto aF
	}
aC:
	U = 0
u:
	V = au
	W = U
	X = 1774
	goto p
aF:
	G = 0
	dE = m.G5
	Fn4154(m, F, G, G, dE)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		U = G
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		U = G
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	U = G
	goto u
aD:
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
aG:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b2 = 2
	E = av
	ax = aw
	b3 = b + 104
	goto aE
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, dD, b, dE, aK, aL, bo, dF, dG, v, ag, dH, dI, dJ, ah, bp int32
	var K, aM, l, ai, dK, dL, dM, bq, br, bs, dN, bt, dO, bu, dP, dQ int32
	var c, dR, bv, dS, dT, dU, dV, A, bw, dW, dX, bx, dY, by, bz, bA int32
	var bB, w, bC, bD, dZ, d0, aN, aO, bE, bF, d1, aj, ak, aP, aQ, L int32
	var bG, bH, N, bI, bJ, n, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS int32
	var bT, aR, O, aS, P, bU, aT, bV, aU, bW, aV, h, i, d, d2, o int32
	var bX, bY, d3, bZ, d4, b0, d5, d6, j, b1, d7, b2, d8, b3, d9, ea int32
	var f, b4, b5, b6, eb, ec, b7, b8, b9, ca, aW, ed, cb, ee, al, aX int32
	var am, cc, an, Q, x, k, p, ef, eg, cd, eh, aY, ce, aZ, cf, a0 int32
	var cg, a1, ch, ci, ei, ej, ek, cj, ck, cl, e, cm, cn, co, cp, el int32
	var em, en, eo, ep, eq, er, es, cq, cr, C, cs, ct, cu, cv, cw, cx int32
	var et, a2, eu, R, cy, cz, ev, ew, ex, cA, g, ey, cB, ao, ez, eA int32
	var eB, cC, q, cD, eC, eD, eE, cE, D, cF, cG, eF, eG, a3, a4, cH int32
	var cI, cJ, cK, cL, E, y, cM, cN, eH, z, cO, S, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ap, cX, cY, cZ, c0, c1, a5, c2, c3, eI, c4, c5 int32
	var c6, c7, c8, F, G, c9, a6, a7, a8, a9, da, db, dc, ba, bb, bc int32
	var bd, be, bf, bg, aq, bh, bi, bj, bk, bl, bm, bn, ar, as, at, au int32
	var av, aw, ax, ay, dd, de, T, U, V, W, X, Y, Z, aa, az, aA int32
	var aB, aC, aD, aE, aF, aG, df, dg, dh, di, dj, ab, r, ac, ad, s int32
	var t, ae, u, aH, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, H int32
	var I, J, dv, dw, dx, dy, dz, dA, aI, dB, dC, af int32
	var eJ int64
	_, _, _ = dJ, dM, dU
	aJ = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	dE = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	if l3 == aJ {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto a
	}
	if aK == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai + 124857
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ai+124398, b+16)
	a = m.M
a:
	dh = m.G1
	Fn5002(m, dh+60253, 511, dh+1555)
	a = m.M
	af = 0
d:
	m.G0 = b + 112
	return af
g:
	if l == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if H == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dA
	if dA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		af = I
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		af = I
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		af = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	af = I
	goto d
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	du = m.G1
	Fn5002(m, du+60253, ae, du+1555)
	a = m.M
	H = ac
	I = 0
	J = ad
	goto g
y:
	ab = 0
	r = ab
	ac = ab
	ad = ab
	s = ab
	t = di
	ae = dj
	u = ab
	goto b
ad:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[74])))
	dO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bu == bs {
		goto ae
	}
	dP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, K, bt)
	a = m.M
	c = dP
af:
	if c != 0 {
		goto ag
	}
	di = 0
	dj = 513
	goto y
ah:
	if v == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
p:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	l = m.Env.PySet_New(m, aM)
	a = m.M
	if l != 0 {
		goto ad
	}
	di = aM
	dj = 512
	goto y
w:
	if l2 != 1 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	K = ah
	goto p
x:
	dF = m.G1
	dG = Fn5104(m, l3, l1+l2<<2, b+88, b+72, l2, aK, dF+60564)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dG < 0 {
		goto ah
	}
	if l2 != 0 {
		K = v
		goto p
	}
	if v != 0 {
		K = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 124857
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+124398, b+48)
	a = m.M
	goto a
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	goto x
ae:
	dQ = m.Env.PyObject_GetAttr(m, K, bt)
	a = m.M
	c = dQ
	goto af
ag:
	dR = m.G5
	if c != dR {
		goto ak
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 22916
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bv+124562, b)
	a = m.M
	dV = m.G5
	A = 0
	az = A
	aA = A
	aB = dV
	aC = A
	aD = A
	aE = A
	aF = 513
	aG = A
al:
	df = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < df {
		r = az
		ac = aA
		ad = aC
		s = aD
		t = aE
		ae = aF
		u = aG
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg
	if dg != 0 {
		r = az
		ac = aA
		ad = aC
		s = aD
		t = aE
		ae = aF
		u = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	r = az
	ac = aA
	ad = aC
	s = aD
	t = aE
	ae = aF
	u = aG
	goto b
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G16
	dX = m.G1
	if bw == dW {
		goto am
	}
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[75])))
	dY = m.G35
	if bw != dY {
		goto an
	}
am:
	by = m.Env.PyDict_Size(m, c)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto ao
	}
	aP = by
	aQ = 1
	L = c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L != 0 {
		bI = aP
		bJ = aQ
		n = L
		goto A
	}
	bG = 0
	bH = 513
ap:
	N = 0
	T = N
	U = bG
	V = c
	W = N
	X = N
	Y = N
	Z = bH
	aa = N
q:
	if V == 0 {
		r = T
		ac = U
		ad = W
		s = X
		t = Y
		ae = Z
		u = aa
		goto b
	}
	az = T
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	aF = Z
	aG = aa
	goto al
A:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		bN = bK
		bO = bK
		bP = aJ
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	B = 0
	if bM != 0 {
		bN = B
		bO = B
		bP = B
		goto B
	}
	bQ = 0
	bR = B
	bS = B
	bT = B
aq:
	O = bQ
	P = bR
	aT = c
	aU = bS
	aV = bT
	aR = O
	aS = P
	bU = aT
	bV = aU
	bW = aV
C:
	switch aR {
	case 0:
		goto ar
	default:
	}
	h = aS
	i = bV
D:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	d2 = Fn5135(m, n, bI, b+108, d, b+104, bJ)
	a = m.M
	switch d2 + 1 {
	case 0:
		ar = d
		as = h
		at = d
		au = i
		av = d
		aw = d
		ax = 513
		ay = d
		goto as
	case 1:
		goto at
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	d3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[76])))
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if b0 == 0 {
		goto au
	}
	d5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, o, bZ)
	a = m.M
	j = d5
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	b1 = 514
	if j == 0 {
		bg = i
		goto s
	}
	d7 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[77])))
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if b3 == 0 {
		goto aw
	}
	d9 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, j, b2)
	a = m.M
	f = d9
ax:
	if f == 0 {
		bg = i
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G14
	if b6 == eb {
		goto ay
	}
	ec = m.G13
	if b6 != ec {
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		an = b7
		Q = b7
		goto t
	}
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	ca = 0
	al = ca
	aX = b9
	am = ca
aA:
	if 1073741823 < aX {
		an = al
		Q = am
		goto t
	}
	cc = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		an = al
		Q = am
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = al
	Q = am
t:
	x = an
	k = i
aB:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		goto aC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eg = m.G14
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ef != eg {
		goto aD
	}
	if cd <= x {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eh+x<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ce < 1073741824 {
		a0 = aY
		cg = ce
		goto F
	}
	a1 = aY
G:
	cl = x + 1
	e = a1
aE:
	if k == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	co = m.Env.PySet_Contains(m, l, e)
	a = m.M
	if -1 < co {
		cw = co
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = m.G55
	if cp == el {
		goto I
	}
	em = m.G55
	en = m.Env.PyType_IsSubtype(m, cp, em)
	a = m.M
	if en != 0 {
		goto I
	}
	F = d
	G = 515
c:
	c9 = 0
	a6 = c9
	a7 = c9
	a8 = F
	a9 = G
J:
	ba = a6
	bb = a7
	bc = a8
	bd = a9
	be = 0
K:
	bh = ba
	bi = 0
	bj = e
	bk = bb
	bl = bc
	bm = bd
	bn = be
L:
	ar = bh
	as = o
	at = bi
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
as:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		T = ar
		U = as
		V = at
		W = au
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		T = ar
		U = as
		V = at
		W = au
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	T = ar
	U = as
	V = at
	W = au
	X = av
	Y = aw
	Z = ax
	aa = ay
	goto q
M:
	bI = 0
	bJ = bB
	n = w
	goto A
an:
	if bx == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bB = 0
	w = m.Env.PyObject_VectorcallMethod(m, bx, b+88, int32(-2147483647), bB)
	a = m.M
	if w != 0 {
		goto aG
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bG = bC
	bH = 513
	goto ap
ao:
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + bA
	aP = by
	aQ = bA
	L = c
	goto z
f:
	aP = aj
	aQ = 0
	L = ak
	goto z
aF:
	d1 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aj = 0
	ak = d1
	goto f
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dZ = m.G13
	if bD == dZ {
		goto M
	}
	d0 = m.G14
	if bD == d0 {
		goto M
	}
	aN = m.Env.PyObject_GetIter(m, w)
	a = m.M
	aO = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		aj = aO
		ak = aN
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		aj = aO
		ak = aN
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aj = aO
	ak = aN
	goto f
B:
	bQ = 1
	bR = bN
	bS = bO
	bT = bP
	goto aq
s:
	aq = 0
	bh = aq
	bi = aq
	bj = bg
	bk = aq
	bl = d
	bm = b1
	bn = aq
	goto L
N:
	bf = 0
	bh = bf
	bi = f
	bj = i
	bk = bf
	bl = d
	bm = b1
	bn = bf
	goto L
O:
	dc = 0
	ba = dc
	bb = da
	bc = db
	bd = 515
	be = dc
	goto K
P:
	da = 0
	db = d
	goto O
Q:
	F = d
	G = 516
	goto c
R:
	a6 = 0
	a7 = g
	a8 = d
	a9 = cB
	goto J
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		H = h
		I = c6
		J = i
		goto g
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	H = h
	I = c8
	J = i
	goto g
aH:
	F = d
	G = 520
	goto c
ar:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	O = 1
	P = bW
	aR = O
	aS = P
	goto C
au:
	d6 = m.Env.PyObject_GetAttr(m, o, bZ)
	a = m.M
	j = d6
	goto av
aw:
	ea = m.Env.PyObject_GetAttr(m, j, b2)
	a = m.M
	f = ea
	goto ax
az:
	aW = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	if aW == 0 {
		goto N
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if cb == 0 {
		goto N
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	al = -1
	aX = ee
	am = cb
	goto aA
e:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		h = o
		i = k
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		h = o
		i = k
		goto D
	}
	O = 0
	P = o
	aT = p
	aU = k
	aV = o
	aR = O
	aS = P
	bU = aT
	bV = aU
	bW = aV
	goto C
aC:
	ch = m.T0[Q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ch != 0 {
		cl = x
		e = ch
		goto aE
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto e
	}
	ei = m.G25
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn5026(m, ci, ej)
	a = m.M
	if ek == 0 {
		bg = k
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg + 1
	a1 = a0
	goto G
aD:
	if cd <= x {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p+x<<2+16)))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cf {
		a1 = aZ
		goto G
	}
	a0 = aZ
	cg = cf
	goto F
H:
	if cw != 1 {
		goto aI
	}
	cx = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[79])))
	eu = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, et, a2, eu)
	a = m.M
	if R == 0 {
		goto aJ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		g = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cy + 1
	g = R
T:
	ey = m.G1
	cB = 517
	ao = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ao == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[80])))
	eA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eB = m.G27
	if eA == eB {
		q = ao
		goto aK
	}
	cC = Fn5143(m, ao, ez)
	a = m.M
	if cC == 0 {
		goto R
	}
	q = cC
aK:
	cD = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	eE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = Fn5129(m, b+88, 3, eE+81, cE<<25>>31+int32(uint32(cE)>>2)&7)
	a = m.M
	if D == 0 {
		a6 = q
		a7 = g
		a8 = d
		a9 = cB
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	eF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eG = m.G12
	if eF == eG {
		goto aL
	}
	cL = -2147483647
	E = g
	y = 0
	cM = b + 80
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
	if z == 0 {
		cY = E
		cZ = y
		c0 = D
		goto aN
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cO + 1
aO:
	S = m.Env.PyObject_Vectorcall(m, E, cM, cL, z)
	a = m.M
	if y == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto V
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	ap = 0
	if S != 0 {
		goto aP
	}
	cX = 0
	cY = cX
	cZ = ap
	c0 = cX
aN:
	ba = 0
	bb = cY
	bc = cZ
	bd = 516
	be = c0
	goto K
I:
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_ExceptionMatches(m, ep)
	a = m.M
	if eq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	es = m.G48
	if er != es {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		C = e
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	C = e
Y:
	cs = m.Env.PySet_Contains(m, l, C)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	cv = 0
	if cv <= cs {
		cw = cs
		goto H
	}
	da = cv
	db = 0
	goto O
aQ:
	cr = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if cr == 0 {
		goto P
	}
	C = cr
	goto Y
aI:
	eI = m.Env.PySet_Add(m, l, e)
	a = m.M
	if eI != -1 {
		x = cl
		k = e
		goto aB
	}
	goto aH
aJ:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aR
	}
	ev = m.G22
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cz, ew)
	a = m.M
	if ex == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	cA = Fn5005(m, a2)
	a = m.M
	if cA == 0 {
		goto Q
	}
	g = cA
	goto T
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cH + 1
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cI + 1
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cL = 2
	E = a3
	y = a4
	cM = b + 76
	goto aM
aP:
	c1 = 0
	Fn5037(m, S, c1, c1)
	a = m.M
	a5 = 516
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		F = ap
		G = a5
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		F = ap
		G = a5
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = ap
	G = a5
	goto c
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, am, b8, I, an, V, ao, W, ap, b9, ca, X, aq, Y, ar int32
	var J, cb, cc, cd, ce, cf, as, Z, aa, at, cg, au, av, ab, u, v int32
	var ch, ci, cj, ck, aw, l, ax, c, cl, cm, cn, ay, co, az, cp, cq int32
	var g, aA, cr, cs, ct, cu, aB, aC, aD, aE, cv, cw, aF, cx, cy, q int32
	var aG, aH, aI, aJ, cz, aK, cA, aL, cB, cC, h, aM, cD, cE, cF, cG int32
	var aN, aO, aP, aQ, cH, aR, cI, aS, cJ, cK, i, cL, cM, cN, cO, aT int32
	var aU, aV, aW, aX, cP, ac, cQ, C, aY, aZ, cR, cS, cT, a0, n, cU int32
	var a1, cV, a2, cW, cX, r, K, a3, cY, cZ, ad, ae, a4, a5, a6, a7 int32
	var w, a8, D, a9, L, ba, bb, bc, bd, be, bf, d, c0, bg, c1, bh int32
	var c2, c3, j, bi, c4, c5, c6, c7, bj, af, bk, bl, bm, bn, c8, bo int32
	var c9, bp, da, db, k, dc, dd, de, df, bq, br, bs, bt, bu, dg, ag int32
	var dh, E, bv, bw, di, dj, dk, bx, o, dl, by, dm, bz, dn, do, s int32
	var N, bA, dp, dq, ah, ai, bB, bC, bD, bE, F, bF, x, bG, O, bH int32
	var bI, bJ, bK, bL, bM, p, dr, bN, ds, bO, dt, du, dv, dw, bP, bQ int32
	var bR, aj, bS, y, bT, z, A, B, bU, bV, e, f, bW, dx, ak, P int32
	var al, bX, t, Q, bY, bZ, R, b0, b1, G, S, dy, dz, dA, T, b2 int32
	var b3, U, b4, b5, b6, H int32
	var dB int64
	_, _ = cd, dA
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	dB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 4730
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27538
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, J+124398, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	b6 = m.G1
	Fn5180(m, b6+4662, 144, b6+3137)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 4730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27538
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, S+124398, b+32)
	a = m.M
	goto d
T:
	G = u + 2
	goto c
U:
	G = u + 3
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
V:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[87])))
	if cm == 0 {
		goto s
	}
	cn = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[88])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if az == 0 {
		goto W
	}
	cp = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	g = cp
X:
	aA = 167
	if g == 0 {
		e = l
		f = aA
		goto a
	}
	cr = m.G18
	if g == cr {
		goto t
	}
	cs = m.G17
	if g == cs {
		goto t
	}
	ct = m.G5
	if g != ct {
		goto Y
	}
t:
	cu = m.G18
	aC = base.B2i32(g == cu)
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aC == 0 {
		goto s
	}
	cv = m.G57
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	Fn5231(m, cw)
	a = m.M
	e = l
	f = aA
a:
	bW = m.G1
	Fn5180(m, bW+4662, f, bW+3137)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = dx
	P = 0
	al = e
aa:
	if 1073741823 < ak {
		t = P
		goto l
	}
	bX = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bX
	if bX != 0 {
		t = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = P
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		H = t
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		H = t
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		H = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = t
	goto f
v:
	as = (2 - l2) & 3
	if as == 0 {
		ab = l2
		goto ab
	}
	Z = l2
	aa = b + 72 + l2<<2
	at = as
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cg == 0 {
		G = Z
		goto c
	}
	au = Z + 1
	av = at + -1
	if av != 0 {
		Z = au
		aa = aa + 4
		at = av
		goto ac
	}
	ab = au
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	u = ab
	v = b + 72 + ab<<2
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if ch == 0 {
		G = u
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ci != 0 {
		goto ae
	}
	G = u + 1
	goto c
Q:
	ce = m.G1
	cf = Fn5221(m, l3, an, b+56, b+72, l2, I, ce+4730)
	a = m.M
	if cf < 0 {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	b9 = m.G1
	ca = Fn5221(m, l3, an, b+56, b+72, l2, I, b9+4730)
	a = m.M
	if ca < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto r
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cj == 0 {
		goto T
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if ck == 0 {
		goto U
	}
	aw = u + 4
	if aw != 2 {
		u = aw
		v = v + 16
		goto ad
	}
	goto g
h:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		e = A
		f = B
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		e = A
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	f = B
	goto a
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, cy, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if q != 0 {
		goto ak
	}
	e = l
	f = 168
	goto a
W:
	cq = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	g = cq
	goto X
Y:
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Z
	}
	z = g
	A = l
	B = 167
	goto h
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[90])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aL == 0 {
		goto al
	}
	cB = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	h = cB
am:
	aM = 169
	if h == 0 {
		y = aM
		goto b
	}
	cD = m.G18
	if h == cD {
		goto y
	}
	cE = m.G17
	if h == cE {
		goto y
	}
	cF = m.G5
	if h != cF {
		goto an
	}
y:
	cG = m.G18
	aO = base.B2i32(h == cG)
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aO != 0 {
		goto ap
	}
	d = q
i:
	c0 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[91])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bh == 0 {
		goto aq
	}
	c2 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	j = c2
ar:
	bi = 171
	if j == 0 {
		e = d
		f = bi
		goto a
	}
	c4 = m.G18
	if j == c4 {
		goto A
	}
	c5 = m.G17
	if j == c5 {
		goto A
	}
	c6 = m.G5
	if j != c6 {
		goto as
	}
A:
	c7 = m.G18
	bl = base.B2i32(j == c7)
at:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if bl != 0 {
		goto au
	}
	p = d
j:
	dr = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[88])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bO == 0 {
		goto av
	}
	dt = m.G18
	du = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, dt)
	a = m.M
	bP = du
aw:
	if 0 <= bP {
		goto ax
	}
	e = p
	f = 173
	goto a
al:
	cC = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	h = cC
	goto am
C:
	z = bT
	A = q
	B = 169
	goto h
b:
	e = q
	f = y
	goto a
an:
	aN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aN < 0 {
		bT = h
		goto C
	}
	aO = aN
	goto ao
n:
	y = 170
	goto b
ay:
	af = 170
	if 1073741823 < K {
		y = af
		goto b
	}
	bk = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		y = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = af
	goto b
ap:
	cH = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[92])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aS == 0 {
		goto az
	}
	cJ = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	i = cJ
aA:
	if i == 0 {
		y = aM
		goto b
	}
	cL = m.G18
	if i == cL {
		goto D
	}
	cM = m.G17
	if i == cM {
		goto D
	}
	cN = m.G5
	if i != cN {
		goto aB
	}
D:
	cO = m.G18
	aU = base.B2i32(i == cO)
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if aU == 0 {
		goto aD
	}
	d = q
	goto i
az:
	cK = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	i = cK
	goto aA
aB:
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aT < 0 {
		bT = i
		goto C
	}
	aU = aT
	goto aC
aD:
	aX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[94])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if C == 0 {
		goto aE
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		n = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	n = C
F:
	cU = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[95])))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a2 == 0 {
		goto aF
	}
	cW = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, n, a1)
	a = m.M
	r = cW
aG:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto ay
	}
	if 1073741823 < K {
		goto G
	}
	a3 = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = m.G12
	if cY == cZ {
		goto aH
	}
	w = 0
	a8 = b + 60
	D = r
	a9 = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	L = Fn5183(m, D, a8, a9)
	a = m.M
	if w == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if L == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		d = L
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		d = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = L
	goto i
aE:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aJ
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aZ, cS)
	a = m.M
	if cT == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	a0 = Fn5182(m, ac)
	a = m.M
	if a0 == 0 {
		goto n
	}
	n = a0
	goto F
aF:
	cX = m.Env.PyObject_GetAttr(m, n, a1)
	a = m.M
	r = cX
	goto aG
aH:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	w = ae
	a8 = b + 56
	D = ad
	a9 = 2
	goto aI
aq:
	c3 = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	j = c3
	goto ar
as:
	bj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto at
	}
	z = j
	A = d
	B = 171
	goto h
aM:
	aj = 172
	if 1073741823 < N {
		e = d
		f = aj
		goto a
	}
	bS = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		e = d
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = d
	f = aj
	goto a
au:
	c8 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[96])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bp == 0 {
		goto aN
	}
	da = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	k = da
aO:
	if k == 0 {
		e = d
		f = bi
		goto a
	}
	dc = m.G18
	if k == dc {
		goto J
	}
	dd = m.G17
	if k == dd {
		goto J
	}
	de = m.G5
	if k != de {
		goto aP
	}
J:
	df = m.G18
	br = base.B2i32(k == df)
aQ:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if br == 0 {
		goto aR
	}
	p = d
	goto j
aN:
	db = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	k = db
	goto aO
aP:
	bq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aQ
	}
	z = k
	A = d
	B = 171
	goto h
aR:
	bu = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[93])))
	ag = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ag, dh)
	a = m.M
	if E == 0 {
		goto aS
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		o = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bv + 1
	o = E
L:
	dl = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[97])))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bz == 0 {
		goto aT
	}
	dn = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, o, by)
	a = m.M
	s = dn
aU:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if s == 0 {
		goto aM
	}
	if 1073741823 < N {
		goto M
	}
	bA = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = m.G12
	if dp == dq {
		goto aV
	}
	F = s
	bF = b + 60
	x = 0
	bG = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	O = Fn5183(m, F, bF, bG)
	a = m.M
	if x == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if O != 0 {
		goto aX
	}
	e = d
	f = 172
	goto a
aS:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto O
	}
	di = m.G22
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bw, dj)
	a = m.M
	if dk != 0 {
		goto aY
	}
	e = d
	f = 172
	goto a
O:
	bx = Fn5182(m, ag)
	a = m.M
	if bx != 0 {
		o = bx
		goto L
	}
	e = d
	f = 172
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aT:
	do = m.Env.PyObject_GetAttr(m, o, by)
	a = m.M
	s = do
	goto aU
aV:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
aZ:
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bC + 1
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	F = ah
	bF = b + 56
	x = ai
	bG = 2
	goto aW
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		p = O
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		p = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = O
	goto j
av:
	dv = m.G18
	dw = m.Env.PyObject_SetAttr(m, c, bN, dv)
	a = m.M
	bP = dw
	goto aw
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		t = p
		goto l
	}
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	ak = bR
	P = p
	al = p
	goto aa
}
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, cl, b, cm, Z, aa, aq, cn, co, t, Q, cp, cq, cr, R, ar int32
	var d, c, S, cs, ct, cu, as, at, cv, au, cw, av, cx, cy, u, B int32
	var aw, cz, cA, cB, ax, ay, cC, az, cD, aA, cE, cF, v, aB, cG, cH int32
	var cI, aC, aD, cJ, aE, cK, aF, cL, cM, i, aG, cN, cO, cP, cQ, aH int32
	var aI, ab, aJ, aK, cR, cS, ac, ad, aL, s, cT, aM, cU, cV, aN, cW int32
	var aO, cX, cY, h, cZ, C, c0, c1, c2, c3, aP, aQ, c4, ae, c5, c6 int32
	var c7, c8, c9, da, db, dc, aR, aS, e, aT, aU, dd, de, df, dg, aV int32
	var aW, aX, w, aY, aZ, a0, a1, af, g, a2, dh, di, dj, a3, a4, a5 int32
	var dk, ag, dl, D, a6, a7, dm, dn, do, a8, p, dp, a9, dq, ba, dr int32
	var ds, x, dt, du, ah, ai, bb, bc, bd, be, y, E, bf, bg, z, bh int32
	var bi, bj, bk, bl, bm, bn, dv, dw, dx, bo, bp, f, bq, br, bs, dy int32
	var bt, q, r, dz, aj, bu, dA, F, ak, bv, dB, A, bw, bx, by, bz int32
	var dC, dD, dE, bA, bB, dF, dG, dH, G, H, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, dI, dJ, dK, dL, bO, bP, bQ, bR, bS, al int32
	var bT, bU, am, I, dM, bV, dN, bW, dO, dP, T, bX, bY, U, bZ, b0 int32
	var b1, b2, b3, b4, an, ao, j, k, l, n, o, b5, J, K, b6, L int32
	var V, b7, b8, b9, ca, cb, cc, cd, ce, W, X, cf, N, O, cg, ch int32
	var Y, ci, cj, ck, P int32
	var dQ int64
	_, _ = cr, cu
	ap = 0
	cl = m.G0
	b = cl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	cm = m.G1
	dQ = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == ap {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 46522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 124857
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, S+124398, b)
	a = m.M
c:
	ck = m.G1
	Fn5680(m, ck+46486, 302, ck+3791)
	a = m.M
	P = 0
d:
	m.G0 = b + 80
	return P
v:
	if N == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = O
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		P = O
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = O
	goto d
e:
	cf = m.G1
	Fn5680(m, cf+46486, W, cf+3791)
	a = m.M
	N = X
	O = 0
	goto v
Z:
	cv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[99])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if av == 0 {
		goto aa
	}
	cx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	u = cx
ab:
	B = 306
	if u == 0 {
		an = B
		goto i
	}
	aw = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[99])))
	cB = m.Env.PyDict_SetItem(m, c, cA, u)
	a = m.M
	if aw <= cB {
		goto ac
	}
	j = 0
	k = aw
	l = B
	n = u
	o = c
a:
	b5 = j
	J = k
	K = 0
	b6 = l
	L = n
	V = o
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if L == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	W = b6
	X = b5
	goto e
ae:
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto Z
	}
	W = 306
	X = 0
	goto e
t:
	if l2 != 1 {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto m
u:
	cn = m.G1
	co = Fn5882(m, l3, l1+l2<<2, b+64, b+60, l2, Z, cn+46522)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co < 0 {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto m
	}
	if t != 0 {
		d = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 46522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 124857
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, Q+124398, b+32)
	a = m.M
	goto c
X:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto u
aa:
	cy = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	u = cy
	goto ab
i:
	ao = 0
	j = ao
	k = ao
	l = an
	n = ao
	o = c
	goto a
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	cC = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[100])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aA == 0 {
		goto ah
	}
	cE = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	v = cE
ai:
	if v != 0 {
		goto aj
	}
	an = 307
	goto i
ah:
	cF = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	v = cF
	goto ai
aj:
	aB = 0
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[100])))
	cI = m.Env.PyDict_SetItem(m, c, cH, v)
	a = m.M
	if !(aB <= cI) {
		j = 0
		k = aB
		l = B
		n = v
		o = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	cJ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[101])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aF == 0 {
		goto ak
	}
	cL = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	i = cL
al:
	aG = 0
	if i == aG {
		goto z
	}
	cN = m.G18
	if i == cN {
		goto A
	}
	cO = m.G17
	if i == cO {
		goto A
	}
	cP = m.G5
	if i != cP {
		goto am
	}
A:
	cQ = m.G18
	ab = base.B2i32(i == cQ)
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cR = m.G17
	cS = m.G18
	if ab != 0 {
		goto ao
	}
	ac = cR
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		s = ad
		goto aq
	}
	aL = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	s = aL
aq:
	if ab != 0 {
		goto ar
	}
	if 1073741823 < s {
		goto C
	}
	cT = m.G17
	aM = s + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = aM
	if aM != 0 {
		goto C
	}
	cU = m.G17
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
C:
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[101])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto as
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	h = cX
at:
	if h == 0 {
		goto z
	}
	cZ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[102])))
	c0 = m.G5
	if C != c0 {
		goto au
	}
	c1 = m.G5
	c2 = m.G18
	if h != c1 {
		goto f
	}
	e = c2
g:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dd = m.G18
	if e == dd {
		goto E
	}
	de = m.G17
	if e == de {
		goto E
	}
	df = m.G5
	if e != df {
		goto av
	}
E:
	dg = m.G18
	aX = base.B2i32(e == dg)
aw:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX != 0 {
		goto ax
	}
	if 1073741823 < w {
		goto F
	}
	aY = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		g = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	g = a1
b:
	a2 = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[101])))
	dj = m.Env.PyDict_SetItem(m, c, di, g)
	a = m.M
	if a2 <= dj {
		goto ay
	}
	j = 0
	k = a2
	l = B
	n = g
	o = c
	goto a
ak:
	cM = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	i = cM
	goto al
G:
	j = aG
	k = b4
	l = 308
	n = 0
	o = c
	goto a
z:
	b4 = 0
	goto G
H:
	b3 = 0
	b5 = b3
	J = b1
	K = b2
	b6 = 308
	L = b3
	V = c
	goto ad
am:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aI < aH {
		b1 = i
		b2 = aH
		goto H
	}
	ab = aI
	goto an
ao:
	ac = cS
	goto ap
I:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = af
	goto b
f:
	aS = m.Env.PyObject_RichCompare(m, h, C, int32(2))
	a = m.M
	if aS == 0 {
		b4 = h
		goto G
	}
	e = aS
	goto g
au:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c5 = m.G10
	if ae == c5 {
		goto f
	}
	c6 = m.G26
	if ae != c6 {
		goto az
	}
	c7 = m.G18
	if h == C {
		e = c7
		goto g
	}
	goto f
ar:
	c3 = m.G18
	if 1073741823 < s {
		g = c3
		goto b
	}
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(aP))) = s + 1
	if s == 1073741823 {
		g = aP
		goto b
	}
	aQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	if s != 0 {
		g = aQ
		goto b
	}
	c4 = m.G18
	af = c4
	goto I
as:
	cY = m.Env.PyObject_GetAttr(m, d, aN)
	a = m.M
	h = cY
	goto at
az:
	c8 = m.G27
	if ae != c8 {
		goto f
	}
	c9 = m.G18
	if h == C {
		e = c9
		goto g
	}
	da = m.G17
	db = m.G18
	dc = m.Env.PyUnicode_Equal(m, h, C)
	a = m.M
	if dc != 0 {
		goto aA
	}
	aR = da
aB:
	e = aR
	goto g
aA:
	aR = db
	goto aB
av:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW < aV {
		b1 = aV
		b2 = e
		goto H
	}
	aX = aW
	goto aw
ax:
	if 1073741823 < w {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = e
		goto b
	}
	af = e
	goto I
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a5 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[103])))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[104])))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ag, dl)
	a = m.M
	if D == 0 {
		goto aC
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		p = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	p = D
K:
	dp = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[105])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if ba == 0 {
		goto aD
	}
	dr = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	x = dr
aE:
	if x == 0 {
		bZ = p
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	du = m.G12
	if dt == du {
		goto aG
	}
	y = 0
	E = p
	bf = b + 68
	bg = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = Fn5667(m, E, bf, bg)
	a = m.M
	if y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if z != 0 {
		goto aI
	}
	bZ = 0
aF:
	b0 = 0
	j = b0
	k = bZ
	l = 309
	n = b0
	o = c
	goto a
N:
	an = 309
	goto i
aC:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aJ
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, a7, dn)
	a = m.M
	if do == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	a8 = Fn5683(m, ag)
	a = m.M
	if a8 == 0 {
		goto N
	}
	p = a8
	goto K
aD:
	ds = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	x = ds
	goto aE
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	y = ai
	E = ah
	bf = b + 64
	bg = 2
	goto aH
aI:
	bn = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	dx = m.Env.PyDict_SetItem(m, c, dw, z)
	a = m.M
	if !(bn <= dx) {
		j = 0
		k = bn
		l = B
		n = z
		o = c
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		W = 311
		X = c
		goto e
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = m.Env.PyDict_Size(m, c)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aM:
	dy = m.Env.PyDict_Size(m, c)
	a = m.M
	if br != dy {
		bA = 0
		bB = bq
		goto aN
	}
	bt = 0
	q = bt
	r = bt
aO:
	dz = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if dz == 0 {
		goto aP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		F = aj
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = dA
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		A = ak
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = dB
aR:
	if q == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	dC = m.G5
	if A == dC {
		goto aS
	}
	dD = m.Env.PyDict_SetItem(m, f, F, A)
	a = m.M
	if dD != 0 {
		G = F
		H = A
		goto aT
	}
aS:
	dE = m.Env.PyDict_Size(m, c)
	a = m.M
	if br == dE {
		q = F
		r = A
		goto aO
	}
	bA = F
	bB = A
aN:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+48484)
	a = m.M
	G = bA
	H = bB
aT:
	if G == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bE = 311
	bF = 0
	if H != 0 {
		goto aU
	}
Q:
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
R:
	if bR == 0 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS < 1073741824 {
		bU = bS
		am = f
		goto S
	}
	I = f
T:
	dM = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[106])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bW == 0 {
		goto aW
	}
	dO = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, bV)
	a = m.M
	T = dO
aX:
	bX = 312
	bY = 0
	if T != 0 {
		goto aY
	}
	j = f
	k = bY
	l = bX
	n = 0
	o = I
	goto a
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto U
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if q == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	dI = m.G18
	if f == dI {
		goto W
	}
	dJ = m.G17
	if f == dJ {
		goto W
	}
	dK = m.G5
	if f != dK {
		goto aZ
	}
W:
	dL = m.G18
	bR = base.B2i32(f == dL)
	goto R
aZ:
	bO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bO {
		bR = bO
		goto R
	}
	W = 312
	X = f
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(am))) = bU + 1
	I = am
	goto T
aV:
	al = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		I = al
		goto T
	}
	bU = bT
	am = al
	goto S
aW:
	dP = m.Env.PyObject_GetAttr(m, d, bV)
	a = m.M
	T = dP
	goto aX
aY:
	U = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if U == 0 {
		j = f
		k = bY
		l = bX
		n = T
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = I
	N = f
	O = U
	goto v
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aO, cP, k, aP, K, aQ, aB, cQ, cR, cS, cT, aC, cU, aR int32
	var aS, cV, af, cW, cX, cY, aT, aD, cZ, aE, ag, aU, ah, c0, e, aV int32
	var aW, c1, aX, c2, aY, c3, c4, g, ai, aj, c5, aZ, c6, c7, c8, a0 int32
	var c9, da, a1, db, a2, a3, a4, a5, x, a6, a7, dc, dd, aF, aG, a8 int32
	var a9, de, ak, al, aH, aI, L, ba, bb, t, bc, bd, n, h, i, c int32
	var df, B, be, bf, bg, d, bh, bi, dg, bj, dh, bk, di, dj, o, bl int32
	var dk, dl, dm, dn, bm, bn, bo, bp, bq, br, do, dp, u, dq, dr, N int32
	var O, bs, bt, aJ, aK, bu, bv, y, P, am, an, ds, dt, bw, ao, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, du, bG, dv, bH, dw, dx, j, Q int32
	var dy, dz, dA, dB, dC, dD, dE, dF, ap, bI, bJ, aL, dG, aq, bK, bL int32
	var bM, l, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, R, dS, z int32
	var bN, dT, dU, dV, bO, bP, bQ, bR, bS, bT, S, bU, bV, bW, bX, dW int32
	var dX, A, bY, dY, dZ, C, bZ, b0, b1, b2, b3, b4, b5, b6, f, b7 int32
	var d0, aM, d1, T, b8, b9, ca, d2, d3, d4, cb, ar, d5, aN, U, cc int32
	var cd, d6, ce, cf, V, W, X, Y, cg, ch, ci, cj, p, q, r, s int32
	var as, at, au, av, aw, ax, ck, cl, D, E, F, cm, cn, co, cp, cq int32
	var cr, cs, Z, aa, ab, v, ac, ad, w, ay, ct, cu, az, cv, cw, cx int32
	var cy, cz, cA, cB, G, H, I, ae, J, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, aA int32
	_, _, _ = cY, c8, dQ
	cO = m.G0
	b = cO - 96
	m.G0 = b
	if l3 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto y
	}
	if aO == 0 {
		goto x
	}
	cP = m.G1
	Fn6658(m, cP+23617, l3)
	a = m.M
y:
	aT = m.G1
	Fn6524(m, aT+23578, 361, aT+2958)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	if H == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if I == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if J == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		aA = ae
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		aA = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aA = ae
	goto i
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	cB = m.G1
	Fn6524(m, cB+23578, ac, cB+2958)
	a = m.M
	G = Z
	H = aa
	I = ab
	ae = 0
	J = ad
	goto j
A:
	cs = 0
	Z = cn
	aa = co
	ab = cp
	v = cs
	ac = cq
	ad = cr
	w = cs
	goto d
c:
	cm = 0
	cn = D
	co = E
	cp = cm
	cq = F
	cr = cm
	goto A
B:
	if 1073741823 < aE {
		goto C
	}
	aU = aE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	ah = 0
	c0 = m.G5
	if ag != c0 {
		V = ah
		W = ah
		X = ah
		Y = ah
		goto f
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto X
	}
	aV = 0
	D = aV
	E = aV
	F = 371
	goto c
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD != 0 {
		goto Z
	}
	D = 0
	E = aB
	F = 370
	goto c
x:
	if l2 != 2 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ab:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
ac:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[107])))
	cS = m.Env.PyObject_GetOptionalAttr(m, k, cR, b+64)
	a = m.M
	if cS != 0 {
		goto Y
	}
	cT = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aC {
		aS = aC
		goto ad
	}
	cU = m.G5
	aR = aC + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	aS = aR
ad:
	cV = m.G5
	aE = aS
	ag = cV
	goto B
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 23617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27538
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, af+124398, b+32)
	a = m.M
	goto y
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cZ
	ag = aD
	goto B
D:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = as
	aa = e
	ab = at
	v = au
	ac = av
	ad = aw
	w = ax
	goto d
a:
	as = B
	at = d
	au = p
	av = q
	aw = r
	ax = s
	goto D
E:
	p = 0
	q = cj
	r = c
	s = n
	goto a
F:
	p = 0
	q = Q
	r = c
	s = j
	goto a
f:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		G = V
		H = W
		I = X
		ae = cg
		J = Y
		goto j
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	G = V
	H = W
	I = X
	ae = ci
	J = Y
	goto j
X:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	c1 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[108])))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aY == aW {
		goto ae
	}
	c3 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = c3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	ai = 372
	aj = 0
	if g == aj {
		D = aj
		E = e
		F = ai
		goto c
	}
	c5 = m.G5
	if g != c5 {
		goto ag
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 20011
	c6 = m.G4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aZ+124562, b)
	a = m.M
	D = aj
	E = e
	F = ai
	goto c
ae:
	c4 = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = c4
	goto af
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G16
	da = m.G1
	if a0 == c9 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[109])))
	db = m.G35
	if a0 != db {
		goto ai
	}
ah:
	a2 = m.Env.PyDict_Size(m, g)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 <= 1073741823 {
		goto aj
	}
	aH = a2
	aI = 1
	L = g
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	if L == 0 {
		D = aj
		E = e
		F = ai
		goto c
	}
	ba = aH
	bb = aI
	t = L
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	h = n
	i = n
	c = n
g:
	df = Fn6642(m, t, ba, b+92, b+84, b+88, bb)
	a = m.M
	switch df + 1 {
	case 0:
		as = h
		at = i
		au = 0
		av = 372
		aw = c
		ax = n
		goto D
	case 1:
		goto al
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[110])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bk == 0 {
		goto am
	}
	di = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = di
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 374
	if o == 0 {
		cj = bl
		goto E
	}
	dk = m.G18
	if o == dk {
		goto I
	}
	dl = m.G17
	if o == dl {
		goto I
	}
	dm = m.G5
	if o != dm {
		goto ao
	}
I:
	dn = m.G18
	bB = base.B2i32(o == dn)
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	if bB == bE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
ar:
	du = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[111])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bH == 0 {
		goto as
	}
	dw = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	j = dw
at:
	Q = 376
	if j == 0 {
		cj = Q
		goto E
	}
	dy = m.G5
	if j != dy {
		goto au
	}
	dz = m.G1
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+62359)
	a = m.M
	dC = m.G5
	p = 0
	q = Q
	r = c
	s = dC
	goto a
K:
	ba = 0
	bb = a5
	t = x
	goto ak
ai:
	if a1 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a5 = 0
	x = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), a5)
	a = m.M
	if x != 0 {
		goto aw
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	D = a6
	E = e
	F = ai
	goto c
aj:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + a4
	aH = a2
	aI = a4
	L = g
	goto G
h:
	aH = ak
	aI = 0
	L = al
	goto G
av:
	de = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ak = 0
	al = de
	goto h
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = m.G13
	if a7 == dc {
		goto K
	}
	dd = m.G14
	if a7 == dd {
		goto K
	}
	aF = m.Env.PyObject_GetIter(m, x)
	a = m.M
	aG = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		ak = aG
		al = aF
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		ak = aG
		al = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ak = aG
	al = aF
	goto h
L:
	p = ce
	q = cf
	r = f
	s = 0
	goto a
ax:
	ce = cd
	cf = 381
	goto L
al:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = 382
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[112])))
	u = Fn6514(m, dp)
	a = m.M
	if u != 0 {
		goto ay
	}
	Z = h
	aa = e
	ab = i
	v = 0
	ac = br
	ad = c
	w = bq
	goto d
am:
	dj = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = dj
	goto an
ao:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bm <= bn {
		bB = bn
		goto ap
	}
	p = bm
	q = bl
	r = c
	s = 0
	goto a
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dr = m.G12
	if dq == dr {
		goto az
	}
	y = u
	P = 0
	am = b + 64 | 4
	an = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	bw = 0
	ao = Fn6515(m, y, am, an, bw)
	a = m.M
	Fn6500(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ao == 0 {
		cn = h
		co = e
		cp = i
		cq = br
		cr = c
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA
	if bA != 0 {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = h
	W = e
	X = i
	Y = c
	goto f
az:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bt + 1
aB:
	aJ = 4
	aK = b + 64
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = N
	P = O
	am = aK
	an = aJ
	goto u
b:
	b7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[113])))
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[114])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if T == 0 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b8 < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == T {
		h = B
		i = d
		c = f
		goto g
	}
v:
	cd = 0
	d6 = m.Env.PyDict_SetItem(m, e, B, f)
	a = m.M
	if cd <= d6 {
		h = B
		i = d
		c = f
		goto g
	}
	goto ax
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = b6
	goto b
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
aE:
	dW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[115])))
	if A != 0 {
		goto aF
	}
	b3 = d
aG:
	p = 0
	q = 379
	r = c
	s = b3
	goto a
as:
	dx = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	j = dx
	goto at
au:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dE = m.G16
	if dD != dE {
		goto aH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if dF != 1 {
		goto aI
	}
	l = j
e:
	dH = m.Env.PyDict_Update(m, l, e)
	a = m.M
	if -1 < dH {
		goto aJ
	}
	dI = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_ExceptionMatches(m, dJ)
	a = m.M
	if dK == 0 {
		p = l
		q = Q
		r = c
		s = n
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = m.G1
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+55268, b+16)
	a = m.M
	p = l
	q = Q
	r = c
	s = n
	goto a
P:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = bM
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dG = m.G16
	aq = Fn6515(m, dG, b+68, -2147483647, aL)
	a = m.M
	if aq == aL {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		l = aq
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		l = aq
		goto e
	}
	bM = aq
	goto P
aI:
	ap = m.Env.PyDict_Copy(m, j)
	a = m.M
	if ap == 0 {
		goto F
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		l = ap
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ == 0 {
		bM = ap
		goto P
	}
	l = ap
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	dR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	if z == 0 {
		bU = l
		goto aK
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aL:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[117])))
	dV = m.Env.PyObject_VectorcallMethod(m, dU, b+64, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if R == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		goto aM
	}
	bU = 0
aK:
	p = bU
	q = 375
	r = c
	s = n
	goto a
aM:
	if c == 0 {
		f = S
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		f = S
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW == 0 {
		b6 = S
		goto O
	}
	f = S
	goto b
aN:
	if c == 0 {
		f = C
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		f = C
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		f = C
		goto b
	}
	b6 = C
	goto O
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bY + 1
aO:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[117])))
	C = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if C != 0 {
		goto aN
	}
	b3 = 0
	goto aG
U:
	if 1073741823 < aN {
		goto V
	}
	cc = aN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
aC:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto W
	}
	d2 = m.G22
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ca, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	ce = cb
	cf = 380
	goto L
aD:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	aN = b9
	U = T
	goto U
W:
	ar = Fn6527(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ar != 0 {
		goto aQ
	}
	p = 0
	q = 380
	r = f
	s = n
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	aN = d5
	U = ar
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
	goto v
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cl, b, at, H, au, V, av, W, aw, X, ax, cm, cn, Y, ay int32
	var Z, az, aa, aA, I, co, cp, cq, cr, cs, aB, aC, ab, ac, ct, ad int32
	var ae, l, n, cu, cv, cw, cx, aD, aE, cy, c, o, cz, af, cA, u int32
	var aF, aG, cB, cC, cD, aH, g, cE, aI, cF, aJ, cG, cH, k, aK, aL int32
	var aM, J, aN, cI, aO, cJ, aP, cK, cL, p, aQ, cM, ag, cN, v, aR int32
	var aS, cO, cP, cQ, aT, h, cR, aU, cS, aV, cT, cU, d, aW, aX, aY int32
	var cV, cW, ah, ai, aZ, a0, a1, a2, w, q, a3, a4, x, a5, a6, a7 int32
	var a8, cX, cY, aj, ak, a9, ba, bb, bc, y, r, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, cZ, al, c0, z, bn, bo, c1, c2, c3, bp, bq int32
	var br, bs, bt, i, c4, bu, c5, bv, c6, c7, f, bw, bx, by, c8, c9 int32
	var am, an, bz, bA, bB, bC, A, s, bD, bE, B, bF, bG, bH, bI, da int32
	var db, ao, ap, bJ, bK, bL, bM, C, t, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, K, aq, bY, bZ, b0, ar, D, E, b1, b2, L, N int32
	var b3, b4, b5, b6, e, b7, j, O, b8, b9, P, ca, cb, Q, cc, cd int32
	var F, R, dc, dd, de, S, ce, cf, T, cg, ch, U, ci, cj, ck, G int32
	var df, dg int64
	_, _ = cq, de
	as = 0
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	at = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == as {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 37013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27538
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+124398, b)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	ck = m.G1
	Fn7462(m, ck+36982, 425, ck+1676)
	a = m.M
	G = 0
g:
	m.G0 = b + 96
	return G
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 37013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, R+124398, b+32)
	a = m.M
	goto e
T:
	F = n + 2
	goto c
U:
	F = n + 3
	goto c
V:
	F = l2 + ac
	goto c
h:
	aE = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[120])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[121])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if u == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	g = u
v:
	cE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[122])))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aJ == 0 {
		goto X
	}
	cG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	k = cG
Y:
	if k != 0 {
		goto Z
	}
	L = g
	N = 428
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		e = N
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		e = N
		goto a
	}
	b5 = L
	b6 = N
ab:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b6
a:
	b7 = m.G1
	Fn7462(m, b7+36982, e, b7+1676)
	a = m.M
	j = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		G = j
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		G = j
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		G = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = j
	goto g
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto ac
	}
	ab = b + 80 + l2<<2
	ac = 0
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ct == 0 {
		goto V
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ad
	}
	ae = l2 + ad
ac:
	if uint32(l2) < 3 {
		goto h
	}
	l = b + 80 + ae<<2
	n = ae
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu == 0 {
		F = n
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cv != 0 {
		goto af
	}
	F = n + 1
	goto c
Q:
	cr = m.G1
	cs = Fn7553(m, l3, au, b+64, b+80, l2, H, cr+37013)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto w
s:
	if l2 != 3 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto h
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cm = m.G1
	cn = Fn7553(m, l3, au, b+64, b+80, l2, H, cm+37013)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto w
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto t
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto u
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cw == 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cx == 0 {
		goto U
	}
	aD = n + 4
	if aD != 3 {
		l = l + 16
		n = aD
		goto ae
	}
	goto h
W:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aG, cC)
	a = m.M
	if cD != 0 {
		goto am
	}
	e = 428
	goto a
x:
	aH = Fn7469(m, af)
	a = m.M
	if aH != 0 {
		g = aH
		goto v
	}
	e = 428
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
X:
	cH = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	k = cH
	goto Y
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aM = m.Env.PyObject_IsInstance(m, o, k)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM == -1 {
		goto an
	}
	if 1073741823 < J {
		goto z
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aM == 0 {
		goto ao
	}
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto ap
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	p = cK
aq:
	if p != 0 {
		goto ar
	}
	e = 429
	goto a
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		j = D
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		j = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = D
	goto d
A:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	b0 = m.G1
	Fn7462(m, b0+36982, bX, b0+1676)
	a = m.M
	ar = 0
	if aq == ar {
		j = ar
		goto d
	}
	D = ar
	E = aq
	goto m
b:
	bW = m.G1
	Fn7462(m, bW+36982, 430, bW+1676)
	a = m.M
	D = 0
	E = p
	goto m
n:
	c4 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[122])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bv == 0 {
		goto as
	}
	c6 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = c6
at:
	if f != 0 {
		goto au
	}
	bX = 432
	K = i
	aq = 0
	goto A
av:
	bs = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	bt = 428
	if bs != 0 {
		e = bt
		goto a
	}
	b5 = k
	b6 = bt
	goto ab
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
an:
	if J <= 1073741823 {
		goto av
	}
	e = 428
	goto a
ao:
	bm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, al, c0)
	a = m.M
	if z == 0 {
		goto ax
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		i = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bn + 1
	i = z
	goto n
ap:
	cL = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	p = cL
	goto aq
ar:
	aQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ag, cN)
	a = m.M
	if v == 0 {
		goto ay
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		h = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
	h = v
C:
	cR = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[122])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aV == 0 {
		goto az
	}
	cT = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	d = cT
aA:
	if d != 0 {
		goto aB
	}
	bX = 430
	K = h
	aq = p
	goto A
ay:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aC
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aS, cP)
	a = m.M
	if cQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	aT = Fn7469(m, ag)
	a = m.M
	if aT == 0 {
		goto b
	}
	h = aT
	goto C
az:
	cU = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	d = cU
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G12
	if cV == cW {
		goto aE
	}
	w = c
	q = 0
	a3 = b + 68
	a4 = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn7459(m, w, a3, a4)
	a = m.M
	if q == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		goto aw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G12
	if cX == cY {
		goto aG
	}
	y = d
	r = 0
	bd = b + 68
	be = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bf = Fn7459(m, y, bd, be)
	a = m.M
	if r == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if bf != 0 {
		D = bf
		E = p
		goto m
	}
	goto b
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
aI:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	w = ah
	q = ai
	a3 = b + 64
	a4 = 2
	goto aF
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	y = aj
	r = ak
	bd = b + 64
	be = 3
	goto aH
ax:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto J
	}
	c1 = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bo, c2)
	a = m.M
	if c3 != 0 {
		goto aM
	}
	e = 432
	goto a
J:
	bp = Fn7469(m, al)
	a = m.M
	if bp != 0 {
		i = bp
		goto n
	}
	e = 432
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = c7
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G12
	if c8 == c9 {
		goto aO
	}
	A = c
	s = 0
	bD = b + 68
	bE = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	B = Fn7459(m, A, bD, bE)
	a = m.M
	if s == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto aQ
	}
	L = f
	N = 432
	goto aa
aO:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	A = am
	s = an
	bD = b + 64
	bE = 2
	goto aP
aQ:
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = m.G12
	if da == db {
		goto aT
	}
	C = f
	t = 0
	bN = b + 68
	bO = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bP = Fn7459(m, C, bN, bO)
	a = m.M
	if t == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if bP != 0 {
		j = bP
		goto d
	}
	e = 432
	goto a
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bK + 1
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	C = ao
	t = ap
	bN = b + 64
	bO = 3
	goto aU
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cT, b, an, aH, aI, cU, cV, aJ, ao, aK, cW, ap, cX, N, aL, aM int32
	var cY, cZ, c0, aN, p, aO, c1, c2, aP, c3, c4, c5, C, O, c6, c7 int32
	var aq, ar, aQ, aR, aS, aT, P, aU, D, aV, i, aW, aX, aY, aZ, a0 int32
	var a1, as, v, a2, c8, c9, da, a3, db, dc, at, e, a4, a5, a6, a7 int32
	var a8, dd, de, a9, ba, ag, bb, df, bc, au, bd, be, Q, dg, dh, di int32
	var dj, av, bf, bg, bh, dk, dl, dm, ah, bi, aw, bj, bk, ax, bl, R int32
	var S, bm, bn, g, bo, bp, dn, ay, s, T, bq, do, dp, ai, br, bs int32
	var bt, bu, d, c, bv, dq, az, dr, U, bw, bx, ds, dt, du, by, q int32
	var bz, dv, dw, bA, dx, dy, dz, E, bB, dA, dB, aA, aB, bC, bD, bE int32
	var bF, F, bG, bH, V, f, bI, bJ, bK, bL, bM, bN, dC, bO, dD, bP int32
	var dE, dF, h, dG, bQ, dH, bR, aC, dI, dJ, bS, dK, dL, dM, dN, bT int32
	var G, bU, bV, bW, bX, bY, bZ, aj, b0, dO, dP, dQ, dR, b1, dS, b2 int32
	var dT, dU, w, b3, dV, b4, b5, ak, b6, dW, dX, dY, dZ, b7, d0, b8 int32
	var d1, d2, j, b9, ca, d3, d4, d5, al, cb, aD, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, W, cm, cn, co, cp, cq, cr, cs, ct, d6, cu int32
	var cv, d7, d8, d9, t, cw, u, H, I, J, K, L, r, cx, cy, cz int32
	var cA, aE, aF, cB, x, y, z, A, B, cC, cD, k, l, n, o, cE int32
	var cF, cG, aG, X, Y, Z, aa, ab, cH, ac, am, cI, ad, ae, af, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	_, _, _, _, _, _ = da, dj, dm, dQ, dY, d9
	cT = m.G0
	b = cT - 112
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + 1
R:
	aI = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[124])))
	aJ = m.Env.PySequence_Contains(m, l1, cV)
	a = m.M
	if aI <= aJ {
		goto S
	}
	cF = 475
	cG = 0
T:
	aG = 0
	X = aG
	Y = cF
	Z = cG
	aa = aG
	ab = aG
d:
	cH = m.G1
	Fn8736(m, cH+22413, Y, cH+3760)
	a = m.M
	ac = X
	am = l2
	cI = aI
	ad = Z
	ae = aa
	af = ab
U:
	if ac == 0 {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	if af == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	if ae == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	if ad == 0 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	m.G0 = b + 112
	return cI
S:
	if aJ == 1 {
		goto V
	}
	ao = 0
	ck = ao
	cl = ao
	W = l2
	cm = 0
	cn = ao
W:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = co + 1
X:
	ac = cl
	am = W
	cI = W
	ad = cm
	ae = cn
	af = ck
	goto U
q:
	cF = 476
	cG = cE
	goto T
r:
	cE = 0
	goto q
a:
	X = i
	Y = l
	Z = n
	aa = o
	ab = k
	goto d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		k = x
		l = y
		n = z
		o = A
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		k = x
		l = y
		n = z
		o = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = x
	l = y
	n = z
	o = A
	goto a
k:
	cB = 0
	x = aE
	y = aF
	z = cB
	A = cB
	B = e
	goto c
b:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if r == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	X = H
	Y = J
	Z = L
	aa = I
	ab = K
	goto d
t:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	d6 = Fn8896(m)
	a = m.M
	if d6 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cu = m.G1
	if s != 0 {
		goto Z
	}
	cv = 27538
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu + cv
	d7 = m.G9
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, cu+52812, b+80)
	a = m.M
Y:
	t = 0
	cw = 477
	if s == t {
		X = i
		Y = cw
		Z = t
		aa = t
		ab = t
		goto d
	}
	u = s
	H = i
	I = t
	J = cw
	K = t
	L = t
	r = t
	goto b
v:
	k = d
	l = 478
	n = at
	o = c
	goto a
ab:
	if 1073741823 < ai {
		goto w
	}
	cp = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cq = 0
	u = s
	H = i
	I = cq
	J = 477
	K = bq
	L = cq
	r = T
	goto b
V:
	aK = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[125])))
	ap = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[126])))
	cX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ap, cX)
	a = m.M
	if N == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		p = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	p = N
x:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = m.G16
	c2 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[124])))
	if aO == c1 {
		goto ad
	}
	c3 = m.G35
	if aO != c3 {
		goto ae
	}
ad:
	c4 = Fn8894(m, l1, aP)
	a = m.M
	C = c4
af:
	if C != 0 {
		goto ag
	}
	O = 0
	u = p
	H = O
	I = O
	J = 476
	K = O
	L = O
	r = O
	goto b
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aM, cZ)
	a = m.M
	if c0 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn8739(m, ap)
	a = m.M
	if aN == 0 {
		goto r
	}
	p = aN
	goto x
ae:
	c5 = m.Env.PyObject_GetItem(m, l1, aP)
	a = m.M
	C = c5
	goto af
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c7 = m.G12
	if c6 == c7 {
		goto ai
	}
	P = p
	aU = b + 104
	D = 0
	aV = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	i = Fn8729(m, P, aU, aV)
	a = m.M
	if D == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	as = 0
	if i == as {
		cE = as
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if v != 0 {
		goto ak
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 56813
	c8 = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, a2+62460, b)
	a = m.M
	a6 = as
al:
	a7 = 0
	X = i
	Y = 477
	Z = a6
	aa = a7
	ab = a7
	goto d
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	P = aq
	aU = b + 100
	D = ar
	aV = 2
	goto aj
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G13
	if a8 == dd {
		goto ap
	}
	de = m.G14
	if a8 != de {
		goto aq
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		Q = a9
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bb {
		bc = ba
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb + 1
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = df
ar:
	au = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd <= 1073741823 {
		bk = ag
		ax = au
		bl = bd
		goto C
	}
	R = ag
	S = au
D:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		d = R
		c = S
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bs = R
		bt = S
		bu = e
		goto E
	}
	d = R
	c = S
e:
	bv = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[125])))
	az = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[127])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dq, az, dr)
	a = m.M
	if U == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		q = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bw + 1
	q = U
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G16
	dw = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	if bz == dv {
		goto at
	}
	dx = m.G35
	if bz != dx {
		goto au
	}
at:
	dy = Fn8894(m, c, bA)
	a = m.M
	E = dy
av:
	if E != 0 {
		goto aw
	}
	bB = 0
	u = q
	H = i
	I = c
	J = 478
	K = d
	L = bB
	r = bB
	goto b
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	at = 0
	e = m.Env.PyObject_VectorcallMethod(m, dc, b+100, int32(-2147483646), at)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	if e != 0 {
		goto ao
	}
	a6 = at
	goto al
E:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bs
	c = bt
	goto e
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s != 0 {
		goto az
	}
	cr = 0
	goto t
I:
	aE = 0
	aF = 477
	goto k
aq:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto ay
	}
	goto I
C:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
	R = bk
	S = ax
	goto D
aA:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
aB:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bj {
		R = ah
		S = aw
		goto D
	}
	bk = ah
	ax = aw
	bl = bj
	goto C
B:
	if Q < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	dg = m.G1
	dh = m.G9
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+124482, b+48)
	a = m.M
	goto I
ap:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto aA
	}
	Q = be
	goto B
aC:
	av = 0
	bf = 477
	if Q < av {
		aE = av
		aF = bf
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bg = m.G1
	if Q == 1 {
		goto aD
	}
	bh = 27538
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg + bh
	dk = m.G9
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bg+52812, b+64)
	a = m.M
	aE = av
	aF = bf
	goto k
aD:
	bh = 124857
	goto aE
az:
	T = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		cr = 1
		goto t
	}
	bq = 0
	do = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dp = Fn8900(m, do, 2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp < bq {
		goto ab
	}
	if 1073741823 < ai {
		d = s
		c = T
		goto e
	}
	br = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		d = s
		c = T
		goto e
	}
	bs = s
	bt = T
	bu = g
	goto E
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aF
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bx, dt)
	a = m.M
	if du == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	by = Fn8739(m, az)
	a = m.M
	if by == 0 {
		goto v
	}
	q = by
	goto F
au:
	dz = m.Env.PyObject_GetItem(m, c, bA)
	a = m.M
	E = dz
	goto av
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dB = m.G12
	if dA == dB {
		goto aG
	}
	F = 0
	bG = b + 104
	bH = -2147483647
	V = q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	f = Fn8729(m, V, bG, bH)
	a = m.M
	if F == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
K:
	if f != 0 {
		goto aI
	}
	k = d
	l = 478
	n = 0
	o = c
	goto a
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	F = aB
	bG = b + 100
	bH = 2
	V = aA
	goto aH
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[130])))
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bP == 0 {
		goto aL
	}
	dE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, l2, bO)
	a = m.M
	h = dE
aM:
	if h != 0 {
		goto aN
	}
	k = d
	l = 482
	n = f
	o = c
	goto a
aL:
	dF = m.Env.PyObject_GetAttr(m, l2, bO)
	a = m.M
	h = dF
	goto aM
aN:
	dG = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[131])))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bR == 0 {
		goto aO
	}
	aC = 482
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+12755)
	a = m.M
	if dJ != 0 {
		x = d
		y = aC
		z = f
		A = c
		B = h
		goto c
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		G = bS
		goto M
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		x = d
		y = aC
		z = f
		A = c
		B = h
		goto c
	}
	dL = m.G1
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+51292)
	a = m.M
	x = d
	y = aC
	z = f
	A = c
	B = h
	goto c
M:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bW = 0
	bX = Fn8923(m, G, f)
	a = m.M
	if bW <= bX {
		goto aP
	}
	u = G
	H = i
	I = c
	J = 482
	K = d
	L = f
	r = bW
	goto b
aO:
	bT = m.Env.PyObject_Call(m, h, bQ, int32(0))
	a = m.M
	if bT != 0 {
		G = bT
		goto M
	}
	x = d
	y = 482
	z = f
	A = c
	B = h
	goto c
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if bX == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if aj != 0 {
		goto aQ
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0 + 56813
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, b0+62460, b+16)
	a = m.M
	k = d
	l = 483
	n = f
	o = c
	goto a
f:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
P:
	ck = d
	cl = i
	W = c
	cm = f
	cn = c
	goto W
aQ:
	dR = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[132])))
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b2 == 0 {
		goto aS
	}
	dT = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, aj, b1)
	a = m.M
	w = dT
aT:
	if w != 0 {
		goto aU
	}
	k = d
	l = 483
	n = f
	o = c
	goto a
aS:
	dU = m.Env.PyObject_GetAttr(m, aj, b1)
	a = m.M
	w = dU
	goto aT
aU:
	b3 = 0
	dV = m.Env.PyObject_SetItem(m, w, d, l2)
	a = m.M
	if !(b3 <= dV) {
		u = w
		H = i
		I = c
		J = 483
		K = d
		L = f
		r = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if ak == 0 {
		b6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6 + 56813
		dW = m.G11
		dX = *(*int32)(unsafe.Add(a, uint32(dW)))
		dY = m.Env.PyErr_Format(m, dX, b6+62460, b+32)
		a = m.M
		k = d
		l = 484
		n = f
		o = c
		goto a
	}
	dZ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[133])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b8 == 0 {
		goto aV
	}
	d1 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ak, b7)
	a = m.M
	j = d1
aW:
	b9 = 484
	if j == 0 {
		k = d
		l = b9
		n = f
		o = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ca + 1
aX:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	al = m.Env.PyObject_VectorcallMethod(m, d5, b+100, int32(-2147483645), int32(0))
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto o
	}
	aD = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		cd = aD
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc
aY:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if al == 0 {
		k = d
		l = b9
		n = f
		o = c
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
aV:
	d2 = m.Env.PyObject_GetAttr(m, ak, b7)
	a = m.M
	j = d2
	goto aW
Z:
	cv = 124857
	goto aa
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, Y, aJ, an, aK, ao, aL, cE, cF, ap, aM, aq, aN int32
	var Z, cG, cH, cI, cJ, cK, aO, ar, as, aP, cL, aQ, aR, at, y, z int32
	var cM, cN, cO, cP, aS, cQ, g, d, aT, aU, aV, cR, cS, cT, aa, aW int32
	var cU, aX, cV, aY, cW, cX, i, aZ, a0, au, cY, a1, cZ, a2, c0, c1 int32
	var A, a3, a4, a5, c2, c3, ab, a6, a7, a8, a9, ba, bb, p, bc, bd int32
	var be, c4, bf, j, k, c5, av, bg, c6, f, aw, bh, c7, c, bi, bj int32
	var bk, bl, bm, c8, ac, c9, B, bn, bo, da, db, dc, dd, de, df, bp int32
	var ax, dg, dh, di, dj, dk, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var l, dl, bA, dm, bB, dn, do, s, bC, bD, bE, e, bF, bG, bH, bI int32
	var dp, ad, dq, C, bJ, bK, dr, ds, dt, du, dv, dw, bL, dx, dy, dz int32
	var dA, dB, n, dC, bM, dD, bN, dE, dF, t, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, dG, b0, b1, b2, b3, dH, b4, b5, dI, dJ int32
	var dK, b6, ay, az, b7, D, E, F, G, b8, q, H, I, J, r, K int32
	var b9, ca, cb, cc, cd, ce, aA, aB, aC, L, aD, ae, aE, cf, cg, N int32
	var O, P, Q, R, S, T, ch, ci, u, v, w, af, U, x, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, aF, dL, aG, ag, aH, ah, cs, h, o int32
	var ai, ct, cu, aj, cv, cw, V, ak, dM, dN, dO, al, cx, cy, am, cz int32
	var cA, cB, W, X int32
	var dP int64
	_, _, _, _, _, _ = cI, df, dk, dw, dB, dO
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto x
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 75442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+124398, b+32)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cB = m.G1
	Fn8736(m, cB+75402, 663, cB+3760)
	a = m.M
	W = b
	X = 0
f:
	m.G0 = W + 128
	return X
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 75442
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 27538
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ak+124398, b+64)
	a = m.M
	goto d
Y:
	V = y + 2
	goto b
Z:
	V = y + 3
	goto b
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	aT = m.G1
	Fn8736(m, aT+75402, 672, aT+3760)
	a = m.M
	h = b
	o = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ai == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == 0 {
		W = h
		X = o
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		W = h
		X = o
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		W = h
		X = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = h
	X = o
	goto f
z:
	aO = (2 - l2) & 3
	if aO == 0 {
		at = l2
		goto ab
	}
	ar = l2
	as = b + 88 + l2<<2
	aP = aO
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if cL == 0 {
		V = ar
		goto b
	}
	aQ = ar + 1
	aR = aP + -1
	if aR != 0 {
		ar = aQ
		as = as + 4
		aP = aR
		goto ac
	}
	at = aQ
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = at
	z = b + 88 + at<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if cM == 0 {
		V = y
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cN != 0 {
		goto ae
	}
	V = y + 1
	goto b
V:
	cJ = m.G1
	cK = Fn8873(m, l3, aJ, b+96, b+88, l2, Y, cJ+75442)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	goto g
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cE = m.G1
	cF = Fn8873(m, l3, aJ, b+96, b+88, l2, Y, cE+75442)
	a = m.M
	if cF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cO == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cP == 0 {
		goto Z
	}
	aS = y + 4
	if aS != 2 {
		y = aS
		z = z + 16
		goto ad
	}
	goto g
aa:
	aU = 0
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	cS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if aU <= cT {
		goto aj
	}
	aa = 0
	aA = aU
	aB = aa
	aC = aa
	L = aa
	aD = 672
	ae = d
	aE = aa
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if aA == 0 {
		u = aB
		v = aC
		w = L
		af = aD
		U = L
		x = aE
		goto l
	}
	N = aA
	O = aB
	P = aC
	Q = L
	R = aD
	S = L
	T = aE
B:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = O
	v = P
	w = Q
	af = R
	U = S
	x = T
l:
	if u == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	cr = m.G1
	Fn8736(m, cr+75402, af, cr+3760)
	a = m.M
	if U != 0 {
		aF = U
		goto C
	}
	h = b
	o = 0
	goto c
D:
	if 1073741823 < aG {
		h = ag
		o = ah
		goto c
	}
	cs = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cs
	if cs != 0 {
		h = ag
		o = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	h = ag
	o = ah
	goto c
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dL
	ag = b
	aH = aF
	ah = 0
	goto D
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
al:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[139])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aY == 0 {
		goto am
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	i = cW
an:
	aZ = 673
	a0 = 0
	if i != 0 {
		goto ao
	}
	au = 0
	N = g
	O = au
	P = au
	Q = a0
	R = aZ
	S = d
	T = au
	goto B
am:
	cX = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	i = cX
	goto an
ao:
	cY = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[140])))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a2 == 0 {
		goto ap
	}
	c0 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	A = c0
aq:
	if A != 0 {
		goto ar
	}
	a3 = 0
	N = g
	O = i
	P = a3
	Q = a0
	R = aZ
	S = d
	T = a3
	goto B
ap:
	c1 = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	A = c1
	goto aq
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c3, b+96, int32(-2147483644), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if ab != 0 {
		goto as
	}
	cd = 673
at:
	ce = m.G1
	Fn8736(m, ce+75402, cd, ce+3760)
	a = m.M
	aF = d
	goto C
as:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cd = 674
		goto at
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = m.Env.PyDict_Size(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
au:
	c4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd != c4 {
		b4 = bc
		b5 = 0
		goto I
	}
	bf = 0
	j = bf
	k = bf
av:
	c5 = m.Env.PyDict_Next(m, d, b+120, b+96, b+124)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bg {
		f = av
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bg + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = c6
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		c = aw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = c7
ay:
	if k == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bm = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[142])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ac, c9)
	a = m.M
	if B == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		l = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
	l = B
J:
	dl = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[143])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bB == 0 {
		goto aA
	}
	dn = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	s = dn
aB:
	if s != 0 {
		goto aC
	}
	D = c
	E = 0
	F = l
	G = f
h:
	b8 = 0
	q = D
	H = E
	I = F
	J = b8
	r = G
	K = b8
i:
	if r == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aA = H
	aB = I
	aC = J
	L = d
	aD = 674
	ae = p
	aE = K
	goto ak
K:
	b7 = 0
	D = c
	E = b7
	F = b7
	G = f
	goto h
u:
	q = c
	H = ay
	I = az
	J = 0
	r = f
	K = bE
	goto i
I:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+48484)
	a = m.M
	b6 = 0
	D = b4
	E = b6
	F = b6
	G = b5
	goto h
aD:
	b4 = c
	b5 = f
	goto I
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		h = b
		o = p
		goto c
	}
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	aG = bz
	ag = b
	aH = p
	ah = p
	goto D
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bo, db)
	a = m.M
	if dc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[144])))
	df = m.Env.PyObject_GetOptionalAttr(m, de, ac, b+96)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp != 0 {
		l = bp
		goto J
	}
	ax = 0
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != ax {
		D = c
		E = ax
		F = 0
		G = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dh = m.G1
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+71259, b)
	a = m.M
	D = c
	E = ax
	F = 0
	G = f
	goto h
aA:
	do = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	s = do
	goto aB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bE = 0
	e = m.Env.PyNumber_Negative(m, s)
	a = m.M
	if e == 0 {
		ay = s
		az = 0
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aF:
	bI = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[125])))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[142])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ad, dq)
	a = m.M
	if C == 0 {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
P:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aH
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	t = dE
aI:
	if t != 0 {
		goto aJ
	}
	q = c
	H = c
	I = e
	J = n
	r = f
	K = bE
	goto i
aG:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bK, ds)
	a = m.M
	if dt == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[144])))
	dw = m.Env.PyObject_GetOptionalAttr(m, dv, ad, b+96)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != 0 {
		n = bL
		goto P
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		dy = m.G1
		dz = m.G11
		dA = *(*int32)(unsafe.Add(a, uint32(dz)))
		dB = m.Env.PyErr_Format(m, dA, dy+71259, b+16)
		a = m.M
		ay = c
		az = e
		goto u
	}
aL:
	ay = c
	az = e
	goto u
aH:
	dF = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	t = dF
	goto aI
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bQ = 0
	bR = Fn8923(m, c, t)
	a = m.M
	if !(bQ <= bR) {
		q = c
		H = c
		I = e
		J = bQ
		r = f
		K = t
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if bR == 0 {
		goto aM
	}
	bU = 0
	bV = Fn8923(m, c, e)
	a = m.M
	if bU <= bV {
		goto aN
	}
	q = c
	H = c
	I = e
	J = bU
	r = f
	K = 0
	goto i
a:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd == dH {
		j = c
		k = f
		goto av
	}
	goto aD
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if bV == 0 {
		goto a
	}
	dG = m.Env.PyDict_SetItem(m, p, f, c)
	a = m.M
	if dG != 0 {
		goto K
	}
	goto a
	goto a
}
func Fn8941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, Y, aJ, an, aK, ao, aL, cE, cF, ap, aM, aq, aN int32
	var Z, cG, cH, cI, cJ, cK, aO, ar, as, aP, cL, aQ, aR, at, y, z int32
	var cM, cN, cO, cP, aS, cQ, g, d, aT, aU, aV, cR, cS, cT, aa, aW int32
	var cU, aX, cV, aY, cW, cX, i, aZ, a0, au, cY, a1, cZ, a2, c0, c1 int32
	var A, a3, a4, a5, c2, c3, ab, a6, a7, a8, a9, ba, bb, p, bc, bd int32
	var be, c4, bf, j, k, c5, av, bg, c6, f, aw, bh, c7, c, bi, bj int32
	var bk, bl, bm, c8, ac, c9, B, bn, bo, da, db, dc, dd, de, df, bp int32
	var ax, dg, dh, di, dj, dk, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var l, dl, bA, dm, bB, dn, do, s, bC, bD, bE, e, bF, bG, bH, bI int32
	var dp, ad, dq, C, bJ, bK, dr, ds, dt, du, dv, dw, bL, dx, dy, dz int32
	var dA, dB, n, dC, bM, dD, bN, dE, dF, t, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, dG, b0, b1, b2, b3, dH, b4, b5, dI, dJ int32
	var dK, b6, ay, az, b7, D, E, F, G, b8, q, H, I, J, r, K int32
	var b9, ca, cb, cc, cd, ce, aA, aB, aC, L, aD, ae, aE, cf, cg, N int32
	var O, P, Q, R, S, T, ch, ci, u, v, w, af, U, x, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, aF, dL, aG, ag, aH, ah, cs, h, o int32
	var ai, ct, cu, aj, cv, cw, V, ak, dM, dN, dO, al, cx, cy, am, cz int32
	var cA, cB, W, X int32
	var dP int64
	_, _, _, _, _, _ = cI, df, dk, dw, dB, dO
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto x
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 76569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+124398, b+32)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cB = m.G1
	Fn8736(m, cB+76529, 677, cB+3760)
	a = m.M
	W = b
	X = 0
f:
	m.G0 = W + 128
	return X
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 76569
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 27538
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ak+124398, b+64)
	a = m.M
	goto d
Y:
	V = y + 2
	goto b
Z:
	V = y + 3
	goto b
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	aT = m.G1
	Fn8736(m, aT+76529, 686, aT+3760)
	a = m.M
	h = b
	o = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ai == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == 0 {
		W = h
		X = o
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		W = h
		X = o
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		W = h
		X = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = h
	X = o
	goto f
z:
	aO = (2 - l2) & 3
	if aO == 0 {
		at = l2
		goto ab
	}
	ar = l2
	as = b + 88 + l2<<2
	aP = aO
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if cL == 0 {
		V = ar
		goto b
	}
	aQ = ar + 1
	aR = aP + -1
	if aR != 0 {
		ar = aQ
		as = as + 4
		aP = aR
		goto ac
	}
	at = aQ
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = at
	z = b + 88 + at<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if cM == 0 {
		V = y
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cN != 0 {
		goto ae
	}
	V = y + 1
	goto b
V:
	cJ = m.G1
	cK = Fn8873(m, l3, aJ, b+96, b+88, l2, Y, cJ+76569)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	goto g
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cE = m.G1
	cF = Fn8873(m, l3, aJ, b+96, b+88, l2, Y, cE+76569)
	a = m.M
	if cF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cO == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cP == 0 {
		goto Z
	}
	aS = y + 4
	if aS != 2 {
		y = aS
		z = z + 16
		goto ad
	}
	goto g
aa:
	aU = 0
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	cS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[145])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if aU <= cT {
		goto aj
	}
	aa = 0
	aA = aU
	aB = aa
	aC = aa
	L = aa
	aD = 686
	ae = d
	aE = aa
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if aA == 0 {
		u = aB
		v = aC
		w = L
		af = aD
		U = L
		x = aE
		goto l
	}
	N = aA
	O = aB
	P = aC
	Q = L
	R = aD
	S = L
	T = aE
B:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = O
	v = P
	w = Q
	af = R
	U = S
	x = T
l:
	if u == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	cr = m.G1
	Fn8736(m, cr+76529, af, cr+3760)
	a = m.M
	if U != 0 {
		aF = U
		goto C
	}
	h = b
	o = 0
	goto c
D:
	if 1073741823 < aG {
		h = ag
		o = ah
		goto c
	}
	cs = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cs
	if cs != 0 {
		h = ag
		o = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	h = ag
	o = ah
	goto c
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dL
	ag = b
	aH = aF
	ah = 0
	goto D
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
al:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[139])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aY == 0 {
		goto am
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	i = cW
an:
	aZ = 687
	a0 = 0
	if i != 0 {
		goto ao
	}
	au = 0
	N = g
	O = au
	P = au
	Q = a0
	R = aZ
	S = d
	T = au
	goto B
am:
	cX = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	i = cX
	goto an
ao:
	cY = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[140])))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a2 == 0 {
		goto ap
	}
	c0 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	A = c0
aq:
	if A != 0 {
		goto ar
	}
	a3 = 0
	N = g
	O = i
	P = a3
	Q = a0
	R = aZ
	S = d
	T = a3
	goto B
ap:
	c1 = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	A = c1
	goto aq
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c3, b+96, int32(-2147483644), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if ab != 0 {
		goto as
	}
	cd = 687
at:
	ce = m.G1
	Fn8736(m, ce+76529, cd, ce+3760)
	a = m.M
	aF = d
	goto C
as:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cd = 688
		goto at
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = m.Env.PyDict_Size(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
au:
	c4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd != c4 {
		b4 = bc
		b5 = 0
		goto I
	}
	bf = 0
	j = bf
	k = bf
av:
	c5 = m.Env.PyDict_Next(m, d, b+120, b+96, b+124)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bg {
		f = av
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bg + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = c6
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		c = aw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = c7
ay:
	if k == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bm = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[142])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ac, c9)
	a = m.M
	if B == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		l = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
	l = B
J:
	dl = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[143])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bB == 0 {
		goto aA
	}
	dn = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	s = dn
aB:
	if s != 0 {
		goto aC
	}
	D = c
	E = 0
	F = l
	G = f
h:
	b8 = 0
	q = D
	H = E
	I = F
	J = b8
	r = G
	K = b8
i:
	if r == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aA = H
	aB = I
	aC = J
	L = d
	aD = 688
	ae = p
	aE = K
	goto ak
K:
	b7 = 0
	D = c
	E = b7
	F = b7
	G = f
	goto h
u:
	q = c
	H = ay
	I = az
	J = 0
	r = f
	K = bE
	goto i
I:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+48484)
	a = m.M
	b6 = 0
	D = b4
	E = b6
	F = b6
	G = b5
	goto h
aD:
	b4 = c
	b5 = f
	goto I
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		h = b
		o = p
		goto c
	}
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	aG = bz
	ag = b
	aH = p
	ah = p
	goto D
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bo, db)
	a = m.M
	if dc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[144])))
	df = m.Env.PyObject_GetOptionalAttr(m, de, ac, b+96)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp != 0 {
		l = bp
		goto J
	}
	ax = 0
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != ax {
		D = c
		E = ax
		F = 0
		G = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dh = m.G1
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+71259, b)
	a = m.M
	D = c
	E = ax
	F = 0
	G = f
	goto h
aA:
	do = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	s = do
	goto aB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bE = 0
	e = m.Env.PyNumber_Negative(m, s)
	a = m.M
	if e == 0 {
		ay = s
		az = 0
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aF:
	bI = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[125])))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[142])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ad, dq)
	a = m.M
	if C == 0 {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
P:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aH
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	t = dE
aI:
	if t != 0 {
		goto aJ
	}
	q = c
	H = c
	I = e
	J = n
	r = f
	K = bE
	goto i
aG:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bK, ds)
	a = m.M
	if dt == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[144])))
	dw = m.Env.PyObject_GetOptionalAttr(m, dv, ad, b+96)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != 0 {
		n = bL
		goto P
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		dy = m.G1
		dz = m.G11
		dA = *(*int32)(unsafe.Add(a, uint32(dz)))
		dB = m.Env.PyErr_Format(m, dA, dy+71259, b+16)
		a = m.M
		ay = c
		az = e
		goto u
	}
aL:
	ay = c
	az = e
	goto u
aH:
	dF = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	t = dF
	goto aI
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bQ = 0
	bR = Fn8923(m, c, t)
	a = m.M
	if !(bQ <= bR) {
		q = c
		H = c
		I = e
		J = bQ
		r = f
		K = t
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if bR == 0 {
		goto aM
	}
	bU = 0
	bV = Fn8923(m, c, e)
	a = m.M
	if bU <= bV {
		goto aN
	}
	q = c
	H = c
	I = e
	J = bU
	r = f
	K = 0
	goto i
a:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd == dH {
		j = c
		k = f
		goto av
	}
	goto aD
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if bV == 0 {
		goto a
	}
	dG = m.Env.PyDict_SetItem(m, p, f, c)
	a = m.M
	if dG != 0 {
		goto K
	}
	goto a
	goto a
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cd, b, aC, Q, aD, ah, aE, ai, aF, aj, aG, ce, cf, ak, aH int32
	var al, aI, am, aJ, R, cg, ch, ci, cj, ck, aK, aL, an, ao, cl, ap int32
	var aq, v, w, cm, cn, co, cp, aM, cq, x, d, aN, cr, cs, aO, ct int32
	var cu, cv, e, cw, E, cx, cy, ar, cz, cA, cB, aP, n, cC, cD, cE int32
	var cF, cG, as, aQ, aR, aS, cH, F, aT, aU, aV, aW, cI, cJ, aX, aY int32
	var aZ, a0, a1, cK, cL, a2, cM, cN, cO, o, a3, cP, cQ, a4, cR, cS int32
	var cT, h, a5, a6, cU, G, cV, cW, cX, at, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, a7, a8, a9, s, ba, bb, c, c6, bc, c7, bd, c8, c9, f int32
	var da, H, db, dc, au, dd, de, df, be, p, dg, dh, di, dj, dk, av int32
	var bf, bg, bh, dl, I, bi, bj, bk, bl, dm, dn, bm, t, bn, bo, bp int32
	var bq, do, dp, dq, g, br, dr, bs, ds, bt, dt, du, q, dv, bu, dw int32
	var bv, dx, dy, i, bw, bx, dz, dA, dB, dC, by, bz, bA, bB, bC, bD int32
	var dD, dE, dF, J, bE, dG, dH, dI, dJ, bF, bG, bH, bI, dK, dL, dM int32
	var K, bJ, bK, bL, S, T, U, V, bM, bN, aw, ax, ay, y, z, A int32
	var B, bO, bP, bQ, bR, bS, bT, bU, bV, j, k, l, bW, u, C, D int32
	var dN, az, aA, W, X, bX, L, N, Y, Z, bY, bZ, r, aa, b0, b1 int32
	var ab, b2, b3, ac, b4, b5, O, ad, dO, dP, dQ, ae, b6, b7, af, b8 int32
	var b9, ag, ca, cb, cc, P int32
	var dR, dS int64
	_, _ = ci, dQ
	aB = 0
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	if l3 == aB {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto w
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 71060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, R+124398, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	cc = m.G1
	Fn8736(m, cc+71020, 1917, cc+3760)
	a = m.M
	P = 0
e:
	m.G0 = b + 96
	return P
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 71060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27538
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+124398, b+32)
	a = m.M
	goto c
V:
	O = w + 2
	goto b
W:
	O = w + 3
	goto b
X:
	O = l2 + ao
	goto b
f:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = m.G16
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[137])))
	if aN == cr {
		goto Y
	}
	ct = m.G35
	if aN != ct {
		goto Z
	}
Y:
	cu = Fn8894(m, d, aO)
	a = m.M
	e = cu
aa:
	if e != 0 {
		goto ab
	}
	bU = 1934
ac:
	bV = 0
	j = bV
	k = bV
	l = bU
a:
	bW = m.G1
	Fn8736(m, bW+71020, l, bW+3760)
	a = m.M
	u = j
	C = k
	D = 0
g:
	if u == 0 {
		L = C
		N = D
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	az = dN
	aA = u
	W = C
	X = D
ad:
	if 1073741823 < az {
		L = W
		N = X
		goto s
	}
	bX = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bX
	if bX != 0 {
		L = W
		N = X
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	L = W
	N = X
s:
	if L == 0 {
		r = N
		goto h
	}
	Y = L
	Z = N
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		r = Z
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		r = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		P = r
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		P = r
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		P = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = r
	goto e
z:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		aq = l2
		goto af
	}
	an = b + 80 + l2<<2
	ao = 0
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if cl == 0 {
		goto X
	}
	ap = ao + 1
	if aL^ap != 3 {
		an = an + 4
		ao = ap
		goto ag
	}
	aq = l2 + ap
af:
	if uint32(l2) < 3 {
		goto f
	}
	v = b + 80 + aq<<2
	w = aq
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if cm == 0 {
		O = w
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cn != 0 {
		goto ai
	}
	O = w + 1
	goto b
S:
	cj = m.G1
	ck = Fn8873(m, l3, aD, b+64, b+80, l2, Q, cj+71060)
	a = m.M
	if ck < 0 {
		goto c
	}
	goto z
w:
	if l2 != 3 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto f
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ce = m.G1
	cf = Fn8873(m, l3, aD, b+64, b+80, l2, Q, ce+71060)
	a = m.M
	if cf < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	goto x
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	goto y
ai:
	co = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if co == 0 {
		goto V
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cp == 0 {
		goto W
	}
	aM = w + 4
	if aM != 3 {
		v = v + 16
		w = aM
		goto ah
	}
	goto f
Z:
	cv = m.Env.PyObject_GetItem(m, d, aO)
	a = m.M
	e = cv
	goto aa
ab:
	cw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[148])))
	cx = m.G5
	if E != cx {
		goto ap
	}
	cy = m.G5
	if e != cy {
		goto i
	}
	F = 1
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if F == 0 {
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	aW = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483645), aX)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aY != 0 {
		c = aY
		goto k
	}
	j = 0
	k = aX
	l = 1935
	goto a
C:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	j = bR
	k = bS
	l = bT
	goto a
l:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		j = z
		k = A
		l = B
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		j = z
		k = A
		l = B
		goto a
	}
	bQ = y
	bR = z
	bS = A
	bT = B
	goto C
v:
	y = aw
	z = 0
	A = ax
	B = ay
	goto l
as:
	cH = m.Env.PyUnicode_Equal(m, e, E)
	a = m.M
	F = base.B2i32(cH != 0)
	goto j
i:
	aP = 1934
	n = m.Env.PyObject_RichCompare(m, e, E, int32(2))
	a = m.M
	if n != 0 {
		goto at
	}
	aw = e
	ax = 0
	ay = aP
	goto v
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G10
	if ar == cz {
		goto i
	}
	cA = m.G26
	if ar != cA {
		goto au
	}
	if e != E {
		goto i
	}
	F = 1
	goto j
au:
	cB = m.G27
	if ar != cB {
		goto i
	}
	if e != E {
		goto as
	}
	F = 1
	goto j
at:
	cC = m.G18
	if n == cC {
		goto D
	}
	cD = m.G17
	if n == cD {
		goto D
	}
	cE = m.G5
	if n != cE {
		goto av
	}
D:
	cF = m.G18
	as = base.B2i32(n == cF)
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	aS = 0
	if as < aS {
		aw = e
		ax = aS
		ay = aP
		goto v
	}
	F = as
	goto j
av:
	cG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	as = cG
	goto aw
F:
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		j = T
		k = U
		l = V
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		j = T
		k = U
		l = V
		goto a
	}
	bQ = S
	bR = T
	bS = U
	bT = V
	goto C
k:
	c6 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[150])))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bd == 0 {
		goto ax
	}
	c8 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, x, bc)
	a = m.M
	f = c8
ay:
	if f != 0 {
		goto az
	}
	j = c
	k = 0
	l = 1939
	goto a
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G16
	cL = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[151])))
	if a1 == cK {
		goto aA
	}
	cM = m.G35
	if a1 != cM {
		goto aB
	}
aA:
	cN = Fn8894(m, d, a2)
	a = m.M
	o = cN
aC:
	if o != 0 {
		goto aD
	}
	bU = 1937
	goto ac
aB:
	cO = m.Env.PyObject_GetItem(m, d, a2)
	a = m.M
	o = cO
	goto aC
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cP = m.G16
	cQ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[137])))
	if a3 == cP {
		goto aE
	}
	cR = m.G35
	if a3 != cR {
		goto aF
	}
aE:
	cS = Fn8894(m, o, a4)
	a = m.M
	h = cS
aG:
	if h != 0 {
		goto aH
	}
	aw = o
	ax = 0
	ay = 1937
	goto v
aF:
	cT = m.Env.PyObject_GetItem(m, o, a4)
	a = m.M
	h = cT
	goto aG
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cU = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[152])))
	cV = m.G5
	if G != cV {
		goto aI
	}
	cW = m.G5
	cX = m.G17
	if h != cW {
		goto m
	}
	s = cX
n:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		c = s
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		c = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = s
	goto k
m:
	a8 = m.Env.PyObject_RichCompare(m, h, G, int32(3))
	a = m.M
	if a8 != 0 {
		s = a8
		goto n
	}
	a9 = 0
	S = h
	T = a9
	U = a9
	V = 1937
	goto F
aI:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G10
	if at == cY {
		goto m
	}
	cZ = m.G26
	if at != cZ {
		goto aJ
	}
	c0 = m.G17
	if h == G {
		s = c0
		goto n
	}
	goto m
aJ:
	c1 = m.G27
	if at != c1 {
		goto m
	}
	c2 = m.G17
	if h == G {
		s = c2
		goto n
	}
	c3 = m.G18
	c4 = m.G17
	c5 = m.Env.PyUnicode_Equal(m, h, G)
	a = m.M
	if c5 != 0 {
		goto aK
	}
	a7 = c3
aL:
	s = a7
	goto n
aK:
	a7 = c4
	goto aL
ax:
	c9 = m.Env.PyObject_GetAttr(m, x, bc)
	a = m.M
	f = c9
	goto ay
az:
	da = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[153])))
	db = m.G5
	if H != db {
		goto aM
	}
	dc = m.G5
	if f != dc {
		goto o
	}
	I = 1
p:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if I == 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
aO:
	bl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = 0
	t = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483646), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if t != 0 {
		goto aP
	}
	j = c
	k = bm
	l = 1940
	goto a
aQ:
	dl = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(dl != 0)
	goto p
o:
	be = 1939
	p = m.Env.PyObject_RichCompare(m, f, H, int32(2))
	a = m.M
	if p != 0 {
		goto aR
	}
	y = f
	z = c
	A = 0
	B = be
	goto l
aM:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G10
	if au == dd {
		goto o
	}
	de = m.G26
	if au != de {
		goto aS
	}
	if f != H {
		goto o
	}
	I = 1
	goto p
aS:
	df = m.G27
	if au != df {
		goto o
	}
	if f != H {
		goto aQ
	}
	I = 1
	goto p
aR:
	dg = m.G18
	if p == dg {
		goto J
	}
	dh = m.G17
	if p == dh {
		goto J
	}
	di = m.G5
	if p != di {
		goto aT
	}
J:
	dj = m.G18
	av = base.B2i32(p == dj)
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bh = 0
	if av < bh {
		y = f
		z = c
		A = bh
		B = be
		goto l
	}
	I = av
	goto p
aT:
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	av = dk
	goto aU
L:
	az = bK
	aA = c
	W = bL
	X = c
	goto ad
M:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bB == 0 {
		goto aV
	}
	dD = m.G5
	dE = m.G17
	dF = m.G18
	if t == dD {
		goto aW
	}
	J = dE
aX:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		u = c
		C = g
		D = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
	u = c
	C = g
	D = J
	goto g
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto aY
	}
	r = c
	goto h
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	do = m.G5
	dp = m.G18
	dq = m.G17
	if t == do {
		goto aZ
	}
	g = dp
a0:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
a1:
	dr = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[155])))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bt == 0 {
		goto a2
	}
	dt = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, x, bs)
	a = m.M
	q = dt
a3:
	if q != 0 {
		goto a4
	}
	j = c
	k = g
	l = 1941
	goto a
aZ:
	g = dq
	goto a0
a2:
	du = m.Env.PyObject_GetAttr(m, x, bs)
	a = m.M
	q = du
	goto a3
a4:
	dv = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[156])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bv == 0 {
		goto a5
	}
	dx = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, q, bu)
	a = m.M
	i = dx
a6:
	if i != 0 {
		goto a7
	}
	y = q
	z = c
	A = g
	B = 1941
	goto l
a5:
	dy = m.Env.PyObject_GetAttr(m, q, bu)
	a = m.M
	i = dy
	goto a6
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dz = m.G18
	if i == dz {
		goto Q
	}
	dA = m.G17
	if i == dA {
		goto Q
	}
	dB = m.G5
	if i != dB {
		goto a8
	}
Q:
	dC = m.G18
	bB = base.B2i32(i == dC)
	goto M
a8:
	by = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= by {
		bB = by
		goto M
	}
	S = i
	T = c
	U = g
	V = 1941
	goto F
aY:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	bK = bA
	bL = 0
	goto L
aV:
	dG = m.G18
	if c == dG {
		goto R
	}
	dH = m.G17
	if c == dH {
		goto R
	}
	dI = m.G5
	if c != dI {
		goto a9
	}
R:
	dJ = m.G18
	bG = base.B2i32(c == dJ)
ba:
	if bG != 0 {
		goto bb
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto bc
	}
	Y = g
	Z = c
	goto ae
aW:
	J = dF
	goto aX
a9:
	bF = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto ba
	}
	j = c
	k = g
	l = 1944
	goto a
bb:
	dK = m.G5
	dL = m.G17
	dM = m.G18
	if t == dK {
		goto bd
	}
	K = dL
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		u = c
		C = g
		D = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
	u = c
	C = g
	D = K
	goto g
bc:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	bK = bI
	bL = g
	goto L
bd:
	K = dM
	goto be
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, co, b, aC, N, aD, ae, aE, af, aF, ag, aG, cp, cq, ah, aH int32
	var ai, aI, aj, aJ, O, cr, cs, ct, cu, cv, aK, aL, ak, al, cw, am int32
	var an, w, x, cx, cy, cz, cA, aM, cB, aN, c, P, f, cC, aO, cD int32
	var cE, y, cF, cG, aP, aQ, aR, cH, Q, cI, ao, j, cJ, cK, d, B int32
	var aS, aT, aU, aV, cL, ap, cM, C, aW, aX, cN, cO, cP, aY, e, aZ int32
	var cQ, a0, cR, a1, cS, cT, s, aq, cU, cV, D, E, a2, a3, ar, as int32
	var a4, a5, k, R, i, S, cW, t, a6, at, a7, a8, a9, ba, bb, bc int32
	var bd, be, au, bf, bg, bh, g, av, bi, bj, bk, bl, bm, cX, cY, cZ int32
	var c0, u, aw, bn, bo, bp, bq, c1, c2, ax, ay, br, bs, bt, bu, bv int32
	var F, z, bw, bx, by, bz, bA, bB, bC, bD, bE, c3, c4, G, H, bF int32
	var bG, az, aA, bH, bI, l, v, T, U, I, bJ, bK, bL, bM, bN, c5 int32
	var c6, V, bO, bP, bQ, bR, bS, bT, bU, A, bV, J, n, o, p, q int32
	var r, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, W, b9 int32
	var ca, h, X, cb, cc, Y, cd, ce, Z, cf, cg, K, aa, c7, c8, c9 int32
	var ab, ch, ci, ac, cj, ck, ad, cl, cm, cn, L int32
	var da, db int64
	_, _ = ct, c9
	aB = 0
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	if l3 == aB {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto x
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+124398, b)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cn = m.G1
	Fn9626(m, cn+107904, 3108, cn+2429)
	a = m.M
	L = 0
h:
	m.G0 = b + 96
	return L
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aa+124398, b+32)
	a = m.M
	goto f
W:
	K = x + 2
	goto b
X:
	K = x + 3
	goto b
Y:
	K = l2 + al
	goto b
i:
	cB = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[159])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aO == 0 {
		goto Z
	}
	cD = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	y = cD
aa:
	if y != 0 {
		goto ab
	}
	A = 3109
c:
	bV = m.G1
	Fn9626(m, bV+107904, A, bV+2429)
	a = m.M
	h = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		L = h
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		L = h
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		L = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = h
	goto h
A:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		an = l2
		goto ac
	}
	ak = b + 80 + l2<<2
	al = 0
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cw == 0 {
		goto Y
	}
	am = al + 1
	if aL^am != 3 {
		ak = ak + 4
		al = am
		goto ad
	}
	an = l2 + am
ac:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 80 + an<<2
	x = an
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if cx == 0 {
		K = x
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cy != 0 {
		goto af
	}
	K = x + 1
	goto b
T:
	cu = m.G1
	cv = Fn9730(m, l3, aD, b+64, b+80, l2, N, cu+109564)
	a = m.M
	if cv < 0 {
		goto f
	}
	goto A
x:
	if l2 != 3 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	cp = m.G1
	cq = Fn9730(m, l3, aD, b+64, b+80, l2, N, cp+109564)
	a = m.M
	if cq < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto A
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto y
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto z
af:
	cz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cz == 0 {
		goto W
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cA == 0 {
		goto X
	}
	aM = x + 4
	if aM != 3 {
		w = w + 16
		x = aM
		goto ae
	}
	goto i
Z:
	cE = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	y = cE
	goto aa
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		h = W
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		h = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = W
	goto a
d:
	b8 = m.G1
	Fn9626(m, b8+107904, 3112, b8+2429)
	a = m.M
	W = 0
	goto B
e:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if o == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if p == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
D:
	J = 0
	n = J
	o = J
	p = J
	q = J
	r = J
	goto e
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if cG&268435456 == 0 {
		goto am
	}
	aR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	Q = 3110
	cI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	ao = 0
	j = Fn9609(m, cI, b+64, 1, ao, ao)
	a = m.M
	if j == ao {
		A = Q
		goto c
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[160])))
	d = Fn9610(m, j, cK)
	a = m.M
	if d == 0 {
		goto an
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	if B == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ao:
	aV = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[162])))
	ap = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[163])))
	cM = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ap, cM)
	a = m.M
	if C == 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		e = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	e = C
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
aq:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[159])))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto ar
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, f, a0)
	a = m.M
	s = cS
as:
	if s != 0 {
		goto at
	}
	aq = 0
	n = d
	o = e
	p = aq
	q = aq
	r = aq
	goto e
an:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		A = Q
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		A = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = Q
	goto c
am:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = m.G12
	if c3 == c4 {
		goto av
	}
	l = 0
	v = c
	T = b + 68
	U = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	I = Fn9612(m, v, T, U)
	a = m.M
	if l == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if I != 0 {
		goto aw
	}
	A = 3114
	goto c
ap:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ax
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aX, cO)
	a = m.M
	if cP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aY = Fn9629(m, ap)
	a = m.M
	if aY == 0 {
		goto D
	}
	e = aY
	goto G
ar:
	cT = m.Env.PyObject_GetAttr(m, f, a0)
	a = m.M
	s = cT
	goto as
at:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G12
	if cU == cV {
		goto ay
	}
	k = d
	R = b + 68
	i = 0
	S = -2147483648
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[164])))
	if t == 0 {
		bf = k
		bg = s
		bh = i
		goto az
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a6 + 1
aA:
	at = m.Env.PyObject_Vectorcall(m, k, R, S, t)
	a = m.M
	if i == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if at != 0 {
		goto aB
	}
	au = 0
	bf = au
	bg = au
	bh = au
az:
	n = bf
	o = e
	p = bg
	q = 0
	r = bh
	goto e
ay:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
aD:
	ar = 1
	as = b + 64
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		k = D
		R = as
		i = E
		S = ar
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		k = D
		R = as
		i = E
		S = ar
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = D
	R = as
	i = E
	S = ar
	goto u
aB:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		av = 0
		n = av
		o = e
		p = av
		q = at
		r = av
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bl == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bm == 0 {
		goto L
	}
	cX = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	u = cX
M:
	if u != 0 {
		goto aF
	}
	aw = 0
	n = g
	o = e
	p = aw
	q = aw
	r = aw
	goto e
L:
	if bk == 0 {
		goto aG
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if cY != 0 {
		cZ = Fn9634(m, e, g)
		a = m.M
		u = cZ
		goto M
	}
aG:
	c0 = Fn9635(m, e, g)
	a = m.M
	u = c0
	goto M
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G12
	if c1 == c2 {
		goto aH
	}
	bv = b + 68
	F = c
	z = 0
	bw = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bx = Fn9612(m, F, bv, bw)
	a = m.M
	if z == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	if bx != 0 {
		W = bx
		goto B
	}
	goto d
aH:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bv = b + 64
	F = ax
	z = ay
	bw = 2
	goto aI
av:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
aM:
	az = 2
	aA = b + 64
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		l = H
		v = G
		T = aA
		U = az
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		l = H
		v = G
		T = aA
		U = az
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = H
	v = G
	T = aA
	U = az
	goto s
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	V = m.Env.PyObject_VectorcallMethod(m, c6, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if V != 0 {
		goto aO
	}
	bQ = m.G1
	Fn9626(m, bQ+107904, 3115, bQ+2429)
	a = m.M
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		h = V
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		h = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = V
	goto a
}
func Fn10219(m *base.Module) int32 {
	a := m.M
	var aF, b, R, c, u, aG, aH, aI, aJ, aK, S, v, aL, aM, aN, aO int32
	var aP, T, w, aQ, aR, aS, aT, aU, U, x, aV, aW, aX, aY, aZ, V int32
	var y, a0, a1, a2, a3, a4, W, z, a5, a6, a7, a8, a9, X, A, ba int32
	var bb, bc, bd, be, Y, B, bf, bg, bh, bi, bj, Z, C, bk, bl, bm int32
	var bn, bo, aa, g, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, p, by int32
	var bz, bA, bB, bC, bD, ac, q, bE, bF, bG, bH, bI, bJ, ad, r, bK int32
	var bL, bM, bN, bO, bP, ae, D, bQ, bR, bS, bT, bU, af, k, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, ag, l, b3, b4, ah, b5, L, b6, b7, b8 int32
	var ai, E, b9, ca, cb, cc, cd, aj, f, ce, cf, cg, ch, ci, ak, cj int32
	var ck, cl, cm, al, h, cn, co, cp, cq, cr, cs, ct, cu, cv, am, i int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, an, F, cF, cG, cH, cI, cJ int32
	var ao, G, cK, cL, cM, cN, cO, ap, H, cP, cQ, cR, cS, cT, aq, s int32
	var cU, cV, cW, cX, cY, cZ, ar, I, c0, c1, c2, c3, c4, as, j, c5 int32
	var c6, c7, c8, N, c9, da, db, dc, at, d, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, O, do, dp, dq, dr, au, n, ds, dt, du, dv int32
	var dw, dx, dy, dz, av, o, dA, dB, dC, dD, dE, dF, dG, aw, t, dH int32
	var dI, dJ, dK, dL, dM, ax, e, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, ay, J, d0, d1, d2, d3, d4, az, aA, aB, P, aC int32
	var Q, aD, aE, K int32
	var d5, d6 int64
	aF = m.G0
	b = aF - 192
	m.G0 = b
	R = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = R
		goto b
	}
	u = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	S = Fn10249(m, b+124, b+128, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	T = Fn10249(m, b+120, b+128, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168])))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	U = Fn10249(m, b+116, b+128, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	V = Fn10249(m, b+112, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181]))) = V
	if V == 0 {
		goto a
	}
	y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	W = Fn10249(m, b+108, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186]))) = W
	if W == 0 {
		goto a
	}
	z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	X = Fn10249(m, b+104, b+128, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189]))) = X
	if X == 0 {
		goto a
	}
	A = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169])))
	be = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	Y = Fn10249(m, b+100, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191]))) = Y
	if Y == 0 {
		goto a
	}
	B = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	Z = Fn10249(m, b+96, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194]))) = Z
	if Z == 0 {
		goto a
	}
	C = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169])))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	aa = Fn10249(m, b+92, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	ab = Fn10249(m, b+88, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	ac = Fn10249(m, b+84, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	ad = Fn10249(m, b+80, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	ae = Fn10249(m, b+76, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219]))) = ae
	if ae == 0 {
		goto a
	}
	D = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221])))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	af = Fn10249(m, b+72, b+128, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223]))) = af
	if af == 0 {
		goto a
	}
	k = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	ag = Fn10249(m, b+68, b+128, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234])))
	ai = Fn10249(m, b+64, b+128, b7, ah, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235]))) = ai
	if ai == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238])))
	aj = Fn10249(m, b+60, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ci
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	al = Fn10249(m, b+56, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	am = Fn10249(m, b+52, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	an = Fn10249(m, b+48, b+128, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256]))) = an
	if an == 0 {
		goto a
	}
	F = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	cI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[259])))
	ao = Fn10249(m, b+44, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[260]))) = ao
	if ao == 0 {
		goto a
	}
	G = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[168])))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	ap = Fn10249(m, b+40, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[264]))) = ap
	if ap == 0 {
		goto a
	}
	H = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	aq = Fn10249(m, b+36, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268]))) = aq
	if aq == 0 {
		goto a
	}
	s = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	ar = Fn10249(m, b+32, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[275])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[276])))
	as = Fn10249(m, b+28, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[277]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	at = Fn10249(m, b+24, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281]))) = at
	if at == 0 {
		goto a
	}
	d = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	au = Fn10249(m, b+20, b+128, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288]))) = au
	if au == 0 {
		goto a
	}
	n = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	av = Fn10249(m, b+16, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292]))) = av
	if av == 0 {
		goto a
	}
	o = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	aw = Fn10249(m, b+12, b+128, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298]))) = aw
	if aw == 0 {
		goto a
	}
	t = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[168])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	ax = Fn10249(m, b+8, b+128, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302]))) = ax
	if ax == 0 {
		goto a
	}
	e = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	ay = Fn10249(m, b+4, b+128, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[168])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[313])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[314])))
	az = Fn10249(m, b, b+128, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[315]))) = az
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		K = 0
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	P = 0
	if aB == P {
		aE = P
		goto c
	}
	K = P
b:
	m.G0 = b + 192
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aE
	goto b
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		K = R
		goto b
	}
	Q = -1
	aD = aC + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		K = Q
		goto b
	}
	aE = Q
	goto c
}
