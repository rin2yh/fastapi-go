//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p99"
	"unsafe"
)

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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107136
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107136
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106516, b+64)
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
	df = m.Env.PyErr_Format(m, de, dc+71579, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+28825, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107136
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107136
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106516, b+64)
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
	df = m.Env.PyErr_Format(m, de, dc+71579, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+28825, b)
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
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58079)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn1947(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn1930(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn1948(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	if aG != aH {
		goto x
	}
	W = Fn1944(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn1935(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn1906(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn1929(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn1931(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn1931(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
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
	dP = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 22122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107136
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, R+106516, b)
	a = m.M
b:
	cy = m.G1
	Fn4659(m, cy+22095, 1167, cy+1823)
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
	Fn4659(m, cs+22095, e, cs+1823)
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
	aC = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[17])))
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
	cC = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, ac, cB+22122)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 22122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 107136
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, P+106516, b+32)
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
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[20])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[17])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[21])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[22])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[17])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[25])))
	dC = m.G5
	i = Fn4654(m, dB)
	a = m.M
	if i == 0 {
		cb = dC
		goto M
	}
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[17])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[22])))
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
func Fn5375(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[26])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[26]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[27]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88284, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 66150
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79303, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[30]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[31]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+345824+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+345872+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+952084+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[33])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[34])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[37])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[39])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[40])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[42])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[44])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[38])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[26])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[27])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[45])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[46])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[27])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[26])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[26]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+105158)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+66150)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+66150, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[35])))
	v = Fn5376(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[27])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[40])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+3354, bA+66145, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+66145)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[45])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[46]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+3354, bI+66145, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[46])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[47])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[46])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[46]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5492(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[48])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[48]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[49]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[50]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88284, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 18815
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79303, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[52]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[53]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[54]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+346848+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+346896+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+952628+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[55])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[56])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[57])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[59])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[60])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[61])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[62])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[64])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[65])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[66])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[60])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[49])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[67])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[68])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[49])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[48])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[48]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[48])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+101174)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+18815)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+18815, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[57])))
	v = Fn5493(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[49])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[62])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1347, bA+18810, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+18810)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[67])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[67]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[68]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1347, bI+18810, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[68])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[69])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[69]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[67]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[68])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[68])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[68]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5497(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[70]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[71]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88284, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 46143
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79303, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[75]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[76]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347024+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347072+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+952740+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[78])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[79])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[80])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[81])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[83])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[86])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[87])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[88])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[71])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[89])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[90])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[71])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[70])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[70]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[70])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+103958)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+46143)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[70])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+46143, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[79])))
	v = Fn5498(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[71])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[71])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[84])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+2504, bA+46138, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+46138)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[89])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[90]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+2504, bI+46138, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[90])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[91])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[91]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[89]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[90])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[90]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5502(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[92])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[93]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88284, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 13516
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79303, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[96]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[97]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[98]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347200+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347248+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+952852+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[99])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[100])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[101])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[102])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[103])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[104])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[105])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[106])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[107])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[108])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[109])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[110])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[102])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[92])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[93])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[111])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[112])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[92])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[92]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[92])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+100434)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+13516)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[92])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+13516, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[101])))
	v = Fn5503(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[93])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1112, bA+13511, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+13511)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[111])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1112, bI+13511, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[112])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[113])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[113]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[111]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[112])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[112]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5507(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[114])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[114]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[116]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[117]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+88284, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 7709
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+79303, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[118]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[119]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[120]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+347392+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+347440+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+952964+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[121])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[122])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[123])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[124])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[125])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[126])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[128])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[129])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[130])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[131])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[132])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[114])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[115])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[133])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[134])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[115])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[114])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[114]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[114])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+100019)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+7709)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[114])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+7709, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[115])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[123])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[123])))
	v = Fn5508(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[115])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[115])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[128])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+969, bA+7704, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+7704)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[133])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[133]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[134]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+969, bI+7704, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[134])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[135])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[135]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[133]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[134])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[134])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[134]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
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
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[136]))) = l0
	D = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[137]))) = D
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
	aD = m.Env.PyImport_AddModuleRef(m, aC+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[138]))) = aD
	if aD == 0 {
		p = E
		goto f
	}
	aE = m.G1
	aF = m.Env.PyImport_AddModuleRef(m, aE+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[139]))) = aF
	if aF == 0 {
		p = E
		goto f
	}
	aG = 0
	S = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	b2 = m.Env.PyObject_SetAttrString(m, b0, S+88284, b1)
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + 16826
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 57881
	aI = i + 32
	b4 = m.Env.PyOS_snprintf(m, aI, int32(200), U+79303, i)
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
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[140]))) = aK
	if aK == W {
		p = W
		goto f
	}
	X = 0
	aL = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, aL+107136, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141]))) = aM
	if aM == X {
		p = X
		goto f
	}
	Y = 0
	aN = m.G1
	aO = m.Env.PyUnicode_FromStringAndSize(m, aN+107136, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142]))) = aO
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
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+347584+F))))
	aQ = b7 & 31
	aR = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aP+347664+aa, aQ, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b9+953076+F+24))) = H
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[143])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		c = f
		b = e
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[144])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		c = f
		b = e
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[145])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		c = f
		b = e
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[146])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		c = f
		b = e
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[147])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		c = f
		b = e
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[148])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		c = f
		b = e
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[149])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		c = f
		b = e
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[150])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		c = f
		b = e
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[151])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		c = f
		b = e
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[152])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = e
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[153])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = e
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[154])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = e
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[155])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = e
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[156])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = e
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[157])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = e
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[158])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = e
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[159])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = e
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[160])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[161])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[162])))
	if c6 == 0 {
		goto D
	}
	ac = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[157])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[155])))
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
	dc = m.Env.PyDict_GetItemString(m, ad, db+16826)
	a = m.M
	if dc != 0 {
		goto E
	}
	aT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[136])))
	de = m.Env.PyDict_SetItemString(m, ad, aT+16826, dd)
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[147])))
	dh = m.Env.PySet_Add(m, g, dg)
	a = m.M
	if dh < 0 {
		k = g
		goto c
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[148])))
	dk = m.Env.PySet_Add(m, g, dj)
	a = m.M
	if dk < 0 {
		k = g
		goto c
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[151])))
	dn = m.Env.PySet_Add(m, g, dm)
	a = m.M
	if dn < 0 {
		k = g
		goto c
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[152])))
	dq = m.Env.PySet_Add(m, g, dp)
	a = m.M
	if dq < 0 {
		k = g
		goto c
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[146])))
	dt = m.Env.PySet_Add(m, g, ds)
	a = m.M
	if dt < 0 {
		k = g
		goto c
	}
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[150])))
	dw = m.Env.PySet_Add(m, g, dv)
	a = m.M
	if dw < 0 {
		k = g
		goto c
	}
	aV = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	dy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[149])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153])))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	dD = m.Env.PyDict_SetItem(m, dA, dB, dC)
	a = m.M
	if 0 <= dD {
		goto F
	}
	c = aY
	b = 2
a:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[136])))
	if dM == 0 {
		goto G
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[137])))
	if c^1|base.B2i32(dO == 0) != 0 {
		goto d
	}
	dP = m.G1
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[163])))
	if z == 0 {
		goto h
	}
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[164])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[137])))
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
	R = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[136])))
	if R == 0 {
		goto e
	}
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[136]))) = 0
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[136])))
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
	m.Env.PyErr_SetString(m, bZ, bX+100681)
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
	dE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	dF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[154])))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[159])))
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
	am = m.Env.PyCode_NewEmpty(m, bd+1182, bd+16821, b)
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
	m.Env.PyErr_SetString(m, dV, dT+16821)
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
	r = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163]))) = N
	*(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[164]))) = 274877906945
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
	bm = m.Env.PyCode_NewEmpty(m, bl+1182, bl+16821, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[164])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[165]))) = bB
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163]))) = at
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[164])))
	bJ = d9
