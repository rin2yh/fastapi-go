//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p101"
	"unsafe"
)

func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bP, d, bQ, U, V, aj, W, bR, bS, t, K, bT, bU, bV, L int32
	var ak, x, al, am, j, X, c, y, u, Y, e, an, ao, bW, bX, b int32
	var ap, aq, bY, bZ, b0, ar, b1, as, at, au, b2, av, aw, b3, b4, ax int32
	var b5, ay, az, b6, b7, aA, aB, b8, aC, b9, aD, ca, aE, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, p, l, cl, cm, cn, co, aF, aG, aH int32
	var aI, aJ, cp, Z, cq, A, aK, aL, cr, cs, ct, aM, n, cu, aN, cv int32
	var aO, cw, cx, k, N, aP, B, cy, cz, aa, ab, aQ, aR, aS, aT, aU int32
	var C, z, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, O, a4, cA, cB int32
	var ac, a5, ad, a6, a7, a8, a9, cC, cD, cE, ba, cF, bb, bc, bd, cG int32
	var be, bf, cH, cI, bg, cJ, bh, bi, cK, cL, bj, bk, cM, bl, cN, bm int32
	var cO, bn, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, v, cZ, ae, bo int32
	var af, bp, o, c0, c1, c2, c3, bq, br, s, bs, r, bt, P, bu, c4 int32
	var c5, D, E, F, bv, bw, bx, by, bz, G, c6, c7, bA, f, g, h int32
	var i, bB, ag, H, ah, I, bC, bD, bE, bF, bG, bH, Q, R, bI, bJ int32
	var w, S, bK, bL, bM, bN, T, c8, c9, da, bO, J int32
	var db int64
	_, _, _, _ = bV, cj, cX, da
	ai = 0
	bP = m.G0
	d = bP - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ai
	bQ = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = db
	if l3 == ai {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T + 23365
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = T + 107136
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+106516, d+32)
	a = m.M
c:
	bO = m.G1
	Fn277(m, bO+23361, 171, bO+2009)
	a = m.M
	J = 0
e:
	m.G0 = d + 112
	return J
T:
	if t == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
U:
	am = 0
	j = m.Env.PyList_New(m, am)
	a = m.M
	if j == am {
		goto V
	}
	X = 0
	c = x
	y = X
	u = X
	Y = X
W:
	e = m.Env.PyLong_FromSsize_t(m, Y)
	a = m.M
	if e != 0 {
		goto X
	}
	f = c
	g = u
	h = y
	i = 174
a:
	bB = m.G1
	Fn277(m, bB+23361, i, bB+2009)
	a = m.M
	ag = f
	H = g
	ah = 0
	I = h
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if I == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if ag == 0 {
		w = ah
		goto l
	}
	Q = ag
	R = ah
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		w = R
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		w = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if S == 0 {
		J = w
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		J = w
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		J = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	J = w
	goto e
t:
	if l2 != 1 {
		goto S
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = L
	x = L
	goto i
u:
	W = 0
	bR = m.G1
	bS = Fn411(m, l3, l1+l2<<2, d+96, W, d+92, l2, U, bR+23365, W)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if bS < W {
		goto T
	}
	if l2 != 0 {
		x = t
		goto i
	}
	if t != 0 {
		x = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = K + 23365
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K + 107136
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+106516, d+64)
	a = m.M
	goto c
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = V
	goto u
f:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	bA = m.Env.PyUnicode_Join(m, c7, j)
	a = m.M
	if bA != 0 {
		ag = G
		H = b
		ah = bA
		I = e
		goto Y
	}
	f = G
	g = b
	h = e
	i = 183
	goto a
w:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		G = s
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		G = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = s
	goto f
V:
	bx = m.G1
	Fn277(m, bx+23361, 173, bx+2009)
	a = m.M
	Q = x
	R = 0
	goto Z
m:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		f = D
		g = b
		h = e
		i = F
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		f = D
		g = b
		h = e
		i = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = D
	g = b
	h = e
	i = F
	goto a
ac:
	r = m.Env.PyNumber_ToBase(m, s, int32(16))
	a = m.M
	if r != 0 {
		goto ad
	}
	f = s
	g = b
	h = e
	i = 182
	goto a
X:
	if y == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	b = m.Env.PyNumber_Lshift(m, bX, e)
	a = m.M
	if b == 0 {
		f = c
		g = u
		h = e
		i = 175
		goto a
	}
	if u == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G27
	if bY != bZ {
		goto ae
	}
	b0 = m.G5
	if b == b0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ar) {
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = b1 * (1 - ar&3)
	if as != 0 {
		goto ag
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		l = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	l = c
x:
	cl = m.G26
	if l == cl {
		goto y
	}
	cm = m.G14
	if l == cm {
		goto y
	}
	cn = m.G5
	if l != cn {
		goto ah
	}
y:
	co = m.G26
	aG = base.B2i32(l == co)
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aG == 0 {
		s = c
		goto A
	}
	aJ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cp, Z, cq)
	a = m.M
	if A == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		n = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	n = A
B:
	cu = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[5])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aO == 0 {
		goto ak
	}
	cw = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	k = cw
al:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto am
	}
	if 1073741823 < N {
		goto C
	}
	aP = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	B = m.Env.PyNumber_ToBase(m, b, int32(16))
	a = m.M
	if B == 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = m.G32
	if cy == cz {
		goto ao
	}
	aU = -2147483646
	C = k
	z = 0
	aV = d + 100
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = z
	aW = 0
	q = Fn261(m, C, aV, aU, aW)
	a = m.M
	if z == aW {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if q != 0 {
		goto aq
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
b:
	if p != 0 {
		l = p
		goto x
	}
	f = c
	g = b
	h = e
	i = 176
	goto a
ae:
	ck = m.Env.PyNumber_And(m, c, b)
	a = m.M
	p = ck
	goto b
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if aB == 0 {
		goto g
	}
	b8 = m.G39
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if b8 != aC {
		p = aC
		goto b
	}
	b9 = m.G39
	aD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aD {
		goto g
	}
	ca = m.G39
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	if aE != 0 {
		goto g
	}
	cb = m.G39
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 38
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+106916, d)
	a = m.M
	f = c
	g = b
	h = e
	i = 176
	goto a
F:
	b5 = m.G27
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	if ay == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	if az == 0 {
		goto p
	}
	b6 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	p = b6
	goto b
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b4&1 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		p = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
	p = b
	goto b
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(au) {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = b2 * (1 - au&3)
	if av != 0 {
		goto ar
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		p = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
	p = b
	goto b
ar:
	b3 = m.Env.PyLong_FromSsize_t(m, av&as)
	a = m.M
	p = b3
	goto b
ah:
	aF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto ai
	}
	D = c
	E = l
	F = 176
	goto m
A:
	bs = Y + 1
	if bs != 32 {
		c = s
		y = e
		u = b
		Y = bs
		goto W
	}
	goto ac
aj:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto G
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aL, cs)
	a = m.M
	if ct != 0 {
		goto as
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
G:
	aM = Fn278(m, Z)
	a = m.M
	if aM != 0 {
		n = aM
		goto B
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	cx = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	k = cx
	goto al
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G27
	if cC != cD {
		goto at
	}
	cE = m.G5
	if b == cE {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ba) {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cF * (1 - ba&3)
	if bb != 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		v = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 1
	v = b
d:
	if v != 0 {
		goto aw
	}
	f = c
	g = b
	h = e
	i = 178
	goto a
an:
	ad = 177
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		f = c
		g = b
		h = e
		i = ad
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		f = c
		g = b
		h = e
		i = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = c
	g = b
	h = e
	i = ad
	goto a
am:
	ac = 177
	if 1073741823 < N {
		f = c
		g = b
		h = e
		i = ac
		goto a
	}
	a5 = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		f = c
		g = b
		h = e
		i = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = c
	g = b
	h = e
	i = ac
	goto a
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ + 1
ax:
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aU = 3
	C = aa
	z = ab
	aV = d + 96
	goto ap
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a3 <= O {
		goto K
	}
	if O <= a3>>1 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O + 1
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cA+O<<2))) = q
	goto H
K:
	cB = m.Env.PyList_Append(m, j, q)
	a = m.M
	if cB != -1 {
		goto H
	}
	D = c
	E = q
	F = 177
	goto m
s:
	c0 = m.G26
	if o == c0 {
		goto L
	}
	c1 = m.G14
	if o == c1 {
		goto L
	}
	c2 = m.G5
	if o != c2 {
		goto aA
	}
L:
	c3 = m.G26
	br = base.B2i32(o == c3)
aB:
	if br == 0 {
		G = o
		goto f
	}
	s = o
	goto A
M:
	if 1073741823 < af {
		goto N
	}
	bp = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	o = bo
	goto s
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bo = c
	af = ae
	goto M
at:
	cY = m.Env.PyNumber_InPlaceXor(m, c, b)
	a = m.M
	v = cY
	goto d
r:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+48))
	if bj == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bk == 0 {
		goto h
	}
	cM = m.G39
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if cM != bl {
		v = bl
		goto d
	}
	cN = m.G39
	bm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bm {
		goto h
	}
	cO = m.G39
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = bn
	if bn != 0 {
		goto h
	}
	cP = m.G39
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15710
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cR
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 96
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+106916, d+16)
	a = m.M
	f = c
	g = b
	h = e
	i = 178
	goto a
P:
	cJ = m.G27
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)+48))
	if bh == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bi == 0 {
		goto r
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	v = cK
	goto d
au:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cI&1 == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		o = c
		goto s
	}
	ae = bg + 1
	goto O
av:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bd) {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = cG * (1 - bd&3)
	if be != 0 {
		goto aC
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		o = c
		goto s
	}
	ae = bf + 1
	goto O
aC:
	cH = m.Env.PyLong_FromSsize_t(m, be^bb)
	a = m.M
	v = cH
	goto d
aw:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = v
	af = cZ
	goto M
aA:
	bq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aB
	}
	f = o
	g = b
	h = e
	i = 179
	goto a
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bt <= P {
		goto Q
	}
	if P <= bt>>1 {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c4+P<<2))) = r
	goto w
Q:
	c5 = m.Env.PyList_Append(m, j, r)
	a = m.M
	if c5 != -1 {
		goto w
	}
	D = s
	E = r
	F = 182
	goto m
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, g, bT, E, F, af, G, ag, H, ah, I, ai, J, aj, K int32
	var ak, L, al, N, bU, bV, bW, bX, am, bY, bZ, b0, b1, O, an, b2 int32
	var b3, P, ao, b4, b5, Q, ap, b6, b7, R, aq, ar, b8, as, b9, at int32
	var S, au, ca, av, cb, aw, T, cc, k, cd, ce, cf, l, ax, ay, U int32
	var az, V, aA, W, aB, X, aC, Y, aD, n, aE, aF, Z, aG, cg, aH int32
	var ch, aI, ci, cj, ck, cl, aa, aJ, cm, cn, ab, aK, co, cp, ac, aL int32
	var cq, cr, ad, aM, aN, cs, aO, ct, aP, ae, aQ, cu, aR, cv, aS, h int32
	var i, cw, aT, aU, aV, aW, aX, c, cx, aY, cy, d, cz, aZ, a0, a1 int32
	var cA, cB, cC, o, a2, a3, p, a4, a5, q, a6, a7, r, a8, a9, s int32
	var ba, bb, t, bc, bd, u, be, bf, bg, cD, bh, bi, cE, bj, cF, bk int32
	var cG, cH, bl, cI, bm, cJ, bn, cK, cL, bo, cM, bp, cN, bq, cO, cP int32
	var br, cQ, bs, cR, bt, cS, cT, bu, cU, bv, cV, bw, cW, cX, bx, by int32
	var bz, bA, e, bB, f, v, bC, bD, w, bE, bF, x, bG, bH, y, bI int32
	var bJ, z, bK, bL, A, bM, bN, B, bO, bP, C, bQ, bR, j int32
	var D, cY, cZ, c0, c1 int64
	_, _, _ = cf, cz, cC
	bS = m.G0
	b = bS - 144
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 86993
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	aZ = d + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 1 {
		goto N
	}
	a0 = 7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if l2 < 1 {
		goto P
	}
	a1 = d + 29060
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, d+106516, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bg = m.G1
	Fn277(m, bg+84234, 443, bg+2009)
	a = m.M
	j = 0
c:
	m.G0 = b + 144
	return j
B:
	bi = 0
	if bi <= bh {
		goto R
	}
	e = 457
a:
	bB = m.G1
	Fn277(m, bB+84234, e, bB+2009)
	a = m.M
	f = bi
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		j = f
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		j = f
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = f
	goto c
S:
	cD = m.Env.PyObject_SetAttr(m, c, aT, aX)
	a = m.M
	bh = cD
	goto B
d:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[12])))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, aX)
	a = m.M
	bh = cy
	goto B
t:
	switch l2 + -1 {
	case 0:
		aF = 0
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto T
	default:
		goto K
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
u:
	N = 0
	bU = m.G1
	bV = Fn411(m, l3, l1+l2<<2, b+64, N, b+112, l2, E, bU+86993, N)
	a = m.M
	if bV < N {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bW != 0 {
		goto U
	}
	bX = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < am {
		goto V
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = am + 1
V:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 != 0 {
		goto W
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2 != 0 {
		goto Y
	}
	b3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 != 0 {
		goto aa
	}
	b5 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[11])))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b6 != 0 {
		goto ac
	}
	b7 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ar != 0 {
		S = ar
		goto ae
	}
	b8 = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < as {
		goto af
	}
	b9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
af:
	at = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	S = at
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au != 0 {
		T = au
		goto ag
	}
	ca = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < av {
		goto ah
	}
	cb = m.G14
	*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
ah:
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	T = aw
ag:
	if l2 != 0 {
		h = S
		i = T
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc != 0 {
		h = S
		i = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, k+106516, b+32)
	a = m.M
	goto e
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto v
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	goto z
J:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	goto A
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		aH = aF
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aH = cg
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	if aH != 0 {
		goto aq
	}
	ch = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aI {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aI + 1
ar:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ck != 0 {
		goto as
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
as:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cm != 0 {
		goto au
	}
	cn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[11])))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
au:
	co = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if co != 0 {
		goto aw
	}
	cp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[11])))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cq != 0 {
		goto ay
	}
	cr = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN != 0 {
		ae = aN
		goto aA
	}
	cs = m.G14
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aO {
		goto aB
	}
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(ct))) = aO + 1
aB:
	aP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	ae = aP
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		h = ae
		i = aQ
		goto d
	}
	cu = m.G14
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aR {
		goto aC
	}
	cv = m.G14
	*(*int32)(unsafe.Add(a, uint32(cv))) = aR + 1
aC:
	aS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = ae
	i = aS
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aF = n
	goto D
F:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto E
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto F
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto G
I:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto H
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto I
L:
	aZ = d + 8377
	goto M
N:
	a0 = 1
	goto O
P:
	a1 = d + 107136
	goto Q
R:
	cE = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[13])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bk == 0 {
		goto aJ
	}
	cG = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, aW)
	a = m.M
	bl = cG
aK:
	if 0 <= bl {
		goto aL
	}
	e = 458
	goto a
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bj, aW)
	a = m.M
	bl = cH
	goto aK
aL:
	cI = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bn == 0 {
		goto aM
	}
	cK = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, aV)
	a = m.M
	bo = cK
aN:
	if 0 <= bo {
		goto aO
	}
	e = 459
	goto a
aM:
	cL = m.Env.PyObject_SetAttr(m, c, bm, aV)
	a = m.M
	bo = cL
	goto aN
aO:
	cM = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bq == 0 {
		goto aP
	}
	cO = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, aU)
	a = m.M
	br = cO
