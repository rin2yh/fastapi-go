//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p99"
	"unsafe"
)

func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107542
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106922, b+32)
	a = m.M
c:
	ce = m.G1
	Fn780(m, ce+6732, 1228, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn780(m, b4+6732, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	k = Fn769(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 1236
	goto a
g:
	aN = m.G1
	Fn780(m, aN+6732, 1234, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn772(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn783(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn927(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+6759, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107542
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106922, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 1235
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn780(m, b1+6732, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 1240
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 1241
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71878, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+29047, b)
	a = m.M
	Z = l
	ar = 1237
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 1238
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 1236
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[6])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 1237
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn772(m, s, V, W)
	a = m.M
	Fn746(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 1236
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn815(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 1236
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 1239
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn772(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn772(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 1242
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn783(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn783(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107542
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106922, b+32)
	a = m.M
c:
	ce = m.G1
	Fn780(m, ce+5816, 2318, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn780(m, b4+5816, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	k = Fn769(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2329
	goto a
g:
	aN = m.G1
	Fn780(m, aN+5816, 2327, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn772(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn783(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn927(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+5843, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 5843
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107542
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106922, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2328
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn780(m, b1+5816, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2333
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2334
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71878, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+29047, b)
	a = m.M
	Z = l
	ar = 2330
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2331
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2329
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[12])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2330
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn772(m, s, V, W)
	a = m.M
	Fn746(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2329
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn815(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2329
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2332
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn772(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn772(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2335
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn783(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn783(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107542
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106922, b+32)
	a = m.M
c:
	ce = m.G1
	Fn780(m, ce+5853, 2360, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn780(m, b4+5853, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	k = Fn769(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2371
	goto a
g:
	aN = m.G1
	Fn780(m, aN+5853, 2369, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn772(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn783(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn927(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+5880, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 5880
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107542
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106922, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2370
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn780(m, b1+5853, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2375
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2376
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71878, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+29047, b)
	a = m.M
	Z = l
	ar = 2372
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2373
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2371
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[15])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2372
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn772(m, s, V, W)
	a = m.M
	Fn746(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2371
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn815(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2371
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2374
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn772(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn772(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2377
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn783(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn783(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107542
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106922, b+32)
	a = m.M
c:
	ce = m.G1
	Fn780(m, ce+5893, 2402, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn780(m, b4+5893, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	k = Fn769(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2412
	goto a
g:
	aN = m.G1
	Fn780(m, aN+5893, 2410, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn772(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn783(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn927(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+5920, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 5920
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107542
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106922, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2411
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn780(m, b1+5893, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2416
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2417
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71878, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+29047, b)
	a = m.M
	Z = l
	ar = 2413
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2414
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2412
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2413
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn772(m, s, V, W)
	a = m.M
	Fn746(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2412
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn815(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2412
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2415
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn772(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn772(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2418
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn783(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn783(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, aa, cf, x, ab, K, ac, L, ad, cg, ch, N, ae, O, af int32
	var y, ci, cj, ck, cl, cm, ag, P, Q, ah, cn, ai, aj, R, q, r int32
	var co, cp, cq, cr, ak, cs, al, S, c, ct, am, cu, cv, g, an, ao int32
	var cw, cx, z, ap, T, aq, ar, as, at, au, av, cy, cz, aw, cA, cB int32
	var ax, ay, az, aA, cC, aB, cD, aC, cE, cF, h, aD, aE, aF, cG, cH int32
	var A, aG, U, aH, aI, aJ, aK, aL, cI, aM, cJ, aN, cK, cL, i, aO int32
	var aP, aQ, cM, cN, e, aR, V, aS, aT, aU, cO, aV, cP, aW, cQ, cR int32
	var j, aX, aY, aZ, cS, cT, B, a0, W, a1, a2, a3, a4, a5, cU, a6 int32
	var cV, a7, cW, cX, k, a8, a9, ba, cY, cZ, C, bb, X, bc, bd, be int32
	var bf, bg, bh, l, bi, bj, c0, c1, f, bk, Y, bl, bm, bn, c2, c3 int32
	var c4, c5, bo, bp, bq, br, c6, bs, c7, bt, c8, c9, d, bu, bv, da int32
	var db, bw, dc, bx, dd, de, df, by, dg, s, dh, di, D, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, dj, dk, E, bI, bJ, n, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, Z, bV, bW, bX, bY, bZ, b0, t, b1 int32
	var u, b2, b3, p, b4, o, F, b5, b6, G, b7, b8, v, H, dl, dm int32
	var dn, I, b9, ca, J, cb, cc, cd, w int32
	var do int64
	_, _ = ck, dn
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	do = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	if l3 == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
	}
	if x == 0 {
		goto s
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto t
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, y+106922, b)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	cd = m.G1
	Fn1914(m, cd+57337, 102, cd+2217)
	a = m.M
	w = 0
h:
	m.G0 = b + 80
	return w
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 57370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29282
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, H+106922, b+32)
	a = m.M
	goto f
M:
	v = q + 2
	goto d
N:
	v = q + 3
	goto d
i:
	cs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[22])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if am == 0 {
		goto O
	}
	cu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = cu
P:
	an = 104
	if g == 0 {
		p = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	z = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto k
	}
	T = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		ar = T
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq
R:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if z == 0 {
		p = an
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	av = 105
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
	aw = m.Env.PySequence_Contains(m, S, cz)
	a = m.M
	if aw < 0 {
		p = av
		goto a
	}
	if aw != 0 {
		goto v
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[25])))
	ax = m.Env.PySequence_Contains(m, S, cB)
	a = m.M
	if ax < 0 {
		p = av
		goto a
	}
	if ax != 0 {
		goto v
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		o = ay
		goto e
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	o = aA
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		w = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		w = o
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		w = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = o
	goto h
w:
	ag = (2 - l2) & 3
	if ag == 0 {
		R = l2
		goto S
	}
	P = l2
	Q = b + 72 + l2<<2
	ah = ag
T:
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cn == 0 {
		v = P
		goto d
	}
	ai = P + 1
	aj = ah + -1
	if aj != 0 {
		P = ai
		Q = Q + 4
		ah = aj
		goto T
	}
	R = ai
S:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = R
	r = b + 72 + R<<2
U:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if co == 0 {
		v = q
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cp != 0 {
		goto V
	}
	v = q + 1
	goto d
J:
	cl = m.G1
	cm = Fn2001(m, l3, ab, b+56, b+72, l2, x, cl+57370)
	a = m.M
	if cm < 0 {
		goto f
	}
	goto w
s:
	if l2 != 2 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto i
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cg = m.G1
	ch = Fn2001(m, l3, ab, b+56, b+72, l2, x, cg+57370)
	a = m.M
	if ch < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto t
V:
	cq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cq == 0 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cr == 0 {
		goto N
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto U
	}
	goto i
O:
	cv = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = cv
	goto P
a:
	b4 = m.G1
	Fn1914(m, b4+57337, p, b4+2217)
	a = m.M
	o = 0
	goto e
v:
	cC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[22])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aC == 0 {
		goto aa
	}
	cE = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	h = cE
ab:
	aD = 110
	if h == 0 {
		p = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
ac:
	aF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	A = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto m
	}
	U = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		aI = U
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH
ad:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if A == 0 {
		p = aD
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	cI = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aN == 0 {
		goto ae
	}
	cK = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	i = cK
af:
	aO = 111
	if i == 0 {
		p = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto n
	}
	V = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		aT = V
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS
ah:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if e == 0 {
		p = aO
		goto a
	}
	cO = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[22])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aW == 0 {
		goto ai
	}
	cQ = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	j = cQ
aj:
	aX = 112
	if j == 0 {
		n = aX
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
ak:
	aZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	B = m.Env.PyObject_VectorcallMethod(m, cT, b+56, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	W = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		a2 = W
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1
al:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if B == 0 {
		n = aX
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[22])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a7 == 0 {
		goto am
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	k = cW
an:
	a8 = 113
	if k == 0 {
		n = a8
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
ao:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	C = m.Env.PyObject_VectorcallMethod(m, cZ, b+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto p
	}
	X = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		bd = X
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc
ap:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if C == 0 {
		n = a8
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	bh = 119
	l = Fn2018(m, e, -1, 1)
	a = m.M
	if l == 0 {
		n = bh
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
aq:
	bj = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = m.Env.PyObject_VectorcallMethod(m, c1, b+56, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto q
	}
	Y = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		bm = Y
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl
ar:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if f == 0 {
		n = bh
		goto b
	}
	c2 = m.G26
	if f == c2 {
		goto A
	}
	c3 = m.G14
	if f == c3 {
		goto A
	}
	c4 = m.G5
	if f != c4 {
		goto as
	}
A:
	c5 = m.G26
	bp = base.B2i32(f == c5)
at:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if bp != 0 {
		goto r
	}
	c6 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[22])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bt == 0 {
		goto au
	}
	c8 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	d = c8
av:
	bu = 120
	if d == 0 {
		n = bu
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aw:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G11
	if da != db {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bw <= dc>>1 {
		goto ay
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bx
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(dd+bx<<2)))
	by = de
az:
	s = by
aA:
	if s == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, di, b+56, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto D
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if D == 0 {
		n = bu
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if E != 0 {
		goto aD
	}
	n = 121
b:
	bK = m.G1
	Fn1914(m, bK+57337, n, bK+2217)
	a = m.M
aE:
	u = 0
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		o = u
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		o = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = u
	goto e
aa:
	cF = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	h = cF
	goto ab
ae:
	cL = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	i = cL
	goto af
ai:
	cR = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	j = cR
	goto aj
c:
	b1 = m.G1
	Fn1914(m, b1+57337, t, b1+2217)
	a = m.M
	goto aE
H:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	t = bZ
	goto c
aB:
	bT = 120
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		t = bT
		goto c
	}
	Z = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		bW = Z
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		t = bT
		goto c
	}
	bW = bV
aF:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	bY = 120
	if bX != 0 {
		t = bY
		goto c
	}
	bZ = bY
	b0 = d
	goto H
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		t = 119
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	bS = 119
	if bR == 0 {
		bZ = bS
		b0 = f
		goto H
	}
	t = bS
	goto c
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		u = bN
		goto G
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	u = bP
	goto G
am:
	cX = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	k = cX
	goto an
as:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bo < 0 {
		goto aG
	}
	bp = bo
	goto at
au:
	c9 = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	d = c9
	goto av
ax:
	dg = Fn2009(m, e)
	a = m.M
	s = dg
	goto aA
ay:
	df = Fn2008(m, e)
	a = m.M
	by = df
	goto az
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bJ, c, bK, L, N, W, bL, bM, t, B, bN, bO, bP, C, X int32
	var b, bQ, Y, bR, Z, bS, D, bT, bU, bV, aa, ab, bW, g, bX, bY int32
	var bZ, b0, ac, ad, ae, af, ag, E, ah, b1, b2, ai, aj, ak, b3, al int32
	var b4, am, b5, b6, k, b7, u, an, b8, b9, ao, ap, aq, ar, as, at int32
	var au, d, ca, av, cb, aw, cc, cd, h, O, ce, cf, cg, ch, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, ci, aG, cj, aH, ck, cl, i, aI, aJ int32
	var cm, cn, f, aK, P, aL, aM, aN, co, y, cp, cq, Q, cr, cs, ct int32
	var aO, o, cu, cv, cw, cx, cy, R, aP, aQ, cz, z, aR, aS, aT, aU int32
	var cA, cB, F, aV, aW, aX, aY, cC, aZ, cD, a0, cE, cF, j, cG, cH int32
	var cI, cJ, a1, a2, a3, a4, cK, a5, cL, a6, cM, cN, r, a7, l, G int32
	var a8, a9, cO, cP, H, ba, S, bb, bc, bd, be, bf, cQ, bg, cR, bh int32
	var cS, cT, e, cU, cV, bi, I, bj, cW, cX, cY, cZ, J, bk, bl, bm int32
	var bn, c0, bo, c1, bp, c2, c3, bq, c4, br, c5, bs, c6, c7, bt, bu int32
	var bv, bw, bx, by, n, bz, s, p, v, bA, bB, bC, T, w, x, bD int32
	var bE, U, bF, q, K, bG, bH, bI, A int32
	var c8 int64
	_, _ = bP, bV
	V = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	bK = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c8
	if l3 == V {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 72722
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 107542
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+106922, c)
	a = m.M
c:
	bI = m.G1
	Fn1914(m, bI+72694, 197, bI+2217)
	a = m.M
	A = 0
f:
	m.G0 = c + 64
	return A
r:
	if g != 0 {
		goto T
	}
	U = 198
s:
	bF = m.G1
	Fn1914(m, bF+72694, U, bF+2217)
	a = m.M
	q = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K == 0 {
		A = q
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		A = q
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = q
	goto f
U:
	bW = m.Env.PyObject_GetAttr(m, b, Y)
	a = m.M
	g = bW
	goto r
V:
	if t == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
k:
	bQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if Z == 0 {
		goto U
	}
	bS = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, b, Y)
	a = m.M
	g = bS
	goto r
p:
	if l2 != 1 {
		goto S
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	b = C
	goto k
q:
	bL = m.G1
	bM = Fn2001(m, l3, l1+l2<<2, c+56, c+52, l2, L, bL+72722)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < 0 {
		goto V
	}
	if l2 != 0 {
		b = t
		goto k
	}
	if t != 0 {
		b = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 72722
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 107542
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, B+106922, c+32)
	a = m.M
	goto c
R:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	goto q
T:
	bX = m.G26
	if g == bX {
		goto t
	}
	bY = m.G14
	if g == bY {
		goto t
	}
	bZ = m.G5
	if g != bZ {
		goto Y
	}
t:
	b0 = m.G26
	ae = base.B2i32(g == b0)
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 0 {
		goto aa
	}
	if 1073741823 < E {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
ab:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	ai = m.Env.PyObject_VectorcallMethod(m, b2, c+56, int32(-2147483647), ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if ai != 0 {
		d = ai
		goto w
	}
	U = 199
	goto s
g:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		q = x
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		q = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	goto d
b:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bC = m.G1
	Fn1914(m, bC+72694, v, bC+2217)
	a = m.M
	T = 0
	if s == T {
		q = T
		goto d
	}
	w = s
	x = T
	goto g
Y:
	ac = 0
	ad = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ac <= ad {
		ae = ad
		goto Z
	}
	s = ac
	p = g
	v = 198
	goto b
y:
	w = d
	x = 0
	goto g
a:
	bz = m.G1
	Fn1914(m, bz+72694, n, bz+2217)
	a = m.M
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aD == 0 {
		goto e
	}
	ci = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37])))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aH == 0 {
		goto ac
	}
	ck = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	i = ck
ad:
	if i == 0 {
		n = O
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
ae:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	f = m.Env.PyObject_VectorcallMethod(m, cn, c+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto l
	}
	P = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		aM = P
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if f == 0 {
		n = O
		goto a
	}
	co = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[39])))
	cp = m.G5
	if y != cp {
		goto ag
	}
	cq = m.G5
	if f != cq {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if z == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ah:
	aU = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cB, c+56, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if F != 0 {
		goto ai
	}
	n = 203
	goto a
D:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto E
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
E:
	if k == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aC = m.G1
	Fn1914(m, aC+72694, 201, aC+2217)
	a = m.M
	q = 0
	goto d
w:
	ca = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aw == 0 {
		goto aj
	}
	cc = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, b, av)
	a = m.M
	h = cc
ak:
	O = 202
	if h == 0 {
		n = O
		goto a
	}
	ce = m.G26
	if h == ce {
		goto F
	}
	cf = m.G14
	if h == cf {
		goto F
	}
	cg = m.G5
	if h != cg {
		goto al
	}
F:
	ch = m.G26
	aD = base.B2i32(h == ch)
	goto z
aa:
	if 1073741823 < E {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
am:
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if am == 0 {
		goto an
	}
	b5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, al)
	a = m.M
	k = b5
ao:
	if k == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	b7 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	if u == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
ap:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	ao = m.Env.PyObject_VectorcallMethod(m, b9, c+56, int32(-2147483647), u)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto G
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto H
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto I
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if ao != 0 {
		d = ao
		goto w
	}
	U = 201
	goto s
an:
	b6 = m.Env.PyObject_GetAttr(m, b, al)
	a = m.M
	k = b6
	goto ao
aj:
	cd = m.Env.PyObject_GetAttr(m, b, av)
	a = m.M
	h = cd
	goto ak
al:
	ax = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ax {
		aD = ax
		goto z
	}
	s = d
	p = h
	v = 202
	goto b
e:
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto aq
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	j = cE
ar:
	if j != 0 {
		goto as
	}
	n = 204
	goto a
ac:
	cl = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	i = cl
	goto ad
at:
	cz = m.Env.PyUnicode_Equal(m, f, y)
	a = m.M
	z = base.B2i32(cz != 0)
	goto i
h:
	aO = 202
	o = m.Env.PyObject_RichCompare(m, f, y, int32(2))
	a = m.M
	if o == 0 {
		s = d
		p = f
		v = aO
		goto b
	}
	cu = m.G26
	if o == cu {
		goto J
	}
	cv = m.G14
	if o == cv {
		goto J
	}
	cw = m.G5
	if o != cw {
		goto au
	}
J:
	cx = m.G26
	R = base.B2i32(o == cx)
av:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto K
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if R < 0 {
		s = d
		p = f
		v = aO
		goto b
	}
	z = R
	goto i
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G25
	if Q == cr {
		goto h
	}
	cs = m.G27
	if Q != cs {
		goto aw
	}
	if f != y {
		goto h
	}
	z = 1
	goto i
aw:
	ct = m.G33
	if Q != ct {
		goto h
	}
	if f != y {
		goto at
	}
	z = 1
	goto i
au:
	cy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	R = cy
	goto av
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
aq:
	cF = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	j = cF
	goto ar
as:
	cG = m.G26
	if j == cG {
		goto L
	}
	cH = m.G14
	if j == cH {
		goto L
	}
	cI = m.G5
	if j != cI {
		goto ax
	}
L:
	cJ = m.G26
	a2 = base.B2i32(j == cJ)
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto M
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if a2 == 0 {
		goto n
	}
	cK = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[42])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if a6 == 0 {
		goto az
	}
	cM = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, a5)
	a = m.M
	r = cM
aA:
	a7 = 205
	if r == 0 {
		n = a7
		goto a
	}
	l = Fn2018(m, r, -1, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if l == 0 {
		goto aB
	}
	if 1073741823 < G {
		goto N
	}
	a8 = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a9 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	H = m.Env.PyObject_VectorcallMethod(m, cP, c+56, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto o
	}
	S = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		bc = S
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb
aD:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if H == 0 {
		n = a7
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	cQ = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[42])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bh == 0 {
		goto aE
	}
	cS = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	e = cS
aF:
	if e != 0 {
		goto aG
	}
	n = 206
	goto a
ax:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ay
	}
	s = d
	p = j
	v = 204
	goto b
aB:
	if 1073741823 < G {
		goto O
	}
	bx = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	by = m.G1
	Fn1914(m, by+72694, 205, by+2217)
	a = m.M
	goto y
az:
	cN = m.Env.PyObject_GetAttr(m, b, a5)
	a = m.M
	r = cN
	goto aA
aE:
	cT = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	e = cT
	goto aF
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G11
	if cU != cV {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi <= I {
		goto P
	}
	if I <= bi>>1 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I + 1
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cW+I<<2))) = d
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c0 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[37])))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bp == 0 {
		goto aJ
	}
	c2 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, b, bo, d)
	a = m.M
	bq = c2
aK:
	if 0 <= bq {
		goto aL
	}
	n = 207
	goto a
aH:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	if J != 0 {
		goto aM
	}
	s = d
	p = e
	v = 206
	goto b
P:
	cX = m.Env.PyList_Append(m, e, d)
	a = m.M
	if 0 <= cX {
		goto j
	}
	s = d
	p = e
	v = 206
	goto b
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
aJ:
	c3 = m.Env.PyObject_SetAttr(m, b, bo, d)
	a = m.M
	bq = c3
	goto aK
aL:
	c4 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[45])))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bs == 0 {
		goto aN
	}
	c6 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, b, br, d)
	a = m.M
	bt = c6
aO:
	if 0 <= bt {
		goto aP
	}
	n = 208
	goto a
aN:
	c7 = m.Env.PyObject_SetAttr(m, b, br, d)
	a = m.M
	bt = c7
	goto aO
aP:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		w = d
		x = bu
		goto g
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	w = d
	x = bw
	goto g
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, ad, cA, ae, af, aE, ag, aF, ah, aG, ai, aH, aj, cB, cC int32
	var aI, cD, aJ, cE, aK, ak, aL, cF, H, aM, al, aN, cG, aO, cH, aP int32
	var am, cI, I, cJ, cK, cL, J, aQ, aR, o, K, aS, aT, L, aU, aV int32
	var aW, N, aX, an, ao, ap, aq, aY, cM, aZ, cN, a0, ar, cO, O, a1 int32
	var as, cP, a2, cQ, a3, P, d, Q, R, a4, a5, cR, cS, i, cT, cU int32
	var c, s, a6, a7, cV, cW, a8, cX, a9, cY, p, cZ, ba, bb, bc, c0 int32
	var c1, c2, S, bd, be, T, bf, bg, U, bh, bi, bj, c3, at, c4, bk int32
	var c5, c6, bl, bm, au, V, bn, k, bo, c7, av, c8, t, bp, bq, c9 int32
	var da, db, br, g, dc, dd, aw, ax, bs, bt, bu, bv, u, bw, q, bx int32
	var by, f, bz, bA, bB, bC, bD, de, df, v, w, bE, bF, ay, az, bG int32
	var bH, W, j, h, X, dg, dh, l, bI, e, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, di, n, bT, dj, dk, Y, bU, bV, bW, bX, bY, x int32
	var y, z, A, bZ, b0, b1, b2, b3, b4, b5, b6, dl, dm, b7, b8, b9 int32
	var ca, cb, cc, cd, B, C, ce, aA, aB, aC, aD, cf, D, cg, E, ch int32
	var ci, cj, ck, cl, cm, cn, r, F, co, cp, Z, cq, cr, aa, cs, ct int32
	var ab, cu, cv, ac, cw, cx, G int32
	var cy, dn, do int64
	_, _, _ = cL, cZ, c2
	cz = m.G0
	b = cz - 112
	m.G0 = b
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	ad = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	dn = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58615
	cZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	ba = p + 7868
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto Y
	}
	bb = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aa
	}
	bc = p + 29282
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, p+106922, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	bj = m.G1
	Fn2591(m, bj+58593, 173, bj+2886)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
j:
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		G = r
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		G = r
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		G = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = r
	goto c
C:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if E == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	r = cg
	F = ch
	goto j
p:
	cf = m.G1
	Fn2591(m, cf+58593, aB, cf+2886)
	a = m.M
	D = aA
	cg = 0
	E = aC
	ch = aD
	goto C
q:
	ce = 0
	aA = ce
	aB = 189
	aC = ce
	aD = k
	goto p
a:
	aA = B
	aB = C
	aC = f
	aD = k
	goto p
ac:
	B = e
	C = 195
	goto a
ad:
	cd = m.G1
	Fn2591(m, cd+58593, 187, cd+2886)
	a = m.M
	r = 0
	F = d
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cc = m.G1
	Fn2591(m, cc+58593, 187, cc+2886)
	a = m.M
	r = 0
	F = d
	goto j
d:
	bo = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[52])))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[53])))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c7, av, c8)
	a = m.M
	if t == 0 {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		g = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	g = t
F:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G32
	if dc == dd {
		goto ag
	}
	u = g
	bw = b + 84
	q = 0
	bx = -2147483648
ah:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	f = Fn2583(m, u, bw, bx)
	a = m.M
	if q == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if f == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
ai:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = m.G32
	if de == df {
		goto aj
	}
	W = b + 80 | 4
	j = c
	h = 0
	X = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[54])))
	if l == 0 {
		bQ = j
		bR = h
		goto ak
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bI + 1
al:
	e = m.Env.PyObject_Vectorcall(m, j, W, X, l)
	a = m.M
	if h == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if e != 0 {
		goto am
	}
	bP = 0
	bQ = bP
	bR = bP
ak:
	x = 0
	y = 190
	z = bQ
	A = bR
an:
	if z == 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		B = x
		C = y
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		B = x
		C = y
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		B = x
		C = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
	C = y
	goto a
J:
	if 1073741823 < au {
		k = V
		goto d
	}
	bn = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		k = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = V
	goto d
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto ap
	}
	k = d
	goto d
K:
	c4 = m.G5
	if at != 0 {
		goto aq
	}
	bk = 0
	aA = bk
	aB = 188
	aC = bk
	aD = c4
	goto p
ar:
	c3 = m.Env.PyObject_GetAttr(m, R, a8)
	a = m.M
	at = c3
	goto K
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
as:
	a5 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51])))
	i = Fn2580(m, cS, b+80, 1)
	a = m.M
	if i == 0 {
		goto ad
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[50])))
	c = Fn2581(m, i, cU)
	a = m.M
	if c == 0 {
		goto ae
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	cV = m.G5
	if d != cV {
		goto ao
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[55])))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto ar
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, R, a8)
	a = m.M
	at = cY
	goto K
w:
	o = 0
	switch l2 + -1 {
	case 0:
		an = o
		ao = o
		ap = o
		goto M
	case 1:
		aV = o
		aW = o
		goto N
	case 2:
		aT = o
		goto O
	case 3:
		goto at
	default:
		goto V
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
x:
	aj = 0
	cB = m.G1
	cC = Fn2694(m, l3, l1+l2<<2, b+80, aj, b+64, l2, ae, cB+58615, aj)
	a = m.M
	if cC < aj {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI != 0 {
		ak = aI
		goto au
	}
	cD = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto av
	}
	cE = m.G14
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
av:
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ak = aK
au:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL != 0 {
		al = aL
		goto aw
	}
	cF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[49])))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = H
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		am = aN
		goto ay
	}
	cG = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aO {
		goto az
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aO + 1
az:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	am = aP
ay:
	if l2 != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cI != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 58615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 107542
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, I+106922, b+32)
	a = m.M
	goto f
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	goto z
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto A
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if an != 0 {
		ar = an
		goto aF
	}
	cM = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aG
	}
	cN = m.G14
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aG:
	a0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	ar = a0
aF:
	if ap != 0 {
		as = ap
		goto aH
	}
	cO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	as = O
aH:
	if ao != 0 {
		P = ar
		d = ao
		Q = as
		goto e
	}
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aJ
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aJ:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	P = ar
	d = a3
	Q = as
	goto e
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	an = N
	ao = aV
	ap = aW
	goto M
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = aT
	aW = L
	goto N
at:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aT = K
	goto O
W:
	ba = p + 8549
	goto X
Y:
	bb = 1
	goto Z
aa:
	bc = p + 107542
	goto ab
aq:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	au = c6
	V = at
	goto J
ap:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	au = bm
	V = d
	goto J
af:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	c9 = m.G20
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bq, da)
	a = m.M
	if db == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn2594(m, av)
	a = m.M
	if br == 0 {
		goto q
	}
	g = br
	goto F
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	u = aw
	bw = b + 80
	q = ax
	bx = 1
	goto ah
aj:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bF + 1
aR:
	ay = 2
	az = b + 80
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = az
	j = v
	h = w
	X = ay
	goto s
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aT:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b7 = m.Env.PyObject_VectorcallMethod(m, dm, b+80, int32(-2147483647), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if b7 == 0 {
		goto ac
	}
	D = e
	cg = b7
	E = f
	ch = k
	goto C
am:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	di = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[57])))
	if n == 0 {
		bY = e
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aW:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	Y = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483646), n)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if Y != 0 {
		goto aS
	}
	bY = 0
aV:
	x = e
	y = 194
	z = bY
	A = 0
	goto an
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cs, b, ar, V, W, as, X, at, Y, au, Z, ct, cu, av, cv int32
	var aw, cw, ax, E, cx, aa, cy, F, ay, ab, ac, az, ad, aA, cz, aB int32
	var cA, aC, y, cB, aD, aE, cC, cD, cE, z, n, aF, ae, aG, cF, af int32
	var cG, A, aH, aI, cH, cI, cJ, aJ, o, cK, cL, ag, ah, aK, aL, aM int32
	var aN, u, j, aO, aP, ai, cM, cN, v, aQ, c, aR, aS, aT, aU, aV int32
	var aW, aX, aY, cO, aZ, cP, a0, cQ, cR, h, a1, cS, cT, G, a2, aj int32
	var a3, a4, a5, a6, a7, cU, cV, H, a8, a9, p, ba, q, ak, cW, bb int32
	var bc, al, bd, B, be, am, bf, bg, bh, bi, bj, bk, bl, bm, r, s int32
	var an, e, bn, bo, cX, bp, g, bq, i, br, bs, bt, bu, C, bv, bw int32
	var bx, by, d, f, t, bz, bA, bB, bC, cY, cZ, I, bD, bE, bF, bG int32
	var bH, J, bI, bJ, bK, bL, bM, bN, c0, c1, K, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, L, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, ao, ap, aq, k, l, cb, x, w, cc, cd, N, ce, cf int32
	var O, cg, ch, P, ci, cj, ck, Q, c2, c3, c4, R, cl, cm, S, cn int32
	var co, T, cp, cq, cr, D int32
	var c5, c6 int64
	_, _, _, _ = cB, cE, c1, c4
	U = 0
	cs = m.G0
	b = cs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	if l3 == U {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aD = y + 7868
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto ab
	}
	aE = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, y+106922, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	cr = m.G1
	Fn2841(m, cr+64687, 95, cr+2281)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29282
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Q+106922, b+32)
	a = m.M
	goto h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aG = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[61])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[62])))
	cG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, af, cG)
	a = m.M
	if A == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		o = A
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	o = A
H:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cL = m.G32
	if cK == cL {
		goto af
	}
	u = o
	j = 0
	aO = b + 80 | 4
	aP = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	ai = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	if v == 0 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