Z:
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[164]))) = bJ + 1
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
func Fn6082(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, e, cd, aC, ce, cf, cg, aD, aE, I, J, aF, aG, aH, aI, aJ int32
	var aK, Y, ch, ci, cj, ck, Z, aL, aa, aM, cl, aN, ab, cm, ac, cn int32
	var aO, ad, aP, aQ, ae, aR, aS, af, K, ag, ah, aT, co, aU, aV, L int32
	var cp, N, cq, aW, g, h, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ai, c3, c4, c5 int32
	var c6, aj, c7, c8, aX, c9, da, aY, db, dc, n, aZ, dd, a0, x, de int32
	var df, dg, a1, a2, a3, a4, a5, dh, di, o, a6, dj, a7, y, dk, dl int32
	var dm, a8, a9, ba, bb, z, bc, bd, dn, do, dp, be, bf, p, bg, bh int32
	var A, q, r, bi, bj, O, bk, bl, bm, c, b, dq, dr, ds, dt, du int32
	var D, E, dv, P, bn, dw, Q, ak, F, al, am, an, dx, dy, dz, dA int32
	var dB, bo, bp, ao, bq, dC, R, br, j, ap, s, bs, i, bt, bu, aq int32
	var bv, bw, bx, by, bz, bA, dD, dE, bB, bC, bD, B, d, C, S, bE int32
	var bF, bG, bH, bI, bJ, dF, t, T, bK, bL, dG, k, bM, dH, U, ar int32
	var G, as, at, au, dI, bN, bO, H, av, dJ, aw, bP, bQ, bR, u, dK int32
	var dL, bS, ax, ay, dM, l, V, az, W, bT, bU, aA, v, bV, bW, bX int32
	var bY, bZ, dN, dO, b0, dP, b1, b2, f, dQ, dR, b3, w, dS, b4, b5 int32
	var b6, b7, b8, dT, X, dU, b9, ca, dV, dW, cb, aB int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = cl, dE, dS
	cc = m.G0
	e = cc - 240
	m.G0 = e
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[166])))
	if aC == 0 {
		goto B
	}
	if aC != l0 {
		goto C
	}
	aB = 0
n:
	m.G0 = e + 240
	return aB
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
D:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[166]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[167]))) = I
	J = 0
	if I == J {
		p = J
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
E:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[168]))) = aH
	if aH == 0 {
		p = J
		goto e
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[169]))) = aJ
	if aJ == 0 {
		p = J
		goto e
	}
	aK = 0
	Y = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[166])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
	cj = m.Env.PyObject_SetAttrString(m, ch, Y+88284, ci)
	a = m.M
	if cj < aK {
		p = aK
		goto e
	}
	ck = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(e+aL))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 15758
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57881
	aM = e + 32
	cl = m.Env.PyOS_snprintf(m, aM, int32(200), aa+79303, e)
	a = m.M
	aN = 1
	ab = 0
	cm = m.Env.PyErr_WarnEx(m, ab, aM, aN)
	a = m.M
	if cm < ab {
		c = ab
		b = aN
		goto a
	}
F:
	ac = 0
	cn = m.G1
	aO = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[170]))) = aO
	if aO == ac {
		p = ac
		goto e
	}
	ad = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+107136, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[171]))) = aQ
	if aQ == ad {
		p = ad
		goto e
	}
	ae = 0
	aR = m.G1
	aS = m.Env.PyUnicode_FromStringAndSize(m, aR+107136, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[172]))) = aS
	if aS == ae {
		c = ae
		b = 1
		goto a
	}
	af = 0
	K = af
	ag = af
	ah = af
G:
	aT = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aT+377488+K))))
	aU = co & 31
	aV = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aT+377536+ag, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	if L == aV {
		N = L
		goto o
	}
	if uint32(ah) < 2 {
		N = L
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = cp
o:
	if N == 0 {
		goto H
	}
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+959476+K+24))) = N
	aW = ah + 1
	if aW != 12 {
		K = K + 4
		ag = ag + aU
		ah = aW
		goto G
	}
	g = 0
	h = 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[173])))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = g
		b = h
		goto a
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[174])))
	cw = m.Env.PyObject_Hash(m, cv)
	a = m.M
	if cw == -1 {
		c = g
		b = h
		goto a
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[175])))
	cz = m.Env.PyObject_Hash(m, cy)
	a = m.M
	if cz == -1 {
		c = g
		b = h
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[176])))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		c = g
		b = h
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[177])))
	cF = m.Env.PyObject_Hash(m, cE)
	a = m.M
	if cF == -1 {
		c = g
		b = h
		goto a
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[178])))
	cI = m.Env.PyObject_Hash(m, cH)
	a = m.M
	if cI == -1 {
		c = g
		b = h
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[179])))
	cL = m.Env.PyObject_Hash(m, cK)
	a = m.M
	if cL == -1 {
		c = g
		b = h
		goto a
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[180])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[181])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[182])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[183])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[184])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[185])))
	if c2 == 0 {
		goto I
	}
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[166])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[177])))
	c6 = m.Env.PyObject_SetAttr(m, c3, c4, c5)
	a = m.M
	if c6 < 0 {
		goto f
	}
I:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyDict_GetItemString(m, aj, c7+15758)
	a = m.M
	if c8 != 0 {
		goto J
	}
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[166])))
	da = m.Env.PyDict_SetItemString(m, aj, aX+15758, c9)
	a = m.M
	if da < 0 {
		goto f
	}
J:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[184])))
	n = Fn6083(m, dc, e+32)
	a = m.M
	if n == 0 {
		goto f
	}
	aZ = 1
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[175])))
	x = Fn6084(m, n, a0)
	a = m.M
	if x == 0 {
		bg = n
		bh = aZ
		goto p
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[167])))
	dg = m.Env.PyDict_SetItem(m, df, a0, x)
	a = m.M
	if dg < 0 {
		A = n
		q = aZ
		r = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[184])))
	o = Fn6083(m, di, e+32)
	a = m.M
	if o != 0 {
		goto K
	}
	c = 1
	b = 2
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[166])))
	if dr == 0 {
		goto L
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[167])))
	if c^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[186])))
	if E == 0 {
		goto h
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[187])))
	if P < 1 {
		goto s
	}
	bn = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(E+bn<<3)+4))
	if dw < b {
		goto h
	}
	if P == 1 {
		goto s
	}
	Q = 0
	ak = bn
M:
	F = int32(uint32(ak-Q)>>1) + Q
	al = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+4))
	if b < al {
		am = Q
		an = F
		goto N
	}
	if b <= al {
		ao = F
		goto O
	}
	am = F + 1
	an = ak
N:
	if am < an {
		Q = am
		ak = an
		goto M
	}
	bo = F
	bp = al
P:
	ao = bo + base.B2i32(bp < b)
O:
	if P <= ao {
		goto h
	}
	bq = E + ao<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if dC != b {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = br + 1
	f = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[167])))
	b3 = 0
	w = m.Env.PyFrame_New(m, D, f, dR, b3)
	a = m.M
	if w == b3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = b
	dS = m.Env.PyTraceBack_Here(m, w)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if w == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto c
	}
	b8 = w
R:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[166])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[166]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[166])))
	if dW != 0 {
		goto S
	}
	cb = -1