aQ:
	if 0 <= br {
		goto aR
	}
	e = 460
	goto a
aP:
	cP = m.Env.PyObject_SetAttr(m, c, bp, aU)
	a = m.M
	br = cP
	goto aQ
aR:
	cQ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[16])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if bt == 0 {
		goto aS
	}
	cS = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, h)
	a = m.M
	bu = cS
aT:
	if 0 <= bu {
		goto aU
	}
	e = 461
	goto a
aS:
	cT = m.Env.PyObject_SetAttr(m, c, bs, h)
	a = m.M
	bu = cT
	goto aT
aU:
	cU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bw == 0 {
		goto aV
	}
	cW = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, i)
	a = m.M
	bx = cW
aW:
	if 0 <= bx {
		goto aX
	}
	e = 462
	goto a
aV:
	cX = m.Env.PyObject_SetAttr(m, c, bv, i)
	a = m.M
	bx = cX
	goto aW
aX:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		f = by
		goto C
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	f = bA
	goto C
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 6719
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 107136
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+106516, b+48)
	a = m.M
a:
	cf = m.G1
	Fn780(m, cf+6692, 1196, cf+2244)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn780(m, ca+6692, 1208, ca+2244)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn780(m, b7+6692, 1208, b7+2244)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn1035(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+55638, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn780(m, bP+6692, H, bP+2244)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1209
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G32
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn772(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1210
	goto b
n:
	bA = m.G1
	Fn780(m, bA+6692, 1208, bA+2244)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G32
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn772(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G13
	if aN == cz {
		goto ab
	}
	cA = m.G11
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G32
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn772(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn783(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn927(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+6719, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 6719
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 107136
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+106516, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 29060
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+106600, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 29060
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+55638, b+16)
	a = m.M
	goto e
aw:
	aW = 107136
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 107136
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 29060
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1038(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn783(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1210
	goto b
Q:
	bz = Fn783(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1210
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1211
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 107136
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+106516, b+48)
	a = m.M
a:
	cf = m.G1
	Fn780(m, cf+9600, 1213, cf+2244)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn780(m, ca+9600, 1223, ca+2244)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn780(m, b7+9600, 1223, b7+2244)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn1035(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+55638, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn780(m, bP+9600, H, bP+2244)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1224
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G32
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn772(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1225
	goto b
n:
	bA = m.G1
	Fn780(m, bA+9600, 1223, bA+2244)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G32
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn772(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G13
	if aN == cz {
		goto ab
	}
	cA = m.G11
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G32
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn772(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn783(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn927(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+9627, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 107136
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+106516, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 29060
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+106600, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 29060
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+55638, b+16)
	a = m.M
	goto e
aw:
	aW = 107136
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 107136
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 29060
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1038(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn783(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1225
	goto b
Q:
	bz = Fn783(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1225
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1226
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, ak, R, S, al, T, am, U, an, V, b1, b2, ao, b3 int32
	var ap, b4, aq, E, b5, W, b6, F, ar, X, Y, as, Z, at, b7, au int32
	var b8, av, v, b9, aw, ax, ca, cb, cc, d, c, ay, i, az, cd, ce int32
	var cf, cg, ch, aA, ci, aB, cj, ck, aC, cl, aa, aD, ab, aE, cm, ac int32
	var cn, w, aF, aG, co, cp, cq, aH, q, aI, aJ, aK, aL, cr, ad, cs int32
	var x, aM, aN, ct, cu, cv, aO, l, cw, cx, ae, af, aP, aQ, aR, aS int32
	var y, t, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n, a2, cy, a3, cz int32
	var a4, cA, cB, u, a5, cC, cD, a6, a7, a8, a9, ba, bb, bc, h, j int32
	var cE, cF, cG, cH, bd, cI, be, cJ, cK, k, cL, bf, cM, bg, cN, cO int32
	var bh, cP, cQ, cR, cS, bi, o, bj, bk, cT, bl, cU, bm, cV, cW, bn int32
	var G, bo, cX, bp, cY, bq, cZ, c0, br, bs, bt, bu, bv, bw, c1, bx int32
	var c2, c3, H, by, bz, bA, bB, bC, bD, bE, z, A, B, C, bF, bG int32
	var ag, ah, ai, aj, e, f, g, bH, p, r, s, bI, bJ, bK, bL, I int32
	var bM, bN, J, bO, bP, K, bQ, bR, bS, L, c4, c5, c6, N, bT, bU int32
	var O, bV, bW, P, bX, bY, bZ, D int32
	var c7, c8 int64
	_, _, _ = b9, cc, c6
	Q = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == Q {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto h
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78813
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	b9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aw = v + 7696
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto S
	}
	ax = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+106516, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bZ = m.G1
	Fn2591(m, bZ+78791, 343, bZ+2886)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 78813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29060
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, L+106516, b+32)
	a = m.M
	goto h
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
U:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
V:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[29])))
	cf = m.Env.PyObject_HasAttrWithError(m, c, ce)
	a = m.M
	switch cf + 1 {
	case 0:
		e = c
		f = 349
		g = d
		goto a
	case 1:
		h = c
		j = d
		goto u
	default:
	}
	cg = m.G5
	if d != cg {
		goto W
	}
	ch = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31])))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aB == 0 {
		goto X
	}
	cj = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, i, aA, c)
	a = m.M
	aC = cj
Y:
	cl = m.G5
	if 0 <= aC {
		goto Z
	}
	e = c
	f = 351
	g = cl
a:
	bH = m.G1
	Fn2591(m, bH+78791, f, bH+2886)
	a = m.M
	p = 0
	r = e
	s = g
e:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = p
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		D = p
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = p
	goto d
p:
	switch l2 + -2 {
	case 0:
		X = Q
		goto x
	case 1:
		goto aa
	default:
		goto P
	}
q:
	V = 0
	b1 = m.G1
	b2 = Fn2694(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, b1+78813, V)
	a = m.M
	if b2 < V {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		E = ao
		goto ab
	}
	b3 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ap {
		goto ac
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap + 1
ac:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	E = aq
ab:
	if 1 < uint32(l2) {
		d = E
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b5 == 0 {
		bS = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		d = E
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+80+W<<2)))
	if b6 == 0 {
		bS = W
		goto t
	}
	d = E
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto q
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if X != 0 {
		d = X
		goto b
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto ai
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	d = av
	goto b
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	X = F
	goto x
Q:
	aw = v + 8377
	goto R
S:
	ax = 2
	goto T
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ag
	f = ah
	g = ai
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		e = z
		f = A
		g = B
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	ag = z
	ah = A
	ai = B
	aj = C
	goto m
f:
	c1 = m.G5
	if j == c1 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if H != 0 {
		goto al
	}
	e = h
	f = 361
	g = j
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	e = c
	f = 355
	g = n
	goto a
u:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[30])))
	cG = m.Env.PyObject_HasAttrWithError(m, h, cF)
	a = m.M
	switch cG + 1 {
	case 0:
		e = h
		f = 356
		g = j
		goto a
	case 1:
		goto ao
	default:
	}
	cH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[30])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if be == 0 {
		goto ap
	}
	cJ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	k = cJ
aq:
	if k != 0 {
		goto ar
	}
	e = h
	f = 357
	g = j
	goto a
W:
	aE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ac, cn)
	a = m.M
	if w == 0 {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	q = w
z:
	aI = m.Env.PyObject_IsInstance(m, d, q)
	a = m.M
	if aI != -1 {
		goto at
	}
	z = c
	A = 353
	B = d
	C = q
	goto n
X:
	ck = m.Env.PyObject_SetAttr(m, i, aA, c)
	a = m.M
	aC = ck
	goto Y
Z:
	aa = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(aD <= 1073741823) {
		p = aa
		r = c
		s = aa
		goto e
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
	p = ab
	r = c
	s = ab
	goto e
as:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aG, cp)
	a = m.M
	if cq != 0 {
		goto au
	}
	e = c
	f = 353
	g = d
	goto a
A:
	aH = Fn2594(m, ac)
	a = m.M
	if aH != 0 {
		q = aH
		goto z
	}
	e = c
	f = 353
	g = d
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if aI != 0 {
		n = d
		goto C
	}
	aL = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[33])))
	ad = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ad, cs)
	a = m.M
	if x == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		l = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	l = x
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = m.G32
	if cw == cx {
		goto aw
	}
	y = l
	t = 0
	aT = b + 68
	aU = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aV = Fn2583(m, y, aT, aU)
	a = m.M
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV != 0 {
		goto ay
	}
	e = c
	f = 354
	g = d
	goto a
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	cy = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[35])))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a4 == 0 {
		goto aA
	}
	cA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	u = cA
aB:
	if u == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	a5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if a6 != 0 {
		goto aC
	}
	e = c
	f = 355
	g = n
	goto a
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ct = m.G20
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aN, cu)
	a = m.M
	if cv != 0 {
		goto aD
	}
	e = c
	f = 354
	g = d
	goto a
H:
	aO = Fn2594(m, ad)
	a = m.M
	if aO != 0 {
		l = aO
		goto D
	}
	e = c
	f = 354
	g = d
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	y = ae
	t = af
	aT = b + 64
	aU = 2
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	n = aV
	goto C
aA:
	cB = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	u = cB
	goto aB
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	h = a6
	j = n
	goto u
aG:
	if G <= 1073741823 {
		goto aH
	}
	e = h
	f = 357
	g = j
	goto a
ao:
	cX = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bq == 0 {
		goto aI
	}
	cZ = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, i, bp, h)
	a = m.M
	br = cZ
aJ:
	if 0 <= br {
		goto f
	}
	e = h
	f = 359
	g = j
	goto a
ap:
	cK = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	k = cK
	goto aq
ar:
	cL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[37])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bg == 0 {
		goto aK
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		goto L
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, k, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		o = bh
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53068)
	a = m.M
L:
	z = h
	A = 357
	B = j
	C = k
	goto n
M:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto N
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	cT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bm == 0 {
		goto aL
	}
	cV = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, i, bl, o)
	a = m.M
	bn = cV
aM:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn < 0 {
		goto aG
	}
	if 1073741823 < G {
		goto f
	}
	bo = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
aK:
	bi = m.Env.PyObject_Call(m, k, bf, int32(0))
	a = m.M
	if bi != 0 {
		o = bi
		goto M
	}
	z = h
	A = 357
	B = j
	C = k
	goto n
aL:
	cW = m.Env.PyObject_SetAttr(m, i, bl, o)
	a = m.M
	bn = cW
	goto aM
aI:
	c0 = m.Env.PyObject_SetAttr(m, i, bp, h)
	a = m.M
	br = c0
	goto aJ
aH:
	bs = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	bt = 357
	if bs == 0 {
		ag = h
		ah = bt
		ai = j
		aj = o
		goto m
	}
	e = h
	f = bt
	g = j
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	bw = 355
	if bv != 0 {
		e = c
		f = bw
		g = n
		goto a
	}
	ag = c
	ah = bw
	ai = n
	aj = c
	goto m
g:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		p = bC
		r = h
		s = j
		goto e
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	p = bE
	r = h
	s = j
	goto e
al:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, cF, b, cG, ai, aj, aG, ak, cH, cI, r, K, cJ, cK, cL, L int32
	var aH, l, aI, e, N, cM, cN, cO, aJ, aK, cP, aL, cQ, aM, cR, cS int32
	var f, aN, aO, aP, cT, cU, aQ, aR, aS, O, cV, aT, al, am, aU, cW int32
	var an, P, Q, R, aV, S, j, D, aW, g, p, h, cX, cY, aX, cZ int32
	var ao, aY, ap, aZ, a0, aq, ar, a1, a2, c0, c1, c2, as, a3, a4, a5 int32
	var a6, a7, a8, c3, a9, c4, ba, c5, c6, bb, t, bc, bd, c7, be, c8 int32
	var bf, c9, da, db, dc, bg, bh, bi, bj, d, T, bk, dd, de, bl, bm int32
	var U, bn, df, bo, at, bp, bq, E, dg, dh, di, dj, au, br, bs, dk int32
	var dl, dm, V, bt, av, bu, bv, aw, bw, F, G, bx, by, k, bz, bA int32
	var dn, ax, s, H, bB, do, dp, bC, bD, bE, bF, bG, c, i, bH, bI int32
	var bJ, bK, bL, bM, dq, dr, n, bN, bO, ay, az, bP, bQ, ds, dt, o int32
	var bR, aA, bS, bT, bU, du, dv, dw, dx, bV, bW, bX, bY, bZ, b0, b1 int32
	var q, b2, b3, dy, aB, dz, dA, b4, b5, aC, aD, aE, b6, b7, b8, dB int32
	var b9, ca, dC, dD, dE, W, cb, cc, cd, ce, X, Y, Z, aa, cf, u int32
	var ab, ac, ad, ae, af, ag, cg, ch, I, ci, cj, ck, cl, cm, cn, co int32
	var v, w, x, y, z, A, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, B, cB, C, ah, cC, cD, cE, J int32
	var dF int64
	_, _, _, _, _ = cL, cO, dj, dm, dE
	aF = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cG = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aF {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 107136
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+106516, b+48)
	a = m.M
a:
	cE = m.G1
	Fn2591(m, cE+10002, 1206, cE+2886)
	a = m.M
	J = 0
c:
	m.G0 = b + 112
	return J
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		J = C
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		J = C
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		J = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	J = C
	goto c
b:
	cB = m.G1
	Fn2591(m, cB+10002, B, cB+2886)
	a = m.M
	C = aI
	goto i
X:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[39])))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto Y
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	f = cR
Z:
	aN = 1207
	if f != 0 {
		goto aa
	}
	aO = 0
	al = aO
	am = aO