ai:
	c = m.Env.PyObject_Vectorcall(m, u, aO, aP, v)
	a = m.M
	if j == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	if c == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[66])))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a0 == 0 {
		goto aj
	}
	cQ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ae, aZ)
	a = m.M
	h = cQ
ak:
	if h == 0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	G = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483645), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto l
	}
	aj = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		a4 = aj
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3
am:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if G == 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if H != 0 {
		goto ao
	}
	k = c
	l = 107
a:
	cb = m.G1
	Fn2841(m, cb+64687, l, cb+2281)
	a = m.M
	x = k
	w = 0
m:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = w
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		D = w
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		D = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = w
	goto e
C:
	switch l2 + -2 {
	case 0:
		ab = U
		goto O
	case 1:
		goto ap
	default:
		goto Y
	}
D:
	Z = 0
	ct = m.G1
	cu = Fn2888(m, l3, l1+l2<<2, b+80, Z, b+64, l2, V, ct+65172, Z)
	a = m.M
	if cu < Z {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		E = av
		goto aq
	}
	cv = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aw {
		goto ar
	}
	cw = m.G14
	*(*int32)(unsafe.Add(a, uint32(cw))) = aw + 1
ar:
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	E = ax
aq:
	if 1 < uint32(l2) {
		z = E
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cx == 0 {
		ck = l2
		goto G
	}
	aa = l2 + 1
	if aa == 2 {
		z = E
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if cy == 0 {
		ck = aa
		goto G
	}
	z = E
	goto b
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto D
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto E
X:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto F
O:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ab != 0 {
		z = ab
		goto b
	}
	cz = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aB {
		goto ax
	}
	cA = m.G14
	*(*int32)(unsafe.Add(a, uint32(cA))) = aB + 1
ax:
	aC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	z = aC
	goto b
ap:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	ab = F
	goto O
Z:
	aD = y + 8549
	goto aa
ab:
	aE = 2
	goto ac
f:
	k = n
	l = 103
	goto a
ae:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto az
	}
	cH = m.G20
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aI, cI)
	a = m.M
	if cJ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aJ = Fn2847(m, af)
	a = m.M
	if aJ == 0 {
		goto f
	}
	o = aJ
	goto H
af:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto P
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	u = ag
	j = ah
	aO = b + 80
	aP = 2
	goto ag
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	k = ap
	l = aq
	goto a
Q:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bn
	if e != 0 {
		goto aC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	d = bp
	f = bn
	t = cX
c:
	if t == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aD:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	I = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483647), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if I == 0 {
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = an
	if J == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if e == 0 {
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c0 == d {
		goto T
	}
	c1 = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
T:
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if K == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bS = 105
	if d == 0 {
		k = c
		l = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		k = c
		l = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	bV = 105
	if bU == 0 {
		ao = d
		ap = c
		aq = bV
		goto p
	}
	k = c
	l = bV
	goto a
g:
	bm = 0
	r = bm
	s = bm
	an = ak
	goto Q
ah:
	if j == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	bl = 103
	if bk != 0 {
		k = n
		l = bl
		goto a
	}
	ao = u
	ap = n
	aq = bl
	goto p
aj:
	cR = m.Env.PyObject_GetAttr(m, ae, aZ)
	a = m.M
	h = cR
	goto ak
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		x = c
		w = G
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		x = c
		w = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = c
	w = G
	goto m
L:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(p)+92))
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ak
	if q == ak {
		goto aF
	}
	cW = m.G5
	if q != cW {
		goto aG
	}
aF:
	if q == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
aG:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
aH:
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != 0 {
		goto aI
	}
	am = 0
U:
	r = am
	s = al
	an = q
	goto Q
aI:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		am = B
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = be + 1
	am = B
	goto U
aC:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aJ:
	i = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if i == 0 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
V:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = e
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		d = 0
		f = g
		t = C
		goto c
	}
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		d = i
		f = g
		t = C
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		d = i
		f = g
		t = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = i
	f = g
	t = C
	goto c