T:
	aB = cb
	goto n
C:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+100600)
	a = m.M
	aB = -1
	goto n
f:
	bm = 1
	c = bm
	b = bm
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	O = 1
	if r == 0 {
		c = O
		b = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		c = O
		b = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		c = O
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = O
	b = q
	goto a
p:
	A = bg
	q = bh
	r = 0
	goto g
e:
	c = p
	b = 1
	goto a
H:
	p = 0
	goto e
K:
	a6 = 2
	dj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[176])))
	y = Fn6084(m, o, a7)
	a = m.M
	if y == 0 {
		bg = o
		bh = a6
		goto p
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[167])))
	dm = m.Env.PyDict_SetItem(m, dl, a7, y)
	a = m.M
	if dm < 0 {
		A = o
		q = a6
		r = y
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto f
	}
	bc = 0
	bd = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[167])))
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	dp = m.Env.PyDict_SetItem(m, dn, do, z)
	a = m.M
	if !(bc <= dp) {
		A = z
		q = 1
		r = bc
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ap
	if j == ap {
		goto U
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + 1
V:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
x:
	bu = m.G1
	aq = m.Env.PyCode_NewEmpty(m, bu+1155, bu+15753, b)
	a = m.M
	if aq != 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA == 0 {
		b8 = i
		goto R
	}
	goto c
s:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = 0
	bp = dB
	goto P
L:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+15753)
	a = m.M
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = j
	if S == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	dF = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[186])))
	if t != 0 {
		goto X
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[186]))) = T
	*(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[187]))) = 274877906945
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	f = d
	goto b
U:
	bB = 0
	bC = m.G1
	bD = m.Env.PyCode_NewEmpty(m, bC+1155, bC+15753, b)
	a = m.M
	if bD == bB {
		goto c
	}
	B = bB
	d = bD
	C = ap
	goto i
W:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == i {
		B = i
		d = aq
		C = s
		goto i
	}
	dE = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	B = i
	d = aq
	C = s
	goto i
X:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[187])))
	if k < 1 {
		goto A
	}
	bM = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(t+bM<<3)+4))
	if dH < b {
		u = k
		goto m
	}
	if k == 1 {
		goto A
	}
	U = 0
	ar = bM
Y:
	G = int32(uint32(ar-U)>>1) + U
	as = *(*int32)(unsafe.Add(a, uint32(t+G<<3)+4))
	if b < as {
		at = U
		au = G
		goto Z
	}
	if b <= as {
		H = G
		goto aa
	}
	at = G + 1
	au = ar
Z:
	if at < au {
		U = at
		ar = au
		goto Y
	}
	bN = G
	bO = as
ab:
	H = bN + base.B2i32(bO < b)
aa:
	if k <= H {
		u = H
		goto m
	}
	av = t + H<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dJ != b {
		u = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		f = d
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	if bR != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = d
	goto b
m:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[188])))
	if k != dL {
		l = k
		V = t
		goto ad
	}
	bS = k + 64
	ax = m.Env.PyMem_Realloc(m, t, bS<<3)
	a = m.M
	if ax == 0 {
		f = d
		goto b
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[188]))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[186]))) = ax
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[187])))
	l = dM
	V = ax
ad:
	if l <= u {
		b0 = l
		goto ae
	}
	az = (l - u) & 3
	if az == 0 {
		aA = l
		goto af
	}
	W = l<<3 + V + -8
	bT = az
ag:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	bU = bT + -1
	if bU != 0 {
		W = W + -8
		bT = bU
		goto ag
	}
	aA = l - az
af:
	if 4294967292 < uint32(u-l) {
		goto ah
	}
	v = aA<<3 + V + -32
	bV = aA
ai:
	bW = v + 24
	dY = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = dY
	bX = v + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(bX)))
	bY = v + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = d0
	*(*int64)(unsafe.Add(a, uint32(bW))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = d1
	bZ = bV + -4
	if u < bZ {
		v = v + -32
		bV = bZ
		goto ai
	}
ah:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[187])))
	b0 = dO
ae:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[187]))) = b0 + 1
	b1 = V + u<<3
	*(*int32)(unsafe.Add(a, uint32(b1))) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	f = d
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = 0
	bO = dI
	goto ab
S:
	cb = 0
	goto T
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, av, cj, L, aw, aa, ax, ab, ay, ac, ck, cl, ad, az, ae int32
	var aA, N, cm, cn, co, af, cp, cq, aB, ag, ah, aC, cr, aD, aE, ai int32
	var w, x, cs, ct, cu, cv, aF, aG, cw, cx, aj, cy, A, aH, aI, cz int32
	var cA, cB, aJ, k, cC, cD, ak, al, aK, aL, aM, aN, B, aO, y, aP int32
	var aQ, h, aR, aS, aT, aU, aV, aW, cE, am, cF, C, aX, aY, cG, cH int32
	var cI, aZ, z, a0, cJ, cK, c, a1, a2, a3, a4, a5, a6, cL, cM, cN int32
	var cO, cP, cQ, an, a7, cR, ao, cS, D, a8, a9, cT, cU, cV, ba, l int32
	var cW, bb, cX, bc, cY, cZ, d, bd, be, bf, bg, c0, ap, c1, E, bh int32
	var bi, c2, c3, c4, bj, n, c5, bk, c6, bl, c7, c8, o, u, bm, bn int32
	var c9, bo, da, bp, db, dc, e, bq, br, bs, bt, dd, de, i, bu, bv int32
	var df, dg, bw, bx, by, dh, O, aq, bz, g, di, bA, dj, dk, ar, bB int32
	var dl, dm, dn, do, as, bC, F, bD, bE, bF, bG, dp, dq, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, P, p, q, f int32
	var j, r, s, bW, at, bX, bY, bZ, b0, b1, Q, R, S, T, b2, b3 int32
	var G, v, U, b4, b5, b6, au, H, I, b7, b8, t, V, b9, ca, W int32
	var cb, cc, J, X, dr, ds, dt, Y, cd, ce, Z, cf, cg, ch, K int32
	var du int64
	_, _ = co, dt
	ci = m.G0
	b = ci - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	du = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto r
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 56543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 29060
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, N+106516, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	ch = m.G1
	Fn6255(m, ch+56506, 2308, ch+2714)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 56543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29060
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, X+106516, b+32)
	a = m.M
	goto c
Y:
	J = w + 2
	goto b
Z:
	J = w + 3
	goto b
f:
	aG = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[191])))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[192])))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aj, cy)
	a = m.M
	if A == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		k = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	k = A
t:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G32
	if cC == cD {
		goto ab
	}
	B = k
	aO = b + 68
	y = 0
	aP = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aQ = 0
	h = Fn6235(m, B, aO, aP, aQ)
	a = m.M
	if y == aQ {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
ad:
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[191])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[193])))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cE, am, cF)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		z = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	z = C
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	a0 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		goto g
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[196])))
	if cM == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+87)))
	if cO&16 != 0 {
		goto z
	}
	cP = m.G12
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = 0
	Fn6291(m, cQ, an, an, an)
	a = m.M
	bO = 2310
af:
	bP = m.G1
	Fn6255(m, bP+56506, bO, bP+2714)
	a = m.M
	H = 0
	I = c
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		t = H
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		t = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = H
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = t
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		K = t
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		K = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = t
	goto e
B:
	aB = (2 - l2) & 3
	if aB == 0 {
		ai = l2
		goto ag
	}
	ag = l2
	ah = b + 56 + l2<<2
	aC = aB
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cr == 0 {
		J = ag
		goto b
	}
	aD = ag + 1
	aE = aC + -1
	if aE != 0 {
		ag = aD
		ah = ah + 4
		aC = aE
		goto ah
	}
	ai = aD