z:
	aU = 0
	v = al
	w = aN
	x = 0
	y = am
	z = aU
	A = aU
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto B
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if z == 0 {
		B = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		B = w
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		B = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = w
	goto b
ab:
	if r == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	aI = 0
	e = m.Env.PyList_New(m, aI)
	a = m.M
	if e != 0 {
		goto X
	}
	B = 1207
	goto b
x:
	if l2 != 1 {
		goto W
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	l = L
	goto n
y:
	ak = 0
	cH = m.G1
	cI = Fn2694(m, l3, l1+l2<<2, b+104, ak, b+100, l2, ai, cH+10025, ak)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cI < ak {
		goto ab
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 107136
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, K+106516, b+80)
	a = m.M
	goto a
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto y
Y:
	cS = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	f = cS
	goto Z
d:
	aW = 0
	g = aW
	p = S
	h = aW
o:
	if D != 0 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX != cY {
		goto af
	}
	if aX <= p {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cZ+p<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY < 1073741824 {
		a0 = aY
		aq = ao
		goto C
	}
	ar = ao
D:
	d = ar
	T = p + 1
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G13
	if bk == dd {
		goto ah
	}
	de = m.G11
	if bk != de {
		goto ai
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl != 2 {
		E = bl
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		bo = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = df
aj:
	at = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp <= 1073741823 {
		bv = U
		aw = at
		bw = bp
		goto F
	}
	F = U
	G = at
G:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		c = F
		i = G
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by == 0 {
		bE = F
		bF = d
		bG = G
		goto H
	}
	c = F
	i = G
f:
	if h == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ak:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, dr, b+104, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ay = 1208
	az = 0
	if n == az {
		aD = ay
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
al:
	bQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto s
	}
	aA = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		bT = aA
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS
am:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o == 0 {
		aD = ay
		goto r
	}
	du = m.G26
	if o == du {
		goto J
	}
	dv = m.G14
	if o == dv {
		goto J
	}
	dw = m.G5
	if o != dw {
		goto an
	}
J:
	dx = m.G26
	bY = base.B2i32(o == dx)
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if bY != 0 {
		g = i
		p = T
		h = c
		goto o
	}
	b1 = 1207
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		aD = b1
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dy <= aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dz+aB<<2))) = q
	g = i
	p = T
	h = c
	goto o
L:
	if 1073741823 < an {
		S = P
		j = Q
		D = R
		goto d
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		S = P
		j = Q
		D = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = P
	j = Q
	D = R
	goto d
as:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	an = cW
	P = -1
	Q = O
	R = aT
	goto L
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G11
	if aP == cT {
		goto at
	}
	cU = m.G13
	if aP != cU {
		goto au
	}
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ <= 1073741823 {
		goto av
	}
	S = 0
	j = f
	D = 0
	goto d
au:
	O = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if O != 0 {
		goto aw
	}
	al = f
	am = 0
	goto z
av:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 0
	an = aR
	P = aS
	Q = f
	R = aS
	goto L
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if aT != 0 {
		goto as
	}
	al = f
	am = O
	goto z
M:
	if I == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	v = ci
	w = cm
	x = cj
	y = j
	z = ck
	A = cl
	goto A
g:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	I = ac
	ci = ab
	cj = ad
	ck = ae
	cl = af
	cm = ag
	goto M
u:
	cf = 1207
	if h == 0 {
		I = g
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = cf
		goto M
	}
	u = h
	ab = X
	ac = g
	ad = Y
	ae = Z
	af = aa
	ag = cf
	goto g
O:
	X = 0
	Y = cc
	Z = cd
	aa = ce
	goto u
h:
	cb = 0
	X = d
	Y = cb
	Z = cb
	aa = W
	goto u
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = Fn2729(m)
	a = m.M
	if dB != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if s != 0 {
		goto ay
	}
	ca = 29060
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	dC = m.G34
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, b9+55638, b+32)
	a = m.M
ax:
	cc = s
	cd = 0
	ce = 0
	goto O
aA:
	aE = 0
	u = c
	ab = aE
	ac = i
	ad = az
	ae = aE
	af = aE
	ag = aD
	goto g
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if h == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[39])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if ba == 0 {
		goto aB
	}
	c5 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, a9, e)
	a = m.M
	bb = c5
aC:
	t = 0
	if bb < t {
		v = t
		w = aN
		x = t
		y = t
		z = t
		A = t
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bf == 0 {
		goto aD
	}
	c9 = m.G5
	da = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l, be, c9)
	a = m.M
	bg = da
aE:
	if 0 <= bg {
		goto aF
	}
	B = 1209
	goto b
ae:
	a1 = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a1 != 0 {
		d = a1
		T = p
		goto ag
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn2615(m, a2, c1)
	a = m.M
	if c2 != 0 {
		goto aG
	}
	as = 0
	cc = as
	cd = as
	ce = as
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
	ar = aq
	goto D
af:
	if aX <= p {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+16+p<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		ar = ap
		goto D
	}
	a0 = aZ
	aq = ap
	goto C
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aB:
	c6 = m.Env.PyObject_SetAttr(m, l, a9, e)
	a = m.M
	bb = c6
	goto aC
aD:
	db = m.G5
	dc = m.Env.PyObject_SetAttr(m, l, be, db)
	a = m.M
	bg = dc
	goto aE
aF:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		C = bh
		goto i
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	C = bj
	goto i
H:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	c = bE
	i = bG
	goto f
ai:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto aH
	}
	W = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	F = bv
	G = aw
	goto G
aI:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bt + 1
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bu {
		F = V
		G = av
		goto G
	}
	bv = V
	aw = av
	bw = bu
	goto F
E:
	if E < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dg = m.G1
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+106600, b)
	a = m.M
	W = 0
	goto h
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq == 2 {
		goto aI
	}
	E = bq
	goto E
aK:
	au = 0
	if E < au {
		W = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = m.G1
	if E == 1 {
		goto aL
	}
	bs = 29060
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	dk = m.G34
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, br+55638, b+16)
	a = m.M
	W = au
	goto h
aL:
	bs = 107136
	goto aM
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		b6 = 0
		goto P
	}
	H = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if H == 0 {
		b6 = 1
		goto P
	}
	bB = 0
	do = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dp = Fn2728(m, do, 2)
	a = m.M
	if !(bB <= dp) {
		X = bB
		Y = s
		Z = k
		aa = H
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		c = s
		i = H
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		c = s
		i = H
		goto f
	}
	bE = s
	bF = k
	bG = H
	goto H
r:
	goto aA
an:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bV <= bW {
		bY = bW
		goto ao
	}
	bX = 0
	u = c
	ab = o
	ac = i
	ad = bX
	ae = bV
	af = bX
	ag = ay
	goto g
ar:
	dA = m.Env.PyList_Append(m, e, q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aC = 0
	if dA == aC {
		g = i
		p = T
		h = c
		goto o
	}
	u = c
	ab = q
	ac = i
	ad = az
	ae = aC
	af = aC
	ag = b1
	goto g
ay:
	ca = 107136
	goto az
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aG, cz, U, aH, ak, aI, al, aJ, am, cA, cB, an, aK, ao int32
	var aL, V, cC, cD, cE, ap, cF, cG, aM, aq, ar, aN, cH, aO, aP, as int32
	var v, w, cI, cJ, cK, cL, aQ, at, au, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, av, cS, cT, aY, aw, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, ax, a9, ba, A, c1, c2, c3, c4, ay, bb, bc, c5, c6, c7, Y int32
	var bd, az, be, bf, bg, aA, B, C, bh, bi, h, bj, bk, c8, aB, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aC, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aD, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aE, ck, aF, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aG = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 64325
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 29060
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+106516, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn2925(m, cx+64208, 124, cx+873)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 64325
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 29060
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+106516, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn3020(m, au, at, at)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn2925(m, aR+64208, 133, aR+873)
	a = m.M
	k = at
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aM = (2 - l2) & 3
	if aM == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aN = aM
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aO = aq + 1
	aP = aN + -1
	if aP != 0 {
		aq = aO
		ar = ar + 4
		aN = aP
		goto W
	}
	as = aO
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn3010(m, l3, aH, b+136, ap, b+152, l2, U, cF+64325, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn3010(m, l3, aH, b+136, am, b+152, l2, U, cA+64325, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aQ = v + 4
	if aQ != 2 {
		v = aQ
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[45])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[46])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	av = 133
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+14034)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = av
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aE = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aE = ac
x:
	ck = m.G1
	Fn2925(m, ck+64208, aE, ck+873)
	a = m.M
	aF = 0
	if ae == aF {
		t = ad
		u = aF
		goto o
	}
	P = ad
	Q = ae
	R = aF
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aE = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 133
	goto p
ai:
	cd = m.G1
	Fn2925(m, cd+64208, 133, cd+873)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G13
	if a4 == cY {
		goto aj
	}
	cZ = m.G11
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	ax = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		aA = ax
		goto C
	}
	B = X
	C = ax
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+71579, b)
	a = m.M
	bv = 134
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 133
	goto h
ag:
	aw = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = aw
		H = av
		goto h
	}
	cV = m.G1
	cW = m.G24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+53068)
	a = m.M
	E = g
	F = 0
	G = aw
	H = av
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn3026(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 29060
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G34
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+55638, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 133
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
	B = bg
	C = aA
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= be {
		B = Y
		C = az
		goto D
	}
	bf = be
	bg = Y
	aA = az
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G34
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+106600, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ay = 0
	if A < ay {
		I = ay
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A != 0 {
		goto ax
	}
	bc = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G34
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+55638, b+48)
	a = m.M
	I = ay
	J = c
	goto c
ax:
	bc = 107136
	goto ay
at:
	D = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn3025(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 133
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn2925(m, bW+64208, bV, bW+873)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 134
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[47])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 134
	goto l
ao:
	bu = 134
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[48])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, au, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aC = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		bJ = aC
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G33
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aD != 0 {
		goto aG
	}
	bU = f
	bV = 135
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+28825, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 134
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aD
		N = f
		O = 135
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 107136
	goto as
}
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cx, b, cy, c, cz, aF, cA, cB, cC, cD, aG, ao, cE, aH, cF, cG int32
	var n, cH, aI, cI, aJ, cJ, cK, h, aK, aL, cL, aM, cM, aN, ap, cN int32
	var cO, aO, cP, cQ, cR, cS, aP, l, aQ, aR, aS, aT, cT, cU, aU, aV int32
	var aq, aW, aX, aY, cV, u, aZ, cW, cX, cY, a0, a1, cZ, c0, a2, a3 int32
	var a4, G, c1, c2, c3, c4, a5, a6, c5, X, a7, c6, c7, c8, c9, a8 int32
	var da, a9, db, dc, j, dd, de, df, dg, ba, bb, bc, bd, be, k, v int32
	var bf, w, bg, H, bh, dh, di, i, bi, bj, bk, bl, Y, bm, dj, dk int32
	var bn, bo, bp, Z, dl, bq, dm, aa, ar, ab, ac, br, g, ad, I, o int32
	var dn, do, bs, dp, as, bt, at, bu, bv, au, av, bw, bx, dq, dr, ds int32
	var by, bz, dt, bA, du, dv, bB, aw, bC, bD, J, ax, bE, dw, dx, dy int32
	var dz, p, dA, K, bF, L, bG, dB, dC, B, bH, bI, C, bJ, bK, bL int32
	var bM, dD, bN, dE, dF, dG, bO, bP, bQ, bR, bS, bT, ae, af, bU, bV int32
	var D, bW, bX, dH, dI, E, bY, bZ, ay, dJ, b0, b1, b2, b3, b4, b5 int32
	var b6, dK, az, dL, N, b7, b8, dM, dN, dO, b9, q, dP, dQ, aA, aB int32
	var ca, cb, cc, cd, O, ce, F, cf, dR, cg, ch, ci, cj, ck, ag, ah int32
	var ai, cl, x, y, z, A, r, cm, cn, aj, ak, al, am, co, cp, P int32
	var Q, R, S, T, U, cq, cr, V, W, s, t, cs, ct, d, e, f int32
	var aC, dS, cu, an, aD, aE, cv, cw int32
	_, _ = cY, c8
	cx = m.G0
	b = cx - 32
	m.G0 = b
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cy != 0 {
		cv = b
		cw = 0
		goto P
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = m.G5
	if l2 == cz {
		goto Q
	}
	aF = 1155
	if l2 == 0 {
		d = l0
		e = b
		f = aF
		goto a
	}
	cA = m.G1
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+68209)
	a = m.M
	d = l0
	e = b
	f = aF
a:
	aC = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dS == aC {
		an = d
		aD = e
		aE = aC
		goto n
	}
	cu = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, cu+56155, f, cu+1634)
	a = m.M
	an = d
	aD = e
	aE = aC
n:
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = -1
	Fn3822(m, an)
	a = m.M
	cv = aD
	cw = aE
P:
	m.G0 = cv + 32
	return cw
Q:
	cD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[53])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aH == 0 {
		goto R
	}
	cF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ao, aG)
	a = m.M
	n = cF
S:
	if n != 0 {
		goto T
	}
	d = l0
	e = b
	f = 1156
	goto a
R:
	cG = m.Env.PyObject_GetAttr(m, ao, aG)
	a = m.M
	n = cG
	goto S
T:
	cH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aJ == 0 {
		goto U
	}
	cJ = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, aI)
	a = m.M
	h = cJ
V:
	if h != 0 {
		goto W
	}
	S = 0
	T = n
	U = 1156
o:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		V = S
		W = U
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		V = S
		W = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = S
	W = U
h:
	if V == 0 {
		d = l0
		e = b
		f = W
		goto a
	}
	s = V
	t = W
d:
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		d = l0
		e = b
		f = t
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		d = l0
		e = b
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = l0
	e = b
	f = t
	goto a
U:
	cK = m.Env.PyObject_GetAttr(m, n, aI)
	a = m.M
	h = cK
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aN == 0 {
		goto X
	}
	ap = 1156
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		s = h
		t = ap
		goto d
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, h, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aO != 0 {
		l = aO
		goto q
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		s = h
		t = ap
		goto d
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53068)
	a = m.M
	s = h
	t = ap
	goto d
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 1
Y:
	aT = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	aU = m.Env.PyObject_VectorcallMethod(m, cU, b+20, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto i
	}
	aq = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		aX = aq
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW
Z:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if aU != 0 {
		goto aa
	}
	d = l0
	e = b
	f = 1156
	goto a