W:
	if i != 0 {
		goto aM
	}
	d = 0
	f = g
	t = C
	goto c
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(p)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = an
	if L == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if r == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	b7 = 107
	if d == 0 {
		k = c
		l = b7
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		k = c
		l = b7
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	ca = 107
	if b9 != 0 {
		k = c
		l = ca
		goto a
	}
	ao = d
	ap = c
	aq = ca
	goto p
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cG, b, cH, ag, ah, aC, cI, cJ, s, Z, cK, cL, cM, aa, aD int32
	var c, aE, aF, cN, ai, cO, H, aG, ab, cP, cQ, cR, aH, aI, aJ, cS int32
	var cT, cU, aK, n, cV, cW, aj, ak, aL, aM, aN, aO, B, I, aP, aQ int32
	var aR, j, aS, aT, aU, aV, aW, cX, al, cY, J, aX, aY, cZ, c0, c1 int32
	var aZ, t, a0, am, a1, a2, a3, a4, c2, an, c3, K, a5, a6, c4, c5 int32
	var c6, a7, u, a8, a9, ba, bb, bc, bd, be, bf, bg, c7, ao, c8, L int32
	var bh, bi, c9, da, db, bj, o, dc, dd, ap, aq, bk, bl, bm, bn, bo int32
	var N, C, bp, bq, e, br, bs, bt, bu, bv, de, df, dg, bw, bx, ac int32
	var by, dh, bz, bA, v, di, dj, bB, bC, bD, bE, w, bF, dk, O, dl int32
	var dm, dn, do, dp, x, bG, bH, bI, bJ, bK, ar, bL, bM, bN, bO, bP int32
	var bQ, P, bR, bS, bT, bU, bV, dq, dr, ds, dt, du, bW, d, f, bX int32
	var dv, as, dw, Q, bY, bZ, dx, dy, dz, b0, l, b1, dA, at, dB, R int32
	var b2, b3, dC, dD, dE, b4, D, dF, dG, S, T, b5, b6, au, av, b7 int32
	var b8, p, y, ad, ae, b9, k, ca, cb, cc, cd, ce, cf, cg, dH, dI int32
	var dJ, dK, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, E int32
	var F, z, G, cu, cv, U, V, W, X, cw, cx, aw, ax, ay, az, g int32
	var h, i, cy, A, q, r, cz, cA, cB, cC, af, cD, cE, cF, Y int32
	var dL, aA int64
	_, _, _, _ = cM, cR, di, du
	aB = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	cH = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	if l3 == aB {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 67238
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 107542
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ab+106922, b+16)
	a = m.M
b:
	cF = m.G1
	Fn4659(m, cF+67211, 208, cF+1823)
	a = m.M
	Y = 0
e:
	m.G0 = b + 96
	return Y
c:
	if q == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		Y = r
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		Y = r
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		Y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Y = r
	goto e
a:
	cy = m.G1
	Fn4659(m, cy+67211, i, cy+1823)
	a = m.M
	A = g
	q = h
	r = 0
	goto c
h:
	g = c
	h = 0
	i = 209
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cW = m.G32
	if cV == cW {
		goto Y
	}
	B = 0
	I = n
	aP = b + 84
	aQ = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aR = 0
	j = Fn4655(m, I, aP, aQ, aR)
	a = m.M
	if B == aR {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	if j == 0 {
		goto h
	}
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[70])))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	cY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cX, al, cY)
	a = m.M
	if J == 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		t = J
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aX + 1
	t = J
x:
	a0 = 0
	am = 209
	a1 = Fn4941(m, j, t)
	a = m.M
	if a1 < a0 {
		E = a0
		F = t
		z = j
		G = am
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if a1 != 0 {
		goto ab
	}
	a4 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[70])))
	an = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c2, an, c3)
	a = m.M
	if K == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		u = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
	u = K
z:
	a8 = 0
	a9 = Fn4941(m, j, u)
	a = m.M
	if a9 < a8 {
		E = a8
		F = u
		z = j
		G = am
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if a9 != 0 {
		goto f
	}
	d = c
	f = 0
k:
	bX = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	dw = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dv, as, dw)
	a = m.M
	if Q == 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		l = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	l = Q
C:
	b1 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[70])))
	at = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[75])))
	dB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dA, at, dB)
	a = m.M
	if R == 0 {
		goto ae
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		D = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	D = R
D:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G32
	if dF == dG {
		goto af
	}
	p = 0
	y = l
	ad = b + 84
	ae = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	b9 = 0
	k = Fn4655(m, y, ad, ae, b9)
	a = m.M
	if p == b9 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	cg = 213
	if k == 0 {
		g = d
		h = f
		i = cg
		goto a
	}
	dH = m.G26
	if k == dH {
		goto G
	}
	dI = m.G14
	if k == dI {
		goto G
	}
	dJ = m.G5
	if k != dJ {
		goto ag
	}
G:
	dK = m.G26
	ci = base.B2i32(k == dK)
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto H
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if ci == 0 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if cl <= 1073741823 {
		goto aj
	}
	A = d
	q = f
	r = d
	goto c
ak:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aJ, cT)
	a = m.M
	if cU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn4666(m, ai)
	a = m.M
	if aK == 0 {
		goto h
	}
	n = aK
	goto i
am:
	if s == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
an:
	aF = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[70])))
	ai = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if H == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		n = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
	n = H
	goto i
t:
	if l2 != 1 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	c = aa
	goto n
u:
	cI = m.G1
	cJ = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, ag, cI+67238)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ < 0 {
		goto am
	}
	if l2 != 0 {
		c = s
		goto n
	}
	if s != 0 {
		c = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 67238
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 107542
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Z+106922, b+48)
	a = m.M
	goto b
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto u
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto I
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	B = ak
	I = aj
	aP = b + 80
	aQ = 2
	goto Z
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	g = aw
	h = ax
	i = az
	goto a
p:
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		g = U
		h = V
		i = X
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		g = U
		h = V
		i = X
		goto a
	}
	aw = U
	ax = V
	ay = W
	az = X
	goto o
d:
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if F == 0 {
		g = c
		h = E
		i = G
		goto a
	}
	U = c
	V = E
	W = F
	X = G
	goto p
K:
	ct = 0
	E = ct
	F = ct
	z = j
	G = 209
	goto d
aa:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn4666(m, al)
	a = m.M
	if aZ == 0 {
		goto K
	}
	t = aZ
	goto x
L:
	cs = 0
	E = cs
	F = cs
	z = j
	G = am
	goto d
f:
	bg = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[70])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ao, c8)
	a = m.M
	if L == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		o = L
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
	o = L
M:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dd = m.G32
	if dc == dd {
		goto au
	}
	bo = b + 84
	N = o
	C = 0
	bp = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	bq = 0
	e = Fn4655(m, N, bo, bp, bq)
	a = m.M
	if C == bq {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if e == 0 {
		goto r
	}
	bv = 211
	de = m.Env.PyObject_Size(m, e)
	a = m.M
	switch de + 1 {
	case 0:
		g = c
		h = e
		i = bv
		goto a
	default:
		d = c
		f = e
		goto k
	case 3:
		goto aw
	}
ab:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a6, c5)
	a = m.M
	if c6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn4666(m, an)
	a = m.M
	if a7 == 0 {
		goto L
	}
	u = a7
	goto z
r:
	g = c
	h = 0
	i = 210
	goto a
at:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	c9 = m.G20
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bi, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn4666(m, ao)
	a = m.M
	if bj == 0 {
		goto r
	}
	o = bj
	goto M
au:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto O
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bo = b + 80
	N = ap
	C = aq
	bp = 2
	goto av
aw:
	df = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bw = m.Env.PySequence_Contains(m, e, dg)
	a = m.M
	if bw < 0 {
		g = c
		h = e
		i = bv
		goto a
	}
	if bw != 1 {
		d = c
		f = e
		goto k
	}
	bx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[77])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	if by < 1 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dh != 28 {
		goto P
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[78]))) = bA
	v = *(*int32)(unsafe.Add(a, uint32(bz+946612+bA<<2)+3536))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(v))) = aA
	di = m.Env.PyObject_Init(m, v, ac)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	w = v
aB:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bF + 1
aC:
	dk = m.G2
	O = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	do = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	x = Fn4943(m, dl, dk+2551, dm, w, dn, do, dp)
	a = m.M
	if x == 0 {
		P = w
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if bJ == 0 {
		goto aD
	}
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bK != 0 {
		bM = bK
		goto aE
	}
	ar = 0
	bL = Fn4944(m, ar)
	a = m.M
	if bL == ar {
		bW = ar
		goto R
	}
	bM = bL
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	d = bM
	f = e
	goto k
R:
	E = e
	F = bW
	z = x
	G = 212
	goto d
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = m.G1
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+38654, b)
	a = m.M
	bW = 0
	goto R
s:
	bR = 212
	bS = m.G1
	Fn4659(m, bS+36274, bR, bS+1823)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		g = c
		h = e
		i = bR
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	bV = 212
	if bU == 0 {
		aw = c
		ax = e
		ay = P
		az = bV
		goto o
	}
	g = c
	h = e
	i = bV
	goto a
P:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	bB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, ac, 0)
	a = m.M
	if bB != 0 {
		w = bB
		goto aB
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		P = bC
		goto s
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	P = bE
	goto s
ad:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto U
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bZ, dy)
	a = m.M
	if dz != 0 {
		goto aF
	}
	g = d
	h = f
	i = 213
	goto a
U:
	b0 = Fn4666(m, as)
	a = m.M
	if b0 != 0 {
		l = b0
		goto C
	}
	g = d
	h = f
	i = 213
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
ae:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto V
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, b3, dD)
	a = m.M
	if dE != 0 {
		goto aG
	}
	U = d
	V = f
	W = l
	X = 213
	goto p
V:
	b4 = Fn4666(m, at)
	a = m.M
	if b4 != 0 {
		D = b4
		goto D
	}
	U = d
	V = f
	W = l
	X = 213
	goto p
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
af:
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b5 + 1
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
aI:
	au = 3
	av = b + 80
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		p = T
		y = S
		ad = av
		ae = au
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		p = T
		y = S
		ad = av
		ae = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = T
	y = S
	ad = av
	ae = au
	goto l
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		g = d
		h = f
		i = cg
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	cr = 213
	if cq != 0 {
		g = d
		h = f
		i = cr
		goto a
	}
	aw = d
	ax = f
	ay = k
	az = cr
	goto o
ag:
	ch = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ch < 0 {
		goto aJ
	}
	ci = ch
	goto ah
ai:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		A = d
		q = f
		r = cm
		goto c
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	A = d
	q = f
	r = co
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
	A = d
	q = f
	r = d
	goto c
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, cz, b, cA, ac, ad, aA, cB, cC, q, P, cD, cE, cF, Q, aB int32
	var c, cG, aC, cH, aD, cI, R, cJ, cK, cL, aE, aF, cM, j, aG, cN int32
	var ae, cO, F, aH, aI, cP, cQ, cR, aJ, k, cS, aK, cT, aL, cU, cV int32
	var r, aM, aN, aO, aP, aQ, aR, aS, aT, cW, aU, cX, aV, cY, cZ, l int32
	var c0, aW, c1, aX, c2, c3, f, aY, aZ, c4, c5, c6, c7, a0, a1, a2 int32
	var a3, a4, a5, c8, af, c9, G, a6, a7, da, db, dc, a8, n, dd, de int32
	var ag, ah, a9, ba, bb, bc, t, H, bd, be, bf, h, bg, bh, bi, bj int32
	var ai, df, dg, dh, di, bk, bl, bm, bn, bo, bp, dj, aj, dk, I, bq int32
	var br, dl, dm, dn, bs, g, do, bt, dp, bu, dq, dr, o, bv, bw, bx int32
	var by, bz, bA, ds, bB, dt, bC, du, dv, u, bD, bE, dw, dx, ak, al int32
	var bF, bG, bH, bI, J, v, bJ, bK, bL, s, bM, bN, bO, bP, bQ, bR int32
	var dy, am, bS, dz, dA, dB, dC, i, dD, bT, dE, bU, dF, dG, p, dH int32
	var dI, bV, dJ, bW, dK, dL, w, dM, bX, bY, dN, dO, an, ao, bZ, b0 int32
	var b1, b2, b3, ap, b4, K, b5, b6, b7, b8, b9, ca, cb, cc, cd, S int32
	var T, U, aq, ar, V, as, ce, cf, L, W, cg, ch, ci, cj, ck, cl int32
	var at, au, av, aw, N, x, y, z, A, cm, cn, co, cp, B, C, D int32
	var X, Y, Z, cq, cr, d, e, cs, ax, ay, aa, ct, cu, cv, E, ab int32
	var cw, cx, cy, O int32
	var dP int64
	_, _ = cF, cL
	az = 0
	cz = m.G0
	b = cz - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	cA = m.G1
	dP = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	if l3 == az {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 22318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107542
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, R+106922, b)
	a = m.M
b:
	cy = m.G1
	Fn4659(m, cy+22291, 1167, cy+1823)
	a = m.M
	O = 0
c:
	m.G0 = b + 64
	return O
l:
	if j != 0 {
		goto T
	}
	d = 0
	e = 1169
a:
	cs = m.G1
	Fn4659(m, cs+22291, e, cs+1823)
	a = m.M
	ax = d
	ay = 0
U:
	if ax == 0 {
		E = ay
		goto m
	}
	aa = ax
	ct = ay
V:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	E = ct
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		O = E
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		O = E
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		O = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = E
	goto c
W:
	cM = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	j = cM
	goto l
X:
	if q == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
f:
	cG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[85])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aD == 0 {
		goto W
	}
	cI = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	j = cI
	goto l
j:
	if l2 != 1 {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	c = Q
	goto f
k:
	cB = m.G1
	cC = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, ac, cB+22318)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cC < 0 {
		goto X
	}
	if l2 != 0 {
		c = q
		goto f
	}
	if q != 0 {
		c = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 22318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 107542
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, P+106922, b+32)
	a = m.M
	goto b
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto k
T:
	aG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ae, cO)
	a = m.M
	if F == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		k = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
	k = F
o:
	cS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[87])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aL == 0 {
		goto ab
	}
	cU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	r = cU
ac:
	aM = 1169
	if r == 0 {
		S = k
		T = j
		U = aM
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aP = m.Env.PyObject_IsInstance(m, j, r)
	a = m.M
	if aP != -1 {
		goto ad
	}
	aq = 0
	ar = r
	V = j
	as = aM
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	L = 0
	if aq == L {
		at = ar
		au = L
		av = as
		aw = L
		goto af
	}
	W = aq
	cg = ar
	ch = L
	ci = as
	cj = L
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	at = cg
	au = ch
	av = ci
	aw = cj
af:
	if at == 0 {
		B = au
		C = av
		D = aw
		goto e
	}
	N = at
	x = 0
	y = au
	z = av
	A = aw
s:
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if x == 0 {
		B = y
		C = z
		D = A
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		B = y
		C = z
		D = A
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		B = y
		C = z
		D = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	B = y
	C = z
	D = A
e:
	if D == 0 {
		d = B
		e = C
		goto a
	}
	X = B
	Y = C
	Z = D
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		d = X
		e = Y
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		d = X
		e = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = X
	e = Y
	goto a
d:
	aq = S
	ar = 0
	V = T
	as = U
	goto ae
u:
	S = 0
	T = j
	U = 1169
	goto d
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ai
	}
	cP = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aI, cQ)
	a = m.M
	if cR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aJ = Fn4666(m, ae)
	a = m.M
	if aJ == 0 {
		goto u
	}
	k = aJ
	goto o
ab:
	cV = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	r = cV
	goto ac
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if aP == 0 {
		goto g
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aV == 0 {
		goto aj
	}
	cY = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	l = cY
ak:
	if l != 0 {
		goto al
	}
	d = 0
	e = 1170
	goto a
g:
	cc = 0
	cd = m.Env.PyList_New(m, cc)
	a = m.M
	if cd != 0 {
		E = cd
		goto m
	}
	d = cc
	e = 1173
	goto a
aj:
	cZ = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	l = cZ
	goto ak
al:
	c0 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[88])))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aX == 0 {
		goto am
	}
	c2 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l, aW)
	a = m.M
	f = c2