ag:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = ai
	x = b + 56 + ai<<2
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if cs == 0 {
		J = w
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ct != 0 {
		goto aj
	}
	J = w + 1
	goto b
V:
	af = 0
	cp = m.G1
	cq = Fn6687(m, l3, aw, b+64, af, b+56, l2, L, cp+56543, af)
	a = m.M
	if cq < af {
		goto c
	}
	goto B
r:
	if l2 != 2 {
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	ck = m.G1
	cl = Fn6687(m, l3, aw, b+64, ac, b+56, l2, L, ck+56543, ac)
	a = m.M
	if cl < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto s
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cu == 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cv == 0 {
		goto Z
	}
	aF = w + 4
	if aF != 2 {
		w = aF
		x = x + 16
		goto ai
	}
	goto f
i:
	if v == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	b6 = m.G1
	Fn6255(m, b6+56506, U, b6+2714)
	a = m.M
	au = 0
	if G == au {
		t = au
		goto h
	}
	H = au
	I = G
	goto A
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		G = R
		v = S
		U = T
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		G = R
		v = S
		U = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
	v = S
	U = T
	goto i
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto n
	}
	at = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bY = at
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX
ao:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if p == 0 {
		G = q
		v = r
		U = s
		goto i
	}
	Q = p
	R = q
	S = r
	T = s
	goto C
D:
	P = 0
	p = P
	q = P
	f = h
	j = P
	r = P
	s = 2309
	goto a
E:
	bV = 0
	p = bV
	q = c
	f = d
	j = bT
	r = bV
	s = bU
	goto a
F:
	bT = 0
	bU = 2311
	goto E
G:
	bS = 0
	p = bR
	q = c
	f = d
	j = bS
	r = bS
	s = u
	goto a
g:
	bQ = m.G1
	Fn6255(m, bQ+56506, 2309, bQ+2714)
	a = m.M
	t = 0
	goto h
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aI, cA)
	a = m.M
	if cB == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn6258(m, aj)
	a = m.M
	if aJ == 0 {
		goto g
	}
	k = aJ
	goto t
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	B = ak
	aO = b + 64
	y = al
	aP = 2
	goto ac
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aY, cH)
	a = m.M
	if cI == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn6258(m, am)
	a = m.M
	if aZ == 0 {
		goto D
	}
	z = aZ
	goto v
z:
	a7 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[191])))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[197])))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ao, cS)
	a = m.M
	if D == 0 {
		goto at
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		l = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
	l = D
I:
	cW = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[198])))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bc == 0 {
		goto au
	}
	cY = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	d = cY
av:
	if d != 0 {
		goto aw
	}
	Q = l
	R = c
	S = 0
	T = 2311
	goto C
p:
	bO = 2311
	goto af
at:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a9, cU)
	a = m.M
	if cV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn6258(m, ao)
	a = m.M
	if ba == 0 {
		goto p
	}
	l = ba
	goto I
au:
	cZ = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	d = cZ
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[191])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[197])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		n = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	n = E
K:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[198])))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, n, bk)
	a = m.M
	o = c7
aB:
	u = 2311
	if o == 0 {
		bR = n
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	c9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[199])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bp == 0 {
		goto aC
	}
	db = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, o, bo)
	a = m.M
	e = db
aD:
	if e == 0 {
		bT = o
		bU = u
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aE:
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if i == 0 {
		bR = e
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G13
	if df != dg {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw <= 1073741823 {
		goto aG
	}
	g = i
q:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bA == 0 {
		goto aH
	}
	dj = m.G1
	dk = m.Env.Py_EnterRecursiveCall(m, dj+14034)
	a = m.M
	if dk == 0 {
		goto aI
	}
	p = e
	q = c
	f = d
	j = 0
	r = g
	s = u
	goto a
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aJ
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn6258(m, ap)
	a = m.M
	if bj == 0 {
		goto F
	}
	n = bj
	goto K
aA:
	c8 = m.Env.PyObject_GetAttr(m, n, bk)
	a = m.M
	o = c8
	goto aB
aC:
	dc = m.Env.PyObject_GetAttr(m, o, bo)
	a = m.M
	e = dc
	goto aD
O:
	if 1073741823 < aq {
		g = O
		goto q
	}
	bz = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		g = O
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = O
	goto q
aF:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by != 0 {
		goto aK
	}
	p = e
	q = c
	f = d
	j = i
	r = 0
	s = u
	goto a
aG:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	O = i
	aq = bx
	goto O
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	O = by
	aq = dh
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if bH != 0 {
		H = bH
		I = c
		goto A
	}
	goto p
aH:
	as = 0
	bC = m.Env.PyObject_Call(m, e, g, as)
	a = m.M
	if bC == as {
		p = e
		q = c
		f = d
		j = as
		r = g
		s = u
		goto a
	}
	F = bC
	goto P
aI:
	ar = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, e, g, ar)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		F = bB
		goto P
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl != 0 {
		p = e
		q = c
		f = d
		j = ar
		r = g
		s = u
		goto a
	}
	dm = m.G1
	dn = m.G24
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	m.Env.PyErr_SetString(m, do, dm+53068)
	a = m.M
	p = e
	q = c
	f = d
	j = ar
	r = g
	s = u
	goto a
}
func Fn9127(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 55282
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ap+67619, b)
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
	Fn8862(m, ch+46976, 720, ch+1770)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
R:
	cm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[203])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[204])))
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
	ct = Fn8850(m, B, aG, aH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 47182
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aS+67619, b+16)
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
	Fn8862(m, by+46976, 721, by+1770)
	a = m.M
	Fn9074(m, C, b+124, b+120, b+116)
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
	Fn8871(m, dd, h, w, x)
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
	df = m.Env.Py_EnterRecursiveCall(m, de+14034)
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
	m.Env.PyErr_SetString(m, dj, dh+53068)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 17767
		cC = m.G17
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, aU+67619, b+32)
		a = m.M
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cF == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 24879
		cG = m.G17
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		cI = m.Env.PyErr_Format(m, cH, aV+67619, b+48)
		a = m.M
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if cJ == 0 {
		aW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW + 59405
		cK = m.G17
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		cM = m.Env.PyErr_Format(m, cL, aW+67619, b+64)
		a = m.M
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if N == 0 {
		aX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 50664
		cN = m.G17
		cO = *(*int32)(unsafe.Add(a, uint32(cN)))
		cP = m.Env.PyErr_Format(m, cO, aX+67619, b+80)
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
	u = Fn8850(m, r, O, P)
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
	G = Fn8850(m, s, R, Q)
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
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[205])))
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
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+14034)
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
	m.Env.PyErr_SetString(m, c7, c5+53068)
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
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aG, cr, U, aH, aj, aI, ak, aJ, al, cs, ct, am, aK, an int32
	var aL, V, cu, cv, cw, ao, cx, cy, aM, ap, aq, aN, cz, aO, aP, ar int32
	var z, A, cA, cB, cC, cD, aQ, aR, g, w, cE, as, cF, G, aS, aT int32
	var cG, cH, cI, aU, p, aV, at, cJ, cK, H, aW, aX, aY, cL, cM, au int32
	var av, aZ, a0, a1, a2, B, a3, I, a4, i, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cN, bd, cO, be, cP, cQ, bf, bg, bh, cR, W, cS, bi, cT int32
	var aw, ax, d, X, cU, e, j, q, cV, cW, bj, cX, ay, bk, az, bl int32
	var aA, bm, aB, bn, bo, cY, cZ, c0, bp, bq, br, c, J, bs, bt, c1 int32
	var Y, aC, aD, c2, bu, c3, bv, c4, c5, x, bw, bx, by, bz, c6, bA int32
	var c7, bB, c8, c9, y, bC, bD, bE, bF, bG, bH, bI, da, db, C, bJ int32
	var dc, dd, aE, r, bK, bL, D, bM, de, df, bN, dg, dh, di, dj, bO int32
	var dk, dl, K, bP, bQ, E, bR, bS, L, N, bT, dm, dn, bU, do, bV int32
	var dp, bW, dq, bX, bY, bZ, F, b0, dr, ds, b1, b2, b3, k, l, n int32
	var h, o, f, b4, b5, b6, b7, Z, aa, ab, ac, ad, b8, b9, aF, s int32
	var t, u, v, ca, O, P, Q, R, cb, cc, cd, ce, cf, cg, ae, ch int32
	var ci, af, cj, ck, S, ag, dt, du, dv, ah, cl, cm, ai, cn, co, cp int32
	var T int32
	var dw int64
	_, _, _ = cw, dj, dv
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	dw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	if l3 == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto u
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto v
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 52190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 29060
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, V+106516, b+16)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	cp = m.G1
	Fn8862(m, cp+52180, 870, cp+1770)
	a = m.M
	T = 0