X:
	aP = m.Env.PyObject_Call(m, h, aM, int32(0))
	a = m.M
	if aP != 0 {
		l = aP
		goto q
	}
	s = h
	t = 1156
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if u == 0 {
		aZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 59317
		cW = m.G17
		cX = *(*int32)(unsafe.Add(a, uint32(cW)))
		cY = m.Env.PyErr_Format(m, cX, aZ+67619, b)
		a = m.M
		d = l0
		e = b
		f = 1157
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
ab:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	a2 = m.Env.PyObject_VectorcallMethod(m, c0, b+20, int32(-2147483647), a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if a2 == 0 {
		d = l0
		e = b
		f = 1157
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = m.G26
	if G == c1 {
		goto t
	}
	c2 = m.G14
	if G == c2 {
		goto t
	}
	c3 = m.G5
	if G != c3 {
		goto ac
	}
t:
	c4 = m.G26
	a6 = base.B2i32(G == c4)
ad:
	if a6 == 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if X != 0 {
		goto ae
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7 + 59317
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, a7+67619, b+16)
	a = m.M
	d = l0
	e = b
	f = 1158
	goto a
ac:
	a5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto ad
	}
	d = l0
	e = b
	f = 1158
	goto a
e:
	if Q == 0 {
		V = P
		W = R
		goto h
	}
	S = P
	T = Q
	U = R
	goto o
u:
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		P = aj
		Q = ak
		R = al
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		P = aj
		Q = ak
		R = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = aj
	Q = ak
	R = al
	goto e
c:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if A == 0 {
		P = x
		Q = y
		R = z
		goto e
	}
	aj = x
	ak = y
	al = z
	am = A
	goto u
f:
	cl = 0
	x = cl
	y = cl
	z = ag
	A = ah
	r = ai
	goto c
b:
	b6 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[59])))
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[60])))
	dL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dK, az, dL)
	a = m.M
	if N == 0 {
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		q = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
	q = N
w:
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dQ = m.G32
	if dP == dQ {
		goto ag
	}
	O = q
	ce = b + 24
	F = 0
	cf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dR
	cg = Fn3796(m, O, ce, cf)
	a = m.M
	if F == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if cg != 0 {
		an = l0
		aD = b
		aE = cg
		goto n
	}
y:
	d = l0
	e = b
	f = 1165
	goto a
ae:
	c9 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	da = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if a9 == 0 {
		goto ai
	}
	db = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	j = db
aj:
	if j != 0 {
		goto ak
	}
	d = l0
	e = b
	f = 1158
	goto a
ai:
	dc = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	j = dc
	goto aj
ak:
	dd = m.G26
	if j == dd {
		goto z
	}
	de = m.G14
	if j == de {
		goto z
	}
	df = m.G5
	if j != df {
		goto al
	}
z:
	dg = m.G26
	bc = base.B2i32(j == dg)
am:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if bc == 0 {
		goto b
	}
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k != 0 {
		goto an
	}
	d = l0
	e = b
	f = 1159
	goto a
al:
	ba = 0
	bb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ba <= bb {
		bc = bb
		goto am
	}
	ag = 1158
	ah = ba
	ai = j
	goto f
an:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
ao:
	w = 1159
	bg = 0
	H = m.Env.PyList_New(m, bg)
	a = m.M
	if H == 0 {
		x = 0
		y = bg
		z = w
		A = v
		r = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bh = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	i = m.Env.PyObject_VectorcallMethod(m, di, b+20, int32(-2147483645), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	Y = 0
	if i == Y {
		ag = w
		ah = Y
		ai = k
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G11
	if bm == dj {
		goto ap
	}
	dk = m.G13
	if bm != dk {
		goto aq
	}
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if bn <= 1073741823 {
		goto ar
	}
	g = i
	ad = 0
	I = 0
k:
	o = ad
l:
	if I != 0 {
		goto as
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dn != do {
		goto at
	}
	if bs <= o {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dp+o<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if bt < 1073741824 {
		bv = bt
		au = as
		goto D
	}
	av = as
E:
	bT = av
	ae = o + 1
au:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	if af == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bW + 1
av:
	bX = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = m.Env.PyObject_VectorcallMethod(m, dI, b+20, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	ay = 0
	if E == ay {
		b2 = g
		b3 = w
		b4 = ay
		b5 = k
		goto G
	}
	dJ = m.Env.PySet_Add(m, k, E)
	a = m.M
	if dJ != 0 {
		x = g
		y = E
		z = w
		A = ay
		r = k
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		o = ae
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		o = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = ae
	goto l
H:
	if 1073741823 < ar {
		g = aa
		ad = ab
		I = ac
		goto k
	}
	br = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		g = aa
		ad = ab
		I = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aa
	ad = ab
	I = ac
	goto k
aq:
	Z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Z != 0 {
		goto aw
	}
	x = 0
	y = i
	z = w
	A = Y
	r = k
	goto c
ar:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 0
	aa = i
	ar = bo
	ab = bp
	ac = bp
	goto H
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dl)+112))
	if bq == 0 {
		x = Z
		y = i
		z = w
		A = Y
		r = k
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = Z
	ar = dm
	ab = -1
	ac = bq
	goto H
G:
	x = b2
	y = 0
	z = b3
	A = b4
	r = b5
	goto c
I:
	b2 = bQ
	b3 = bR
	b4 = 0
	b5 = bS
	goto G
g:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	dt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = Fn3991(m, dt, k)
	a = m.M
	if 0 <= bA {
		goto ax
	}
	d = l0
	e = b
	f = 1160
	goto a
as:
	bw = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bw != 0 {
		bT = bw
		ae = o
		goto au
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn3845(m, bx, dr)
	a = m.M
	if ds == 0 {
		bQ = g
		bR = w
		bS = k
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(au))) = bv + 1
	av = au
	goto E
at:
	if bs <= o {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+16+o<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		av = at
		goto E
	}
	bv = bu
	au = at
	goto D
ax:
	if bA == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	dv = m.G9
	bB = Fn3796(m, dv, b+24, -2147483647)
	a = m.M
	if bB == 0 {
		d = l0
		e = b
		f = 1161
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		d = l0
		e = b
		f = 1162
		goto a
	}
	ax = 0
	bE = 1162
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[63])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dz = m.Env.PyDict_SetItem(m, J, dx, dy)
	a = m.M
	if dz < ax {
		ag = bE
		ah = ax
		ai = J
		goto f
	}
	p = m.Env.PyList_New(m, int32(1))
	a = m.M
	if p == 0 {
		ag = bE
		ah = ax
		ai = J
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
ay:
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L == 0 {
		S = p
		T = K
		U = 1163
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	bG = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	B = m.Env.PyObject_VectorcallMethod(m, dC, b+20, int32(-2147483645), int32(0))
	a = m.M
	Fn3769(m, K)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if B == 0 {
		s = p
		t = 1162
		goto d
	}
	C = m.Env.PyNumber_Add(m, p, B)
	a = m.M
	if C == 0 {
		bQ = p
		bR = 1162
		bS = B
		goto I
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
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	dD = m.G1
	bN = 0
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[62])))
	dG = m.Env.PyObject_SetItem(m, dE, dF, C)
	a = m.M
	if !(bN <= dG) {
		aj = bN
		ak = 0
		al = 1162
		am = C
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
af:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto az
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, b8, dN)
	a = m.M
	if dO == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	b9 = Fn3814(m, az)
	a = m.M
	if b9 == 0 {
		goto y
	}
	q = b9
	goto w
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cb + 1
aB:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	O = aA
	ce = b + 20
	F = aB
	cf = 2
	goto ah
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cq, b, aE, al, am, aF, an, aG, ao, aH, ap, cr, cs, aI, ct int32
	var aJ, cu, aK, F, cv, aq, cw, G, aL, ar, as, aM, at, aN, cx, aO int32
	var cy, aP, z, cz, aQ, aR, cA, cB, cC, j, aS, H, aT, cD, cE, aU int32
	var I, cF, aV, cG, aW, cH, d, au, cI, cJ, h, aX, aY, aZ, a0, a1 int32
	var a2, a3, cK, cL, av, J, a4, a5, a6, a7, cM, a8, cN, a9, cO, cP int32
	var f, ba, cQ, cR, bb, bc, bd, be, bf, K, cS, bg, cT, aw, L, N int32
	var O, bh, P, c, A, k, l, cU, cV, bi, cW, ax, bj, ay, bk, az int32
	var bl, aA, bm, bn, cX, cY, cZ, bo, bp, bq, br, bs, bt, e, aB, bu int32
	var bv, bw, c0, aC, c1, B, bx, by, c2, c3, c4, bz, q, bA, bB, bC int32
	var c5, bD, c6, bE, c7, c8, t, bF, bG, c9, bH, da, bI, db, bJ, dc int32
	var dd, bK, de, bL, df, dg, g, bM, bN, dh, di, i, bO, aD, bP, bQ int32
	var bR, dj, dk, dl, dm, bS, bT, bU, bV, dn, bW, do, bX, dp, bY, dq int32
	var dr, C, bZ, b0, D, Q, R, S, b1, b2, n, o, p, b3, b4, T int32
	var U, u, v, w, x, b5, V, W, X, Y, Z, aa, ab, ac, b6, b7 int32
	var r, s, y, b8, b9, ca, cb, ad, cc, cd, ae, ce, cf, af, cg, ch int32
	var ci, ag, ds, dt, du, ah, cj, ck, ai, cl, cm, aj, cn, co, cp, E int32
	var dv, dw int64
	_, _, _ = cz, cC, du
	ak = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == ak {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 40462
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	cz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aQ = z + 7696
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto V
	}
	aR = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, z+106516, b)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	cp = m.G1
	Fn6255(m, cp+40436, 3045, cp+2714)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 40462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 29060
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ag+106516, b+32)
	a = m.M
	goto i
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
X:
	cD = m.G5
	if j != cD {
		d = j
		goto g
	}
	cE = m.G5
	aU = 0
	I = m.Env.PySet_New(m, aU)
	a = m.M
	if I != 0 {
		goto Y
	}
	u = aU
	v = cE
	w = 3049
	x = 0
b:
	b5 = m.G1
	Fn6255(m, b5+40436, w, b5+2714)
	a = m.M
	V = u
	W = 0
	X = v
	Y = x
y:
	if Y == 0 {
		r = V
		s = W
		y = X
		goto l
	}
	Z = V
	aa = W
	ab = X
	ac = Y
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = Z
	s = aa
	y = ab
l:
	if r == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		E = s
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		E = s
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		E = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = s
	goto f
t:
	switch l2 + -2 {
	case 0:
		ar = ak
		goto A
	case 1:
		goto aa
	default:
		goto S
	}
u:
	ap = 0
	cr = m.G1
	cs = Fn6687(m, l3, l1+l2<<2, b+64, ap, b+80, l2, al, cr+40462, ap)
	a = m.M
	if cs < ap {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		F = aI
		goto ab
	}
	ct = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aJ {
		goto ac
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aJ + 1
ac:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	F = aK
ab:
	if 1 < uint32(l2) {
		j = F
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cv == 0 {
		ci = l2
		goto x
	}
	aq = l2 + 1
	if aq == 2 {
		j = F
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+80+aq<<2)))
	if cw == 0 {
		ci = aq
		goto x
	}
	j = F
	goto a
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto u
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto v
R:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto w
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if ar != 0 {
		j = ar
		goto a
	}
	cx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto ai
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	j = aP
	goto a
aa:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ar = G
	goto A
T:
	aQ = z + 8377
	goto U
V:
	aR = 2
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	h = Fn6235(m, cJ, b+68, -2147483647, au)
	a = m.M
	if h != 0 {
		goto ak
	}
	u = au
	v = d
	w = 3050
	x = 0
	goto b
Y:
	cF = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aV {
		d = I
		goto g
	}
	cG = m.G5
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	if aW != 0 {
		d = I
		goto g
	}
	cH = m.G5
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	d = I
	goto g
ak:
	aX = 0
	aY = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if !(aX <= aY) {
		u = aX
		v = d
		w = 3051
		x = h
		goto b
	}
	if aY != 1 {
		goto al
	}
	aZ = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		a2 = aZ
		goto am
	}
	a1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	a2 = a1
am:
	Z = 0
	aa = a2
	ab = d
	ac = h
	goto Z
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), av)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if J == 0 {
		u = av
		v = d
		w = 3053
		x = h
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	cM = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a9 == 0 {
		goto ao
	}
	cO = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, H, a8)
	a = m.M
	f = cO
ap:
	if f != 0 {
		goto aq
	}
	u = av
	v = d
	w = 3054
	x = h
	goto b
ao:
	cP = m.Env.PyObject_GetAttr(m, H, a8)
	a = m.M
	f = cP
	goto ap
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = m.G11
	if ba == cQ {
		goto ar
	}
	cR = m.G13
	if ba != cR {
		goto as
	}
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb <= 1073741823 {
		goto at
	}
	P = 0
	c = f
	A = 0
p:
	k = 0
	l = P
D:
	if A != 0 {
		goto au
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cU != cV {
		goto av
	}
	if bi <= l {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cW+l<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bj < 1073741824 {
		az = ax
		bl = bj
		goto E
	}
	aA = ax
F:
	e = aA
	aB = l + 1
aw:
	if k == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bw = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	aC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[70])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aC, c1)
	a = m.M
	if B == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		q = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bx + 1
	q = B
G:
	bA = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if bA != -1 {
		goto ay
	}
	bZ = q
	b0 = 3055
az:
	D = bZ
	Q = e
	R = c
	S = b0
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if R == 0 {
		T = Q
		U = S
		goto r
	}
	n = Q
	o = R
	p = S
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		T = n
		U = p
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		T = n
		U = p
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = n
	U = p
r:
	u = T
	v = d
	w = U
	x = h
	goto b
J:
	n = e
	o = c
	p = 3055
	goto c
K:
	if 1073741823 < aw {
		P = L
		c = N
		A = O
		goto p
	}
	bh = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		P = L
		c = N
		A = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	P = L
	c = N
	A = O
	goto p
as:
	be = 3054
	bf = 0
	K = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if K != 0 {
		goto aA
	}
	D = f
	Q = bf
	R = 0
	S = be
	goto H
at:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	bd = 0
	aw = bc
	L = bd
	N = f
	O = bd
	goto K
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bg == 0 {
		D = f
		Q = bf
		R = K
		S = be
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cT
	L = -1
	N = K
	O = bg
	goto K
d:
	V = e
	W = C
	X = d
	Y = h
	goto y
L:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dr = m.G26
	C = dr
	goto d
aB:
	dn = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bW {
		goto aC
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(do))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = m.G26
	if 1073741823 < bX {
		C = dp
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dq = m.G26
	if bY != 0 {
		C = dq
		goto d
	}
	goto L
h:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bq = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G14
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	bt = bs
aD:
	V = k
	W = bt
	X = d
	Y = h
	goto y
au:
	bm = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bm != 0 {
		e = bm
		aB = l
		goto aw
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto h
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn6292(m, bn, cY)
	a = m.M
	if cZ != 0 {
		goto aE
	}
	n = k
	o = c
	p = 3054
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(az))) = bl + 1
	aA = az
	goto F
av:
	if bi <= l {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		aA = ay
		goto F
	}
	az = ay
	bl = bk
	goto E
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aF
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, by, c3)
	a = m.M
	if c4 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn6258(m, aC)
	a = m.M
	if bz == 0 {
		goto J
	}
	q = bz
	goto G
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if bA == 0 {
		k = e
		l = aB
		goto D
	}
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[71])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bE == 0 {
		goto aG
	}
	c7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	t = c7
aH:
	if t != 0 {
		goto aI
	}
	n = e
	o = c
	p = 3057
	goto c
aG:
	c8 = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	t = c8
	goto aH
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if t != aS {
		goto aJ
	}
	c9 = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bH {
		goto aK
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	db = m.G26
	if 1073741823 < bI {
		C = db
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	dc = m.G26
	if bJ != 0 {
		C = dc
		goto d
	}
	goto L
aJ:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[71])))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bL == 0 {
		goto aL
	}
	df = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, e, bK)
	a = m.M
	g = df
aM:
	bM = 3059
	if g != 0 {
		goto aN
	}
	n = e
	o = c
	p = bM
	goto c
aL:
	dg = m.Env.PyObject_GetAttr(m, e, bK)
	a = m.M
	g = dg
	goto aM
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto s
	}
	aD = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		bQ = aD
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP
aP:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if i == 0 {
		n = e
		o = c
		p = bM
		goto c
	}
	dj = m.G26
	if i == dj {
		goto P
	}
	dk = m.G14
	if i == dk {
		goto P
	}
	dl = m.G5
	if i != dl {
		goto aQ
	}
P:
	dm = m.G26
	bT = base.B2i32(i == dm)
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if bT == 0 {
		k = e
		l = aB
		goto D
	}
	goto aB