an:
	if f != 0 {
		goto ao
	}
	bx = l
	by = 0
	bz = 1170
ap:
	bA = 0
	N = bx
	x = bA
	y = by
	z = bz
	A = bA
	goto s
am:
	c3 = m.Env.PyObject_GetAttr(m, l, aW)
	a = m.M
	f = c3
	goto an
x:
	d = 0
	e = 1171
	goto a
aq:
	ds = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[89])))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bC == 0 {
		goto ar
	}
	du = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, o, bB)
	a = m.M
	u = du
as:
	if u != 0 {
		goto at
	}
	N = g
	x = o
	y = bw
	z = bv
	A = 0
	goto s
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	c4 = m.G26
	if f == c4 {
		goto z
	}
	c5 = m.G14
	if f == c5 {
		goto z
	}
	c6 = m.G5
	if f != c6 {
		goto au
	}
z:
	c7 = m.G26
	a2 = base.B2i32(f == c7)
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if a2 != 0 {
		goto g
	}
	a5 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70])))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, af, c9)
	a = m.M
	if G == 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		n = G
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
	n = G
B:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = m.G32
	if dd == de {
		goto ax
	}
	t = 0
	H = n
	bd = b + 60
	be = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bf = 0
	h = Fn4655(m, H, bd, be, bf)
	a = m.M
	if t == bf {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ai = 0
	if h != 0 {
		goto az
	}
	d = ai
	e = 1171
	goto a
au:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto av
	}
	S = a0
	T = f
	U = 1170
	goto d
aw:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aA
	}
	da = m.G20
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a7, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a8 = Fn4666(m, af)
	a = m.M
	if a8 == 0 {
		goto x
	}
	n = a8
	goto B
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	t = ah
	H = ag
	bd = b + 56
	be = 2
	goto ay
az:
	df = m.G26
	if h == df {
		goto E
	}
	dg = m.G14
	if h == dg {
		goto E
	}
	dh = m.G5
	if h != dh {
		goto aD
	}
E:
	di = m.G26
	bm = base.B2i32(h == di)
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bm != 0 {
		goto g
	}
	bp = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aj, dk)
	a = m.M
	if I == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		g = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bq + 1
	g = I
G:
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bu == 0 {
		goto aG
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	o = dq
aH:
	bv = 1174
	bw = 0
	if o != 0 {
		goto aq
	}
	bx = g
	by = bw
	bz = bv
	goto ap
aD:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aE
	}
	S = bk
	T = h
	U = 1171
	goto d
aF:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto H
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, br, dm)
	a = m.M
	if dn != 0 {
		goto aI
	}
	d = ai
	e = 1174
	goto a
H:
	bs = Fn4666(m, aj)
	a = m.M
	if bs != 0 {
		g = bs
		goto G
	}
	d = ai
	e = 1174
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aG:
	dr = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	o = dr
	goto aH
ar:
	dv = m.Env.PyObject_GetAttr(m, o, bB)
	a = m.M
	u = dv
	goto as
at:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G32
	if dw == dx {
		goto aJ
	}
	J = g
	v = 0
	bJ = b + 60
	bK = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	bL = 0
	s = Fn4655(m, J, bJ, bK, bL)
	a = m.M
	if v == bL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if s != 0 {
		goto aL
	}
	d = 0
	e = 1174
	goto a
aJ:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG + 1
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	J = ak
	v = al
	bJ = b + 56
	bK = 2
	goto aK
aL:
	dy = m.G5
	if s == dy {
		goto aO
	}
	am = m.Env.PyList_New(m, int32(1))
	a = m.M
	if am != 0 {
		goto aP
	}
	d = s
	e = 1176
	goto a
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[92])))
	dC = m.G5
	i = Fn4654(m, dB)
	a = m.M
	if i == 0 {
		cb = dC
		goto M
	}
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bU == 0 {
		goto aQ
	}
	dF = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	p = dF
aR:
	dH = m.G5
	if p != 0 {
		goto aS
	}
	X = dH
	Y = 1177
	Z = i
	goto ah
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bS + 1
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(dz))) = s
	ax = s
	ay = am
	goto U
M:
	d = cb
	e = 1177
	goto a
aQ:
	dG = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	p = dG
	goto aR
aS:
	dI = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[89])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bW == 0 {
		goto aU
	}
	dK = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, p, bV)
	a = m.M
	w = dK
aV:
	dM = m.G5
	if w != 0 {
		goto aW
	}
	W = p
	cg = 0
	ch = dM
	ci = 1177
	cj = i
	goto ag
aU:
	dL = m.Env.PyObject_GetAttr(m, p, bV)
	a = m.M
	w = dL
	goto aV
aW:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aX
	}
	b3 = b + 60
	ap = 0
	b4 = -2147483647
	K = i
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	b5 = Fn4655(m, K, b3, b4, 0)
	a = m.M
	Fn4616(m, ap)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	ca = m.G5
	if b5 == 0 {
		cb = ca
		goto M
	}
	aa = ca
	ct = b5
	goto V
aX:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bZ + 1
aZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b0 + 1
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	b3 = b + 56
	ap = ao
	b4 = 2
	K = an
	goto aY
}
func Fn5512(m *base.Module, l0 int32) int32 {
	a := m.M
	var bV, i, bW, ay, bX, bY, bZ, az, aA, D, E, aB, aC, aD, aE, aF int32
	var aG, S, b0, b1, b2, b3, T, aH, U, aI, b4, aJ, V, b5, W, b6 int32
	var aK, X, aL, aM, Y, aN, aO, Z, F, aa, ab, aP, b7, aQ, aR, G int32
	var b8, H, b9, aS, e, f, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, ac, c7, c8, c9, da, ad, db, dc, aT, dd, de, aU, g, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var aV, dx, dy, dz, aW, aX, aY, ae, dA, dB, dC, dD, af, dE, dF, dG int32
	var dH, v, aZ, dI, dJ, dK, a0, a1, k, a2, a3, a4, a5, p, c, b int32
	var dL, dM, dN, dO, dP, y, z, dQ, I, a6, dR, J, ag, A, ah, ai int32
	var aj, dS, dT, dU, dV, dW, a7, a8, ak, a9, dX, K, ba, l, al, q int32
	var bb, j, bc, bd, am, be, bf, bg, bh, bi, bj, dY, dZ, bk, bl, bm int32
	var w, d, x, L, bn, bo, bp, bq, br, bs, d0, r, N, bt, bu, d1 int32
	var n, bv, d2, O, an, B, ao, ap, aq, d3, bw, bx, C, ar, d4, as int32
	var by, bz, bA, s, d5, d6, bB, at, au, d7, o, P, av, Q, bC, bD int32
	var aw, t, bE, bF, bG, bH, bI, d8, d9, bJ, ea, bK, bL, h, eb, ec int32
	var bM, u, ed, bN, bO, bP, bQ, bR, ee, R, ef, bS, bT, eg, eh, bU int32
	var ax int32
	var ei, ej, ek, el, em int64
	_, _, _ = b4, dZ, ed
	bV = m.G0
	i = bV - 240
	m.G0 = i
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[93])))
	if ay == 0 {
		goto w
	}
	if ay != l0 {
		goto x
	}
	ax = 0
n:
	m.G0 = i + 240
	return ax
w:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < az {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + 1
y:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93]))) = l0
	D = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94]))) = D
	E = 0
	if D == E {
		p = E
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
z:
	aC = m.G1
	aD = m.Env.PyImport_AddModuleRef(m, aC+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[95]))) = aD
	if aD == 0 {
		p = E
		goto f
	}
	aE = m.G1
	aF = m.Env.PyImport_AddModuleRef(m, aE+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[96]))) = aF
	if aF == 0 {
		p = E
		goto f
	}
	aG = 0
	S = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	b2 = m.Env.PyObject_SetAttrString(m, b0, S+88690, b1)
	a = m.M
	if b2 < aG {
		p = aG
		goto f
	}
	b3 = m.G7
	T = *(*int32)(unsafe.Add(a, uint32(b3)))
	if T&-65536 == 51314688 {
		goto A
	}
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = int32(uint32(T) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(T)>>(uint(aH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + 17022
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 58180
	aI = i + 32
	b4 = m.Env.PyOS_snprintf(m, aI, int32(200), U+79676, i)
	a = m.M
	aJ = 1
	V = 0
	b5 = m.Env.PyErr_WarnEx(m, V, aI, aJ)
	a = m.M
	if b5 < V {
		c = V
		b = aJ
		goto a
	}
A:
	W = 0
	b6 = m.G1
	aK = m.Env.PyTuple_New(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[97]))) = aK
	if aK == W {
		p = W
		goto f
	}
	X = 0
	aL = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, aL+107542, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98]))) = aM
	if aM == X {
		p = X
		goto f
	}
	Y = 0
	aN = m.G1
	aO = m.Env.PyUnicode_FromStringAndSize(m, aN+107542, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[99]))) = aO
	if aO == Y {
		c = Y
		b = 1
		goto a
	}
	Z = 0
	F = Z
	aa = Z
	ab = Z
B:
	aP = m.G1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+347984+F))))
	aQ = b7 & 31
	aR = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aP+348064+aa, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = G
	if G == aR {
		H = G
		goto o
	}
	if uint32(ab) < 3 {
		H = G
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = b8
o:
	if H == 0 {
		goto C
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9+955060+F+24))) = H
	aS = ab + 1
	if aS != 19 {
		F = F + 4
		aa = aa + aQ
		ab = aS
		goto B
	}
	e = 1
	f = 0
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[100])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		c = f
		b = e
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[101])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		c = f
		b = e
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		c = f
		b = e
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[103])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		c = f
		b = e
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		c = f
		b = e
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[105])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		c = f
		b = e
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[106])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		c = f
		b = e
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[107])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		c = f
		b = e
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[108])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		c = f
		b = e
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[109])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = e
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[110])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = e
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[111])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = e
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[112])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = e
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[113])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = e
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[114])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = e
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = e
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[116])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = e
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[118])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[119])))
	if c6 == 0 {
		goto D
	}
	ac = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	da = m.Env.PyObject_SetAttr(m, c7, c8, c9)
	a = m.M
	if da < 0 {
		goto g
	}
D:
	ad = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ad == 0 {
		goto g
	}
	db = m.G1
	dc = m.Env.PyDict_GetItemString(m, ad, db+17022)
	a = m.M
	if dc != 0 {
		goto E
	}
	aT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	de = m.Env.PyDict_SetItemString(m, ad, aT+17022, dd)
	a = m.M
	if de < 0 {
		goto g
	}
E:
	aU = 0
	g = m.Env.PySet_New(m, aU)
	a = m.M
	if g == aU {
		goto g
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[104])))
	dh = m.Env.PySet_Add(m, g, dg)
	a = m.M
	if dh < 0 {
		k = g
		goto c
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[105])))
	dk = m.Env.PySet_Add(m, g, dj)
	a = m.M
	if dk < 0 {
		k = g
		goto c
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[108])))
	dn = m.Env.PySet_Add(m, g, dm)
	a = m.M
	if dn < 0 {
		k = g
		goto c
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[109])))
	dq = m.Env.PySet_Add(m, g, dp)
	a = m.M
	if dq < 0 {
		k = g
		goto c
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[103])))
	dt = m.Env.PySet_Add(m, g, ds)
	a = m.M
	if dt < 0 {
		k = g
		goto c
	}
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[107])))
	dw = m.Env.PySet_Add(m, g, dv)
	a = m.M
	if dw < 0 {
		k = g
		goto c
	}
	aV = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	dy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, g)
	a = m.M
	if dz < 0 {
		k = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aY = 1
	ae = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[110])))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	dD = m.Env.PyDict_SetItem(m, dA, dB, dC)
	a = m.M
	if 0 <= dD {
		goto F
	}
	c = aY
	b = 2
a:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[93])))
	if dM == 0 {
		goto G
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[94])))
	if c^1|base.B2i32(dO == 0) != 0 {
		goto d
	}
	dP = m.G1
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[120])))
	if z == 0 {
		goto h
	}
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[121])))
	if I < 1 {
		goto q
	}
	a6 = I + -1
	dR = *(*int32)(unsafe.Add(a, uint32(z+a6<<3)+4))
	if dR < b {
		goto h
	}
	if I == 1 {
		goto q
	}
	J = 0
	ag = a6
H:
	A = int32(uint32(ag-J)>>1) + J
	ah = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+4))
	if b < ah {
		ai = J
		aj = A
		goto I
	}
	if b <= ah {
		ak = A
		goto J
	}
	ai = A + 1
	aj = ag
I:
	if ai < aj {
		J = ai
		ag = aj
		goto H
	}
	a7 = A
	a8 = ah
K:
	ak = a7 + base.B2i32(a8 < b)
J:
	if I <= ak {
		goto h
	}
	a9 = z + ak<<3
	dX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dX != b {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		h = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
	h = K
b:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[94])))
	bM = 0
	u = m.Env.PyFrame_New(m, y, h, ec, bM)
	a = m.M
	if u == bM {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ed = m.Env.PyTraceBack_Here(m, u)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if u == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto d
	}
	bR = u
M:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d:
	ee = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[93])))
	if R == 0 {
		goto e
	}
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[93]))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
e:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[93])))
	if eh != 0 {
		goto N
	}
	bU = -1
O:
	ax = bU
	goto n
x:
	bX = m.G1
	bY = m.G6
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+101087)
	a = m.M
	ax = -1
	goto n
C:
	c = 0
	b = 1
	goto a
f:
	c = p
	b = 1
	goto a
g:
	p = 1
	goto f
c:
	a2 = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		c = a2
		b = a2
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	a5 = 1
	if a4 != 0 {
		c = a5
		b = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto g
F:
	af = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	dF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[111])))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	dH = m.Env.PyDict_SetItem(m, dE, dF, dG)
	a = m.M
	if !(0 <= dH) {
		c = aY
		b = 3
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto g
	}
	aZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[94])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[116])))
	dK = m.Env.PyDict_SetItem(m, dI, dJ, v)
	a = m.M
	if dK < 0 {
		k = v
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
h:
	l = *(*int32)(unsafe.Add(a, uint32(y)+88))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = al
	if l == al {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
Q:
	j = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if j == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
s:
	bd = m.G1
	am = m.Env.PyCode_NewEmpty(m, bd+1182, bd+17017, b)
	a = m.M
	if am != 0 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj == 0 {
		bR = j
		goto M
	}
	goto d
q:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a7 = 0
	a8 = dW
	goto K
G:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS != 0 {
		goto e
	}
	dT = m.G1
	dU = m.G3
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+17017)
	a = m.M
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = l
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	d0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[120])))
	if r != 0 {
		goto S
	}
	N = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if N == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120]))) = N
	*(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[121]))) = 274877906945
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	h = d
	goto b
P:
	bk = 0
	bl = m.G1
	bm = m.Env.PyCode_NewEmpty(m, bl+1182, bl+17017, b)
	a = m.M
	if bm == bk {
		goto d
	}
	w = bk
	d = bm
	x = al
	goto i
R:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if dY == j {
		w = j
		d = am
		x = q
		goto i
	}
	dZ = m.Env.PyException_SetTraceback(m, l, j)
	a = m.M
	w = j
	d = am
	x = q
	goto i
S:
	d1 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[121])))
	if n < 1 {
		goto v
	}
	bv = n + -1
	d2 = *(*int32)(unsafe.Add(a, uint32(r+bv<<3)+4))
	if d2 < b {
		s = n
		goto m
	}
	if n == 1 {
		goto v
	}
	O = 0
	an = bv
T:
	B = int32(uint32(an-O)>>1) + O
	ao = *(*int32)(unsafe.Add(a, uint32(r+B<<3)+4))
	if b < ao {
		ap = O
		aq = B
		goto U
	}
	if b <= ao {
		C = B
		goto V
	}
	ap = B + 1
	aq = an
U:
	if ap < aq {
		O = ap
		an = aq
		goto T
	}
	bw = B
	bx = ao
W:
	C = bw + base.B2i32(bx < b)
V:
	if n <= C {
		s = C
		goto m
	}
	ar = r + C<<3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if d4 != b {
		s = C
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
X:
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		h = d
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	if bA != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	h = d
	goto b
m:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[122])))
	if n != d6 {
		o = n
		P = r
		goto Y
	}
	bB = n + 64
	at = m.Env.PyMem_Realloc(m, r, bB<<3)
	a = m.M
	if at == 0 {
		h = d
		goto b
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122]))) = bB
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120]))) = at
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	o = d7
	P = at