h:
	m.G0 = b + 96
	return T
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 52190
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 29060
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ag+106516, b+48)
	a = m.M
	goto f
Q:
	S = z + 2
	goto c
R:
	S = z + 3
	goto c
i:
	aR = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[208])))
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[209])))
	cF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cE, as, cF)
	a = m.M
	if G == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		p = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	p = G
w:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
T:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	H = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483647), at)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if H != 0 {
		goto U
	}
	aY = 0
	Z = aY
	aa = aY
	ab = p
	ac = at
	ad = 880
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		s = Z
		t = aa
		u = ac
		v = ad
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		s = Z
		t = aa
		u = ac
		v = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = Z
	t = aa
	u = ac
	v = ad
b:
	ca = m.G1
	Fn8862(m, ca+52180, v, ca+1770)
	a = m.M
	O = s
	P = t
	Q = 0
	R = u
W:
	if R == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		T = Q
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		T = Q
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		T = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = Q
	goto h
y:
	aM = (2 - l2) & 3
	if aM == 0 {
		ar = l2
		goto X
	}
	ap = l2
	aq = b + 72 + l2<<2
	aN = aM
Y:
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cz == 0 {
		S = ap
		goto c
	}
	aO = ap + 1
	aP = aN + -1
	if aP != 0 {
		ap = aO
		aq = aq + 4
		aN = aP
		goto Y
	}
	ar = aO
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ar
	A = b + 72 + ar<<2
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if cA == 0 {
		S = z
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cB != 0 {
		goto aa
	}
	S = z + 1
	goto c
N:
	ao = 0
	cx = m.G1
	cy = Fn9023(m, l3, aH, b+80, ao, b+72, l2, U, cx+52190, ao)
	a = m.M
	if cy < ao {
		goto f
	}
	goto y
u:
	if l2 != 2 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = 0
	cs = m.G1
	ct = Fn9023(m, l3, aH, b+80, al, b+72, l2, U, cs+52190, al)
	a = m.M
	if ct < al {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
O:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto v
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cC == 0 {
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cD == 0 {
		goto R
	}
	aQ = z + 4
	if aQ != 2 {
		z = aQ
		A = A + 16
		goto Z
	}
	goto i
z:
	aF = 0
	s = aF
	t = aF
	u = aF
	v = 880
	goto b
S:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aT, cH)
	a = m.M
	if cI == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn8860(m, as)
	a = m.M
	if aU == 0 {
		goto z
	}
	p = aU
	goto w
U:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = m.G32
	if cL == cM {
		goto ag
	}
	B = 0
	a3 = b + 84
	I = p
	a4 = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	i = Fn8850(m, I, a3, a4)
	a = m.M
	if B == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	bb = 0
	if i != 0 {
		goto ai
	}
	bc = 0
	s = bc
	t = bb
	u = bc
	v = 880
	goto b
ag:
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	B = av
	a3 = b + 80
	I = au
	a4 = 3
	goto ah
ai:
	cN = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bd {
		goto al
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = bd + 1
al:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cP = m.G11
	if be == cP {
		goto am
	}
	cQ = m.G13
	if be != cQ {
		goto an
	}
am:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		ax = bf
		d = i
		X = bf
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	bh = 0
	ax = bh
	d = i
	X = bh
D:
	cU = m.G5
	e = cU
	j = 0
	q = ax
j:
	if X != 0 {
		goto ao
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != cW {
		goto ap
	}
	if bj <= q {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cX+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		aA = ay
		bm = bk
		goto E
	}
	aB = ay
F:
	c = aB
	J = q + 1
aq:
	if j == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	c1 = m.G5
	Y = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if e == c1 {
		goto ar
	}
	aC = 0
	aD = 886
	if Y < aC {
		L = aD
		N = aC
		goto d
	}
	if Y != 1 {
		goto l
	}
	c2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[211])))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bv == 0 {
		goto as
	}
	c4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, w, bu)
	a = m.M
	x = c4
at:
	if x == 0 {
		L = aD
		N = aC
		goto d
	}
	bw = 0
	bx = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if bx < bw {
		k = e
		l = c
		n = x
		h = d
		o = aD
		f = bw
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bx != 0 {
		goto l
	}
	c6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[211])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bB == 0 {
		goto au
	}
	c8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, w, bA)
	a = m.M
	y = c8
av:
	bC = 887
	if y != 0 {
		goto aw
	}
	bD = 0
	k = e
	l = c
	n = bD
	h = d
	o = bC
	f = bD
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto H
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if f == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if n == 0 {
		s = k
		t = l
		u = i
		v = o
		goto b
	}
	Z = k
	aa = l
	ab = n
	ac = i
	ad = o
	goto V