aQ:
	bS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bS {
		bT = bS
		goto aR
	}
	bZ = i
	b0 = 3059
	goto az
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 305
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+68209)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, ci+94624, c, ci+2472)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[73])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 308
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[76])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn7159(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 309
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 309
	goto a
m:
	aH = Fn7158(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 309
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G13
	if aS == cE {
		goto W
	}
	cF = m.G11
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G26
	if F == cR {
		goto s
	}
	cS = m.G14
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G26
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G26
	if G == cV {
		goto t
	}
	cW = m.G14
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G26
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G26
	if H == cZ {
		goto u
	}
	c0 = m.G14
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G26
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn7137(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 315
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 309
	b7 = 0
	dy = Fn7272(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 29060
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+55638, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 309
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106600, b)
	a = m.M
	k = d
	l = 309
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 309
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 29060
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+55638, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 107136
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn7271(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 309
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 310
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn7137(m, R)
	a = m.M
	S = 312
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn7187(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[80])))
	bq = Fn7281(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 315
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 311
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 310
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 310
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G26
	if h == c9 {
		goto B
	}
	da = m.G14
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G26
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 311
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[81])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 316
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[79])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn7137(m, P)
	a = m.M
	Q = 317
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn7187(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[82])))
	o = Fn7149(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 320
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G26
	if i == dj {
		goto F
	}
	dk = m.G14
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G26
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 316
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[83])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn7137(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 320
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 107136
	goto ai
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 408
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+68209)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, ci+94624, c, ci+2472)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[73])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 411
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[76])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn7159(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 412
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 412
	goto a
m:
	aH = Fn7158(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 412
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G13
	if aS == cE {
		goto W
	}
	cF = m.G11
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G26
	if F == cR {
		goto s
	}
	cS = m.G14
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G26
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G26
	if G == cV {
		goto t
	}
	cW = m.G14
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G26
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G26
	if H == cZ {
		goto u
	}
	c0 = m.G14
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G26
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn7137(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 418
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 412
	b7 = 0
	dy = Fn7272(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 29060
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+55638, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 412
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106600, b)
	a = m.M
	k = d
	l = 412
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 412
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 29060
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+55638, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 107136
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn7271(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 412
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 413
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn7137(m, R)
	a = m.M
	S = 415
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn7187(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[84])))
	bq = Fn7281(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 418
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 414
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 413
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 413
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G26
	if h == c9 {
		goto B
	}
	da = m.G14
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G26
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 414
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[81])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 419
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[79])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn7137(m, P)
	a = m.M
	Q = 420
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn7187(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[82])))
	o = Fn7149(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 423
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G26
	if i == dj {
		goto F
	}
	dk = m.G14
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G26
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 419
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[83])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn7137(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 423
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 107136
	goto ai
}
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, a0, cQ, U, a1, aC, a2, aD, a3, cR, cS, aE, a4, aF, a5 int32
	var V, cT, cU, cV, cW, cX, a6, aG, aH, a7, cY, a8, a9, aI, t, u int32
	var cZ, c0, c1, c2, ba, c3, bb, v, w, c4, bc, c5, c6, d, bd, c7 int32
	var be, c8, bf, c9, da, i, W, db, bg, dc, bh, dd, de, k, bi, bj int32
	var l, bk, bl, df, bm, dg, bn, dh, di, n, bo, bp, x, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, by, dj, dk, bz, bA, X, bB, dl, bC, aJ int32
	var bD, bE, A, dm, dn, do, dp, aK, bF, bG, bH, dq, dr, ds, Y, bI int32
	var aL, bJ, bK, bL, aM, B, C, bM, bN, f, bO, bP, dt, aN, o, D int32
	var bQ, du, dv, bR, bS, bT, bU, bV, e, g, bW, dw, aO, dx, E, bX int32
	var bY, dy, dz, dA, bZ, h, b0, F, dB, dC, aP, aQ, b1, b2, b3, b4 int32
	var G, b5, y, b6, aR, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg int32
	var ch, dD, ci, cj, dE, dF, dG, ck, aa, ab, ac, aS, ad, ae, af, cl int32
	var cm, cn, co, H, I, z, J, K, L, cp, cq, N, aT, O, aU, aV int32
	var aW, aX, aY, cr, cs, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, ct, cu, P, Q, as, R, p, cv, cw, cx, aZ, at, au, av, aw int32
	var cy, cz, q, r, s, cA, cB, cC, cD, cE, cF, j, ax, cG, cH, ay int32
	var cI, cJ, S, az, dH, dI, dJ, aA, cK, cL, aB, cM, cN, cO, T int32
	var dK int64
	_, _, _, _, _ = cV, dp, ds, dG, dJ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 74643
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 29060
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, V+106516, b+48)
	a = m.M
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
h:
	cO = m.G1
	Fn8586(m, cO+74624, 870, cO+1614)
	a = m.M
	T = 0
d:
	m.G0 = b + 128
	return T
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 74643
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 29060
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, az+106516, b+80)
	a = m.M
	goto b
T:
	S = t + 2
	goto a
U:
	S = t + 3
	goto a
e:
	c3 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[87])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bc == 0 {
		goto V
	}
	c5 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, w, bb)
	a = m.M
	d = c5
W:
	if d != 0 {
		goto X
	}
	bd = m.G1
	Fn8586(m, bd+74624, 872, bd+1614)
	a = m.M
	j = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		T = j
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		T = j
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		T = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	T = j
	goto d
u:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aI = l2
		goto Y
	}
	aG = l2
	aH = b + 104 + l2<<2
	a7 = a6
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cY == 0 {
		S = aG
		goto a
	}
	a8 = aG + 1
	a9 = a7 + -1
	if a9 != 0 {
		aG = a8
		aH = aH + 4
		a7 = a9
		goto Z
	}
	aI = a8
Y:
	if uint32(l2+1) < 3 {
		goto e
	}
	t = aI
	u = b + 104 + aI<<2
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ == 0 {
		S = t
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c0 != 0 {
		goto ab
	}
	S = t + 1
	goto a
Q:
	cW = m.G1
	cX = Fn8687(m, l3, a1, b+112, b+104, l2, U, cW+74643)
	a = m.M
	if cX < 0 {
		goto b
	}
	goto u
s:
	if l2 != 2 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto e
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	cR = m.G1
	cS = Fn8687(m, l3, a1, b+112, b+104, l2, U, cR+74643)
	a = m.M
	if cS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
R:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto t
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c1 == 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if c2 == 0 {
		goto U
	}
	ba = t + 4
	if ba != 2 {
		t = ba
		u = u + 16
		goto aa
	}
	goto e
V:
	c6 = m.Env.PyObject_GetAttr(m, w, bb)
	a = m.M
	d = c6
	goto W
X:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[87])))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bf == 0 {
		goto ag
	}
	c9 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, v, be)
	a = m.M
	i = c9
ah:
	if i != 0 {
		goto ai
	}
	W = 0
	H = W
	I = W
	z = d
	J = 872
	K = W
	L = W
j:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	N = 0
	if I == N {
		ag = H
		ah = N
		ai = N
		aj = J
		ak = K
		al = L
		goto w
	}
	aT = H
	O = I
	aU = N
	aV = N
	aW = J
	aX = K
	aY = L
x:
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	ag = aT
	ah = aV
	ai = aU
	aj = aW
	ak = aX
	al = aY
w:
	if ag == 0 {
		P = ah
		Q = ai
		as = aj
		R = ak
		p = al
		goto k
	}
	am = ag
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = ao
	as = ap
	R = aq
	p = ar
k:
	if p == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	cx = m.G1
	Fn8586(m, cx+74624, as, cx+1614)
	a = m.M
	aZ = 0
	if R == aZ {
		q = P
		r = Q
		s = aZ
		goto m
	}
	at = P
	au = Q
	av = aZ
	aw = R
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cy {
		q = at
		r = au
		s = av
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if cz != 0 {
		q = at
		r = au
		s = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	q = at
	r = au
	s = av
m:
	if i == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = s
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		j = s
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		j = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto f
ag:
	da = m.Env.PyObject_GetAttr(m, v, be)
	a = m.M
	i = da
	goto ah
ai:
	db = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[88])))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bh == 0 {
		goto al
	}
	dd = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, w, bg)
	a = m.M
	k = dd
am:
	if k != 0 {
		goto an
	}
	bi = 0
	ad = bi
	ae = 873
	af = bi
p:
	cl = m.G1
	Fn8586(m, cl+74624, ae, cl+1614)
	a = m.M
	cm = ad
	cn = af
	co = 0
ao:
	at = cm
	au = cn
	av = co
	aw = d
	goto ak
al:
	de = m.Env.PyObject_GetAttr(m, w, bg)
	a = m.M
	k = de
	goto am
an:
	bj = 0
	l = Fn8703(m, k, i, bj)
	a = m.M
	if l != 0 {
		goto ap
	}
	aa = bj
	ab = k
	ac = 873
q:
	aS = 0
	aT = aa
	O = ab
	aU = aS
	aV = aS
	aW = ac
	aX = d
	aY = aS
	goto x
ap:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[88])))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bn == 0 {
		goto aq
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, v, bm)
	a = m.M
	n = dh
ar:
	bo = 873
	bp = 0
	if n != 0 {
		goto as
	}
	bs = 0
	bt = bp
at:
	H = bs
	I = 0
	z = l
	J = bo
	K = d
	L = bt
	goto j
aq:
	di = m.Env.PyObject_GetAttr(m, v, bm)
	a = m.M
	n = di
	goto ar
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G13
	if by == dj {
		goto av
	}
	dk = m.G11
	if by != dk {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 2 {
		A = bz
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		bC = bA
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dl
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bD <= 1073741823 {
		bK = bD
		bL = X
		aM = aJ
		goto D
	}
	B = X
	C = aJ
E:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		e = B
		g = C
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = B
		bU = c
		bV = C
		goto F
	}
	e = B
	g = C
g:
	bW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[90])))
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aO, dx)
	a = m.M
	if E == 0 {
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		h = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bX + 1
	h = E
G:
	b0 = 0
	F = Fn8703(m, d, i, b0)
	a = m.M
	if F != 0 {
		goto az
	}
	am = h
	an = e
	ao = g
	ap = 874
	aq = d
	ar = b0
	goto aj
as:
	x = Fn8703(m, d, n, 0)
	a = m.M
	if x == 0 {
		H = 0
		I = n
		z = l
		J = bo
		K = d
		L = bp
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c = m.Env.PyNumber_Divmod(m, l, x)
	a = m.M
	if c != 0 {
		goto au
	}
	bs = x
	bt = 0
	goto at
I:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dD = Fn8585(m)
	a = m.M
	if dD != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	ci = m.G1
	if o != 0 {
		goto aB
	}
	cj = 29060
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ci+55638, b+32)
	a = m.M
aA:
	ck = 0
	ag = o
	ah = ck
	ai = ck
	aj = 873
	ak = d
	al = 0
	goto w
F:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bT
	g = bV
	goto g
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	o = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aE
	}
	cf = 0
	goto I
L:
	aa = 0
	ab = c
	ac = 873
	goto q
aw:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aD
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
	B = bL
	C = aM
	goto E
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI + 1
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bJ {
		B = Y
		C = aL
		goto E
	}
	bK = bJ
	bL = Y
	aM = aL
	goto D
C:
	if A < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dm = m.G1
	dn = m.G34
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, dm+106600, b)
	a = m.M
	goto L
av:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == 2 {
		goto aF
	}
	A = bE
	goto C
aH:
	aK = 0
	bF = 873
	if A < aK {
		aa = aK
		ab = c
		ac = bF
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bG = m.G1
	if A == 1 {
		goto aI
	}
	bH = 29060
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + bH
	dq = m.G34
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bG+55638, b+16)
	a = m.M
	aa = aK
	ab = c
	ac = bF
	goto q
aI:
	bH = 107136
	goto aJ
aE:
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		cf = 1
		goto I
	}
	bQ = 0
	du = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dv = Fn8580(m, du, 2)
	a = m.M
	if !(bQ <= dv) {
		H = o
		I = bQ
		z = D
		J = 873
		K = d
		L = f
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		e = o
		g = D
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		e = o
		g = D
		goto g
	}
	bT = o
	bU = f
	bV = D
	goto F
ay:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto M
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bY, dz)
	a = m.M
	if dA != 0 {
		goto aK
	}
	ad = e
	ae = 874
	af = g
	goto p
M:
	bZ = Fn8582(m, aO)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto G
	}
	ad = e
	ae = 874
	af = g
	goto p
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G32
	if dB == dC {
		goto aL
	}
	G = h
	b5 = b + 116
	y = 0
	b6 = -2147483646
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aR = Fn8572(m, G, b5, b6)
	a = m.M
	if y == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto N
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if aR != 0 {
		goto aN
	}
	ad = e
	ae = 874
	af = g
	goto p
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b1 + 1
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2 + 1
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = aP
	b5 = b + 112
	y = aQ
	b6 = 3
	goto aM
aN:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		cd = 0
		aT = cd
		O = aR
		aU = g
		aV = e
		aW = 874
		aX = d
		aY = cd
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	cm = e
	cn = g
	co = Z
	goto ao
aB:
	cj = 107136
	goto aC
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, ct, b, cu, ai, aj, aF, cv, cw, q, P, cx, cy, cz, Q, aG int32
	var e, aH, aI, cA, ak, cB, z, aJ, R, cC, cD, cE, aK, aL, aM, cF int32
	var cG, cH, aN, h, cI, aO, cJ, aP, cK, cL, g, aQ, aR, aS, aT, cM int32
	var cN, c, aU, al, aV, aW, aX, aY, cO, cP, aZ, a0, S, a1, cQ, a2 int32
	var am, a3, a4, A, cR, cS, cT, cU, a5, a6, cV, cW, cX, T, a7, an int32
	var a8, a9, ao, ba, B, C, bb, bc, f, bd, be, cY, ap, o, D, bf int32
	var cZ, c0, bg, bh, bi, bj, bk, d, i, bl, bm, c1, c2, c3, bn, c4 int32
	var aq, c5, E, bo, bp, c6, c7, c8, bq, j, c9, br, da, bs, db, dc int32
	var k, bt, bu, dd, de, ar, as, bv, bw, bx, by, F, bz, x, bA, df int32
	var dg, U, bB, bC, bD, bE, bF, bG, dh, at, di, G, bH, bI, dj, dk int32
	var dl, bJ, l, dm, bK, dn, bL, do, dp, n, bM, bN, bO, dq, dr, au int32
	var av, bP, bQ, bR, bS, H, bT, y, bU, ds, dt, V, bV, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, aw, ax, b4, ay, W, az, aA, aB, aC, b5 int32
	var b6, X, Y, Z, aa, ab, b7, b8, b9, ca, cb, cc, cd, du, ce, cf int32
	var dv, dw, dx, s, t, u, v, ac, ad, ae, af, cg, ch, I, J, ag int32
	var ci, aD, K, L, N, cj, ck, cl, cm, cn, p, w, co, cp, ah, cq int32
	var cr, cs, O int32
	var dy int64
	_, _, _, _, _ = cz, cE, cU, cX, dx
	aE = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	cu = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	if l3 == aE {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 67717
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 107136
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, R+106516, b+48)
	a = m.M
a:
	cs = m.G1
	Fn9206(m, cs+67712, 261, cs+3054)
	a = m.M
	O = 0
e:
	m.G0 = b + 128
	return O
c:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		O = p
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		O = p
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		O = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = p
	goto e
v:
	p = 0
	w = e
	goto c
f:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cn = m.G1
	Fn9206(m, cn+67712, 266, cn+3054)
	a = m.M
	goto v
i:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		p = K
		w = L
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		p = K
		w = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = K
	w = L
	goto c
g:
	ci = m.G1
	Fn9206(m, ci+67712, ag, ci+3054)
	a = m.M
	aD = 0
	if J == aD {
		p = aD
		w = I
		goto c
	}
	K = aD
	L = I
	N = J
	goto i
x:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		I = ac
		J = ad
		ag = af
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		I = ac
		J = ad
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = ac
	J = ad
	ag = af
	goto g
b:
	if u == 0 {
		I = s
		J = t
		ag = v
		goto g
	}
	ac = s
	ad = t
	ae = u
	af = v
	goto x
y:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cc = 266
	cd = 0
	du = Fn9373(m)
	a = m.M
	if du != 0 {
		s = e
		t = cd
		u = o
		v = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ce = m.G1
	if o != 0 {
		goto V
	}
	cf = 29060
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ce+55638, b+32)
	a = m.M
	s = e
	t = cd
	u = o
	v = cc
	goto b
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	s = Y
	t = Z
	u = aa
	v = ab
	goto b
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	if ay == 0 {
		s = az
		t = aA
		u = aB
		v = aC
		goto b
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	goto A
j:
	b4 = m.G1
	Fn9206(m, b4+67712, aw, b4+3054)
	a = m.M
	K = 0
	L = ax
	N = i
	goto i
k:
	aw = 268
	ax = d
	goto j
l:
	aw = 270
	ax = d
	goto j
m:
	b3 = m.G1
	Fn9206(m, b3+67712, 266, b3+3054)
	a = m.M
	goto v
n:
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto X
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	g = cK
Y:
	if g != 0 {
		goto Z
	}
	aQ = 0
	X = h
	Y = e
	Z = aQ
	aa = aQ
	ab = 266
	goto A
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ab
	}
	cF = m.G20
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aM, cG)
	a = m.M
	if cH == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aN = Fn9213(m, ak)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto n
ac:
	if q == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ad:
	aI = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[93])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if z == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
	goto n
s:
	if l2 != 1 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto o