Y:
	if o <= s {
		bJ = o
		goto Z
	}
	av = (o - s) & 3
	if av == 0 {
		aw = o
		goto aa
	}
	Q = o<<3 + P + -8
	bC = av
ab:
	ei = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q+8))) = ei
	bD = bC + -1
	if bD != 0 {
		Q = Q + -8
		bC = bD
		goto ab
	}
	aw = o - av
aa:
	if 4294967292 < uint32(s-o) {
		goto ac
	}
	t = aw<<3 + P + -32
	bE = aw
ad:
	bF = t + 24
	ej = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ej
	bG = t + 16
	ek = *(*int64)(unsafe.Add(a, uint32(bG)))
	bH = t + 8
	el = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = el
	*(*int64)(unsafe.Add(a, uint32(bF))) = ek
	em = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = em
	bI = bE + -4
	if s < bI {
		t = t + -32
		bE = bI
		goto ad
	}
ac:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[121])))
	bJ = d9
Z:
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[121]))) = bJ + 1
	bK = P + s<<3
	*(*int32)(unsafe.Add(a, uint32(bK))) = d
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = b
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	h = d
	goto b
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bw = 0
	bx = d3
	goto W
N:
	bU = 0
	goto O
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, co, b, Z, ap, aa, ab, aq, cp, cq, ar, E, as, ac, at, cr int32
	var au, cs, av, ad, aw, ct, ax, cu, ay, ae, az, cv, aA, cw, aB, af int32
	var cx, F, cy, cz, cA, G, aC, aD, ag, aE, H, aF, cB, I, cC, aG int32
	var cD, cE, cF, aH, cG, aI, aJ, f, ah, J, K, aK, d, cH, ai, cI int32
	var w, aL, L, cJ, cK, cL, N, aM, aN, O, aO, aP, P, aQ, aR, Q int32
	var aS, aT, aU, aV, cM, cN, cO, aW, c, aX, cP, aj, cQ, x, aY, aZ int32
	var cR, cS, cT, a0, h, a1, cU, ak, cV, y, a2, a3, cW, cX, cY, a4 int32
	var t, cZ, c0, al, am, a5, a6, a7, a8, z, u, a9, ba, o, bb, bc int32
	var bd, be, bf, bg, bh, c1, c2, R, q, bi, bj, bk, bl, c3, bm, an int32
	var c4, bn, r, bo, A, B, bp, bq, s, br, bs, bt, bu, bv, bw, bx int32
	var by, c5, bz, c6, bA, c7, c8, bB, bC, bD, c9, da, db, dc, bE, bF int32
	var bG, bH, bI, dd, bJ, de, bK, df, dg, j, dh, bL, di, bM, dj, dk int32
	var i, bN, bO, bP, C, g, dl, bQ, dm, bR, dn, do, bS, bT, bU, dp int32
	var bV, dq, bW, dr, ds, bX, bY, bZ, b0, S, T, b1, b2, b3, k, l int32
	var p, n, b4, b5, b6, b7, b8, b9, ca, cb, e, cc, v, U, cd, ce int32
	var V, cf, cg, W, ch, ci, X, cj, ck, Y, cl, cm, D int32
	var cn, dt, du, dv int64
	_, _ = cA, cL
	ao = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	Z = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ao {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto f
	}
	if aa == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107542
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, L+106922, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	aU = m.G1
	Fn7312(m, aU+87368, 343, aU+3488)
	a = m.M
	D = 0
e:
	m.G0 = b + 128
	return D
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		D = v
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		D = v
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		D = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	D = v
	goto e
a:
	cc = m.G1
	Fn7312(m, cc+87368, e, cc+3488)
	a = m.M
	v = 0
	goto k
p:
	aX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[126])))
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[128])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aj, cQ)
	a = m.M
	if x == 0 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		h = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	h = x
w:
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[126])))
	ak = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[129])))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ak, cV)
	a = m.M
	if y == 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		t = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
	t = y
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = m.G32
	if cZ == c0 {
		goto V
	}
	z = h
	u = 0
	a9 = b + 68
	ba = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	o = Fn7310(m, z, a9, ba)
	a = m.M
	if u == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bh = 0
	if o != 0 {
		goto X
	}
	k = 0
	l = 396
	p = c
	n = bh
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if k == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if n == 0 {
		e = l
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		e = l
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		e = l
		goto a
	}
	ca = l
	cb = n
Y:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	e = ca
	goto a
Z:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto B
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cN)
	a = m.M
	if cO != 0 {
		goto aa
	}
	e = 395
	goto a
s:
	aK = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[126])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[127])))
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ai, cI)
	a = m.M
	if w == 0 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		c = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	c = w
	goto p
u:
	if l2 != 1 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	H = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	cB = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(cB)))
	if I < 1073741824 {
		goto ad
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
C:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto ae
	}
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
ae:
	aI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = m.G5
	f = aJ
	ah = H
	J = aJ
	K = aI
	goto s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
v:
	cp = m.G1
	cq = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cp+87399)
	a = m.M
	if cq < 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		ac = ar
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	ac = E
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at != 0 {
		ad = at
		goto ah
	}
	cr = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < au {
		goto ai
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	ad = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		ae = aw
		goto aj
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto ak
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ae = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az != 0 {
		af = az
		goto al
	}
	cv = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aA {
		goto am
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = aA + 1
am:
	aB = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	af = aB
al:
	if l2 != 0 {
		f = ad
		ah = ac
		J = ae
		K = af
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cx != 0 {
		f = ad
		ah = ac
		J = ae
		K = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107542
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, F+106922, b+32)
	a = m.M
	goto f
R:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aq + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	goto v
ad:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	if I == 1073741823 {
		goto C
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = I + 2
	goto C
B:
	aW = Fn7319(m, ai)
	a = m.M
	if aW != 0 {
		c = aW
		goto p
	}
	e = 395
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
D:
	b3 = 0
	k = b3
	l = 396
	p = c
	n = b3
	goto b
T:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ao
	}
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aZ, cS)
	a = m.M
	if cT == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a0 = Fn7319(m, aj)
	a = m.M
	if a0 == 0 {
		goto D
	}
	h = a0
	goto w
E:
	k = 0
	l = 396
	p = c
	n = h
	goto b
U:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ap
	}
	cW = m.G20
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a3, cX)
	a = m.M
	if cY == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn7319(m, ak)
	a = m.M
	if a4 == 0 {
		goto E
	}
	t = a4
	goto x
V:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	z = al
	u = am
	a9 = b + 64
	ba = 3
	goto W
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G32
	if c1 != c2 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bj + 1
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[130])))
	if bm == 0 {
		goto av
	}
	r = bm
	bo = b + 64
	A = R
	B = q
	bp = 1
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
ax:
	s = m.Env.PyObject_Vectorcall(m, A, bo, bp, r)
	a = m.M
	if B == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s != 0 {
		goto ay
	}
	e = 395
	goto a
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		e = S
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 == 0 {
		ca = S
		cb = T
		goto Y
	}
	e = S
	goto a
L:
	if bH == 0 {
		goto az
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
	g = f
c:
	dl = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[131])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if bR == 0 {
		goto aA
	}
	dn = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, d, bQ, g)
	a = m.M
	bS = dn
aB:
	if 0 <= bS {
		goto aC
	}
	S = 398
	T = g
	goto K
aD:
	k = o
	l = 395
	p = c
	n = 0
	goto b
av:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	k = o
	l = 395
	p = R
	n = bh
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	c4 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[130])))
	if bn == an {
		goto aD
	}
	r = bn
	bo = b + 68
	A = c
	B = an
	bp = -2147483648
	goto aw
ay:
	c5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bA == 0 {
		goto aE
	}
	c7 = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, d, bz, s)
	a = m.M
	bB = c7
aF:
	if 0 <= bB {
		goto aG
	}
	S = 395
	T = s
	goto K
aE:
	c8 = m.Env.PyObject_SetAttr(m, d, bz, s)
	a = m.M
	bB = c8
	goto aF
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	c9 = m.G26
	if f == c9 {
		goto O
	}
	da = m.G14
	if f == da {
		goto O
	}
	db = m.G5
	if f != db {
		goto aH
	}
O:
	dc = m.G26
	bH = base.B2i32(f == dc)
	goto L
aH:
	bE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bE {
		bH = bE
		goto L
	}
	e = 398
	goto a
az:
	dd = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[133])))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bK == 0 {
		goto aI
	}
	df = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	j = df
aJ:
	if j != 0 {
		goto aK
	}
	e = 398
	goto a
aI:
	dg = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	j = dg
	goto aJ
aK:
	dh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[134])))
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bM == 0 {
		goto aL
	}
	dj = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, j, bL)
	a = m.M
	i = dj
aM:
	if i != 0 {
		goto aN
	}
	bN = 0
	k = bN
	l = 398
	p = j
	n = bN
	goto b
aL:
	dk = m.Env.PyObject_GetAttr(m, j, bL)
	a = m.M
	i = dk
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	if C == 1073741823 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		g = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = i
	goto c
aA:
	do = m.Env.PyObject_SetAttr(m, d, bQ, g)
	a = m.M
	bS = do
	goto aB
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dp = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[135])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bW == 0 {
		goto aO
	}
	dr = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, d, bV, K)
	a = m.M
	bX = dr
aP:
	if 0 <= bX {
		goto aQ
	}
	e = 399
	goto a
aO:
	ds = m.Env.PyObject_SetAttr(m, d, bV, K)
	a = m.M
	bX = ds
	goto aP
aQ:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		v = bY
		goto k
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	v = b0
	goto k
}
func Fn7882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7883(m, b)
	a = m.M
	return c
}
func Fn9159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ci, b, f, ab, ap, cj, ck, cl, cm, aq, ar, o, cn, as, at int32
	var co, cp, au, c, av, cq, aw, ax, ay, p, ac, az, aA, ad, cr, i int32
	var ae, cs, H, af, aB, aC, aD, aE, B, aF, aG, aH, aI, ct, I, aJ int32
	var aK, aL, aM, J, aN, aO, C, cu, ag, q, cv, aP, ah, aQ, ai, aR int32
	var cw, K, d, e, L, aS, cx, cy, cz, aT, cA, j, cB, aU, cC, cD int32
	var cE, cF, aV, cG, cH, cI, cJ, aW, cK, cL, cM, N, aX, cN, cO, cP int32
	var aY, cQ, k, cR, cS, D, E, aZ, a0, aj, ak, a1, a2, l, r, O int32
	var P, a3, u, a4, a5, a6, a7, cT, cU, cV, v, F, a8, a9, al, am int32
	var ba, bb, Q, n, s, R, cW, G, bc, bd, be, bf, bg, bh, bi, bj int32
	var S, bk, bl, bm, bn, bo, bp, cX, bq, cY, br, cZ, T, bs, bt, U int32
	var bu, bv, V, bw, bx, by, h, w, x, y, c0, bz, c1, c2, c3, bA int32
	var c4, c5, c6, c7, g, bB, bC, bD, bE, c8, c9, da, db, dc, an, bF int32
	var bG, dd, ao, t, bH, W, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, X, bX, bY, bZ, b0, b1, b2, b3, b4, b5, de int32
	var df, b6, dg, dh, di, dj, z, b7, b8, b9, ca, dk, dl, cb, cc, Y int32
	var cd, ce, Z, cf, cg, ch, A int32
	var dm int64
	_, _, _, _, _, _ = cl, cz, cE, cI, cM, cP
	aa = 0
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ab != 0 {
		goto R
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 55425
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ap+67918, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f:
	ch = m.G1
	Fn8894(m, ch+47119, 720, ch+1770)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
R:
	cm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[136])))
	o = m.Env.X_PyType_Lookup(m, aq, ar)
	a = m.M
	if o == 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cn)+136))
	if as != 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
	c = o
B:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	cq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	p = m.Env.X_PyType_Lookup(m, ax, ay)
	a = m.M
	if p == av {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)+136))
	if az != 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		i = p
		ae = ac
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	i = p
	ae = ac
C:
	cs = m.G32
	if ae == cs {
		goto W
	}
	B = i
	aF = 0
	aG = b + 100
	aH = -2147483648
X:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	ct = Fn8882(m, B, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ct
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ag = cu
Y:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto Z
	}
	cv = m.G5
	if q != cv {
		goto aa
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aP != 0 {
		ag = aP
		goto Y
	}
	ah = 0
	K = ah
	d = ah
	e = ah
ab:
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if L != 0 {
		goto ac
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 47325
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aS+67918, b+16)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn8894(m, by+47119, 721, by+1770)
	a = m.M
	Fn9106(m, C, b+124, b+120, b+116)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if y == 0 {
		t = h
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bz != 0 {
		goto ad
	}
	c1 = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	g = c1
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if g == 0 {
		t = h
		goto j
	}
	c8 = m.G26
	if g == c8 {
		goto I
	}
	c9 = m.G14
	if g == c9 {
		goto I
	}
	da = m.G5
	if g != da {
		goto ae
	}
I:
	db = m.G26
	an = base.B2i32(g == db)
af:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if an < 0 {
		t = h
		goto j
	}
	if an != 0 {
		goto ag
	}
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8903(m, dd, h, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	t = ao
j:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = K
	if W == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if t == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
T:
	au = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, o, ab, aq)
	a = m.M
	if au == 0 {
		goto a
	}
	c = au
	goto B
S:
	co = m.G4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetObject(m, cp, ar)
	a = m.M
	goto a
h:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
U:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, ay)
	a = m.M
	goto h
V:
	ad = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, p, aw, ax)
	a = m.M
	if ad == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = ad
	ae = cr
	goto C
W:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto K
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	B = af
	aF = H
	aG = b + 96
	aH = 1
	goto X
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ak:
	cw = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	K = q
	d = ai
	e = cw
	goto ab
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if z == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b9 {
		A = G
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ca
	if ca != 0 {
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = G
	goto c
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+14230)
	a = m.M
	if df != 0 {
		goto M
	}
	b6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b6 != 0 {
		z = b6
		goto n
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto M
	}
	dh = m.G1
	di = m.G24
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+53211)
	a = m.M