an:
	cR = m.G5
	W = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if W == 0 {
		s = cR
		t = bb
		u = i
		v = 882
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	cT = m.G5
	if bi != 0 {
		ax = -1
		d = W
		X = bi
		goto D
	}
	aw = 0
	k = cT
	l = aw
	n = aw
	h = W
	o = 882
	f = aw
	goto a
e:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	b1 = m.Env.PyObject_VectorcallMethod(m, ds, b+80, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if b1 == 0 {
		goto ay
	}
	O = e
	P = F
	Q = b1
	R = i
	goto W
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = bZ
	goto e
az:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX <= 1073741823 {
		goto aA
	}
	F = c
	goto e
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		F = j
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br == 0 {
		bZ = j
		goto J
	}
	F = j
	goto e
ao:
	bn = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		c = bn
		J = q
		goto aq
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto k
	}
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn8886(m, bo, cZ)
	a = m.M
	if c0 != 0 {
		goto aB
	}
	bp = 0
	k = e
	l = j
	n = bp
	h = d
	o = 882
	f = bp
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto F
ap:
	if bj <= q {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto F
	}
	aA = az
	bm = bl
	goto E
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
l:
	goto az
ar:
	bT = 0
	dm = m.G5
	if bT <= Y {
		goto aC
	}
	k = dm
	l = c
	n = 0
	h = d
	o = 892
	f = bT
	goto a
d:
	k = e
	l = c
	n = 0
	h = d
	o = L
	f = N
	goto a
as:
	c5 = m.Env.PyObject_GetAttr(m, w, bu)
	a = m.M
	x = c5
	goto at
au:
	c9 = m.Env.PyObject_GetAttr(m, w, bA)
	a = m.M
	y = c9
	goto av
aw:
	bE = 0
	bF = m.Env.PySequence_Contains(m, y, e)
	a = m.M
	if bF < bE {
		k = e
		l = c
		n = y
		h = d
		o = bC
		f = bE
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if bF != 0 {
		goto l
	}
	bI = 0
	da = m.Env.PyObject_IsSubclass(m, e, c)
	a = m.M
	switch da + 1 {
	case 0:
		k = e
		l = c
		n = bI
		h = d
		o = 888
		f = bI
		goto a
	case 1:
	default:
		goto l
	}
	db = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[213])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aE = 0
	r = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483645), aE)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	D = 889
	if r == 0 {
		k = e
		l = c
		n = aE
		h = d
		o = D
		f = 0
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	de = m.G33
	if bM == de {
		goto aE
	}
	df = m.G5
	if r != df {
		bN = m.G1
		dg = *(*int32)(unsafe.Add(a, uint32(bM)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bN + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
		dh = m.G16
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bN+28825, b)
		a = m.M
		k = e
		l = c
		n = aE
		h = d
		o = D
		f = r
		goto a
	}
aE:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dk = m.G6
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	K = Fn8850(m, dl, b+84, -2147483647)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if K == 0 {
		k = e
		l = c
		n = bO
		h = d
		o = D
		f = 0
		goto a
	}
	E = 0
	Fn8895(m, K, E, E, E)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		L = D
		N = E
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		L = D
		N = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = D
	N = E
	goto d
aC:
	dn = m.G5
	if Y != 1 {
		e = dn
		j = c
		q = J
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aF:
	do = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bV {
		e = c
		j = c
		q = J
		goto j
	}
	dp = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bW
	if bW != 0 {
		e = c
		j = c
		q = J
		goto j
	}
	dq = m.G5
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	e = c
	j = c
	q = J
	goto j
aA:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		F = c
		goto e
	}
	bZ = c
	goto J
ay:
	s = e
	t = F
	u = i
	v = 894
	goto b
}
func Fn9417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 37821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29060
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+106516, b)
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
	Fn9206(m, b2+37803, 385, b2+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 37821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 29060
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+106516, b+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[217])))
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
	Fn9206(m, bP+37803, g, bP+3054)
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
	cb = Fn9357(m, l3, aw, b+64, b+56, l2, O, ca+37821)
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
	b6 = Fn9357(m, l3, aw, b+64, b+56, l2, O, b5+37821)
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
	cv = Fn9419(m, i)
	a = m.M
	c = cv
	goto w
al:
	cu = Fn9418(m, i)
	a = m.M
	c = cu
	goto w
am:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[218])))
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
	z = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[219])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[220])))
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
	bK = Fn9199(m, u, S, T)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[221])))
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[222])))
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
	a0 = Fn9213(m, ak)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[223])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[224])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[221])))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[225])))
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
	be = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[226])))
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
	y = Fn9199(m, D, bl, bm)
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
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[227])))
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
	bd = Fn9213(m, am)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[228])))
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
func Fn9438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ce, b, cf, ae, af, ay, cg, ch, n, O, ci, cj, ck, P, az int32
	var ag, ah, aA, cl, ai, cm, G, aB, Q, cn, co, cp, aC, aD, aE, cq int32
	var cr, cs, aF, aj, aG, o, ct, aH, cu, aI, cv, cw, d, e, aJ, aK int32
	var aL, cx, cy, R, ak, aM, aN, aO, aP, H, B, aQ, aR, f, aS, aT int32
	var aU, aV, k, cz, aW, aX, p, cA, aY, aZ, a0, c, cB, a1, a2, q int32
	var a3, a4, a5, S, cC, a6, r, cD, T, al, a7, a8, a9, ba, C, I int32
	var bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, U, cE, am, s, cF int32
	var bl, an, bm, ao, bn, cG, t, u, v, l, bo, ap, aq, ar, J, h int32
	var bp, bq, br, bs, cH, cI, cJ, cK, bt, bu, bv, bw, bx, by, bz, cL int32
	var bA, cM, bB, cN, cO, as, bC, bD, cP, at, cQ, cR, bE, cS, cT, cU int32
	var cV, D, bF, bG, bH, bI, bJ, V, bK, cW, bL, bM, E, cX, cY, cZ int32
	var bN, bO, W, bP, c0, c1, c2, c3, bQ, bR, bS, bT, c4, c5, i, j int32
	var w, bU, c6, K, c7, c8, c9, da, db, bV, bW, bX, L, au, bY, bZ int32
	var b0, x, y, F, X, b1, b2, Y, b3, b4, Z, b5, b6, b7, av, aa int32
	var ab, ac, b8, b9, z, A, ca, cb, ad, cc, cd, N int32
	var dc, aw int64
	_, _, _, _ = ck, cp, cX, c2
	ax = 0
	ce = m.G0
	b = ce - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	cf = m.G1
	dc = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	if l3 == ax {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 40163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 107136
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+106516, b+16)
	a = m.M
b:
	aG = m.G1
	Fn9206(m, aG+40117, 543, aG+3054)
	a = m.M
	N = 0
d:
	m.G0 = b + 96
	return N
e:
	if A == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		N = z
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		N = z
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = z
	goto d
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		z = aa
		A = ab
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9
	if b9 != 0 {
		z = aa
		A = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	z = aa
	A = ab
	goto e
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	b7 = m.G1
	Fn9206(m, b7+40117, F, b7+3054)
	a = m.M
	av = 0
	if y == av {
		z = av
		A = x
		goto e
	}
	aa = av
	ab = x
	ac = y
	goto v
j:
	au = 549
	bY = m.G1
	Fn9206(m, bY+35163, au, bY+3054)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	x = l
	y = g
	F = au
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bU + 1
S:
	c6 = m.G2
	K = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	da = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233])))
	db = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234])))
	bV = Fn9369(m, c7, c6+5282, c8, w, c9, da, db)
	a = m.M
	if bV == 0 {
		L = w
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aa = bV
	ab = l
	ac = g
	goto v
a:
	x = i
	y = 0
	F = j
	goto c
z:
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[235])))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto T
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, aH)
	a = m.M
	d = cv
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	e = 547
	if d != 0 {
		goto V
	}
	i = 0
	j = e
	goto a
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto A
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aE, cr)
	a = m.M
	if cs != 0 {
		goto X
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	i = aF
	j = 547
	goto a
Y:
	if n == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[236])))
	cm = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ai, cm)
	a = m.M
	if G == ah {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	o = G
	goto z
t:
	if l2 != 1 {
		goto R
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ag = P
	goto k
u:
	cg = m.G1
	ch = Fn9357(m, l3, l1+l2<<2, b+72, b+68, l2, ae, cg+40163)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ch < 0 {
		goto Y
	}
	if l2 != 0 {
		ag = n
		goto k
	}
	if n != 0 {
		ag = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 40163
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 107136
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, O+106516, b+48)
	a = m.M
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto u
A:
	aj = Fn9213(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj != 0 {
		o = aj
		goto z
	}
	i = 0
	j = 547
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
T:
	cw = m.Env.PyObject_GetAttr(m, o, aH)
	a = m.M
	d = cw
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G32
	if cx == cy {
		goto ac
	}
	H = d
	B = aL
	aQ = b + 76
	aR = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	f = Fn9199(m, H, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if B == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if f == k {
		i = k
		j = e
		goto a
	}
	cz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[237])))
	p = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if p == 0 {
		goto ae
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cA)+136))
	if aY != 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		c = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
	c = p