t:
	cv = m.G1
	cw = Fn9357(m, l3, l1+l2<<2, b+112, b+108, l2, ai, cv+67717)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw < 0 {
		goto ac
	}
	if l2 != 0 {
		e = q
		goto o
	}
	if q != 0 {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 67717
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 107136
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, P+106516, b+80)
	a = m.M
	goto a
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto t
X:
	cL = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	g = cL
	goto Y
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cN, b+112, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto p
	}
	al = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		aW = al
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV
ah:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G13
	if aY == cO {
		goto ai
	}
	cP = m.G11
	if aY != cP {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		A = aZ
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		a2 = a0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a1 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cQ
ak:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		a9 = a3
		ao = am
		ba = S
		goto F
	}
	B = am
	C = S
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		d = B
		i = C
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bi = B
		bj = c
		bk = C
		goto H
	}
	d = B
	i = C
h:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92])))
	if c2&8 == 0 {
		goto al
	}
	c4 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[96])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bn, aq, c5)
	a = m.M
	if E == 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		j = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bo + 1
	j = E
J:
	c9 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[97])))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bs == 0 {
		goto an
	}
	db = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	k = db
ao:
	if k != 0 {
		goto ap
	}
	ac = d
	ad = i
	ae = j
	af = 268
	goto x
H:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	i = bk
	goto h
aj:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	o = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aq
	}
	b9 = 0
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	B = ao
	C = ba
	goto G
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
as:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= a8 {
		B = an
		C = T
		goto G
	}
	a9 = a8
	ao = an
	ba = T
	goto F
E:
	if A < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cR = m.G1
	cS = m.G34
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+106600, b)
	a = m.M
	goto f
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ar
	}
	A = a4
	goto E
at:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a5 = m.G1
	if A == 1 {
		goto au
	}
	a6 = 29060
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a5+55638, b+16)
	a = m.M
	goto f
au:
	a6 = 107136
	goto av
aq:
	D = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		b9 = 1
		goto y
	}
	bf = 0
	cZ = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c0 = Fn9370(m, cZ, 2)
	a = m.M
	if !(bf <= c0) {
		ay = f
		W = D
		az = e
		aA = bf
		aB = o
		aC = 266
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(bg <= 1073741823) {
		d = D
		i = o
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = D
		i = o
		goto h
	}
	bi = D
	bj = f
	bk = o
	goto H
d:
	b2 = Fn9403(m, i, r, 0)
	a = m.M
	if b2 != 0 {
		K = b2
		L = r
		N = i
		goto i
	}
	aw = 271
	ax = r
	goto j
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = b1
	goto d
al:
	dh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[98])))
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bn, at, di)
	a = m.M
	if G == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
	l = G
M:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[97])))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto ax
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	n = do
ay:
	if n != 0 {
		goto az
	}
	bM = 0
	ay = bM
	W = l
	az = d
	aA = i
	aB = bM
	aC = 270
	goto B
am:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	c6 = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn9213(m, aq)
	a = m.M
	if bq == 0 {
		goto k
	}
	j = bq
	goto J
an:
	dc = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	k = dc
	goto ao
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G32
	if dd == de {
		goto aB
	}
	F = k
	bz = b + 116
	x = 0
	bA = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	U = Fn9199(m, F, bz, bA)
	a = m.M
	if x == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if U == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		r = U
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		b1 = U
		goto L
	}
	r = U
	goto d
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	F = ar
	bz = b + 112
	x = as
	bA = 3
	goto aC
aw:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aF
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bI, dk)
	a = m.M
	if dl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bJ = Fn9213(m, at)
	a = m.M
	if bJ == 0 {
		goto l
	}
	l = bJ
	goto M
ax:
	dp = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	n = dp
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = m.G32
	if dq == dr {
		goto aG
	}
	H = n
	bT = b + 116
	y = 0
	bU = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	V = Fn9199(m, H, bT, bU)
	a = m.M
	if y == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		r = V
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		r = V
		goto d
	}
	b1 = V
	goto L
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	H = au
	bT = b + 112
	y = av
	bU = 3
	goto aH
V:
	cf = 107136
	goto W
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bZ, b, ao, F, ap, S, aq, T, ar, U, as, b0, b1, V, at int32
	var W, au, X, av, G, b2, b3, b4, b5, b6, aw, ax, Y, Z, b7, aa int32
	var ab, p, q, b8, b9, ca, cb, ay, az, H, f, ac, ad, aA, cc, aB int32
	var aC, r, cd, ce, aD, aE, aF, aG, aH, c, aI, aJ, cf, cg, ch, ae int32
	var aK, aL, aM, aN, ci, af, cj, w, aO, aP, ck, cl, cm, aQ, i, cn int32
	var aR, co, aS, cp, cq, g, aT, aU, x, cr, cs, ag, ah, aV, aW, aX int32
	var aY, y, aZ, s, a0, t, a1, a2, a3, a4, a5, a6, a7, a8, ct, cu int32
	var cv, a9, ai, cw, ba, cx, cy, j, cz, cA, bb, cB, bc, cC, cD, cE int32
	var cF, k, bd, u, be, bf, bg, bh, cG, bi, bj, bk, aj, bl, bm, bn int32
	var bo, bp, bq, br, cH, bs, ak, cI, bt, cJ, cK, n, cL, bu, bv, bw int32
	var al, bx, by, v, bz, cM, cN, bA, bB, bC, z, cO, cP, cQ, cR, h int32
	var cS, am, bD, A, B, C, bE, bF, I, J, bG, bH, d, e, bI, l int32
	var o, bJ, bK, K, bL, bM, L, bN, bO, N, bP, bQ, D, O, cT, cU int32
	var cV, P, bR, bS, Q, bT, bU, R, bV, bW, bX, E int32
	var cW, cX, bY int64
	_, _, _ = b4, cd, cV
	an = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto q
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 37546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29060
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+106516, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bX = m.G1
	Fn9206(m, bX+37528, 414, bX+3054)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 37546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+106516, b+32)
	a = m.M
	goto c
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
T:
	D = l2 + Z
	goto b
f:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	if aA < 1 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cc != 20 {
		goto t
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104]))) = aC
	r = *(*int32)(unsafe.Add(a, uint32(aB+987284+aC<<2)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(r))) = bY
	cd = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
W:
	cf = m.G5
	cg = m.G14
	ch = m.G26
	ae = base.B2i32(f == ch)
	aK = ae | (base.B2i32(f == cg) | base.B2i32(f == cf))
k:
	if aK != 0 {
		aM = ae
		goto u
	}
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto u
	}
	d = 421
	e = c
a:
	bI = m.G1
	Fn9206(m, bI+37528, d, bI+3054)
	a = m.M
	l = 0
	o = e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		E = l
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		E = l
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		E = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto e
w:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ab = l2
		goto X
	}
	Y = b + 80 + l2<<2
	Z = 0
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 == 0 {
		goto T
	}
	aa = Z + 1
	if ax^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Y
	}
	ab = l2 + aa
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 80 + ab<<2
	q = ab
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		D = q
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto aa
	}
	D = q + 1
	goto b
O:
	b5 = m.G1
	b6 = Fn9357(m, l3, ap, b+64, b+80, l2, F, b5+37546)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	b0 = m.G1
	b1 = Fn9357(m, l3, ap, b+64, b+80, l2, F, b0+37546)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto S
	}
	ay = q + 4
	if ay != 3 {
		p = p + 16
		q = ay
		goto Z
	}
	goto f
t:
	ce = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aD = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aD != 0 {
		c = aD
		goto U
	}
	aE = 414
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aE
		e = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aE
	e = aH
	goto a
x:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		d = I
		e = c
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		d = I
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = c
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		d = C
		e = c
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		d = C
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	e = c
	goto a
o:
	if aK != 0 {
		br = ae
		goto y
	}
	bq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bq {
		br = bq
		goto y
	}
	d = 423
	e = c
	goto a
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bp = 422
	if k == 0 {
		d = bp
		e = c
		goto a
	}
	B = k
	C = bp
	goto n
u:
	if aM == 0 {
		goto o
	}
	aN = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[92])))
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[98])))
	cj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ci, af, cj)
	a = m.M
	if w == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		i = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	i = w
A:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aS == 0 {
		goto aj
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	g = cp
ak:
	if g != 0 {
		goto al
	}
	I = 421
	J = i
	goto x
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aP, cl)
	a = m.M
	if cm != 0 {
		goto am
	}
	d = 421
	e = c
	goto a
B:
	aQ = Fn9213(m, af)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto A
	}
	d = 421
	e = c
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cq = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	g = cq
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	x = Fn9397(m, f, -1, 1)
	a = m.M
	if x == 0 {
		B = g
		C = 421
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G32
	if cr == cs {
		goto an
	}
	y = g
	aZ = -2147483647
	s = 0
	a0 = b + 68
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = Fn9199(m, y, a0, aZ)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if t != 0 {
		goto ap
	}
	d = 421
	e = c
	goto a
an:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ag
	aZ = 2
	s = ah
	a0 = b + 64
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ct = m.G5
	if t != ct {
		goto o
	}
as:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto at
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ai, a9)
	a = m.M
	j = cx
au:
	if j != 0 {
		goto av
	}
	d = 422
	e = c
	goto a
G:
	cu = m.G5
	if t != cu {
		goto o
	}
	goto as
at:
	cy = m.Env.PyObject_GetAttr(m, ai, a9)
	a = m.M
	j = cy
	goto au
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G11
	if cz != cA {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bb <= cB>>1 {
		goto ax
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+bc<<2)))
	k = cD
H:
	if k == 0 {
		goto I
	}
	bd = 0
	u = Fn9403(m, j, k, bd)
	a = m.M
	if u == bd {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = Fn9403(m, cG, u, 1)
	a = m.M
	if bi != 0 {
		goto ay
	}
	I = 422
	J = u
	goto x
aw:
	cF = Fn9419(m, f)
	a = m.M
	k = cF
	goto H
ax:
	cE = Fn9418(m, f)
	a = m.M
	k = cE
	goto H
I:
	goto ah
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
y:
	if br == 0 {
		goto h
	}
	cH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[106])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bt == 0 {
		goto az
	}
	cJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ak, bs)
	a = m.M
	n = cJ
aA:
	if n != 0 {
		goto aB
	}
	d = 424
	e = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bA = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if bA != 0 {
		goto aD
	}
	d = 426
	e = c
	goto a
az:
	cK = m.Env.PyObject_GetAttr(m, ak, bs)
	a = m.M
	n = cK
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = Fn9403(m, cL, n, 1)
	a = m.M
	if bu == 0 {
		B = n
		C = 424
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	h = Fn9197(m, z+860012, 0, cO, c, cP, cQ, cR)
	a = m.M
	if h == 0 {
		d = 428
		e = c
		goto a
	}
	cS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = am
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aE:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= A {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	if A == 1073741823 {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		l = h
		o = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	o = c
	goto g
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b5, b, h, an, b6, ab, ac, ao, b7, b8, ap, b9, aq, ca, ar int32
	var ad, cb, O, cc, cd, ce, P, as, at, ae, au, cf, av, cg, aw, w int32
	var ax, Q, x, ay, ch, az, aA, A, ci, R, cj, ck, cl, cm, aB, aC int32
	var aD, aE, aF, c, aG, cn, y, co, cp, cq, cr, aH, aI, cs, af, ct int32
	var cu, S, cv, cw, B, ag, aJ, aK, C, cx, cy, cz, cA, aL, aM, ah int32
	var aN, cB, aO, cC, ai, cD, D, aP, aQ, cE, cF, cG, aR, j, cH, aS int32
	var cI, aT, cJ, cK, g, aU, aV, i, cL, aW, cM, aX, aj, ak, cN, cO int32
	var aY, cP, cQ, cR, cS, aZ, k, a0, a1, a2, a3, E, z, al, a4, a5 int32
	var a6, cT, am, cU, F, a7, a8, cV, cW, cX, a9, l, cY, ba, cZ, bb int32
	var c0, c1, f, bc, bd, be, bf, bg, c2, c3, n, bh, bi, bj, T, bk int32
	var c4, bl, bm, q, c5, c6, bn, bo, bp, bq, o, br, bs, c7, G, c8 int32
	var c9, da, db, dc, H, bt, bu, bv, bw, dd, de, bx, by, bz, bA, bB int32
	var bC, bD, I, bE, bF, bG, bH, bI, bJ, bK, r, p, s, t, bL, bM int32
	var J, K, L, bN, bO, u, v, bP, bQ, d, e, bR, U, V, bS, bT int32
	var W, bU, bV, X, bW, bX, bY, bZ, Y, b0, b1, b2, b3, b4, N int32
	var df, Z int64
	_, _, _, _ = ce, ci, cl, c5
	aa = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == aa {
		N = aa
		goto d
	}
	an = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	df = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	if l3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107136
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+106516, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = m.G1
	Fn10742(m, b4+40395, 469, b4+3421)
	a = m.M
	N = aa
d:
	m.G0 = b + 80
	return N
p:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bY {
		N = V
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		N = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	N = V
	goto d
a:
	bR = m.G1
	Fn10742(m, bR+40395, e, bR+3421)
	a = m.M
	U = d
	V = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		y = w
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = cn
S:
	co = m.G26
	if y == co {
		goto s
	}
	cp = m.G14
	if y == cp {
		goto s
	}
	cq = m.G5
	if y != cq {
		goto T
	}
s:
	cr = m.G26
	aI = base.B2i32(y == cr)
U:
	if aI == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cs == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	S = 483
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = Fn10734(m, cw, b+60, -2147483647, af)
	a = m.M
	if B == af {
		d = c
		e = S
		goto a
	}
	ag = 0
	Fn10776(m, B, ag, ag, ag)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		d = c
		e = S
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		d = c
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = c
	e = S
	goto a
u:
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+152))
	aB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, Q, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto r
	}
	aC = 469
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		d = aD
		e = aC
		goto a
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	d = aF
	e = aC
	goto a
j:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[114])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[115])))
	if ay < 1 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ch != 12 {
		goto u
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115]))) = aA
	A = *(*int32)(unsafe.Add(a, uint32(az+1017588+aA<<2)+3724))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	ci = m.Env.PyObject_Init(m, A, Q)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
	goto r
m:
	if l2 != 1 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	cf = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < av {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = av + 1
W:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	w = aw
	goto j
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
n:
	b7 = m.G1
	b8 = Fn10931(m, l3, l1+l2<<2, b+56, h, b+72, l2, ab, b7+40427, 1)
	a = m.M
	if b8 < 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ad = ap
		goto X
	}
	b9 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aq {
		goto Y
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ad = ar
X:
	if l2 != 0 {
		w = ad
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cb != 0 {
		w = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 40427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 107136
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+106516, b+32)
	a = m.M
	goto f
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto n
T:
	aH = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto U
	}
	d = c
	e = 482
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = m.G26
	if C == cx {
		goto v
	}
	cy = m.G14
	if C == cy {
		goto v
	}
	cz = m.G5
	if C != cz {
		goto aa
	}
v:
	cA = m.G26
	aM = base.B2i32(C == cA)
ab:
	if aM == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		z = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cB
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[116])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[120])))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cT, am, cU)
	a = m.M
	if F == 0 {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		l = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	l = F
x:
	cY = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[121])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bb == 0 {
		goto ae
	}
	c0 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	f = c0
af:
	if f != 0 {
		goto ag
	}
	bI = l
	bJ = 485
ah:
	bK = 0
	r = bK
	p = bI
	s = bJ
	t = bK
c:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if r == 0 {
		u = s
		v = t
		goto k
	}
	J = r
	K = s
	L = t
z:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		u = K
		v = L
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		u = K
		v = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = K
	v = L
k:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		d = c
		e = u
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		d = c
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = u
	goto a
aa:
	aL = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto ab
	}
	d = c
	e = 484
	goto a