M:
	z = 0
	goto n
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		j = L
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = cA
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	cB = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if cB == 0 {
		aU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 17963
		cC = m.G17
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, aU+67918, b+32)
		a = m.M
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cF == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 25101
		cG = m.G17
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		cI = m.Env.PyErr_Format(m, cH, aV+67918, b+48)
		a = m.M
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if cJ == 0 {
		aW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW + 59704
		cK = m.G17
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		cM = m.Env.PyErr_Format(m, cL, aW+67918, b+64)
		a = m.M
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if N == 0 {
		aX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 50807
		cN = m.G17
		cO = *(*int32)(unsafe.Add(a, uint32(cN)))
		cP = m.Env.PyErr_Format(m, cO, aX+67918, b+80)
		a = m.M
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		k = N
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	k = cQ
an:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cS = m.G32
	if cR == cS {
		goto ao
	}
	l = 0
	r = k
	O = b + 100
	P = -2147483648
o:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	u = Fn8882(m, r, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if l == a3 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if u == 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G32
	if cT == cU {
		goto aq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = -2147483644
	n = 0
	s = cV
	R = b + 96 | 4
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	dm = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_rotl(dm, int64(32))
	G = Fn8882(m, s, R, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	if n == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if G == bi {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = K
	if S == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	if br != 0 {
		goto al
	}
	cZ = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	z = cZ
	goto n
ao:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
as:
	aj = 1
	ak = b + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = E
	r = D
	O = ak
	P = aj
	goto o
ap:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto b
aq:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	al = 5
	am = b + 96
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = al
	n = F
	s = v
	R = am
	goto q
ag:
	if h == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = K
	if X == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		A = b3
		goto c
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	A = b5
	goto c
ad:
	c2 = m.G1
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+14230)
	a = m.M
	if c3 != 0 {
		goto Q
	}
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bA != 0 {
		g = bA
		goto F
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto Q
	}
	c5 = m.G1
	c6 = m.G24
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+53211)
	a = m.M
Q:
	g = 0
	goto F
ae:
	dc = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = dc
	goto af
}
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, av, b4, O, aw, Z, ax, aa, ay, b5, b6, ab, az, ac, aA int32
	var P, b7, b8, b9, ca, cb, aB, ad, ae, aC, cc, aD, aE, af, v, w int32
	var cd, ce, cf, cg, aF, ch, d, i, ci, cj, ck, aG, aH, aI, cl, aJ int32
	var cm, aK, cn, co, ag, aL, cp, cq, aM, cr, aN, cs, ct, cu, cv, c int32
	var n, cw, aO, cx, aP, cy, cz, j, ah, cA, cB, cC, cD, aQ, aR, aS int32
	var aT, cE, z, cF, cG, ai, cH, cI, cJ, cK, o, cL, cM, cN, cO, cP int32
	var aj, aU, aV, aW, aX, cQ, ak, cR, A, aY, aZ, cS, cT, cU, a0, s int32
	var a1, a2, a3, cV, Q, cW, a4, cX, cY, al, cZ, a5, c0, c1, k, B int32
	var c2, c3, c4, c5, a6, a7, a8, a9, ba, c6, am, c7, C, bb, bc, c8 int32
	var c9, da, bd, l, db, be, dc, bf, dd, de, p, R, bg, df, dg, an int32
	var ao, bh, bi, bj, bk, x, bl, D, bm, y, bn, bo, bp, bq, ap, br int32
	var bs, dh, di, dj, bt, dk, bu, dl, dm, aq, bv, bw, dn, bx, do, by int32
	var dp, dq, ar, t, E, F, bz, bA, bB, bC, dr, bD, ds, bE, dt, du int32
	var as, h, bF, dv, dw, G, H, bG, bH, at, au, bI, bJ, u, q, S int32
	var T, bK, bL, bM, bN, bO, e, f, g, bP, I, J, K, bQ, bR, bS int32
	var bT, r, U, bU, bV, V, bW, bX, L, W, dx, dy, dz, X, bY, bZ int32
	var Y, b0, b1, b2, N int32
	var dA int64
	_, _ = b9, dz
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	if l3 == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto t
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 37964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29282
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+106922, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	b2 = m.G1
	Fn9238(m, b2+37946, 385, b2+3054)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 37964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 29282
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+106922, b+32)
	a = m.M
	goto d
U:
	L = v + 2
	goto c
V:
	L = v + 3
	goto c
g:
	ch = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == i {
		goto u
	}
	ci = m.G14
	if i == ci {
		goto u
	}
	cj = m.G5
	if i != cj {
		goto W
	}
u:
	ck = m.G26
	aI = base.B2i32(i == ck)
X:
	if aI != 0 {
		goto Y
	}
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[141])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto Z
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	ag = cn
aa:
	if ag != 0 {
		r = ag
		goto h
	}
	aL = 0
	e = aL
	f = aL
	g = 390
a:
	bP = m.G1
	Fn9238(m, bP+37946, g, bP+3054)
	a = m.M
	I = 0
	J = e
	K = f
ab:
	if J == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if K == 0 {
		r = I
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		r = I
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		r = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	r = I
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		N = r
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		N = r
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		N = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	N = r
	goto f
v:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ac
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cc == 0 {
		L = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ad
	}
	af = aD
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = af
	w = b + 56 + af<<2
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd == 0 {
		L = v
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ce != 0 {
		goto af
	}
	L = v + 1
	goto c
R:
	ca = m.G1
	cb = Fn9389(m, l3, aw, b+64, b+56, l2, O, ca+37964)
	a = m.M
	if cb < 0 {
		goto d
	}
	goto v
s:
	if l2 != 2 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b5 = m.G1
	b6 = Fn9389(m, l3, aw, b+64, b+56, l2, O, b5+37964)
	a = m.M
	if b6 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto t
af:
	cf = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cf == 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cg == 0 {
		goto V
	}
	aF = v + 4
	if aF != 2 {
		v = aF
		w = w + 16
		goto ae
	}
	goto g
W:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aG <= aH {
		aI = aH
		goto X
	}
	e = 0
	f = aG
	g = 389
	goto a
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = m.G11
	if cp != cq {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM <= cr>>1 {
		goto al
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aN<<2)))
	c = ct
w:
	n = 0
	if c != 0 {
		goto am
	}
	e = 0
	f = n
	g = 391
	goto a
Z:
	co = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	ag = co
	goto aa
ak:
	cv = Fn9451(m, i)
	a = m.M
	c = cv
	goto w
al:
	cu = Fn9450(m, i)
	a = m.M
	c = cu
	goto w
am:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[142])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto an
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	j = cy
ao:
	ah = 392
	if j == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cA = m.G26
	if j == cA {
		goto x
	}
	cB = m.G14
	if j == cB {
		goto x
	}
	cC = m.G5
	if j != cC {
		goto ap
	}
x:
	cD = m.G26
	aR = base.B2i32(j == cD)
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aR == 0 {
		goto z
	}
	cE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[143])))
	cF = m.G5
	if z != cF {
		goto ar
	}
	cG = m.G5
	if c != cG {
		goto i
	}
n:
	dr = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[144])))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bE == 0 {
		goto as
	}
	dt = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	as = dt
at:
	if as != 0 {
		h = as
		goto j
	}
	e = c
	f = n
	g = 393
	goto a
an:
	cz = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	j = cz
	goto ao
j:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bF + 1
au:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = m.G32
	if dv == dw {
		goto av
	}
	u = h
	q = 0
	S = b + 68
	T = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bK = Fn9231(m, u, S, T)
	a = m.M
	if q == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bK == 0 {
		goto aw
	}
	I = bK
	J = c
	K = h
	goto ab
B:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	e = c
	f = n
	g = bC
	goto a
q:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		e = c
		f = n
		g = F
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		e = c
		f = n
		g = F
		goto a
	}
	bB = E
	bC = F
	goto B
ap:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aq
	}
	E = j
	F = 392
	goto q
b:
	e = c
	f = 0
	g = t
	goto a
z:
	aX = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[146])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if A == 0 {
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		s = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	s = A
C:
	a1 = m.Env.PySequence_Contains(m, s, c)
	a = m.M
	if 0 <= a1 {
		goto ay
	}
	E = s
	F = 394
	goto q
D:
	if aW != 0 {
		goto n
	}
	goto z
i:
	o = m.Env.PyObject_RichCompare(m, c, z, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cL = m.G26
	if o == cL {
		goto E
	}
	cM = m.G14
	if o == cM {
		goto E
	}
	cN = m.G5
	if o != cN {
		goto az
	}
E:
	cO = m.G26
	aj = base.B2i32(o == cO)
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if aj < 0 {
		t = ah
		goto b
	}
	aW = aj
	goto D
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G25
	if ai == cH {
		goto i
	}
	cI = m.G27
	if ai != cI {
		goto aB
	}
	if c == z {
		goto n
	}
	goto i
aB:
	cJ = m.G33
	if ai != cJ {
		goto i
	}
	if c == z {
		goto n
	}
	cK = m.Env.PyUnicode_Equal(m, c, z)
	a = m.M
	aW = base.B2i32(cK != 0)
	goto D
az:
	cP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aj = cP
	goto aA
ax:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aZ, cT)
	a = m.M
	if cU != 0 {
		goto aC
	}
	e = c
	f = n
	g = 394
	goto a
G:
	a0 = Fn9245(m, ak)
	a = m.M
	if a0 != 0 {
		s = a0
		goto C
	}
	e = c
	f = n
	g = 394
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a1 != 1 {
		goto aD
	}
	cW = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[147])))
	if Q == 0 {
		goto aE
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	al = cX
aF:
	if al != 0 {
		h = al
		goto j
	}
	e = c
	f = 0
	g = 395
	goto a
aD:
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[148])))
	if Q == 0 {
		goto aG
	}
	c0 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = c0
aH:
	B = 396
	if k == 0 {
		t = B
		goto b
	}
	c2 = m.G26
	if k == c2 {
		goto I
	}
	c3 = m.G14
	if k == c3 {
		goto I
	}
	c4 = m.G5
	if k != c4 {
		goto aI
	}
I:
	c5 = m.G26
	a7 = base.B2i32(k == c5)
aJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if a7 != 0 {
		goto K
	}
	ba = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[145])))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[149])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c6, am, c7)
	a = m.M
	if C == 0 {
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		l = C
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	l = C
L:
	db = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[150])))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bf == 0 {
		goto aL
	}
	dd = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	p = dd
aM:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto aN
	}
	if 1073741823 < R {
		goto M
	}
	bg = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = m.G32
	if df == dg {
		goto aO
	}
	x = 0
	bl = b + 68
	D = p
	bm = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn9231(m, D, bl, bm)
	a = m.M
	if x == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	ap = 0
	if y == ap {
		e = c
		f = ap
		g = B
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dh = m.G5
	if y == dh {
		goto P
	}
K:
	dn = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[151])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if by == 0 {
		goto aQ
	}
	dp = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	ar = dp
aR:
	if ar != 0 {
		h = ar
		goto j
	}
	t = 399
	goto b
aE:
	cY = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	al = cY
	goto aF
aG:
	c1 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = c1
	goto aH
aI:
	a6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aJ
	}
	E = k
	F = 396
	goto q
aK:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aS
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bc, c9)
	a = m.M
	if da == 0 {
		t = B
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bd = Fn9245(m, am)
	a = m.M
	if bd == 0 {
		t = B
		goto b
	}
	l = bd
	goto L
aL:
	de = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	p = de
	goto aM
aN:
	if 1073741823 < R {
		t = B
		goto b
	}
	bv = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	bw = 396
	if bv == 0 {
		bB = l
		bC = bw
		goto B
	}
	t = bw
	goto b
aO:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh + 1
aT:
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	x = ao
	bl = b + 64
	D = an
	bm = 2
	goto aP
P:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[152])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bu == 0 {
		goto aV
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	aq = dl
aW:
	if aq != 0 {
		h = aq
		goto j
	}
	e = c
	f = ap
	g = 397
	goto a
O:
	di = m.G5
	if y != di {
		goto K
	}
	goto P
aV:
	dm = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	aq = dm
	goto aW
aQ:
	dq = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	ar = dq
	goto aR
as:
	du = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	as = du
	goto at
av:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
aY:
	at = 3
	au = b + 64
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = G
	q = H
	S = au
	T = at
	goto o
aw:
	e = c
	f = h
	g = 400
	goto a
}
func Fn10462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, cm, b, aA, ag, ah, aB, ai, aC, aj, aD, cn, co, aE, cp, aF int32
	var cq, aG, I, cr, ak, cs, J, aH, al, K, aI, L, aJ, ct, aK, cu int32
	var aL, v, cv, aM, aN, cw, cx, cy, N, cz, cA, s, e, O, P, aO int32
	var cB, cC, c, aP, aQ, aR, aS, cD, aT, cE, aU, cF, cG, r, aV, aW int32
	var aX, cH, cI, g, cJ, am, an, Q, cK, cL, cM, aY, t, cN, cO, w int32
	var aZ, a0, cP, cQ, ao, ap, a1, a2, a3, a4, aq, x, a5, a6, y, a7 int32
	var a8, a9, ba, R, bb, bc, bd, be, cR, ar, cS, z, bf, bg, cT, cU int32
	var cV, bh, p, cW, cX, as, at, bi, bj, bk, bl, bm, A, u, bn, j int32
	var bo, bp, bq, br, cY, cZ, c0, c1, bs, bt, bu, bv, c2, c3, d, c4 int32
	var B, au, S, c5, c6, c7, bw, k, c8, av, T, c9, da, db, bx, q int32
	var by, dc, dd, bz, de, df, bA, bB, bC, bD, bE, C, D, bF, bG, h int32
	var l, i, bH, bI, bJ, bK, bL, bM, bN, bO, dg, dh, aw, ax, bP, bQ int32
	var bR, bS, ay, E, bT, bU, F, bV, bW, bX, bY, U, bZ, b0, b1, di int32
	var az, dj, dk, dl, dm, b2, V, W, b3, b4, f, n, o, b5, X, G int32
	var b6, b7, Y, b8, b9, Z, ca, cb, aa, cc, cd, ce, ab, dn, do, dp int32
	var ac, cf, cg, ad, ch, ci, ae, cj, ck, cl, H int32
	var dq, dr int64
	_, _, _, _, _ = cv, cy, dl, dm, dp
	af = 0
	cm = m.G0
	b = cm - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dr
	if l3 == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11216
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aM = v + 7868
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto T
	}
	aN = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, v+106922, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cl = m.G1
	Fn10343(m, cl+11196, 311, cl+2132)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 11216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 29282
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+106922, b+48)
	a = m.M
	goto g
s:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	if P == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 2
t:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, cC, b+96, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c != 0 {
		goto V
	}
	n = 312
	o = e
b:
	b5 = m.G1
	Fn10343(m, b5+11196, n, b5+2132)
	a = m.M
	X = o
	G = 0
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		H = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		H = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		H = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = G
	goto e
f:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = cA
	e = cz
	O = N
	goto s
n:
	switch l2 + -2 {
	case 0:
		al = af
		goto w
	case 1:
		goto X
	default:
		goto Q
	}
o:
	cn = m.G1
	co = Fn10435(m, l3, l1+l2<<2, b+96, b+72, l2, ag, cn+11216)
	a = m.M
	if co < 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		I = aE
		goto Y
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
Z:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	I = aG
Y:
	if 1 < uint32(l2) {
		N = I
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if cr == 0 {
		ce = l2
		goto r
	}
	ak = l2 + 1
	if ak == 2 {
		N = I
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+72+ak<<2)))
	if cs == 0 {
		ce = ak
		goto r
	}
	N = I
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	goto q
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if al != 0 {
		s = L
		e = K
		O = al
		goto s
	}
	ct = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aK {
		goto af
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aK + 1
af:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	N = aL
	goto f
X:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	al = J
	goto w
R:
	aM = v + 8549
	goto S
T:
	aN = 2
	goto U
V:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cD = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[156])))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aU == 0 {
		goto ah
	}
	cF = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, s, aT)
	a = m.M
	r = cF
ai:
	if r != 0 {
		goto aj
	}
	n = 313
	o = c
	goto b
ah:
	cG = m.Env.PyObject_GetAttr(m, s, aT)
	a = m.M
	r = cG
	goto ai
aj:
	aV = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if 0 <= aV {
		goto ak
	}
	V = 313
	W = r
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		f = V
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = V
	o = c
	goto b
a:
	n = f
	o = c
	goto b
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if aV != 0 {
		goto am
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[159])))
	g = Fn10333(m, cI)
	a = m.M
	if g != 0 {
		goto an
	}
	n = 314
	o = c
	goto b
l:
	n = 315
	o = c
	goto b
ao:
	di = m.G5
	if s != di {
		goto ap
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 11216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 14458
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, az+107382, b+32)
	a = m.M
aq:
	n = 317
	o = c
	goto b
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G32
	if dg == dh {
		goto as
	}
	ay = 0
	E = d
	bT = b + 92
	bU = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	F = Fn10335(m, E, bT, bU)
	a = m.M
	Fn10317(m, ay)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	U = 316
	if F == 0 {
		f = U
		goto a
	}
	bZ = 0
	Fn10374(m, F, bZ, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		f = U
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		f = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = U
	o = c
	goto b
c:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if i == 0 {
		f = h
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		f = h
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = h
	goto a
am:
	be = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[157])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[158])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ar, cS)
	a = m.M
	if z == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		p = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	p = z
E:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G32
	if cW == cX {
		goto av
	}
	bm = b + 100
	A = p
	u = 0
	bn = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	j = Fn10335(m, A, bm, bn)
	a = m.M
	if u == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if j == 0 {
		goto l
	}
	cY = m.G26
	if j == cY {
		goto G
	}
	cZ = m.G14
	if j == cZ {
		goto G
	}
	c0 = m.G5
	if j != c0 {
		goto ax
	}
G:
	c1 = m.G26
	bt = base.B2i32(j == c1)
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bt == 0 {
		goto ao
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[159])))
	d = Fn10333(m, c3)
	a = m.M
	if d != 0 {
		goto az
	}
	n = 316
	o = c
	goto b
an:
	cJ = m.G1
	am = 314
	an = 0
	Q = m.Env.PyObject_Repr(m, c)
	a = m.M
	if Q == an {
		h = am
		l = g
		i = an
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[160])))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cM = m.G33
	if cL == cM {
		t = Q
		goto aA
	}
	aY = Fn10453(m, Q, cK)
	a = m.M
	if aY == 0 {
		h = am
		l = g
		i = an
		goto c
	}
	t = aY
aA:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[161])))
	w = m.Env.PyUnicode_Concat(m, cO, t)
	a = m.M
	if w == 0 {
		h = am
		l = g
		i = t
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G32
	if cP == cQ {
		goto aB
	}
	aq = 0
	x = g
	a5 = b + 100
	a6 = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	y = Fn10335(m, x, a5, a6)
	a = m.M
	Fn10317(m, aq)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	R = 314
	if y == 0 {
		f = R
		goto a
	}
	bb = 0
	Fn10374(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		f = R
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		f = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = R
	o = c
	goto b
aB:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	aq = ap
	x = ao
	a5 = b + 96
	a6 = 2
	goto aC
au:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aF
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bg, cU)
	a = m.M
	if cV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bh = Fn10336(m, ar)
	a = m.M
	if bh == 0 {
		goto l
	}
	p = bh
	goto E
av:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bm = b + 96
	A = as
	u = at
	bn = 3
	goto aw
ax:
	bs = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto ay
	}
	V = 315
	W = j
	goto al