D:
	cB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[238])))
	q = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if q == 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	a6 = a3
	r = q
aj:
	cD = m.G32
	if a6 == cD {
		goto ak
	}
	C = 0
	I = r
	bb = b + 76
	bc = -2147483648
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	g = Fn9199(m, I, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	if C == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if g == bi {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	am = cE
am:
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	if s == 0 {
		goto an
	}
	cF = m.G5
	if s != cF {
		goto ao
	}
an:
	bl = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bl != 0 {
		am = bl
		goto am
	}
	an = 0
	t = an
	u = an
	v = an
ap:
	l = m.Env.PySequence_List(m, g)
	a = m.M
	if l != 0 {
		goto aq
	}
	bo = m.G1
	Fn9206(m, bo+40117, 548, bo+3054)
	a = m.M
	Fn9380(m, U, b+88, b+92, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	J = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if J == 0 {
		goto o
	}
	h = Fn9242(m, c, J)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if h == 0 {
		goto o
	}
	cH = m.G26
	if h == cH {
		goto I
	}
	cI = m.G14
	if h == cI {
		goto I
	}
	cJ = m.G5
	if h != cJ {
		goto ar
	}
I:
	cK = m.G26
	as = base.B2i32(h == cK)
as:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if as < 0 {
		goto o
	}
	if as != 0 {
		goto at
	}
	cP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9231(m, cP, ap, aq, ar)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
o:
	Fn9365(m, U, v, u, t)
	a = m.M
	x = 0
	y = g
	F = e
	goto c
ac:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto K
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	H = R
	B = ak
	aQ = b + 72
	aR = 2
	goto ad
ae:
	c4 = m.G4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetObject(m, c5, aX)
	a = m.M
	i = k
	j = e
	goto a
af:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, p, f, aW)
	a = m.M
	if a0 == 0 {
		i = k
		j = e
		goto a
	}
	c = a0
	goto D
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bQ = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bQ != 0 {
		w = bQ
		goto x
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		L = bR
		goto j
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	L = bT
	goto j
at:
	Fn9174(m, ap)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9174(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	Fn9174(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	Fn9365(m, U, v, u, t)
	a = m.M
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 26513
	c0 = m.G43
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+10539, b)
	a = m.M
	x = W
	y = g
	F = 549
	goto c
n:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		i = k
		j = e
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		i = k
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = k
	j = e
	goto a
ag:
	cY = m.G4
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetObject(m, cZ, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto n
ah:
	S = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, q, f, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	if S == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6 = cC
	r = S
	goto aj
ak:
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto M
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	C = al
	I = T
	bb = b + 72
	bc = 1
	goto al
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bm + 1
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn + 1
az:
	cG = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = cG
	u = s
	v = ao
	goto ap
p:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if D == 0 {
		x = l
		y = g
		F = e
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bJ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[239])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[240])))
	if bK < 1 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cW != 24 {
		goto L
	}
	bL = m.G1
	bM = bK + -1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[240]))) = bM
	E = *(*int32)(unsafe.Add(a, uint32(bL+987284+bM<<2)+1988))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(E))) = aw
	cX = m.Env.PyObject_Init(m, E, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	w = E
	goto x
aA:
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+14034)
	a = m.M
	if cR != 0 {
		goto P
	}
	bE = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		D = bE
		goto p
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		goto P
	}
	cT = m.G1
	cU = m.G24
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+53068)
	a = m.M
P:
	D = 0
	goto p
ar:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	as = cO
	goto as
aq:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	if v == bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cL = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[241])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bB != 0 {
		goto aA
	}
	cN = m.Env.PyObject_Call(m, c, bA, int32(0))
	a = m.M
	D = cN
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	x = l
	y = g
	F = au
	goto c
}
func Fn10446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, G, an, T, ao, U, ap, b4, b5, V, aq, W, ar int32
	var H, b6, b7, b8, b9, ca, as, X, Y, at, cb, au, av, Z, w, x int32
	var cc, cd, ce, cf, aw, k, l, ax, cg, ch, ay, ci, cj, ck, n, az int32
	var cl, cm, aA, cn, co, cp, i, aB, cq, cr, aC, cs, ct, cu, c, aD int32
	var cv, aa, cw, z, aE, aF, cx, cy, cz, aG, aH, o, cA, cB, ab, ac int32
	var aI, aJ, aK, aL, A, aM, y, aN, f, aO, aP, aQ, aR, cC, cD, cE int32
	var cF, aS, aT, aU, aV, cG, cH, h, cI, ad, I, cJ, cK, cL, aW, g int32
	var cM, J, cN, cO, cP, aX, j, cQ, K, cR, cS, cT, aY, p, aZ, cU int32
	var a0, a1, a2, cV, cW, cX, ae, af, ag, ah, a3, B, a4, a5, a6, a7 int32
	var a8, a9, cY, cZ, ai, aj, ba, bb, bc, bd, ak, be, bf, C, D, bg int32
	var bh, bi, bj, L, bk, bl, bm, c0, bn, c1, bo, c2, c3, bp, c4, bq int32
	var c5, br, c6, c7, bs, c8, bt, c9, bu, da, db, bv, bw, bx, by, bz int32
	var bA, bB, d, e, bC, al, bD, r, s, t, N, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, u, v, bN, bO, bP, bQ, bR, bS, q, O, bT, bU int32
	var P, bV, bW, E, Q, dc, dd, de, R, bX, bY, S, bZ, b0, b1, F int32
	var df int64
	_, _ = b8, de
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	df = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 95281
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29060
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+106516, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	b1 = m.G1
	Fn10311(m, b1+95230, 375, b1+2132)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 95281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29060
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Q+106516, b+32)
	a = m.M
	goto c
P:
	E = w + 2
	goto b
Q:
	E = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = m.G9
	ch = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[244])))
	if ax == cg {
		goto R
	}
	ci = m.G10
	if ax != ci {
		goto S
	}
R:
	cj = Fn10447(m, l, ay)
	a = m.M
	n = cj
T:
	if n == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = m.G9
	cm = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[245])))
	if az == cl {
		goto V
	}
	cn = m.G10
	if az != cn {
		goto W
	}
V:
	co = Fn10447(m, l, aA)
	a = m.M
	i = co
X:
	if i != 0 {
		goto Y
	}
	d = 0
	e = 377
a:
	bC = m.G1
	Fn10311(m, bC+95230, e, bC+2132)
	a = m.M
	u = d
	v = 0
j:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if i == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if u == 0 {
		q = v
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		q = v
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		q = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = q
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		F = q
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		F = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto e
v:
	as = (2 - l2) & 3
	if as == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 64 + l2<<2
	at = as
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cb == 0 {
		E = X
		goto b
	}
	au = X + 1
	av = at + -1
	if av != 0 {
		X = au
		Y = Y + 4
		at = av
		goto aa
	}
	Z = au
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = Z
	x = b + 64 + Z<<2
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if cc == 0 {
		E = w
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cd != 0 {
		goto ac
	}
	E = w + 1
	goto b
M:
	b9 = m.G1
	ca = Fn10403(m, l3, an, b+80, b+64, l2, G, b9+95281)
	a = m.M
	if ca < 0 {
		goto c
	}
	goto v
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	b4 = m.G1
	b5 = Fn10403(m, l3, an, b+80, b+64, l2, G, b4+95281)
	a = m.M
	if b5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto t
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ce == 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cf == 0 {
		goto Q
	}
	aw = w + 4
	if aw != 2 {
		w = aw
		x = x + 16
		goto ab
	}
	goto f
S:
	ck = m.Env.PyObject_GetItem(m, l, ay)
	a = m.M
	n = ck
	goto T
w:
	u = c
	v = 0
	goto j
h:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if r == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bM = m.G1
	Fn10311(m, bM+95230, N, bM+2132)
	a = m.M
	goto w
p:
	bD = 0
	r = al
	s = bD
	t = bD
	N = ad
	goto h
y:
	al = 0
	goto p
q:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = m.G32
	if cA == cB {
		goto ah
	}
	A = o
	aM = b + 80 | 4
	y = 0
	aN = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn10303(m, A, aM, aN)
	a = m.M
	if y == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if f != 0 {
		goto aj
	}
	d = c
	e = 379
	goto a
U:
	aH = m.G1
	Fn10311(m, aH+95230, 376, aH+2132)
	a = m.M
	q = 0
	goto g
W:
	cp = m.Env.PyObject_GetItem(m, l, aA)
	a = m.M
	i = cp
	goto X
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = m.G9
	cr = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[246])))
	if aB == cq {
		goto ak
	}
	cs = m.G10
	if aB != cs {
		goto al
	}
ak:
	ct = Fn10447(m, l, aC)
	a = m.M
	c = ct
am:
	if c != 0 {
		goto an
	}
	d = 0
	e = 378
	goto a
al:
	cu = m.Env.PyObject_GetItem(m, l, aC)
	a = m.M
	c = cu
	goto am
an:
	aD = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[247])))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[248])))
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cv, aa, cw)
	a = m.M
	if z == 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		o = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	o = z
	goto q
ao:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto A
	}
	cx = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aF, cy)
	a = m.M
	if cz != 0 {
		goto ap
	}
	d = c
	e = 379
	goto a
A:
	aG = Fn10304(m, aa)
	a = m.M
	if aG != 0 {
		o = aG
		goto q
	}
	d = c
	e = 379
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	A = ab
	aM = b + 80
	y = ac
	aN = 4
	goto ai
aj:
	cC = m.G26
	if f == cC {
		goto C
	}
	cD = m.G14
	if f == cD {
		goto C
	}
	cE = m.G5
	if f != cE {
		goto as
	}
C:
	cF = m.G26
	aT = base.B2i32(f == cF)
at:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aT == 0 {
		goto au
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[249])))
	h = Fn10301(m, cH)
	a = m.M
	if h != 0 {
		goto av
	}
	d = c
	e = 380
	goto a
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bB = m.G1
	Fn10311(m, bB+95230, 379, bB+2132)
	a = m.M
	goto w
as:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS < 0 {
		goto aw
	}
	aT = aS
	goto at
au:
	c0 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[250])))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bo == 0 {
		goto ax
	}
	c2 = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, k, bn, n)
	a = m.M
	bp = c2
ay:
	if 0 <= bp {
		goto az
	}
	d = c
	e = 382
	goto a
av:
	cI = m.G1
	ad = 381
	I = m.Env.PyObject_Repr(m, n)
	a = m.M
	if I == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[251])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cL = m.G33
	if cK == cL {
		g = I
		goto aA
	}
	aW = Fn10421(m, I, cJ)
	a = m.M
	if aW == 0 {
		goto y
	}
	g = aW
aA:
	cM = m.G1
	J = m.Env.PyObject_Repr(m, i)
	a = m.M
	if J == 0 {
		al = g
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[251])))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = m.G33
	if cO == cP {
		j = J
		goto aB
	}
	aX = Fn10421(m, J, cN)
	a = m.M
	if aX == 0 {
		al = g
		goto p
	}
	j = aX
aB:
	cQ = m.G1
	K = m.Env.PyObject_Repr(m, c)
	a = m.M
	if K == 0 {
		r = g
		s = j
		t = 0
		N = ad
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[251])))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cT = m.G33
	if cS == cT {
		p = K
		goto F
	}
	aY = Fn10421(m, K, cR)
	a = m.M
	if aY != 0 {
		p = aY
		goto F
	}
	r = g
	s = j
	t = 0
	N = ad
	goto h
F:
	aZ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	B = Fn10422(m, b+80, 6, cV+cW+cX+48, a2<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a2)>>(uint(ag)%32))&ah|(a1<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a1)>>(uint(ag)%32))&ah)|(a3<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a3)>>(uint(ag)%32))&ah))
	a = m.M
	if B == 0 {
		r = g
		s = j
		t = p
		N = 380
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = m.G32
	if cY == cZ {
		goto aC
	}
	ak = 0
	be = b + 76
	bf = -2147483647
	C = h
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	D = Fn10303(m, C, be, bf)
	a = m.M
	Fn10285(m, ak)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	L = 380
	if D == 0 {
		d = c
		e = L
		goto a
	}
	bk = 0
	Fn10342(m, D, bk, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		d = c
		e = L
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		d = c
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = c
	e = L
	goto a
aC:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	ak = aj
	be = b + 72
	bf = 2
	C = ai
	goto aD
ax:
	c3 = m.Env.PyObject_SetAttr(m, k, bn, n)
	a = m.M
	bp = c3
	goto ay
az:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[254])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto aG
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, k, bq, i)
	a = m.M
	bs = c6
aH:
	if 0 <= bs {
		goto aI
	}
	d = c
	e = 383
	goto a
aG:
	c7 = m.Env.PyObject_SetAttr(m, k, bq, i)
	a = m.M
	bs = c7
	goto aH
aI:
	c8 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[255])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bu == 0 {
		goto aJ
	}
	da = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, k, bt, c)
	a = m.M
	bv = da
aK:
	if 0 <= bv {
		goto aL
	}
	d = c
	e = 384
	goto a
aJ:
	db = m.Env.PyObject_SetAttr(m, k, bt, c)
	a = m.M
	bv = db
	goto aK
aL:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		u = c
		v = bw
		goto j
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	u = c
	v = by
	goto j
}
func Fn12118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[257])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 92399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 29060
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, X+106516, b)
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
	Fn11799(m, cy+92240, 695, cy+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 92399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 29060
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ao+106516, b+32)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[258])))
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
	Fn11799(m, a8+92240, 696, a8+1278)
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
	cJ = Fn11985(m, l3, aV, b+56, b+72, l2, W, cI+92399)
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
	cE = Fn11985(m, l3, aV, b+56, b+72, l2, W, cD+92399)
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
	be = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[259])))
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
	Fn11799(m, cg+92240, g, cg+1278)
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
	Fn11799(m, cj+92240, aS, cj+1278)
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
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[260])))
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
	c6 = Fn12055(m, c, q)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	b4 = 700
	dH = m.G19
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Q = Fn11792(m, dI, b+60, -2147483647)
	a = m.M
	if Q == b3 {
		f = c
		g = b4
		h = d
		goto a
	}
	aR = 0
	Fn11833(m, Q, aR, aR, aR)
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
	A = Fn12099(m, d, i)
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
	y = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[262])))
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
	l = Fn12099(m, n, c)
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
	db = Fn12014(m, da)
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
	dg = Fn12033(m, l, d)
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
	dl = Fn12014(m, dk)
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
	bK = Fn12069(m, A, n)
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	bN = 705
	dB = m.G19
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	L = Fn11792(m, dC, b+60, -2147483647)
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
	N = Fn12099(m, d, i)
	a = m.M
	if N == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[263])))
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
	Fn11833(m, L, aQ, aQ, aQ)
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
	R = Fn12099(m, n, c)
	a = m.M
	if R == 0 {
		ac = e
		ad = 701
		ae = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[263])))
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