ac:
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[116])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ai, cD)
	a = m.M
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		j = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aP + 1
	j = D
A:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[118])))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aT == 0 {
		goto aj
	}
	cJ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	g = cJ
ak:
	if g != 0 {
		goto al
	}
	bI = j
	bJ = 484
	goto ah
ai:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aQ, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	d = c
	e = 484
	goto a
B:
	aR = Fn10749(m, ai)
	a = m.M
	if aR != 0 {
		j = aR
		goto A
	}
	d = c
	e = 484
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cK = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	g = cK
	goto ak
al:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	i = m.Env.PyDict_Copy(m, h)
	a = m.M
	if i == 0 {
		J = g
		K = 484
		L = 0
		goto z
	}
	cL = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[119])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aX == 0 {
		goto an
	}
	aj = 484
	ak = 0
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aY != 0 {
		k = aY
		goto D
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53068)
	a = m.M
	r = g
	p = i
	s = aj
	t = ak
	goto c
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	if E == 1073741823 {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		z = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = k
	goto b
an:
	aZ = m.Env.PyObject_Call(m, g, aW, i)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto D
	}
	r = g
	p = i
	s = 484
	t = 0
	goto c
ad:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a8, cW)
	a = m.M
	if cX != 0 {
		goto ao
	}
	d = c
	e = 485
	goto a
G:
	a9 = Fn10749(m, am)
	a = m.M
	if a9 != 0 {
		l = a9
		goto x
	}
	d = c
	e = 485
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ae:
	c1 = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	f = c1
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aq:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	n = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if n == 0 {
		J = f
		K = 486
		L = f
		goto z
	}
	bj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[123])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[124])))
	if bk < 1 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c4 != 32 {
		goto J
	}
	bl = m.G1
	bm = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[124]))) = bm
	q = *(*int32)(unsafe.Add(a, uint32(bl+1017588+bm<<2)+3760))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(q))) = Z
	c5 = m.Env.PyObject_Init(m, q, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	o = q
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
at:
	c7 = m.G2
	G = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	H = Fn10942(m, c8, c7+6099, c9, o, da, db, dc)
	a = m.M
	if H == 0 {
		I = o
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bx = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if bx != 0 {
		U = c
		V = bx
		goto p
	}
	d = c
	e = 485
	goto a
l:
	bE = 486
	bF = m.G1
	Fn10742(m, bF+35199, bE, bF+3421)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	r = f
	p = n
	s = bE
	t = f
	goto c
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+152))
	bn = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if bn != 0 {
		o = bn
		goto ar
	}
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		I = bo
		goto l
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	I = bq
	goto l
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aw, S, cw, cx, cy, q, ad, cz, cA, cB, cC, ae, r, af int32
	var ag, ax, cD, cE, cF, ay, az, aA, aB, aC, B, aD, cG, ah, cH, F int32
	var aE, aF, cI, cJ, cK, aG, j, cL, aH, cM, aI, cN, cO, c, aJ, aK int32
	var aL, aM, cP, ai, cQ, G, aN, aO, cR, cS, cT, aP, d, aQ, cU, aj int32
	var cV, H, aR, aS, cW, cX, cY, aT, k, cZ, c0, ak, al, aU, aV, aW int32
	var aX, aY, I, C, aZ, am, J, a0, a1, a2, a3, c1, c2, an, ao, a4 int32
	var a5, a6, a7, a8, D, K, a9, ba, f, bb, bc, bd, be, bf, bg, T int32
	var bh, U, bi, c3, bj, bk, s, c4, c5, bl, bm, bn, bo, t, bp, c6 int32
	var L, c7, c8, c9, da, db, N, bq, br, bs, bt, dc, dd, g, bu, bv int32
	var bw, bx, by, bz, bA, O, bB, bC, bD, bE, de, ap, df, P, bF, bG int32
	var dg, dh, di, bH, l, dj, dk, aq, ar, bI, bJ, bK, bL, bM, bN, E int32
	var Q, bO, p, bP, bQ, bR, bS, dl, bT, dm, bU, dn, do, e, bV, bW int32
	var h, dp, bX, dq, bY, dr, ds, bZ, dt, du, dv, dw, b0, V, b1, b2 int32
	var b3, b4, b5, u, b6, b7, b8, b9, n, o, ca, cb, cc, W, as, at int32
	var cd, ce, X, Y, cf, cg, ch, ci, cj, ck, cl, v, w, x, Z, aa int32
	var ab, cm, cn, R, ac, co, au, y, z, cp, cq, A, cr, cs, ct, cu int32
	var i int32
	var av int64
	_, _ = cy, c4
	cv = m.G0
	b = cv - 32
	m.G0 = b
	if l2 < 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 16298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 29060
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, S+106516, b)
	a = m.M
	i = aw
a:
	m.G0 = b + 32
	return i
R:
	if l3 == 0 {
		goto o
	}
	q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < q {
		i = q
		goto a
	}
	if ad == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+87)))
	if cA&4 != 0 {
		ae = ad
		goto S
	}
	cB = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if cB == 0 {
		i = q
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = cC
S:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = q
		goto a
	}
	if ae < 1 {
		B = r
		goto g
	}
	af = l1 + l2<<2
	ag = l3 + 16
	ax = ae
T:
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	cF = m.Env.PyDict_SetItem(m, r, cD, cE)
	a = m.M
	if cF <= -1 {
		goto U
	}
	ay = 4
	az = ax + -1
	if az == 0 {
		B = r
		goto g
	}
	af = af + ay
	ag = ag + ay
	ax = az
	goto T
p:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	i = ct
	goto a
g:
	aD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[116])))
	ah = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[120])))
	cH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ah, cH)
	a = m.M
	if F == 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		j = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
	j = F
q:
	cL = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[121])))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aI == 0 {
		goto W
	}
	cN = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	c = cN
X:
	if c != 0 {
		goto Y
	}
	W = j
	as = 1122
	at = 0
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if c != 0 {
		X = as
		Y = at
		goto s
	}
	v = 0
	w = as
	x = at
c:
	if x == 0 {
		R = v
		ac = w
		goto h
	}
	Z = v
	aa = w
	ab = x
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		R = Z
		ac = aa
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		R = Z
		ac = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = Z
	ac = aa
h:
	co = m.G1
	Fn10742(m, co+16279, ac, co+3421)
	a = m.M
	au = 0
	if R == au {
		A = au
		goto e
	}
	y = R
	z = au
f:
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		A = z
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		A = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = z
e:
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		i = A
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		i = A
		goto a
	}
	ct = A
	cu = B
	goto p
o:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		B = aC
		goto g
	}
	i = 0
	goto a
U:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		i = q
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB == 0 {
		ct = q
		cu = r
		goto p
	}
	i = q
	goto a
t:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	v = ci
	w = ck
	x = cl
	goto c
s:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf <= 1073741823 {
		goto ab
	}
	v = 0
	w = X
	x = Y
	goto c
b:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	cc = 1123
	if n == 0 {
		X = cc
		Y = o
		goto s
	}
	W = n
	as = cc
	at = o
	goto Z
v:
	b9 = 0
	n = b9
	o = b9
	goto b
ac:
	bE = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[116])))
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132])))
	df = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, de, ap, df)
	a = m.M
	if P == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		l = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bF + 1
	l = P
w:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dk = m.G32
	if dj == dk {
		goto ae
	}
	bM = -2147483647
	bN = b + 28
	E = 0
	Q = l
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	bO = 0
	p = Fn10734(m, Q, bN, bM, bO)
	a = m.M
	if E == bO {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if p == 0 {
		goto j
	}
	dl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[133])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bU == 0 {
		goto ag
	}
	dn = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, p, bT)
	a = m.M
	e = dn
ah:
	if e == 0 {
		u = p
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	h = m.Env.PyDict_Copy(m, B)
	a = m.M
	if h != 0 {
		goto ai
	}
	Z = g
	aa = 1125
	ab = e
	goto aa
k:
	bB = m.G1
	Fn10742(m, bB+34030, 1123, bB+3421)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		n = f
		o = T
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		n = f
		o = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = f
	o = T
	goto b
l:
	bA = m.G1
	Fn10742(m, bA+16279, 1122, bA+3421)
	a = m.M
	A = 0
	goto e
V:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aF, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn10749(m, ah)
	a = m.M
	if aG == 0 {
		goto l
	}
	j = aG
	goto q
W:
	cO = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	c = cO
	goto X
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ak:
	aM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[116])))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ai, cQ)
	a = m.M
	if G == 0 {
		goto al
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		d = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
	d = G
A:
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[116])))
	aj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aj, cV)
	a = m.M
	if H == 0 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		k = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	k = H
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c0 = m.G32
	if cZ == c0 {
		goto an
	}
	aY = b + 28
	I = k
	C = 0
	aZ = -2147483648
ao:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	J = Fn10734(m, I, aY, aZ, am)
	a = m.M
	if C == am {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if J != 0 {
		goto ap
	}
	n = 0
	o = d
	goto b
al:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aq
	}
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aO, cS)
	a = m.M
	if cT == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aP = Fn10749(m, ai)
	a = m.M
	if aP == 0 {
		goto v
	}
	d = aP
	goto A
am:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto D
	}
	cW = m.G20
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aS, cX)
	a = m.M
	if cY != 0 {
		goto ar
	}
	n = 0
	o = d
	goto b
D:
	aT = Fn10749(m, aj)
	a = m.M
	if aT != 0 {
		k = aT
		goto B
	}
	n = 0
	o = d
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
an:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
as:
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
at:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aY = b + 24
	I = ak
	C = al
	aZ = 1
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G32
	if c1 == c2 {
		goto au
	}
	a8 = b + 28
	D = 0
	K = d
	a9 = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ba = 0
	f = Fn10734(m, K, a8, a9, ba)
	a = m.M
	if D == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	T = 0
	if f != 0 {
		goto aw
	}
	n = 0
	o = T
	goto b
au:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a8 = b + 24
	D = ao
	K = an
	a9 = 2
	goto av
aw:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[137])))
	if bi < 1 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c3 != 28 {
		goto I
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137]))) = bk
	s = *(*int32)(unsafe.Add(a, uint32(bj+1017588+bk<<2)+4084))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(s))) = av
	c4 = m.Env.PyObject_Init(m, s, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	t = s
az:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
aA:
	c6 = m.G2
	L = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	db = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	N = Fn10942(m, c7, c6+6105, c8, t, c9, da, db)
	a = m.M
	if N == 0 {
		O = t
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = m.Env.PyObject_VectorcallMethod(m, dd, b+24, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if g != 0 {
		goto ac
	}
	goto l
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		t = bl
		goto az
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		O = bm
		goto k
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	O = bo
	goto k
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 <= 1073741823 {
		goto aB
	}
	v = g
	w = 1125
	x = e
	goto c
j:
	b5 = m.G1
	Fn10742(m, b5+16279, 1125, b5+3421)
	a = m.M
	y = g
	z = 0
	goto f
ad:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aC
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bG, dh)
	a = m.M
	if di == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bH = Fn10749(m, ap)
	a = m.M
	if bH == 0 {
		goto j
	}
	l = bH
	goto w
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bM = 2
	bN = b + 24
	E = ar
	Q = aq
	goto af
ag:
	do = m.Env.PyObject_GetAttr(m, p, bT)
	a = m.M
	e = do
	goto ah
ai:
	dp = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[119])))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if bY == 0 {
		goto aF
	}
	dr = m.G1
	ds = m.Env.Py_EnterRecursiveCall(m, dr+14034)
	a = m.M
	if ds != 0 {
		u = h
		goto d
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, e, bX, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		V = bZ
		goto P
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt != 0 {
		u = h
		goto d
	}
	du = m.G1
	dv = m.G24
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+53068)
	a = m.M
	u = h
	goto d
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		y = g
		z = V
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		y = g
		z = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = g
	z = V
	goto f
aF:
	b0 = m.Env.PyObject_Call(m, e, bX, h)
	a = m.M
	if b0 == 0 {
		u = h
		goto d
	}
	V = b0
	goto P
aB:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	b8 = 1125
	if b7 == 0 {
		ci = g
		cj = u
		ck = b8
		cl = e
		goto t
	}
	v = g
	w = b8
	x = e
	goto c
ab:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = 0
	if cg != 0 {
		v = ch
		w = X
		x = Y
		goto c
	}
	ci = ch
	cj = c
	ck = X
	cl = Y
	goto t
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aC, cl, S, aD, ad, aE, ae, aF, cm, cn, af, aG, ag, aH int32
	var T, co, cp, cq, cr, cs, aI, ah, ai, aJ, ct, aK, aL, aj, o, p int32
	var cu, cv, cw, cx, aM, aN, j, h, cy, ak, cz, C, aO, aP, cA, cB int32
	var cC, aQ, g, cD, aR, cE, aS, cF, cG, q, al, cH, cI, am, an, aT int32
	var aU, aV, aW, D, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, cJ, a5 int32
	var cK, a6, cL, cM, l, t, d, a7, a8, a9, ba, i, U, cN, cO, c int32
	var ao, bb, cP, cQ, bc, ap, cR, bd, be, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bf, bg, bh, c0, e, bi, bj, bk, bl, c1, bm, c2, bn, c3, c4 int32
	var n, c5, c6, V, bo, bp, bq, br, c7, c8, bs, E, bt, bu, c9, aq int32
	var bv, da, db, F, dc, bw, dd, de, df, dg, u, dh, di, G, bx, by int32
	var ar, bz, bA, bB, bC, bD, bE, W, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, v, w, x, y, z, A, B, bQ, as, bR, X, at, au int32
	var bS, bT, bU, f, av, H, aw, ax, ay, az, aA, aB, bV, bW, I, J int32
	var K, L, N, O, P, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, k, Y, b9, ca, Z, cb, cc, Q, aa, dj, dk, dl, ab, cd, ce int32
	var ac, cf, cg, ch, R int32
	var dm, dn, do, ci, cj int64
	var dp float64
	_, _ = cq, dl
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto s
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 9345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29060
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, T+106516, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ch = m.G1
	Fn11799(m, ch+9320, 436, ch+1278)
	a = m.M
	R = 0
f:
	m.G0 = b + 80
	return R
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 9345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 29060
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+106516, b+32)
	a = m.M
	goto d
O:
	Q = o + 2
	goto c
P:
	Q = o + 3
	goto c
g:
	aN = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[143])))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ak, cz)
	a = m.M
	if C == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		g = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	g = C
u:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[144])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto R
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	q = cF
S:
	if q != 0 {
		goto T
	}
	al = 0
	as = al
	bR = 450
	X = g
	at = al
	au = al
U:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	bU = m.G1
	Fn11799(m, bU+9320, bR, bU+1278)
	a = m.M
	f = 0
	if at == f {
		I = as
		J = f
		K = f
		L = f
		N = f
		O = au
		P = f
		goto V
	}
	av = as
	H = at
	aw = f
	ax = au
	ay = f
	az = f
	aA = f
	aB = f
w:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = av
	J = aB
	K = az
	L = aw
	N = aA
	O = ax
	P = ay
V:
	if I == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if J == 0 {
		k = K
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		k = K
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		k = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = K
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		R = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		R = k
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		R = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	R = k
	goto f
y:
	aI = (2 - l2) & 3
	if aI == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 56 + l2<<2
	aJ = aI
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		Q = ah
		goto c
	}
	aK = ah + 1
	aL = aJ + -1
	if aL != 0 {
		ah = aK
		ai = ai + 4
		aJ = aL
		goto X
	}
	aj = aK
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = aj
	p = b + 56 + aj<<2
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		Q = o
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	Q = o + 1
	goto c