az:
	c4 = m.G1
	B = 316
	au = 0
	S = m.Env.PyObject_Repr(m, c)
	a = m.M
	if S == au {
		h = B
		l = d
		i = au
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[160])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = m.G33
	if c6 == c7 {
		k = S
		goto aI
	}
	bw = Fn10453(m, S, c5)
	a = m.M
	if bw == 0 {
		h = B
		l = d
		i = au
		goto c
	}
	k = bw
aI:
	c8 = m.G1
	av = 0
	T = m.Env.PyObject_Repr(m, O)
	a = m.M
	if T == av {
		D = av
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[160])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+4))
	db = m.G33
	if da == db {
		q = T
		goto aJ
	}
	bx = Fn10453(m, T, c9)
	a = m.M
	if bx == 0 {
		D = av
		goto N
	}
	q = bx
aJ:
	by = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bB = 25
	bC = 31
	bD = 2
	bE = 7
	C = Fn10454(m, b+96, 4, de+df+47, bA<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bA)>>(uint(bD)%32))&bE|(bz<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bz)>>(uint(bD)%32))&bE))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = q
N:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		h = B
		l = d
		i = D
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		h = B
		l = d
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = B
	l = d
	i = D
	goto c
as:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aL:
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
	ay = ax
	E = aw
	bT = b + 88
	bU = 2
	goto at
ap:
	dm = m.Env.PyDict_SetDefaultRef(m, s, c, O, b+96)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b2 == 0 {
		goto aq
	}
	X = c
	G = b2
	goto W
}
func Fn12084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cT, e, b, cU, cV, bf, cW, cX, cY, cZ, bg, bh, aF, bi, bj, V int32
	var aG, c0, bk, c1, c2, c3, c4, aH, W, bl, bm, x, bn, bo, c5, c6 int32
	var bp, bq, br, X, bs, bt, c7, c8, bu, c9, da, y, bv, Y, bw, bx int32
	var db, Z, dc, dd, de, df, dg, dh, by, di, dj, dk, aa, C, bz, ab int32
	var bA, dl, dm, aI, bB, dn, bC, do, dp, dq, r, z, dr, aJ, ds, bD int32
	var dt, aK, du, dv, dw, dx, dy, dz, dA, aL, dB, D, bE, bF, dC, dD int32
	var bG, dE, bH, aM, dF, E, bI, bJ, dG, dH, bK, dI, bL, k, p, bM int32
	var bN, bO, dJ, F, ac, bP, aN, aO, bQ, dK, bR, aP, bS, bT, ad, l int32
	var ae, dL, dM, aQ, bU, af, bV, bW, bX, ag, dN, dO, bY, dP, bZ, dQ int32
	var dR, d, b0, dS, b1, aR, dT, b2, dU, dV, c, G, dW, b3, dX, dY int32
	var dZ, d0, A, b4, d1, H, aS, b5, aT, b6, b7, b8, b9, I, ca, cb int32
	var aU, aV, aW, d2, d3, aX, cc, d4, aY, cd, d5, ce, n, d6, d7, d8 int32
	var d9, ea, ah, cf, cg, eb, ec, ed, ch, ee, ef, J, ci, eg, ai, aZ int32
	var aj, eh, ei, a0, cj, ej, ak, ck, ek, al, a1, am, el, cl, em, a2 int32
	var en, an, cm, eo, K, cn, ep, ao, a3, ap, co, eq, cp, er, a4, es int32
	var aq, cq, et, ar, a5, as, cr, eu, ev, a6, ew, at, cs, o, ex, ey int32
	var ez, eA, eB, au, ct, cu, q, cv, cw, cx, cy, cz, eC, eD, L, cA int32
	var av, f, cB, cC, cD, cE, a7, cF, eE, cG, aw, cH, cI, a8, a9, ba int32
	var bb, cJ, cK, cL, N, O, P, Q, cM, cN, R, S, T, ax, ay, az int32
	var aA, aB, aC, cO, cP, s, t, u, v, w, cQ, cR, g, i, h, j int32
	var bc, eF, cS, U, aD, aE, bd, be int32
	var eG, eH, B float64
	cT = m.G0
	e = cT - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cU {
	case 0:
		goto O
	case 1:
		goto P
	default:
		bd = e
		be = 0
	}
u:
	m.G0 = bd + 16
	return be
g:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn11842(m, U)
	a = m.M
	bd = aD
	be = aE
	goto u
b:
	bc = 0
	eF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if eF == bc {
		U = g
		aD = h
		aE = bc
		goto g
	}
	cS = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, cS+54072, j, cS+1278)
	a = m.M
	U = g
	aD = h
	aE = bc
	goto g
h:
	if w == 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = s
	i = t
	h = u
	j = v
	goto b
v:
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	s = ax
	t = ay
	u = az
	v = aB
	w = aC
	goto h
i:
	if R == 0 {
		s = l0
		t = l1
		u = e
		v = S
		w = T
		goto h
	}
	ax = l0
	ay = l1
	az = e
	aA = R
	aB = S
	aC = T
	goto v
m:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		R = N
		S = O
		T = P
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		R = N
		S = O
		T = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	R = N
	S = O
	T = P
	goto i
w:
	cL = 0
	N = cL
	O = cJ
	P = cL
	Q = cK
	goto m
x:
	if bb == 0 {
		R = a8
		S = a9
		T = ba
		goto i
	}
	N = a8
	O = a9
	P = ba
	Q = bb
	goto m
j:
	ae = ad
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dL <= ae {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dM+ae<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	if af == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	bX = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = m.G5
	if ag == dN {
		goto y
	}
	dO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[164])))
	dP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bZ == 0 {
		goto T
	}
	dQ = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, ag, bY)
	a = m.M
	d = dQ
U:
	b0 = 295
	if d == 0 {
		cJ = b0
		cK = l
		goto w
	}
	dS = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[164])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if b2 == 0 {
		goto V
	}
	dU = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, aR, b1)
	a = m.M
	c = dU
W:
	if c != 0 {
		goto X
	}
	N = d
	O = b0
	P = 0
	Q = l
	goto m
P:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if l2 != 0 {
		goto Y
	}
	a8 = 0
	a9 = 297
	ba = bP
	bb = ac
	goto x
O:
	cV = m.G5
	if l2 == cV {
		goto Z
	}
	bf = 252
	if l2 == 0 {
		g = l0
		i = l1
		h = e
		j = bf
		goto b
	}
	cW = m.G1
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetString(m, cY, cW+38944)
	a = m.M
	g = l0
	i = l1
	h = e
	j = bf
	goto b
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = m.Env.PySequence_List(m, cZ)
	a = m.M
	if bg == 0 {
		g = l0
		i = l1
		h = e
		j = 277
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		g = l0
		i = l1
		h = e
		j = 278
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bi == 0 {
		goto z
	}
	bj = aF + 8
	V = aF
	aG = bi
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aG <= c0>>1 {
		goto ab
	}
	bk = aG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+bk<<2)))
	aH = c2
ac:
	if aH != 0 {
		goto ad
	}
	g = l0
	i = l1
	h = e
	j = 280
	goto b
z:
	dn = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bC {
		goto ae
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bC + 1
ae:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[165])))
	if z == 0 {
		goto af
	}
	dr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[166])))
	if aJ == 4 {
		goto ag
	}
	switch aJ + -128 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	switch aJ + -1 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
ai:
	aL = m.G1
	dB = m.G0
	D = dB - 16
	m.G0 = D
	bE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[167])))
	if bE != 0 {
		bG = bE
		goto am
	}
	bF = 0
	dC = Fn12089(m, aL+1028480)
	a = m.M
	if dC < bF {
		bH = bF
		goto an
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[167])))
	bG = dD
am:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	dE = Fn11824(m, bG, D+12, -2147483647)
	a = m.M
	bH = dE
an:
	m.G0 = D + 16
	k = bH
e:
	if k != 0 {
		goto ao
	}
	g = l0
	i = l1
	h = e
	j = 291
	goto b
ab:
	c3 = m.G1
	c4 = Fn12085(m, c3+1028500, V)
	a = m.M
	aH = c4
	goto ac
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if W == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, c6, e+8, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if bp == 0 {
		g = l0
		i = l1
		h = e
		j = 281
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	if X == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = m.Env.PyDict_GetItemWithError(m, c7, c8)
	a = m.M
	if bu != 0 {
		y = bu
		goto B
	}
	c9 = m.G5
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		y = c9
		goto B
	}
	g = l0
	i = l1
	h = e
	j = 282
	goto b
B:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + 1
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if Y == 0 {
		Z = y
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bw {
		Z = y
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx
	if bx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = db
C:
	dc = m.G5
	if Z != dc {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = m.Env.PyDict_SetItem(m, dd, de, df)
	a = m.M
	if !(0 <= dg) {
		g = l0
		i = l1
		h = e
		j = 284
		goto b
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bB != 0 {
		bj = aI + 8
		V = aI
		aG = bB
		goto aa
	}
	goto z
as:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = Fn12038(m, Z, dh)
	a = m.M
	if !(0 <= by) {
		g = l0
		i = l1
		h = e
		j = 285
		goto b
	}
	if by == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dk = m.Env.PyDict_DelItem(m, di, dj)
	a = m.M
	if !(0 <= dk) {
		g = l0
		i = l1
		h = e
		j = 287
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bz <= ab {
		goto D
	}
	if ab <= bz>>1 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab + 1
	dl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+ab<<2))) = aa
	goto q
D:
	dm = m.Env.PyList_Append(m, C, aa)
	a = m.M
	if dm != -1 {
		goto q
	}
	g = l0
	i = l1
	h = e
	j = 288
	goto b
af:
	aM = m.G1
	dF = m.G0
	E = dF - 16
	m.G0 = E
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[167])))
	if bI != 0 {
		bK = bI
		goto au
	}
	bJ = 0
	dG = Fn12089(m, aM+1028480)
	a = m.M
	if dG < bJ {
		bL = bJ
		goto av
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[167])))
	bK = dH
au:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	dI = Fn11824(m, bK, E+12, -2147483647)
	a = m.M
	bL = dI
av:
	m.G0 = E + 16
	k = bL
	goto e
ak:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[169])))
	dA = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, dz)
	a = m.M
	k = dA
	goto e
al:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[169])))
	dx = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, dw, 0)
	a = m.M
	k = dx
	goto e
aj:
	aK = 0
	du = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aK, aK, aK)
	a = m.M
	k = du
	goto e
ah:
	bD = 0
	dt = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, bD, bD)
	a = m.M
	k = dt
	goto e
ag:
	ds = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	k = ds
	goto e
ao:
	p = m.Env.PySequence_List(m, k)
	a = m.M
	if p == 0 {
		cJ = 291
		cK = k
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bO = 0
	dJ = m.Env.PyList_Sort(m, p)
	a = m.M
	if !(bO <= dJ) {
		ax = l0
		ay = l1
		az = e
		aA = p
		aB = 291
		aC = bO
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ad = 0
	l = p
	goto j
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bQ {
		bR = aO
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = dK
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		ad = aN
		l = ac
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT
	if bT != 0 {
		ad = aN
		l = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ad = aN
	l = ac
	goto j
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cF {
		cG = a7
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cF + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = eE
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bd = e
	be = cG
	goto u
a:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if f != 0 {
		ae = bX
		goto Q
	}
	goto y
k:
	f = int32(uint32(av^-1) >> 31)
	goto a
t:
	if L == 0 {
		f = A
		goto a
	}
	if H&2 != 0 {
		goto ay
	}
	cA = L
az:
	av = cA
	goto k
l:
	a8 = d
	a9 = 295
	ba = c
	bb = l
	goto x
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = eC - eD
	goto t
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		U = l0
		aD = e
		aE = cx
		goto g
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	U = l0
	aD = e
	aE = cz
	goto g
T:
	dR = m.Env.PyObject_GetAttr(m, ag, bY)
	a = m.M
	d = dR
	goto U
V:
	dV = m.Env.PyObject_GetAttr(m, aR, b1)
	a = m.M
	c = dV
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G25
	if G != dW {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = m.G25
	if b3 != dX {
		goto aC
	}
	eG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(eG, eH) == 0 {
		goto c
	}
	f = 1
	goto a
d:
	if q < 0 {
		goto l
	}
	f = q
	goto a
f:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if o == 0 {
		goto l
	}
	ex = m.G26
	if o == ex {
		goto I
	}
	ey = m.G14
	if o == ey {
		goto I
	}
	ez = m.G5
	if o != ez {
		goto aD
	}
I:
	eA = m.G26
	au = base.B2i32(o == eA)
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		q = au
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		q = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = au
	goto d
c:
	f = 0
	goto a
aB:
	d0 = m.G27
	if G != d0 {
		goto aF
	}
	A = 1
	if d == c {
		f = A
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G27
	if b4 != d1 {
		goto aG
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != aS {
		goto aH
	}
	I = int32(uint32(H) >> 3)
aI:
	if I == 0 {
		f = A
		goto a
	}
	if I == 1 {
		goto aA
	}
	ca = I << 2
	cb = 8
	aU = d + ca + cb
	aV = I
	aW = c + ca + cb
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d2 - d3
	if uint32(aV) < 2 {
		L = aX
		goto t
	}
	cc = -4
	if aX == 0 {
		aU = aU + cc
		aV = aV + -1
		aW = aW + cc
		goto aJ
	}
	L = aX
	goto t
aC:
	dY = m.G27
	if b3 != dY {
		goto f
	}
	dZ = Fn12087(m, d, c)
	a = m.M
	q = dZ
	goto d
aF:
	eb = m.G33
	if G != eb {
		goto aK
	}
	if d != c {
		goto aL
	}
	f = 1
	goto a
aG:
	d4 = m.G25
	if b4 != d4 {
		goto f
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aY) {
		goto aM
	}
	cd = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(B, base.F64_convert_i32_s(d5*(cd-aY&3))) == 0 {
		goto c
	}
	f = cd
	goto a
aH:
	b5 = 3
	aT = H & b5
	b6 = aS & b5
	if !(uint32(aT) <= uint32(b6)) {
		av = -1
		goto k
	}
	if !(uint32(b6) <= uint32(aT)) {
		av = 1
		goto k
	}
	b7 = 3
	b8 = int32(uint32(H) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(aS)>>(uint(b7)%32))) * (1 - aT)
	if b9 != 0 {
		av = b9
		goto k
	}
	I = b8
	goto aI
aM:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aN
	}
	if base.F64_le(B, float64(0)) == 0 {
		goto c
	}
	f = A
	goto a
aN:
	ce = aY & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(ce) {
		goto c
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		f = A
		goto a
	}
aP:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if n == 0 {
		goto l
	}
	d6 = m.G26
	if n == d6 {
		goto J
	}
	d7 = m.G14
	if n == d7 {
		goto J
	}
	d8 = m.G5
	if n != d8 {
		goto aQ
	}
J:
	d9 = m.G26
	ah = base.B2i32(n == d9)
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		q = ah
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		q = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = ah
	goto d
aO:
	if ce == 0 {
		f = A
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	ea = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ah = ea
	goto aR
aK:
	ef = m.G42
	if G != ef {
		goto aS
	}
	J = 1
	if d == c {
		f = J
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = m.G42
	if ci != eg {
		goto aT
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai < aZ {
		goto aU
	}
	aj = aZ
aV:
	if aj != 0 {
		goto aW
	}
	if ai == 0 {
		goto c
	}
	f = J
	goto a
aL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G33
	if ec != ed {
		goto f
	}
	ch = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ch != -1 {
		goto aX
	}
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto l
	}
aX:
	f = int32(uint32(ch^-1) >> 31)
	goto a
aS:
	eo = m.G38
	if G != eo {
		goto f
	}
	K = 1
	if d == c {
		f = K
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G38
	if cn != ep {
		goto aY
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao < a3 {
		goto aZ
	}
	ap = a3
a0:
	if ap != 0 {
		goto a1
	}
	if ao == 0 {
		goto c
	}
	f = K
	goto a
aT:
	ek = m.G38
	if ci != ek {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al < a1 {
		goto a2
	}
	am = a1
a3:
	if am != 0 {
		goto a4
	}
	if al == 0 {
		goto c
	}
	f = J
	goto a
aW:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a0 = eh - ei
	if aj < 2 {
		ak = a0
		goto K
	}
	if a0 != 0 {
		ak = a0
		goto K
	}
	cj = 16
	ej = m.Env.Memcmp(m, d+cj, c+cj, aj)
	a = m.M
	ak = ej
K:
	if ak != 0 {
		goto a5
	}
	ck = ai - aZ
a6:
	if ck <= -1 {
		goto c
	}
	f = J
	goto a
aU:
	aj = ai
	goto aV
a5:
	ck = ak
	goto a6
a4:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	a2 = el - em
	if am < 2 {
		an = a2
		goto L
	}
	if a2 != 0 {
		an = a2
		goto L
	}
	en = m.Env.Memcmp(m, d+16, cl, am)
	a = m.M
	an = en
L:
	if an != 0 {
		goto a7
	}
	cm = al - a1
a8:
	if cm <= -1 {
		goto c
	}
	f = J
	goto a
a2:
	am = al
	goto a3
a7:
	cm = an
	goto a8
aY:
	et = m.G42
	if cn != et {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < a5 {
		goto a9
	}
	as = a5
ba:
	if as != 0 {
		goto bb
	}
	if ar == 0 {
		goto c
	}
	f = K
	goto a
a1:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	a4 = eq - er
	if ap < 2 {
		aq = a4
		goto M
	}
	if a4 != 0 {
		aq = a4
		goto M
	}
	es = m.Env.Memcmp(m, co, cp, ap)
	a = m.M
	aq = es
M:
	if aq != 0 {
		goto bc
	}
	cq = ao - a3
bd:
	if cq <= -1 {
		goto c
	}
	f = K
	goto a
aZ:
	ap = ao
	goto a0
bc:
	cq = aq
	goto bd
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a6 = eu - ev
	if as < 2 {
		at = a6
		goto N
	}
	if a6 != 0 {
		at = a6
		goto N
	}
	ew = m.Env.Memcmp(m, cr, c+16, as)
	a = m.M
	at = ew
N:
	if at != 0 {
		goto be
	}
	cs = ar - a5
bf:
	if -1 < cs {
		f = K
		goto a
	}
	goto c
a9:
	as = ar
	goto ba
be:
	cs = at
	goto bf
aD:
	eB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	au = eB
	goto aE
ay:
	cA = 0 - L
	goto az
}
func Fn12150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aU, cC, W, aV, ar, aW, as, aX, cD, cE, at, aY, au, aZ int32
	var X, cF, cG, cH, cI, cJ, a0, av, aw, a1, cK, a2, a3, ax, w, x int32
	var cL, cM, cN, cO, a4, e, c, a5, cP, a6, cQ, a7, cR, cS, j, a8 int32
	var cT, cU, a9, ba, bb, bc, cV, ay, Y, bd, n, cW, be, cX, bf, cY int32
	var cZ, k, c0, c1, bg, bh, bi, c2, az, Z, bj, d, c3, q, c4, bk int32
	var c5, c6, c7, G, aA, bl, aB, bm, bn, bo, bp, H, bq, aC, aD, aE int32
	var c8, c9, aF, br, da, db, aG, dc, dd, I, bs, aa, bt, l, de, aH int32
	var bu, df, dg, dh, J, aI, bv, aJ, bw, bx, by, bz, K, bA, aK, aL int32
	var aM, di, dj, aN, bB, dk, dl, aO, bC, dm, dn, y, aP, bD, bE, bF int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bG, bH, dy, z, i, bI int32
	var bJ, A, bK, bL, bM, dz, dA, bN, dB, dC, L, aQ, bO, bP, N, dD int32
	var dE, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, O, b0, ab, P, b1 int32
	var b2, b3, dF, dG, b4, dH, dI, Q, aR, b5, b6, b7, b8, R, dJ, dK int32
	var b9, ca, cb, cc, cd, ac, ad, ae, ce, cf, af, ag, ah, ai, f, g int32
	var h, cg, aS, S, aj, ak, al, ch, ci, cj, aT, B, C, D, E, F int32
	var ck, cl, r, s, t, u, cm, cn, o, v, p, co, cp, am, cq, cr int32
	var an, cs, ct, T, ao, dL, dM, dN, ap, cu, cv, aq, cw, cx, cy, U int32
	var V int32
	var dO, dP, dQ, cz, cA int64
	var dR float64
	_, _ = cH, dN
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	if l3 == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto x
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 92805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 29282
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, X+106922, b)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	cy = m.G1
	Fn11831(m, cy+92646, 695, cy+1278)
	a = m.M
	U = b
	V = 0
g:
	m.G0 = U + 80
	return V
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 92805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 29282
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ao+106922, b+32)
	a = m.M
	goto e
T:
	T = w + 2
	goto b
U:
	T = w + 3
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
V:
	cP = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[172])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a7 == 0 {
		goto W
	}
	cR = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, e, a6)
	a = m.M
	j = cR
X:
	if j != 0 {
		goto Y
	}
	a8 = m.G1
	Fn11831(m, a8+92646, 696, a8+1278)
	a = m.M
	o = b
	v = c
	p = 0
i:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	am = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if am == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if an == 0 {
		U = o
		V = p
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cs {
		U = o
		V = p
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ct
	if ct != 0 {
		U = o
		V = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	U = o
	V = p
	goto g
A:
	a0 = (2 - l2) & 3
	if a0 == 0 {
		ax = l2
		goto Z
	}
	av = l2
	aw = b + 72 + l2<<2
	a1 = a0
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK == 0 {
		T = av
		goto b
	}
	a2 = av + 1
	a3 = a1 + -1
	if a3 != 0 {
		av = a2
		aw = aw + 4
		a1 = a3
		goto aa
	}
	ax = a2
Z:
	if uint32(l2+1) < 3 {
		goto h
	}
	w = ax
	x = b + 72 + ax<<2
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if cL == 0 {
		T = w
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cM != 0 {
		goto ac
	}
	T = w + 1
	goto b
Q:
	cI = m.G1
	cJ = Fn12017(m, l3, aV, b+56, b+72, l2, W, cI+92805)
	a = m.M
	if cJ < 0 {
		goto e
	}
	goto A
x:
	if l2 != 2 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto h
y:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aX {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	cD = m.G1
	cE = Fn12017(m, l3, aV, b+56, b+72, l2, W, cD+92805)
	a = m.M
	if cE < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto y
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cN == 0 {
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cO == 0 {
		goto U
	}
	a4 = w + 4
	if a4 != 2 {
		w = a4
		x = x + 16
		goto ab
	}
	goto h
W:
	cS = m.Env.PyObject_GetAttr(m, e, a6)
	a = m.M
	j = cS
	goto X
Y:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G27
	if cT != cU {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 <= 1073741823 {
		goto ai
	}
	n = j
p:
	cW = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[164])))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bf == 0 {
		goto aj
	}
	cY = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, e, be)
	a = m.M
	k = cY
ak:
	if k != 0 {
		goto al
	}
	f = c
	g = 697
	h = 0
a:
	cg = m.G1
	Fn11831(m, cg+92646, g, cg+1278)
	a = m.M
	B = b
	C = f
	D = h
	E = 0
	F = n
q:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		r = B
		s = C
		t = D
		u = E
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		r = B
		s = C
		t = D
		u = E
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	r = B
	s = C
	t = D
	u = E
r:
	if t == 0 {
		o = r
		v = s
		p = u
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		o = r
		v = s
		p = u
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		o = r
		v = s
		p = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = r
	v = s
	p = u
	goto i
s:
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cj = m.G1
	Fn11831(m, cj+92646, aS, cj+1278)
	a = m.M
	aT = 0
	if al == aT {
		r = b
		s = aj
		t = ak
		u = aT
		goto r
	}
	B = b
	C = aj
	D = ak
	E = aT
	F = al
	goto q
C:
	if 1073741823 < ay {
		n = Y
		goto p
	}
	bd = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		n = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = Y
	goto p
ah:
	bb = m.Env.PyNumber_Long(m, j)
	a = m.M
	if bb != 0 {
		goto am
	}
	bc = 0
	aS = 696
	S = j
	aj = c
	ak = bc
	al = bc
	goto s
ai:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	ay = ba
	Y = j
	goto C
am:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = cV
	Y = bb
	goto C
aj:
	cZ = m.Env.PyObject_GetAttr(m, e, be)
	a = m.M
	k = cZ
	goto ak
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G27
	if c0 != c1 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg <= 1073741823 {
		goto ao
	}
	d = k
t:
	c3 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[173])))
	c4 = m.G5
	if q == c4 {
		goto D
	}
	if c == q {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G25
	if bk != c5 {
		goto ap
	}
	c6 = Fn12087(m, c, q)
	a = m.M
	aG = c6
aq:
	if 0 <= aG {
		bt = aG
		goto E
	}
	f = c
	g = 698
	h = d
	goto a
k:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = ag
	g = ah
	h = ai
	goto a
F:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ce {
		f = c
		g = ad
		h = ae
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cf
	if cf != 0 {
		f = c
		g = ad
		h = ae
		goto a
	}
	af = ac
	ag = c
	ah = ad
	ai = ae
	goto k
G:
	if 1073741823 < az {
		d = Z
		goto t
	}
	bj = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		d = Z
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = Z
	goto t
an:
	bi = m.Env.PyNumber_Long(m, k)
	a = m.M
	if bi != 0 {
		goto ar
	}
	ac = k
	ad = 697
	ae = 0
	goto F
ao:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	az = bh
	Z = k
	goto G
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	az = c2
	Z = bi
	goto G
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto H
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if P == 0 {
		goto as
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	b4 = 700
	dH = m.G19
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Q = Fn11824(m, dI, b+60, -2147483647)
	a = m.M
	if Q == b3 {
		f = c
		g = b4
		h = d
		goto a
	}
	aR = 0
	Fn11865(m, Q, aR, aR, aR)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		f = c
		g = b4
		h = d
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	b7 = 700
	if b6 == 0 {
		af = Q
		ag = c
		ah = b7
		ai = d
		goto k
	}
	f = c
	g = b7
	h = d
	goto a
l:
	P = base.B2i32(0 < ab)
	goto c
u:
	if O == 0 {
		P = aH
		goto c
	}
	if J&2 != 0 {
		goto at
	}
	b0 = O
au:
	ab = b0
	goto l
v:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	A = Fn12131(m, d, i)
	a = m.M
	if A != 0 {
		goto av
	}
	f = i
	g = 704
	h = d
	goto a
d:
	if z != 0 {
		i = z
		goto v
	}
	f = c
	g = 703
	h = d
	goto a
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE != 0 {
		goto ax
	}
	bH = bG
ay:
	dy = m.Env.PyLong_FromLong(m, bH+1)
	a = m.M
	z = dy
	goto d
az:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = dw - dx
	goto u
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G27
	dn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[175])))
	if bC != dm {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP&1 == 0 {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		i = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bD + 1
	i = y
	goto v
j:
	l = Fn12131(m, n, c)
	a = m.M
	if l != 0 {
		goto aD
	}
	f = c
	g = 699
	h = d
	goto a
E:
	if bt == 0 {
		goto aA
	}
	goto j
m:
	bt = int32(uint32(aa^-1) >> 31)
	goto E
w:
	if I == 0 {
		goto j
	}
	if G&2 != 0 {
		goto aE
	}
	bs = I
aF:
	aa = bs
	goto m
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = dc - dd
	goto w
D:
	da = m.Env.PyObject_RichCompare(m, c, q, int32(5))
	a = m.M
	db = Fn12046(m, da)
	a = m.M
	aG = db
	goto aq
ap:
	c7 = m.G27
	if bk != c7 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G != aA {
		goto aH
	}
	H = int32(uint32(G) >> 3)
aI:
	if H == 0 {
		goto j
	}
	if H == 1 {
		goto aG
	}
	bq = H<<2 + 8
	aC = c + bq
	aD = H
	aE = q + bq
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = c8 - c9
	if uint32(aD) < 2 {
		I = aF
		goto w
	}
	br = -4
	if aF == 0 {
		aC = aC + br
		aD = aD + -1
		aE = aE + br
		goto aJ
	}
	I = aF
	goto w
aH:
	bl = 3
	aB = G & bl
	bm = aA & bl
	if !(uint32(aB) <= uint32(bm)) {
		aa = -1
		goto m
	}
	if !(uint32(bm) <= uint32(aB)) {
		aa = 1
		goto m
	}
	bn = 3
	bo = int32(uint32(G) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(aA)>>(uint(bn)%32))) * (1 - aB)
	if bp != 0 {
		aa = bp
		goto m
	}
	H = bo
	goto aI
aE:
	bs = 0 - I
	goto aF
aD:
	de = m.G5
	if d == de {
		goto J
	}
	aH = 0
	if l == d {
		P = aH
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	df = m.G25
	if bu != df {
		goto aK
	}
	dg = Fn12065(m, l, d)
	a = m.M
	aO = dg
aL:
	if 0 <= aO {
		P = aO
		goto c
	}
	aS = 699
	S = l
	aj = c
	ak = d
	al = n
	goto s
J:
	dk = m.Env.PyObject_RichCompare(m, l, d, int32(4))
	a = m.M
	dl = Fn12046(m, dk)
	a = m.M
	aO = dl
	goto aL
aK:
	dh = m.G27
	if bu != dh {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aI {
		goto aM
	}
	K = int32(uint32(J) >> 3)
aN:
	if K == 0 {
		P = aH
		goto c
	}
	if K == 1 {
		goto az
	}
	bA = K<<2 + 8
	aK = K
	aL = l + bA
	aM = d + bA
aO:
	di = *(*int32)(unsafe.Add(a, uint32(aL)))
	dj = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = di - dj
	if uint32(aK) < 2 {
		O = aN
		goto u
	}
	bB = -4
	if aN == 0 {
		aK = aK + -1
		aL = aL + bB
		aM = aM + bB
		goto aO
	}
	O = aN
	goto u
aM:
	bv = 3
	aJ = J & bv
	bw = aI & bv
	if !(uint32(aJ) <= uint32(bw)) {
		ab = -1
		goto l
	}
	if !(uint32(bw) <= uint32(aJ)) {
		ab = 1
		goto l
	}
	bx = 3
	by = int32(uint32(J) >> (uint(bx) % 32))
	bz = (by - int32(uint32(aI)>>(uint(bx)%32))) * (1 - aJ)
	if bz != 0 {
		ab = bz
		goto l
	}
	K = by
	goto aN
aB:
	dt = m.G25
	if bC != dt {
		goto aP
	}
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	du = m.Env.PyFloat_FromDouble(m, base.F64_add(dR, float64(1)))
	a = m.M
	z = du
	goto d
aC:
	bE = aP & 2
	bF = int32(uint32(aP) >> 3)
	if bF == 1 {
		goto aw
	}
	if bF != 2 {
		goto aQ
	}
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cz = dP<<30 | dQ
	if bE != 0 {
		goto aR
	}
	cA = cz
aS:
	do = m.Env.PyLong_FromLongLong(m, cA+1)
	a = m.M
	z = do
	goto d
aQ:
	dp = m.G27
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+48))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	z = ds
	goto d
aR:
	cA = 0 - cz
	goto aS
aP:
	dv = m.Env.PyNumber_InPlaceAdd(m, c, y)
	a = m.M
	z = dv
	goto d
ax:
	bH = 0 - bG
	goto ay
av:
	bK = Fn12101(m, A, n)
	a = m.M
	if !(0 <= bK) {
		aS = 704
		S = A
		aj = i
		ak = d
		al = n
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if bK == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	bN = 705
	dB = m.G19
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	L = Fn11824(m, dC, b+60, -2147483647)
	a = m.M
	if L != 0 {
		goto aU
	}
	f = i
	g = bN
	h = d
	goto a
aV:
	bY = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	bZ = 705
	if bY != 0 {
		f = i
		g = bZ
		h = d
		goto a
	}
	af = L
	ag = i
	ah = bZ
	ai = d
	goto k
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 1
aW:
	N = Fn12131(m, d, i)
	a = m.M
	if N == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bQ = m.Env.PyObject_VectorcallMethod(m, dE, b+56, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if bQ == 0 {
		goto N
	}
	B = b
	C = i
	D = d
	E = bQ
	F = n
	goto q
aU:
	aQ = 0
	Fn11865(m, L, aQ, aQ, aQ)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if bO <= 1073741823 {
		goto aV
	}
	f = i
	g = bN
	h = d
	goto a
aY:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	bX = 706
	if bW == 0 {
		af = e
		ag = i
		ah = bX
		ai = d
		goto k
	}
	f = i
	g = bX
	h = d
	goto a
N:
	f = i
	g = 706
	h = d
	goto a
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV <= 1073741823 {
		goto aY
	}
	goto N
at:
	b0 = 0 - O
	goto au
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aZ:
	R = Fn12131(m, n, c)
	a = m.M
	if R == 0 {
		ac = e
		ad = 701
		ae = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	b9 = m.Env.PyObject_VectorcallMethod(m, dK, b+56, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if b9 != 0 {
		B = b
		C = c
		D = d
		E = b9
		F = n
		goto q
	}
	f = c
	g = 701
	h = d
	goto a
}