L:
	cr = m.G1
	cs = Fn11985(m, l3, aD, b+64, b+56, l2, S, cr+9345)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cm = m.G1
	cn = Fn11985(m, l3, aD, b+64, b+56, l2, S, cm+9345)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto P
	}
	aM = o + 4
	if aM != 2 {
		o = aM
		p = p + 16
		goto Y
	}
	goto g
a:
	bQ = m.G1
	Fn11799(m, bQ+9320, w, bQ+1278)
	a = m.M
	av = v
	H = s
	aw = x
	ax = y
	ay = z
	az = 0
	aA = A
	aB = B
	goto w
z:
	bP = 0
	av = d
	H = s
	aw = bL
	ax = bM
	ay = bP
	az = bN
	aA = bP
	aB = bO
	goto w
A:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	bJ = m.G1
	Fn11799(m, bJ+9320, bE, bJ+1278)
	a = m.M
	bK = 0
	bL = bF
	bM = bG
	bN = bK
	bO = bK
	goto z
b:
	if e != 0 {
		goto ae
	}
	as = d
	bR = 453
	X = c
	at = s
	au = i
	goto U
af:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto ag
	}
	bh = bg
ah:
	c0 = m.Env.PyLong_FromLong(m, bh+-1)
	a = m.M
	e = c0
	goto b
q:
	bf = m.G1
	Fn11799(m, bf+9320, 449, bf+1278)
	a = m.M
	k = 0
	goto h
Q:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn11806(m, ak)
	a = m.M
	if aQ == 0 {
		goto q
	}
	g = aQ
	goto u
R:
	cG = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	q = cG
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G32
	if cH == cI {
		goto aj
	}
	D = g
	aX = b + 68
	r = 0
	aY = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn11792(m, D, aX, aY)
	a = m.M
	if r == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if s == 0 {
		goto q
	}
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[144])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto al
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	l = cL
am:
	if l != 0 {
		goto an
	}
	t = 0
	v = t
	w = 451
	x = t
	y = t
	z = t
	A = t
	B = t
	goto a
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	D = am
	aX = b + 64
	r = an
	aY = 3
	goto ak
al:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	l = cM
	goto am
an:
	d = Fn12032(m, l, s)
	a = m.M
	if d == 0 {
		a7 = 0
		bE = 451
		W = l
		bF = a7
		bG = a7
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = 0
	i = m.Env.PyNumber_Rshift(m, j, s)
	a = m.M
	if i == 0 {
		U = 0
		v = d
		w = 452
		x = U
		y = U
		z = ba
		A = U
		B = U
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[145])))
	c = m.Env.PyNumber_Lshift(m, cO, d)
	a = m.M
	if c == 0 {
		ao = 0
		v = d
		w = 453
		x = ao
		y = i
		z = ba
		A = ao
		B = ao
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G27
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[145])))
	if bb != cP {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&1 == 0 {
		goto ar
	}
	cR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = cR
	goto b
aq:
	cX = m.G25
	if bb != cX {
		goto as
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(dp, float64(-1)))
	a = m.M
	e = cY
	goto b
ar:
	bd = ap & 2
	be = int32(uint32(ap) >> 3)
	if be == 1 {
		goto af
	}
	if be != 2 {
		goto at
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ci = dn<<30 | do
	if bd != 0 {
		goto au
	}
	cj = ci
av:
	cS = m.Env.PyLong_FromLongLong(m, cj+-1)
	a = m.M
	e = cS
	goto b
at:
	cT = m.G27
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	e = cW
	goto b
au:
	cj = 0 - ci
	goto av
as:
	cZ = m.Env.PyNumber_Subtract(m, c, bc)
	a = m.M
	e = cZ
	goto b
ag:
	bh = 0 - bg
	goto ah
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = 0
	bl = Fn12006(m, i, e)
	a = m.M
	if bk <= bl {
		goto aw
	}
	bC = 454
ax:
	bD = 0
	v = d
	w = bC
	x = e
	y = i
	z = bk
	A = bD
	B = bD
	goto a
aw:
	if bl == 0 {
		goto ay
	}
	c1 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[144])))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn == 0 {
		goto az
	}
	c3 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = c3
aA:
	if n != 0 {
		goto aB
	}
	bC = 455
	goto ax
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aC:
	bL = e
	bM = i
	bN = d
	bO = 0
	goto z
az:
	c4 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = c4
	goto aA
aB:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[146])))
	V = Fn12075(m, n, c6, 8)
	a = m.M
	if V == 0 {
		bE = 455
		W = n
		bF = e
		bG = i
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	br = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	E = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if E == 0 {
		v = d
		w = 456
		x = e
		y = i
		z = V
		A = bs
		B = 0
		goto a
	}
	c9 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[149])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		F = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[149])))
	F = db
aE:
	dc = m.G5
	if F == dc {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	de = m.G33
	if bw == de {
		goto J
	}
	if dd&268435456 == 0 {
		goto J
	}
aF:
	df = m.Env.PyNumber_Remainder(m, F, E)
	a = m.M
	u = df
aG:
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	G = Fn11792(m, di, b+68, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if G == 0 {
		goto i
	}
	ar = 0
	Fn11833(m, G, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	v = d
	w = 458
	x = e
	y = i
	z = V
	A = E
	B = F
	goto a
J:
	dg = m.Env.PyUnicode_Format(m, F, E)
	a = m.M
	u = dg
	goto aG
}
func Fn12120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aF, b8, O, aG, ae, aH, af, aI, b9, ca, ag, aJ, ah, aK int32
	var P, cb, cc, cd, ce, cf, aL, ai, aj, aM, cg, aN, aO, ak, A, B int32
	var ch, ci, cj, ck, aP, j, k, al, C, cl, am, p, cm, aQ, an, aR int32
	var ao, aS, cn, Q, q, r, co, aT, cp, aU, cq, cr, n, R, S, cs int32
	var aV, ct, aW, cu, cv, s, c, aX, aY, aZ, a0, cw, cx, cy, cz, a1 int32
	var a2, a3, t, a4, a5, cA, a6, cB, a7, cC, cD, o, T, ap, cE, a8 int32
	var cF, a9, cG, cH, u, d, ba, bb, bc, bd, cI, cJ, cK, cL, be, bf int32
	var bg, v, bh, cM, bi, cN, bj, cO, cP, e, U, F, cQ, cR, bk, bl int32
	var bm, cS, V, aq, bn, f, cT, bo, cU, bp, cV, cW, g, cX, cY, ar int32
	var bq, br, as, cZ, at, i, bs, c0, c1, c2, c3, c4, W, au, bt, bu int32
	var bv, bw, G, c5, bx, av, aw, ax, c6, c7, ay, by, c8, c9, az, da int32
	var db, D, bz, dc, w, bA, bB, bC, bD, bE, H, bF, bG, X, h, bH int32
	var Y, bI, bJ, bK, bL, bM, bN, bO, bP, x, y, z, I, J, K, E int32
	var dd, de, df, aA, aB, bQ, aC, bR, bS, aD, bT, bU, aE, bV, bW, bX int32
	var l, Z, bY, bZ, aa, b0, b1, L, ab, dg, dh, di, ac, b2, b3, ad int32
	var b4, b5, b6, N int32
	var dj int64
	_, _ = cd, di
	b7 = m.G0
	b = b7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29060
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+106516, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b6 = m.G1
	Fn11799(m, b6+91622, 720, b6+1278)
	a = m.M
	N = 0
g:
	m.G0 = b + 96
	return N
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29060
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ab+106516, b+32)
	a = m.M
	goto e
P:
	L = A + 2
	goto c
Q:
	L = A + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(C)+92))
	am = cl
R:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto S
	}
	cm = m.G5
	if p != cm {
		goto T
	}
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aQ != 0 {
		am = aQ
		goto R
	}
	an = 0
	Q = an
	q = an
	r = an
U:
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[152])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto V
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	n = cq
W:
	R = 722
	S = 0
	if n == S {
		bO = S
		bP = R
		goto s
	}
	cs = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[152])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aW == 0 {
		goto X
	}
	cu = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	s = cu
Y:
	if s == 0 {
		x = n
		y = S
		z = R
		goto b
	}
	c = Fn12087(m, n, s)
	a = m.M
	if c == 0 {
		I = s
		J = n
		K = S
		E = R
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cw = m.G26
	if c == cw {
		goto v
	}
	cx = m.G14
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto Z
	}
v:
	cz = m.G26
	a3 = base.B2i32(c == cz)
aa:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto ab
	}
	if 1073741823 < t {
		goto w
	}
	a4 = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	cA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[153])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a7 == a5 {
		goto ac
	}
	cC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	o = cC
ad:
	T = 723
	ap = 0
	if o != 0 {
		goto ae
	}
	x = ap
	y = 0
	z = T
b:
	I = 0
	J = x
	K = y
	E = z
i:
	Fn11758(m, J)
	a = m.M
	Fn11758(m, I)
	a = m.M
	Fn11758(m, K)
	a = m.M
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn11999(m, C, de)
	a = m.M
	if df == 0 {
		goto af
	}
	aA = m.G1
	Fn11799(m, aA+91622, E, aA+1278)
	a = m.M
	Fn11998(m, C, b+64, b+92, b+88)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[154])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	Fn11993(m, C, q, Q, r)
	a = m.M
	l = aB
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		N = l
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		N = l
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		N = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = l
	goto g
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		ak = l2
		goto ah
	}
	ai = l2
	aj = b + 80 + l2<<2
	aM = aL
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cg == 0 {
		L = ai
		goto c
	}
	aN = ai + 1
	aO = aM + -1
	if aO != 0 {
		ai = aN
		aj = aj + 4
		aM = aO
		goto ai
	}
	ak = aN
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ak
	B = b + 80 + ak<<2
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		L = A
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ci != 0 {
		goto ak
	}
	L = A + 1
	goto c
M:
	ce = m.G1
	cf = Fn11985(m, l3, aG, b+64, b+80, l2, O, ce+91780)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto A
q:
	if l2 != 2 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	b9 = m.G1
	ca = Fn11985(m, l3, aG, b+64, b+80, l2, O, b9+91780)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto r
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ck == 0 {
		goto Q
	}
	aP = A + 4
	if aP != 2 {
		A = aP
		B = B + 16
		goto aj
	}
	goto h
T:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ap:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
aq:
	cn = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	Q = p
	q = ao
	r = cn
	goto U
V:
	cr = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	n = cr
	goto W
s:
	x = 0
	y = bO
	z = bP
	goto b
X:
	cv = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	s = cv
	goto Y
Z:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto aa
	}
	x = a1
	y = c
	z = R
	goto b
a:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	if Y == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		l = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		l = h
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto d
o:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = X
	goto a
ae:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[153])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ar
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	u = cG
as:
	if u == 0 {
		x = ap
		y = o
		z = T
		goto b
	}
	d = Fn12087(m, o, u)
	a = m.M
	if d == 0 {
		I = u
		J = ap
		K = o
		E = T
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cI = m.G26
	if d == cI {
		goto D
	}
	cJ = m.G14
	if d == cJ {
		goto D
	}
	cK = m.G5
	if d != cK {
		goto at
	}
D:
	cL = m.G26
	bg = base.B2i32(d == cL)
au:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg == 0 {
		goto av
	}
	if 1073741823 < v {
		goto E
	}
	bh = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cM = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[155])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bj == 0 {
		goto aw
	}
	cO = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, k, bi)
	a = m.M
	e = cO
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	U = 724
	F = 0
	if e == F {
		bO = F
		bP = U
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = m.G27
	if cQ != cR {
		goto ay
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto az
	}
	f = e
p:
	cT = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[155])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bp == 0 {
		goto aA
	}
	cV = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, j, bo)
	a = m.M
	g = cV
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aC
	}
	I = f
	J = 0
	K = F
	E = U
	goto i
ab:
	if 1073741823 < t {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		X = c
		goto o
	}
	h = c
	goto a
ac:
	cD = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	o = cD
	goto ad
ar:
	cH = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	u = cH
	goto as
at:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if be <= bf {
		bg = bf
		goto au
	}
	x = d
	y = be
	z = T
	goto b
F:
	if 1073741823 < aq {
		f = V
		goto p
	}
	bn = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		f = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = V
	goto p
ay:
	bm = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bm == 0 {
		x = e
		y = F
		z = U
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bm
	aq = cS
	goto F
az:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	V = e
	aq = bl
	goto F
av:
	if 1073741823 < v {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		X = d
		goto o
	}
	h = d
	goto a
aw:
	cP = m.Env.PyObject_GetAttr(m, k, bi)
	a = m.M
	e = cP
	goto ax
aA:
	cW = m.Env.PyObject_GetAttr(m, j, bo)
	a = m.M
	g = cW
	goto aB
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G27
	if cX != cY {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		br = ar
		goto aE
	}
	bq = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = bq
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	at = br
	i = g
aF:
	if 1073741823 < at {
		goto G
	}
	bs = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c0 = m.G5
	if f != c0 {
		goto aG
	}
	c1 = m.G5
	c2 = m.G26
	if i == c1 {
		w = c2
		goto j
	}
aH:
	dc = m.G14
	w = dc
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		h = H
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		h = H
		goto a
	}
	X = H
	goto o
aD:
	as = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as == 0 {
		I = f
		J = g
		K = F
		E = U
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cZ
	i = as
	goto aF
aG:
	c3 = m.G5
	if i == c3 {
		goto aH
	}
	c4 = m.G26
	if f == i {
		w = c4
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W != au {
		goto aJ
	}
	G = int32(uint32(W) >> 3)
aK:
	c5 = m.G26
	if G == 0 {
		D = c5
		goto J
	}
	if G == 1 {
		goto aL
	}
	bx = G<<2 + 8
	av = G
	aw = f + bx
	ax = i + bx
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c6 - c7
	if uint32(av) < 2 {
		az = ay
		goto K
	}
	by = -4
	if ay == 0 {
		av = av + -1
		aw = aw + by
		ax = ax + by
		goto aM
	}
	az = ay
K:
	da = m.G26
	if az == 0 {
		D = da
		goto J
	}
L:
	db = m.G14
	D = db
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		w = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	w = D
	goto j
aJ:
	bt = 3
	bu = W & bt
	if bu != au&bt {
		goto L
	}
	bv = 3
	bw = int32(uint32(W) >> (uint(bv) % 32))
	if base.B2i32(bw-int32(uint32(au)>>(uint(bv)%32)) != 0)&base.B2i32(bu != 1) != 0 {
		goto L
	}
	G = bw
	goto aK
aL:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = c8 - c9
	goto K
af:
	Fn11993(m, C, q, Q, r)
	a = m.M
	bX = m.G1
	Fn11799(m, bX+91622, E, bX+1278)
	a = m.M
	l = 0
	goto d
}
func Fn12463(m *base.Module) int32 {
	a := m.M
	var v, b, j, e, d, w, x, y, z, A, B, C, D, E, F, G int32
	var H, k, f, I, J, K, L, N, O, l, c, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, n, o, aa, ab, ac, ad, p, q, r, h int32
	var s, i, t, u, g int32
	var ae int64
	v = m.G0
	b = v - 96
	m.G0 = b
	j = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		g = j
		goto a
	}
	d = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	k = Fn12477(m, b+12, b+16, E, F, G, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))) = k
	if k == 0 {
		goto b
	}
	f = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	l = Fn12477(m, b+8, b+16, L, N, O, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = l
	if l == 0 {
		goto b
	}
	c = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	ae = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	p = Fn12477(m, b+4, b+16, ab, ac, ad, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		g = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	h = 0
	if r == h {
		u = h
		goto c
	}
	g = h
a:
	m.G0 = b + 96
	return g
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		g = j
		goto a
	}
	i = -1
	t = s + i
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		g = i
		goto a
	}
	u = i
	goto c
}
