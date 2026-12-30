//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p97"
	"unsafe"
)

func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aj, bR, C, ak, Q, al, R, am, bS, bT, S, an, T, ao int32
	var D, bU, bV, bW, bX, bY, ap, U, V, aq, bZ, ar, as, W, n, o int32
	var b0, b1, b2, b3, at, b4, au, X, f, b5, av, b6, b7, l, aw, ax int32
	var ay, az, aA, b8, Y, b9, t, aB, aC, ca, cb, cc, aD, cd, aE, ce int32
	var aF, cf, cg, e, aG, aH, aI, ch, ci, c, aJ, Z, aK, aL, aM, aN int32
	var cj, ck, aO, E, aP, aQ, aR, aS, aT, aa, cl, cm, d, aU, aV, cn int32
	var co, cp, aW, aX, aY, cq, ab, F, aZ, j, a0, cr, ac, cs, u, a1 int32
	var a2, ct, cu, cv, a3, h, cw, cx, ad, ae, a4, a5, a6, a7, a8, v int32
	var p, a9, ba, bb, bc, bd, be, w, x, bf, g, cy, bg, cz, bh, cA int32
	var cB, i, G, bi, cC, cD, af, ag, bj, bk, bl, bm, q, y, bn, bo int32
	var cE, cF, H, bp, bq, br, bs, bt, bu, bv, bw, bx, I, by, ah, bz int32
	var bA, bB, J, ai, r, z, bC, bD, bE, bF, s, bG, k, K, bH, bI int32
	var L, bJ, bK, A, N, cG, cH, cI, O, bL, bM, P, bN, bO, bP, B int32
	var cJ int64
	_, _ = bW, cI
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto p
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 59121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, D+122245, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bP = m.G1
	Fn1707(m, bP+59085, 351, bP+3009)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 59121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27185
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, N+122245, b+32)
	a = m.M
	goto c
P:
	A = n + 2
	goto a
Q:
	A = n + 3
	goto a
f:
	b4 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if av == 0 {
		goto R
	}
	b6 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	l = b6
S:
	if l != 0 {
		goto T
	}
	s = 364
b:
	bG = m.G1
	Fn1707(m, bG+59085, s, bG+3009)
	a = m.M
U:
	k = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = k
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		B = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		B = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = k
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto V
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bZ == 0 {
		A = U
		goto a
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto W
	}
	W = ar
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = W
	o = b + 56 + W<<2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b0 == 0 {
		A = n
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b1 != 0 {
		goto Y
	}
	A = n + 1
	goto a
M:
	bX = m.G1
	bY = Fn1792(m, l3, ak, b+64, b+56, l2, C, bX+59121)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bS = m.G1
	bT = Fn1792(m, l3, ak, b+64, b+56, l2, C, bS+59121)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto q
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b3 == 0 {
		goto Q
	}
	at = n + 4
	if at != 2 {
		n = at
		o = o + 16
		goto X
	}
	goto f
R:
	b7 = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	l = b7
	goto S
T:
	aw = 0
	ax = m.Env.PySequence_Contains(m, l, X)
	a = m.M
	if aw <= ax {
		goto ad
	}
	I = l
	by = 364
	ah = aw
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	bB = m.G1
	Fn1707(m, bB+59085, by, bB+3009)
	a = m.M
	J = 0
	if ah == J {
		k = J
		goto g
	}
	ai = J
	r = J
	z = ah
t:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	k = ai
	goto g
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ax != 0 {
		goto af
	}
	aA = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b8, Y, b9)
	a = m.M
	if t == 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	g = t
w:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[5])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bh == 0 {
		goto ah
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	i = cA
ai:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto aj
	}
	if 1073741823 < G {
		goto x
	}
	bi = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G27
	if cC == cD {
		goto ak
	}
	q = 0
	y = i
	bn = b + 68
	bo = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = Fn1696(m, y, bn, bo)
	a = m.M
	if q == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if H != 0 {
		goto am
	}
	s = 365
	goto b
af:
	cd = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aF == 0 {
		goto an
	}
	cf = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	e = cf
ao:
	aG = 367
	if e == 0 {
		s = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ap:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto m
	}
	Z = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		aL = Z
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK
aq:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		s = aG
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = 0
	E = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if E != 0 {
		goto as
	}
	w = 368
	x = aO
h:
	bf = m.G1
	Fn1707(m, bf+59085, w, bf+3009)
	a = m.M
	ai = 0
	r = x
	z = c
	goto t
ag:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto A
	}
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aC, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	s = 365
	goto b
A:
	aD = Fn1710(m, Y)
	a = m.M
	if aD != 0 {
		g = aD
		goto w
	}
	s = 365
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cg = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	e = cg
	goto ao
as:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		w = 369
		x = aa
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G28
	if cn != co {
		goto D
	}
	cp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if cp == 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= 1073741823 {
		goto av
	}
	j = d
n:
	a0 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if u == 0 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		h = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
	h = u
E:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = m.G27
	if cw == cx {
		goto ax
	}
	a8 = b + 68
	v = h
	p = 0
	a9 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ba = Fn1696(m, v, a8, a9)
	a = m.M
	if p == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if ba != 0 {
		ai = ba
		r = j
		z = c
		goto t
	}
	w = 370
	x = j
	goto h
G:
	if 1073741823 < ab {
		j = F
		goto n
	}
	aZ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = F
	goto n
D:
	aY = m.Env.PySequence_List(m, d)
	a = m.M
	if aY != 0 {
		goto az
	}
	I = d
	by = 369
	ah = c
	goto ae
av:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	ab = aX
	F = d
	goto G
az:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cq
	F = aY
	goto G
aw:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv != 0 {
		goto aA
	}
	w = 370
	x = j
	goto h
H:
	a3 = Fn1710(m, ac)
	a = m.M
	if a3 != 0 {
		h = a3
		goto E
	}
	w = 370
	x = j
	goto h
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = b + 64
	v = ad
	p = ae
	a9 = 2
	goto ay
ah:
	cB = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	i = cB
	goto ai
aj:
	if 1073741823 < G {
		goto J
	}
	bw = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bx = m.G1
	Fn1707(m, bx+59085, 365, bx+3009)
	a = m.M
	goto U
ak:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	q = ag
	y = af
	bn = b + 64
	bo = 3
	goto al
am:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
	k = f
	goto g
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bV, b, bW, aj, ak, aw, al, bX, bY, p, W, bZ, b0, b1, X int32
	var ax, d, b2, ay, b3, az, b4, Y, b5, b6, b7, aA, aB, b8, q, aC int32
	var G, am, aD, aE, c, b9, aF, ca, aG, cb, A, aH, cc, cd, ce, cf int32
	var cg, ch, aI, ci, aJ, cj, ck, B, aK, aL, Z, an, cl, cm, cn, aM int32
	var aN, co, cp, r, aO, aP, aQ, aR, aa, cq, aS, aT, cr, aU, cs, aV int32
	var ct, cu, f, aW, ab, aX, cv, aY, aZ, j, cw, cx, a0, a1, a2, a3 int32
	var a4, a5, a6, s, a7, cy, H, cz, cA, cB, cC, cD, C, a8, a9, ba int32
	var bb, cE, I, ac, bc, bd, be, bf, bg, cF, bh, cG, bi, cH, cI, g int32
	var cJ, bj, cK, bk, cL, cM, k, bl, bm, cN, ao, ad, cO, cP, cQ, bn int32
	var e, bo, bp, cR, bq, cS, br, cT, cU, h, cV, bs, cW, bt, cX, cY int32
	var t, bu, bv, cZ, ae, c0, c1, c2, bw, i, bx, by, c3, c4, l, ap int32
	var c5, c6, c7, bz, bA, c8, c9, da, aq, ar, as, at, bB, af, bC, bD int32
	var bE, bF, bG, bH, J, K, L, bI, u, n, v, w, x, bJ, bK, N int32
	var O, P, Q, bL, bM, R, S, T, D, E, F, bN, bO, U, ag, bP int32
	var au, y, z, bQ, bR, o, ah, bS, bT, bU, V int32
	var db, ai int64
	_, _, _, _, _ = b1, b7, cb, cg, cw
	av = 0
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bW = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == av {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 122704
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, Y+122245, b+16)
	a = m.M
a:
	bU = m.G1
	Fn2452(m, bU+96736, 329, bU+2445)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
p:
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn2452(m, aC+96736, 330, aC+2445)
	a = m.M
L:
	o = 0
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		V = o
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		V = o
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		V = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = o
	goto f
M:
	b8 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	q = b8
	goto p
N:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto M
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	q = b4
	goto p
n:
	if l2 != 1 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	d = X
	goto k
o:
	al = 0
	bX = m.G1
	bY = Fn2566(m, l3, l1+l2<<2, b+80, al, b+76, l2, aj, bX+97689, al)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bY < al {
		goto N
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 122704
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, W+122245, b+48)
	a = m.M
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto o
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		o = y
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		o = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto g
h:
	bP = m.G1
	Fn2452(m, bP+96736, ag, bP+2445)
	a = m.M
	au = 0
	if U == au {
		o = au
		goto g
	}
	y = au
	z = U
	goto c
i:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		U = E
		ag = F
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		U = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	U = E
	ag = F
	goto h
j:
	if R == 0 {
		U = S
		ag = T
		goto h
	}
	D = R
	E = S
	F = T
	goto i
l:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		R = N
		S = O
		T = Q
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		R = N
		S = O
		T = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
	goto j
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if w == 0 {
		R = u
		S = v
		T = x
		goto j
	}
	N = u
	O = v
	P = w
	Q = x
	goto l
d:
	bI = m.G1
	Fn2452(m, bI+96736, L, bI+2445)
	a = m.M
	y = 0
	z = c
	goto c
e:
	u = 0
	n = J
	v = c
	w = aa
	x = K
	goto b
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[18])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bi == 0 {
		goto R
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	g = cH
S:
	if g != 0 {
		goto T
	}
	L = 333
	goto d
m:
	ac = 332
	bc = m.G1
	Fn2452(m, bc+35285, ac, bc+2445)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		J = f
		K = ac
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		J = f
		K = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = f
	K = ac
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
U:
	cy = m.G2
	H = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	cD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	C = Fn2651(m, cz, cy+1257, cA, s, cB, cC, cD)
	a = m.M
	if C == 0 {
		I = s
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	cE = m.Env.PyList_Extend(m, c, C)
	a = m.M
	if cE != -1 {
		goto Q
	}
	D = C
	E = c
	F = 332
	goto i
K:
	G = m.Env.PyObject_Repr(m, q)
	a = m.M
	if G == 0 {
		am = 0
		u = am
		n = q
		v = am
		w = am
		x = 330
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9))) = G
	aF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	cb = m.Env.PyObject_GetOptionalAttr(m, ca, aG, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A != 0 {
		goto W
	}
	aH = 331
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc != 0 {
		L = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	cd = m.G1
	ce = m.G11
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, cd+70190, b)
	a = m.M
	L = aH
	goto d
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	a6 = m.G1
	Fn2452(m, a6+96736, 330, a6+2445)
	a = m.M
	goto L
W:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[15])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto X
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	B = cj
Y:
	if B != 0 {
		goto Z
	}
	N = 0
	O = c
	P = A
	Q = 331
	goto l
X:
	ck = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	B = ck
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = b + 84
	aL = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[16])))
	an = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[17])))
	if an != cl {
		goto aa
	}
	aM = 24
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(Z+aM)))
	if aN == 0 {
		goto x
	}
	co = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, aK, -2147483646, 0)
	a = m.M
	r = co
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ad
	}
	L = 331
	goto d
x:
	cp = m.Env.PyObject_VectorcallDict(m, Z, aK, int32(-2147483646), int32(0))
	a = m.M
	r = cp
	goto ac
aa:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if cm&8 == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)+28))
	aM = cn
	goto ab
ad:
	aa = 0
	cq = m.Env.PyList_Extend(m, c, r)
	a = m.M
	if cq == -1 {
		u = 0
		n = r
		v = c
		w = aa
		x = 331
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[24])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aV == 0 {
		goto ae
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	f = ct
af:
	if f != 0 {
		goto ag
	}
	L = 332
	goto d
ae:
	cu = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	f = cu
	goto af
ag:
	aW = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	if aX < 1 {
		goto ah
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if cv == 36 {
		aY = m.G1
		aZ = aX + -1
		*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26]))) = aZ
		j = *(*int32)(unsafe.Add(a, uint32(aY+915796+aZ<<2)+1676))
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(j))) = ai
		cw = m.Env.PyObject_Init(m, j, ab)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		s = j
		goto s
	}
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	a0 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if a0 != 0 {
		s = a0
		goto s
	}
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		I = a1
		goto m
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	I = a3
	goto m
R:
	cI = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	g = cI
	goto S
T:
	cJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[27])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bk == 0 {
		goto ai
	}
	cL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	k = cL
aj:
	if k != 0 {
		goto ak
	}
	D = g
	E = c
	F = 333
	goto i
ai:
	cM = m.Env.PyObject_GetAttr(m, g, bj)
	a = m.M
	k = cM
	goto aj
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cN = m.G1
	ao = 333
	ad = m.Env.PyObject_Str(m, k)
	a = m.M
	if ad == 0 {
		J = k
		K = ao
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[28])))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cQ = m.G26
	if cP == cQ {
		e = ad
		goto al
	}
	bn = Fn2656(m, ad, cO)
	a = m.M
	if bn == 0 {
		J = k
		K = ao
		goto e
	}
	e = bn
al:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[18])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto am
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	h = cT
an:
	if h != 0 {
		goto ao
	}
	D = e
	E = c
	F = 334
	goto i
am:
	cU = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	h = cU
	goto an
ao:
	cV = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[29])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bt == 0 {
		goto ap
	}
	cX = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, bs)
	a = m.M
	t = cX
aq:
	if t != 0 {
		goto ar
	}
	u = e
	n = h
	v = c
	w = aa
	x = 334
	goto b
ap:
	cY = m.Env.PyObject_GetAttr(m, h, bs)
	a = m.M
	t = cY
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cZ = m.G1
	ae = m.Env.PyObject_Str(m, t)
	a = m.M
	if ae == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[28])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c2 = m.G26
	if c1 == c2 {
		i = ae
		goto as
	}
	bw = Fn2656(m, ae, c0)
	a = m.M
	if bw == 0 {
		goto E
	}
	i = bw
as:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[30])))
	l = m.Env.PyUnicode_Join(m, c4, c)
	a = m.M
	if l != 0 {
		goto at
	}
	u = e
	n = i
	v = c
	w = aa
	x = 335
	goto b
E:
	N = e
	O = c
	P = t
	Q = 334
	goto l
at:
	ap = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = Fn2657(m, b+80, 6, c8+c9+da+3, bA<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bA)>>(uint(as)%32))&at|(bz<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bz)>>(uint(as)%32))&at)|(bB<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bB)>>(uint(as)%32))&at))
	a = m.M
	if af == 0 {
		u = e
		n = i
		v = c
		w = l
		x = ao
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		y = af
		z = c
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		y = af
		z = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = af
	z = c
	goto c
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 57715
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122704
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+122245, b+48)
	a = m.M
a:
	cc = m.G1
	Fn2709(m, cc+57698, 344, cc+4148)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[35])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn2708(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 348
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn2711(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn2709(m, b9+57698, u, b9+4148)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn2835(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+57715, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 57715
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 122704
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+122245, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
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
	da = Fn2904(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+52540, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn2709(m, aO+57698, 348, aO+4148)
	a = m.M
	Fn2710(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 350
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G29
	if aW == cD {
		goto ad
	}
	cE = m.G28
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27185
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+122329, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27185
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G17
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+52540, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 122704
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 122704
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27185
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn2903(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[38])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[35])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 351
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn2711(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 7146
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122704
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+122245, b+48)
	a = m.M
a:
	cc = m.G1
	Fn2709(m, cc+7129, 353, cc+4148)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[38])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn2708(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 357
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn2711(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn2709(m, b9+7129, u, b9+4148)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn2835(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+7146, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 7146
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 122704
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+122245, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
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
	da = Fn2904(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+52540, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn2709(m, aO+7129, 357, aO+4148)
	a = m.M
	Fn2710(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 359
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G29
	if aW == cD {
		goto ad
	}
	cE = m.G28
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27185
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+122329, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27185
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G17
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+52540, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 122704
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 122704
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27185
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn2903(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[38])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[38])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 360
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn2711(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 51057
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122704
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+122245, b+48)
	a = m.M
a:
	cc = m.G1
	Fn2709(m, cc+51040, 362, cc+4148)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[39])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn2708(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 365
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn2711(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn2709(m, b9+51040, u, b9+4148)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn2835(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+51057, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 51057
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 122704
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+122245, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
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
	da = Fn2904(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+52540, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn2709(m, aO+51040, 365, aO+4148)
	a = m.M
	Fn2710(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 367
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G29
	if aW == cD {
		goto ad
	}
	cE = m.G28
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27185
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+122329, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27185
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G17
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+52540, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 122704
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 122704
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27185
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn2903(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[38])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[39])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 368
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn2711(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cq, b, cr, ao, ap, aP, cs, ct, q, Q, cu, cv, cw, R, aQ int32
	var g, aR, B, cx, cy, e, aS, aT, S, cz, cA, cB, aU, aV, cC, aW int32
	var cD, aX, cE, cF, n, aY, aZ, aq, h, T, a0, a1, r, cG, ar, s int32
	var cH, a2, as, a3, at, a4, cI, i, U, j, cJ, a5, cK, a6, cL, cM int32
	var d, cN, cO, cP, a7, cQ, cR, H, I, a8, a9, au, av, ba, bb, t int32
	var o, V, W, X, bc, bd, be, bf, bg, bh, cS, bi, cT, bj, Y, bk int32
	var bl, bm, bn, bo, cU, bp, cV, bq, cW, cX, Z, br, bs, bt, cY, bu int32
	var cZ, bv, c0, c1, c, aw, bw, bx, c2, c3, by, bz, bA, aa, c4, bB int32
	var ax, bC, u, bD, f, ay, ab, k, l, c5, c6, bE, c7, az, bF, aA int32
	var bG, bH, aB, aC, bI, bJ, c8, c9, da, bK, bL, bM, bN, bO, bP, C int32
	var ac, bQ, bR, bS, db, dc, J, K, bT, bU, aD, aE, bV, bW, v, p int32
	var ad, ae, af, bX, bY, bZ, b0, b1, b2, L, N, O, b3, b4, aF, ag int32
	var aG, b5, ah, b6, b7, b8, b9, ca, cb, aH, aI, aJ, aK, aL, aM, aN int32
	var D, E, F, G, ai, aj, ak, al, am, cc, w, x, y, z, A, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, an, cn, co, cp, P int32
	var dd int64
	_, _ = cw, cB
	aO = 0
	cq = m.G0
	b = cq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == aO {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto a
	}
	if ao == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 25556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 122704
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+122245, b)
	a = m.M
a:
	cp = m.G1
	Fn3370(m, cp+25538, 1810, cp+3301)
	a = m.M
	P = 0
c:
	m.G0 = b + 64
	return P
d:
	if e == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto i
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == 0 {
		P = A
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		P = A
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = co
	if co != 0 {
		P = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	P = A
	goto c
e:
	cc = m.G1
	Fn3370(m, cc+25538, am, cc+3301)
	a = m.M
	w = ai
	x = aj
	y = ak
	z = al
	A = 0
	goto d
P:
	h = Fn3380(m, n, -1, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < T {
		goto D
	}
	a0 = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	a1 = b + 60
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ar = cG
R:
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s == 0 {
		goto S
	}
	cH = m.G5
	if s != cH {
		goto T
	}
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a2 != 0 {
		ar = a2
		goto R
	}
	as = 0
	i = as
	U = as
	j = as
U:
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto V
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	d = cL
W:
	if d != 0 {
		goto X
	}
	cN = m.G4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = Fn3369(m, r, cO)
	a = m.M
	if cP != 0 {
		goto Y
	}
	aG = 1814
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = U
	if ah == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		aN = B
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		aN = B
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	aH = 0
	if cb != 0 {
		aN = aH
		goto o
	}
	aI = i
	aJ = aH
	aK = d
	aL = aH
	aM = aG
E:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	D = aJ
	E = aK
	F = aL
	G = aM
b:
	ai = D
	aj = E
	ak = F
	al = h
	am = G
	goto e
F:
	aq = 0
	ai = aq
	aj = aq
	ak = B
	al = aq
	am = aZ
	goto e
aa:
	cC = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aX == 0 {
		goto ab
	}
	cE = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	n = cE
ac:
	aY = 1812
	if n != 0 {
		goto P
	}
	aZ = aY
	goto F
ad:
	if q == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
ae:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, cy, b+56, int32(-2147483647), B)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if e != 0 {
		goto aa
	}
	aZ = 1811
	goto F
B:
	if l2 != 1 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	g = R
	goto p
C:
	cs = m.G1
	ct = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, ao, cs+25556)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct < 0 {
		goto ad
	}
	if l2 != 0 {
		g = q
		goto p
	}
	if q != 0 {
		g = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 25556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 122704
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+122245, b+32)
	a = m.M
	goto a
N:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	goto C
ab:
	cF = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	n = cF
	goto ac
o:
	D = 0
	E = d
	F = aN
	G = aG
	goto b
f:
	w = 0
	x = d
	y = bo
	z = h
	A = ag
	goto d
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		D = c
		E = aw
		F = N
		G = O
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	aF = 0
	if b4 == aF {
		aI = L
		aJ = c
		aK = aF
		aL = N
		aM = O
		goto E
	}
	D = c
	E = aF
	F = N
	G = O
	goto b
r:
	k = 0
	l = ay
s:
	if ab != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G28
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto ai
	}
	if bE <= l {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c7+l<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if bF < 1073741824 {
		bH = bF
		aB = az
		goto H
	}
	aC = az
I:
	C = aC
	ac = l + 1
aj:
	if k == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = m.G27
	if db == dc {
		goto al
	}
	v = c
	p = 0
	ad = -2147483647
	ae = a1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	af = Fn3379(m, v, ae, ad)
	a = m.M
	if p == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto J
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if af != 0 {
		goto am
	}
	L = f
	N = C
	O = 1825
	goto q
Q:
	ax = 0
	if 1073741823 < T {
		ai = ax
		aj = ax
		ak = B
		al = ax
		am = aY
		goto e
	}
	bC = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	u = 0
	bD = 1812
	if bC != 0 {
		ai = u
		aj = u
		ak = u
		al = u
		am = bD
		goto e
	}
	aI = n
	aJ = u
	aK = u
	aL = u
	aM = bD
	goto E
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a3 + 1
an:
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + 1
ao:
	cI = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	i = cI
	U = s
	j = at
	goto U
V:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	d = cM
	goto W
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+88))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = br
	if Z == br {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	Fn3372(m, r, j, U, i)
	a = m.M
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[44])))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bv == 0 {
		goto ap
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	c = c0
aq:
	aw = 0
	if c != 0 {
		goto ar
	}
	bw = 0
	D = bw
	E = aw
	F = bw
	G = 1823
	goto b
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G27
	if cQ == cR {
		goto at
	}
	t = d
	o = 0
	V = a1
	W = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	X = Fn3379(m, t, V, W)
	a = m.M
	if o == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if X != 0 {
		goto au
	}
	aG = 1818
	goto Z
at:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
aw:
	au = 2
	av = b + 56
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		t = H
		o = I
		V = av
		W = au
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		t = H
		o = I
		V = av
		W = au
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = H
	o = I
	V = av
	W = au
	goto x
au:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	cS = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bi {
		goto ax
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = U
	if Y == 0 {
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bo = 0
	cU = m.G5
	if i == bo {
		ag = cU
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = m.G5
	if 1073741823 < bp {
		ag = cV
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	cW = m.G5
	if bq != 0 {
		ag = cW
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cX = m.G5
	ag = cX
	goto f
ap:
	c1 = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	c = c1
	goto aq
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = m.G28
	if bx == c2 {
		goto ay
	}
	c3 = m.G29
	if bx != c3 {
		goto az
	}
ay:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		f = e
		ay = by
		ab = by
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
	bA = 0
	f = e
	ay = bA
	ab = bA
	goto r
az:
	aa = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aa == 0 {
		D = c
		E = aw
		F = 0
		G = 1824
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	if bB != 0 {
		f = aa
		ay = -1
		ab = bB
		goto r
	}
	L = aa
	N = 0
	O = 1824
	goto q
g:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bM = 0
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO <= 1073741823 {
		goto aA
	}
	w = c
	x = bM
	y = k
	z = h
	A = bN
	goto d
ah:
	bI = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bI != 0 {
		C = bI
		ac = l
		goto aj
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto g
	}
	c8 = m.G18
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn3408(m, bJ, c9)
	a = m.M
	if da != 0 {
		goto aB
	}
	L = f
	N = k
	O = 1824
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH + 1
	aC = aB
	goto I
ai:
	if bE <= l {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+16+l<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bG {
		aC = aA
		goto I
	}
	bH = bG
	aB = aA
	goto H
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aA:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	w = c
	x = bM
	y = k
	z = h
	A = bP
	goto d
al:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bU + 1
aD:
	aD = 2
	aE = b + 56
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		v = J
		p = K
		ad = aD
		ae = aE
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		v = J
		p = K
		ad = aD
		ae = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = J
	p = K
	ad = aD
	ae = aE
	goto u
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b1 {
		k = C
		l = ac
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b2
	if b2 != 0 {
		k = C
		l = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	k = C
	l = ac
	goto s
}
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bZ, b, aj, Q, R, ak, S, al, b0, b1, am, b2, an, b3, ao int32
	var E, b4, T, b5, U, ap, V, aq, b6, ar, b7, as, F, b8, b9, ca int32
	var h, cb, at, d, cc, cd, ce, au, av, cf, aw, cg, W, ch, t, ax int32
	var ay, ci, cj, ck, az, cl, X, cm, u, aA, aB, cn, co, cp, aC, e int32
	var aD, cq, Y, cr, v, aE, aF, cs, ct, cu, aG, o, cv, cw, w, x int32
	var aH, aI, Z, aa, aJ, aK, i, j, G, H, k, aL, aM, aN, aO, aP int32
	var aQ, cx, aR, cy, aS, cz, cA, aT, aU, aV, aW, aX, aY, g, cB, cC int32
	var ab, ac, aZ, a0, a1, a2, y, a3, p, a4, l, a5, a6, a7, a8, cD int32
	var a9, cE, ba, cF, cG, bb, bc, bd, be, bf, cH, ad, cI, z, bg, bh int32
	var cJ, cK, cL, bi, f, cM, bj, cN, bk, cO, cP, q, cQ, cR, ae, af int32
	var bl, bm, bn, bo, A, r, bp, bq, n, br, bs, bt, bu, bv, bw, cS int32
	var bx, cT, by, cU, cV, bz, bA, bB, bC, bD, bE, bF, bG, bH, B, C int32
	var bI, bJ, ag, ah, c, bK, s, I, bL, bM, J, bN, bO, K, bP, bQ int32
	var bR, L, cW, cX, cY, N, bS, bT, O, bU, bV, P, bW, bX, bY, D int32
	var cZ, c0 int64
	_, _ = ca, cY
	ai = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27185
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, F+122245, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bY = m.G1
	Fn3766(m, bY+89317, 140, bY+3044)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, L+122245, b+32)
	a = m.M
	goto f
e:
	cb = m.G22
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == cb {
		goto u
	}
	cc = m.G21
	if h == cc {
		goto u
	}
	cd = m.G5
	if h != cd {
		goto P
	}
u:
	ce = m.G22
	av = base.B2i32(h == ce)
Q:
	cf = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	if av == 0 {
		goto R
	}
	cg = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[52])))
	ch = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aw, W, ch)
	a = m.M
	if t == 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		g = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	g = t
v:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G27
	if cB == cC {
		goto T
	}
	y = g
	a3 = b + 68
	p = 0
	a4 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	l = Fn3765(m, y, a3, a4)
	a = m.M
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if l != 0 {
		goto V
	}
	c = 142
a:
	bK = m.G1
	Fn3766(m, bK+89317, c, bK+3044)
	a = m.M
	s = 0
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = s
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		D = s
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		D = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = s
	goto d
q:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	b6 = m.G22
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ar {
		goto Y
	}
	b7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b7))) = ar + 1
Y:
	as = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	h = as
	goto e
r:
	b0 = m.G1
	b1 = Fn3849(m, l3, l1+l2<<2, b+64, b+80, l2, Q, b0+92332)
	a = m.M
	if b1 < 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am != 0 {
		E = am
		goto Z
	}
	b2 = m.G22
	an = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < an {
		goto aa
	}
	b3 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b3))) = an + 1
aa:
	ao = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	E = ao
Z:
	if 1 < uint32(l2) {
		h = E
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b4 == 0 {
		bR = l2
		goto t
	}
	T = l2 + 1
	if T == 2 {
		h = E
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+T<<2)))
	if b5 == 0 {
		bR = T
		goto t
	}
	h = E
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto r
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto s
P:
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= au {
		av = au
		goto Q
	}
	c = 141
	goto a
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ag
	goto a
m:
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		c = B
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		c = B
		goto a
	}
	ag = B
	ah = C
	goto l
b:
	bf = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[47])))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[51])))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ad, cI)
	a = m.M
	if z == 0 {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		f = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	f = z
y:
	cM = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[50])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bk == 0 {
		goto ae
	}
	cO = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	q = cO
af:
	if q == 0 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G27
	if cQ == cR {
		goto ah
	}
	A = f
	r = 0
	bp = b + 68
	bq = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	n = Fn3765(m, A, bp, bq)
	a = m.M
	if r == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if n != 0 {
		goto aj
	}
	c = 145
	goto a
B:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto b
R:
	cl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[48])))
	cm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aw, X, cm)
	a = m.M
	if u == 0 {
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		e = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	e = u
C:
	aD = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[47])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if v == 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		o = v
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
	o = v
D:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G27
	if cv == cw {
		goto am
	}
	i = 0
	j = e
	G = b + 68
	H = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	k = Fn3765(m, j, G, H)
	a = m.M
	if i == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if k != 0 {
		goto an
	}
	c = 144
	goto a
S:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto G
	}
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ay, cj)
	a = m.M
	if ck != 0 {
		goto ao
	}
	c = 142
	goto a
G:
	az = Fn3769(m, W)
	a = m.M
	if az != 0 {
		g = az
		goto v
	}
	c = 142
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto H
	}
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aB, co)
	a = m.M
	if cp != 0 {
		goto ap
	}
	c = 144
	goto a
H:
	aC = Fn3769(m, X)
	a = m.M
	if aC != 0 {
		e = aC
		goto C
	}
	c = 144
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto aq
	}
	c = 144
	goto a
al:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ar
	}
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aF, ct)
	a = m.M
	if cu == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aG = Fn3769(m, Y)
	a = m.M
	if aG == 0 {
		goto I
	}
	o = aG
	goto D
am:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
as:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
at:
	Z = 3
	aa = b + 64
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		i = x
		j = w
		G = aa
		H = Z
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		i = x
		j = w
		G = aa
		H = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	j = w
	G = aa
	H = Z
	goto o
an:
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[50])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aS == 0 {
		goto au
	}
	cz = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, k)
	a = m.M
	aT = cz
av:
	if 0 <= aT {
		goto aw
	}
	B = 144
	C = k
	goto m
au:
	cA = m.Env.PyObject_SetAttr(m, d, aR, k)
	a = m.M
	aT = cA
	goto av
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto b
	}
	be = k
	goto B
aq:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	aY = 144
	if aX == 0 {
		ag = aY
		ah = e
		goto l
	}
	c = aY
	goto a
T:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aZ + 1
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto J
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	y = ab
	a3 = b + 64
	p = ac
	a4 = 2
	goto U
V:
	cD = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[50])))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if ba == 0 {
		goto az
	}
	cF = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, d, a9, l)
	a = m.M
	bb = cF
aA:
	if 0 <= bb {
		goto aB
	}
	B = 142
	C = l
	goto m
az:
	cG = m.Env.PyObject_SetAttr(m, d, a9, l)
	a = m.M
	bb = cG
	goto aA
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto b
	}
	be = l
	goto B
ad:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto K
	}
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bh, cK)
	a = m.M
	if cL != 0 {
		goto aC
	}
	c = 145
	goto a
K:
	bi = Fn3769(m, ad)
	a = m.M
	if bi != 0 {
		f = bi
		goto y
	}
	c = 145
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ae:
	cP = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	q = cP
	goto af
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF <= 1073741823 {
		goto aD
	}
	c = 145
	goto a
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + 1
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = ae
	r = af
	bp = b + 64
	bq = 2
	goto ai
aj:
	cS = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[53])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if by == 0 {
		goto aG
	}
	cU = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, n)
	a = m.M
	bz = cU
aH:
	if 0 <= bz {
		goto aI
	}
	B = 145
	C = n
	goto m
aG:
	cV = m.Env.PyObject_SetAttr(m, d, bx, n)
	a = m.M
	bz = cV
	goto aH
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		s = bC
		goto x
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	s = bE
	goto x
aD:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 145
	if bG != 0 {
		c = bH
		goto a
	}
	ag = bH
	ah = f
	goto l
}
func Fn4773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, ci, b, aw, ae, af, ax, ag, ay, ah, az, cj, ck, aA, cl, aB int32
	var cm, aC, H, cn, ai, co, I, aD, aj, ak, aE, al, aF, cp, aG, cq int32
	var aH, t, cr, aI, aJ, cs, ct, cu, u, h, cv, aK, aL, cw, am, cx int32
	var v, aM, aN, cy, cz, cA, aO, an, j, cB, cC, J, ao, aP, aQ, aR int32
	var aS, w, d, aT, aU, cD, k, aV, c, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, cE, a8, cF, cG, cH, a9, cI, cJ, ba, cK, bb int32
	var bc, bd, be, o, bf, bg, cL, cM, ap, aq, bh, bi, cN, K, L, x int32
	var ar, as, bj, bk, bl, bm, bn, bo, l, bp, bq, at, e, f, cO, n int32
	var br, bs, bt, g, bu, bv, cP, bw, cQ, bx, cR, cS, p, by, bz, bA int32
	var cT, bB, bC, bD, bE, bF, cU, cV, cW, cX, i, bG, cY, bH, cZ, bI int32
	var c0, c1, bJ, bK, bL, bM, bN, bO, bP, bQ, N, O, P, Q, bR, bS int32
	var y, z, A, B, R, bT, bU, S, T, U, au, V, bV, bW, bX, av int32
	var C, D, E, F, bY, bZ, q, r, s, b0, b1, b2, b3, W, b4, b5 int32
	var X, b6, b7, Y, b8, b9, ca, Z, c2, c3, c4, aa, cb, cc, ab, cd int32
	var ce, ac, cf, cg, ch, G int32
	var c5, c6 int64
	_, _, _, _ = cr, cu, cH, c4
	ad = 0
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aw = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	if l3 == ad {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto g
	}
	if ae == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21660
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aI = t + 6388
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 2 {
		goto U
	}
	aJ = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, t+122245, b)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto i
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ch = m.G1
	Fn4655(m, ch+21633, 152, ch+2246)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 21660
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 27185
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+122245, b+48)
	a = m.M
	goto g
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
	am = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cw, am, cx)
	a = m.M
	if v == aK {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	j = v
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G27
	if cB == cC {
		goto Z
	}
	w = j
	d = 0
	aT = b + 84
	aU = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
ac:
	c = m.Env.PyObject_Vectorcall(m, w, aT, aU, k)
	a = m.M
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto ad
	}
	a3 = a0
ae:
	a4 = a3
	a5 = 153
af:
	a6 = 0
	S = a6
	T = a4
	U = a6
	au = a5
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bX = m.G1
	Fn4655(m, bX+21633, au, bX+2246)
	a = m.M
	av = 0
	if T == av {
		q = S
		r = av
		s = U
		goto l
	}
	C = S
	D = av
	E = T
	F = U
D:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		q = C
		r = D
		s = F
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		q = C
		r = D
		s = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	q = C
	r = D
	s = F
l:
	if s == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		G = r
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		G = r
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		G = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = r
	goto d
v:
	switch l2 + -2 {
	case 0:
		aj = ad
		goto E
	case 1:
		goto ag
	default:
		goto R
	}
w:
	cj = m.G1
	ck = Fn4764(m, l3, l1+l2<<2, b+80, b+104, l2, ae, cj+21660)
	a = m.M
	if ck < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA != 0 {
		H = aA
		goto ah
	}
	cl = m.G21
	aB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aB {
		goto ai
	}
	cm = m.G21
	*(*int32)(unsafe.Add(a, uint32(cm))) = aB + 1
ai:
	aC = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	H = aC
ah:
	if 1 < uint32(l2) {
		u = H
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if cn == 0 {
		ca = l2
		goto z
	}
	ai = l2 + 1
	if ai == 2 {
		u = H
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+104+ai<<2)))
	if co == 0 {
		ca = ai
		goto z
	}
	u = H
	goto a
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	goto w
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto x
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto y
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if aj != 0 {
		u = aj
		goto a
	}
	cp = m.G21
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aG {
		goto ao
	}
	cq = m.G21
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG + 1
ao:
	aH = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	u = aH
	goto a
ag:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	aj = I
	goto E
S:
	aI = t + 6849
	goto T
U:
	aJ = 2
	goto V
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = y
	T = A
	U = z
	au = B
	goto C
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	e = at
	f = at
r:
	cO = Fn4774(m, l, bq, b+116, b+124, b+120, bp)
	a = m.M
	switch cO + 1 {
	case 0:
		O = e
		P = f
		Q = 154
		goto G
	case 1:
		goto aq
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == bt {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[59])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bx == 0 {
		goto ar
	}
	cR = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, g, bw)
	a = m.M
	p = cR
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	by = 155
	if p == 0 {
		N = by
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cT = m.G5
	if p != cT {
		e = g
		f = n
		goto r
	}
	bB = m.Env.PySequence_Contains(m, c, n)
	a = m.M
	if bB < 0 {
		N = by
		goto e
	}
	if bB != 1 {
		e = g
		f = n
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	if bE == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto I
	}
	cU = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	i = cU
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	bG = 156
	if i == 0 {
		N = bG
		goto e
	}
	cY = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[59])))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bI == 0 {
		goto at
	}
	c0 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, g, bH, i)
	a = m.M
	bJ = c0
au:
	if bJ < 0 {
		N = bG
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e = g
	f = n
	goto r
L:
	l = o
	bp = be
	bq = 0
	goto F
ab:
	bl = 0
	if d == bl {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bo = 0
	y = bl
	z = bo
	A = bo
	B = 153
	goto b
ad:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	cE = m.G5
	if h != cE {
		goto av
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 19817
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, a8+122409, b+32)
	a = m.M
	y = a7
	z = 0
	A = c
	B = 154
	goto b
W:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto M
	}
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aN, cz)
	a = m.M
	if cA != 0 {
		goto aw
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	a3 = aO
	goto ae
M:
	an = Fn4658(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		j = an
		goto Y
	}
	a4 = 0
	a5 = 153
	goto af
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
Z:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto N
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	w = J
	d = ao
	aT = b + 80
	aU = 2
	goto aa
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G9
	cJ = m.G1
	if a9 == cI {
		goto az
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[60])))
	cK = m.G33
	if a9 != cK {
		goto aA
	}
az:
	bb = m.Env.PyDict_Size(m, h)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		x = h
		ar = 1
		as = bb
		goto O
	}
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + bd
	x = h
	ar = bd
	as = bb
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		l = x
		bp = ar
		bq = as
		goto F
	}
	bj = 0
	bk = 154
aB:
	S = 0
	T = c
	U = bj
	au = bk
	goto C
aA:
	if ba == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	be = 0
	o = m.Env.PyObject_VectorcallMethod(m, ba, b+80, int32(-2147483647), be)
	a = m.M
	if o != 0 {
		goto aD
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	bj = bf
	bk = 154
	goto aB
f:
	x = K
	ar = 0
	as = L
	goto O
aC:
	cN = m.Env.PyObject_GetIter(m, h)
	a = m.M
	K = cN
	L = 0
	goto f
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cL = m.G29
	if bg == cL {
		goto L
	}
	cM = m.G28
	if bg == cM {
		goto L
	}
	ap = m.Env.PyObject_GetIter(m, o)
	a = m.M
	aq = 0
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		K = ap
		L = aq
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		K = ap
		L = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	K = ap
	L = aq
	goto f
G:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		y = O
		z = P
		A = c
		B = Q
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		y = O
		z = P
		A = c
		B = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = O
	z = P
	A = c
	B = Q
	goto b
e:
	O = g
	P = n
	Q = N
	goto G
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP <= 1073741823 {
		goto aE
	}
	C = e
	D = bO
	E = c
	F = f
	goto D
ar:
	cS = m.Env.PyObject_GetAttr(m, g, bw)
	a = m.M
	p = cS
	goto as
I:
	if bD == 0 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if cV != 0 {
		cW = Fn4775(m, c, n)
		a = m.M
		i = cW
		goto J
	}
aF:
	cX = Fn4776(m, c, n)
	a = m.M
	i = cX
	goto J
at:
	c1 = m.Env.PyObject_SetAttr(m, g, bH, i)
	a = m.M
	bJ = c1
	goto au
aE:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP + 1
	C = e
	D = bQ
	E = c
	F = f
	goto D
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bY, b, bZ, R, S, ad, T, b0, b1, t, J, b2, b3, b4, K int32
	var ae, g, b5, af, b6, ag, b7, L, b8, b9, ca, ah, ai, cb, p, aj int32
	var cc, cd, ak, N, al, am, an, ao, ap, ce, U, cf, B, aq, ar, cg int32
	var ch, ci, as, at, au, f, cj, av, ck, aw, cl, cm, x, cn, co, V int32
	var W, ax, ay, az, aA, C, y, aB, aC, cp, cq, aD, u, aE, aF, aG int32
	var aH, aI, aJ, aK, cr, X, cs, D, aL, aM, ct, cu, cv, aN, h, cw int32
	var aO, cx, aP, cy, cz, z, aQ, cA, cB, Y, Z, aR, aS, aT, aU, aV int32
	var E, A, aW, cC, cD, aX, d, aY, aZ, a0, a1, a2, a3, a4, cE, cF int32
	var a5, cG, a6, cH, cI, aa, a7, a8, a9, e, ba, O, bb, cJ, bc, bd int32
	var F, cK, cL, be, bf, bg, bh, bi, bj, bk, bl, bm, n, bn, v, bo int32
	var cM, G, cN, cO, cP, cQ, cR, o, bp, bq, cS, cT, br, cU, cV, cW int32
	var H, ab, bs, bt, bu, cX, cY, bv, c, bw, bx, cZ, c0, c1, c2, by int32
	var bz, w, bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK, bL, bM int32
	var q, r, s, bN, i, j, k, bO, bP, bQ, bR, bS, bT, l, Q, bU int32
	var bV, bW, I int32
	var c3, bX int64
	_, _, _, _ = b4, ca, cK, cY
	ac = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bZ = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == ac {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 103065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 122704
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+122245, b)
	a = m.M
d:
	bW = m.G1
	Fn5788(m, bW+102932, 335, bW+2753)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
p:
	aj = 341
	if p == 0 {
		n = aj
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[63])))
	ak = m.Env.PySequence_Contains(m, p, cd)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak < 0 {
		goto O
	}
	if 1073741823 < N {
		goto q
	}
	al = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if ak != 0 {
		goto P
	}
	am = m.G21
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		l = am
		goto e
	}
	ao = m.G21
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	l = ao
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		I = l
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		I = l
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		I = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = l
	goto f
Q:
	cb = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	p = cb
	goto p
R:
	if t == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
g:
	b5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[62])))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ag == 0 {
		goto Q
	}
	b7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	p = b7
	goto p
n:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	g = K
	goto g
o:
	T = 0
	b0 = m.G1
	b1 = Fn5889(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, b0+103065, T)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 < T {
		goto R
	}
	if l2 != 0 {
		g = t
		goto g
	}
	if t != 0 {
		g = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 103065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122704
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+122245, b+32)
	a = m.M
	goto d
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto o
c:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if i == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if k == 0 {
		l = j
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		l = j
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
b:
	bN = m.G1
	Fn5788(m, bN+102932, r, bN+2753)
	a = m.M
	i = q
	j = 0
	k = s
	goto c
s:
	bM = 0
	q = bM
	r = 346
	s = bM
	goto b
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	bL = m.G1
	Fn5788(m, bL+102932, bH, bL+2753)
	a = m.M
	i = bG
	j = 0
	k = bI
	goto c
v:
	bG = d
	P = o
	bH = 352
	bI = e
	goto t
w:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	q = d
	r = 352
	s = e
	goto b
U:
	cX = m.G5
	cY = Fn5804(m, o, cX, b+64)
	a = m.M
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(bv)
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bv {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cZ = m.G22
	if c == cZ {
		goto y
	}
	c0 = m.G21
	if c == c0 {
		goto y
	}
	c1 = m.G5
	if c != c1 {
		goto V
	}
y:
	c2 = m.G22
	bz = base.B2i32(c == c2)
W:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz == 0 {
		goto X
	}
	if 1073741823 < w {
		goto z
	}
	bA = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
Y:
	i = d
	j = e
	k = e
	goto c
i:
	ab = 352
	bs = m.G1
	Fn5788(m, bs+35365, ab, bs+2753)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		q = d
		r = ab
		s = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu == 0 {
		bF = H
		goto w
	}
	q = d
	r = ab
	s = e
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
Z:
	cM = m.G2
	G = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	o = Fn5915(m, cN, cM+3164, cO, v, cP, cQ, cR)
	a = m.M
	if o == 0 {
		H = v
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+60)))
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(cT)
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	if cS == br {
		goto U
	}
	cU = m.G1
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+54409)
	a = m.M
	goto v
a:
	bn = m.G1
	Fn5788(m, bn+102932, n, bn+2753)
	a = m.M
	l = 0
	goto e
C:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	n = bm
	goto a
j:
	cj = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[63])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aw == 0 {
		goto aa
	}
	cl = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	x = cl
ab:
	if x == 0 {
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G27
	if cn == co {
		goto ad
	}
	C = f
	y = 0
	aB = b + 68
	aC = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	aD = 0
	u = Fn5779(m, C, aB, aC, aD)
	a = m.M
	if y == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if u != 0 {
		goto af
	}
	n = 344
	goto a
O:
	if 1073741823 < N {
		n = aj
		goto a
	}
	at = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	au = 341
	if at == 0 {
		bl = p
		bm = au
		goto C
	}
	n = au
	goto a
P:
	ap = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ce, U, cf)
	a = m.M
	if B == 0 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		f = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	f = B
	goto j
ag:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto F
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, ar, ch)
	a = m.M
	if ci != 0 {
		goto ah
	}
	n = 344
	goto a
F:
	as = Fn5791(m, U)
	a = m.M
	if as != 0 {
		f = as
		goto j
	}
	n = 344
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aa:
	cm = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	x = cm
	goto ab
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi <= 1073741823 {
		goto ai
	}
	n = 344
	goto a
ad:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto G
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	C = V
	y = W
	aB = b + 64
	aC = 3
	goto ae
af:
	aK = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cr, X, cs)
	a = m.M
	if D == 0 {
		goto al
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		h = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	h = D
H:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto am
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	z = cy
an:
	if z != 0 {
		goto ao
	}
	aQ = 0
	bG = aQ
	P = h
	bH = 346
	bI = aQ
	goto t
al:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ap
	}
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aM, cu)
	a = m.M
	if cv == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aN = Fn5791(m, X)
	a = m.M
	if aN == 0 {
		goto s
	}
	h = aN
	goto H
am:
	cz = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	z = cz
	goto an
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G27
	if cA == cB {
		goto aq
	}
	aV = b + 68
	E = h
	A = 0
	aW = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	aX = 0
	d = Fn5779(m, E, aV, aW, aX)
	a = m.M
	if A == aX {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if d != 0 {
		goto as
	}
	a4 = 0
	q = a4
	r = 346
	s = a4
	goto b
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
au:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	aV = b + 64
	E = Y
	A = Z
	aW = 3
	goto ar
as:
	cE = m.G5
	if d == cE {
		goto av
	}
	cF = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[74])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a6 == 0 {
		goto aw
	}
	cH = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	aa = cH
ax:
	if aa != 0 {
		e = aa
		goto m
	}
	q = d
	r = 348
	s = 0
	goto b
m:
	ba = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	if bb < 1 {
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cJ != 16 {
		goto L
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76]))) = bd
	F = *(*int32)(unsafe.Add(a, uint32(bc+951364+bd<<2)+2344))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(F))) = bX
	cK = m.Env.PyObject_Init(m, F, O)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	v = F
	goto A
av:
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		e = a7
		goto m
	}
	a9 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	e = a9
	goto m
aw:
	cI = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	aa = cI
	goto ax
L:
	cL = *(*int32)(unsafe.Add(a, uint32(O)+152))
	be = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, O, 0)
	a = m.M
	if be != 0 {
		v = be
		goto A
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		H = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	H = bh
	goto i
ai:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = 344
	if bj != 0 {
		n = bk
		goto a
	}
	bl = f
	bm = bk
	goto C
ay:
	bC = 352
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		q = d
		r = bC
		s = e
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		q = d
		r = bC
		s = e
		goto b
	}
	bF = c
	goto w
V:
	by = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if by < 0 {
		goto ay
	}
	bz = by
	goto W
X:
	if 1073741823 < w {
		i = d
		j = c
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	if w == 1073741823 {
		i = d
		j = c
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = d
		j = c
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = c
	k = e
	goto c
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, cM, b, cN, aJ, aK, a5, aL, cO, cP, x, af, cQ, cR, cS, ag int32
	var a6, i, aM, cT, a7, a8, a9, ah, cU, cV, cW, ba, bb, ai, bc, bd int32
	var cX, cY, be, cZ, bf, bg, bh, bi, y, bj, bk, c0, c1, aN, aO, bl int32
	var bm, c2, aj, ak, Q, aP, aQ, bn, bo, bp, bq, br, al, j, c, d int32
	var o, g, c3, c4, c5, p, c6, z, bs, bt, e, bu, bv, A, c7, aR int32
	var B, c8, bw, aS, bx, aT, by, c9, C, f, h, bz, bA, da, aU, db int32
	var R, bB, bC, dc, dd, de, bD, l, df, dg, am, aV, bE, bF, bG, bH int32
	var S, bI, bJ, bK, bL, dh, an, bM, bN, bO, bP, T, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, ao, bZ, b0, aW, U, di, D, q, dj, b1, dk int32
	var dl, dm, dn, do, aX, b2, aY, b3, dp, b4, aZ, b5, dq, dr, a0, ds int32
	var ap, b6, aq, b7, b8, b9, ca, cb, cc, ar, cd, ce, cf, cg, ch, ci int32
	var cj, as, ck, cl, cm, cn, at, co, cp, cq, cr, cs, ct, cu, a1, E int32
	var dt, V, W, X, Y, Z, aa, ab, au, av, aw, ax, ay, az, aA, cv int32
	var cw, F, G, r, H, I, J, aB, cx, cy, N, O, K, P, ac, L int32
	var aC, cz, cA, cB, du, aD, aE, aF, aG, aH, a2, a3, cC, s, t, u int32
	var v, w, cD, cE, cF, cG, cH, cI, n, k, aI, cJ, cK, cL, ad, ae int32
	var dv int64
	_, _ = cS, cW
	a4 = 0
	cM = m.G0
	b = cM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	cN = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	if l3 == a4 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 11845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 122704
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, ah+122245, b)
	a = m.M
a:
	cL = m.G1
	Fn5788(m, cL+11806, 780, cL+2753)
	a = m.M
	ad = 0
	ae = b
d:
	m.G0 = ae + 80
	return ad
b:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aI == 0 {
		ad = n
		ae = k
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		ad = n
		ae = k
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cK
	if cK != 0 {
		ad = n
		ae = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ad = n
	ae = k
	goto d
R:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai != 0 {
		goto S
	}
	bc = 0
	F = bc
	G = aM
	r = b
	H = bc
	I = 790
	J = ai
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if aB == 0 {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	N = F
	O = G
	K = r
	P = H
	ac = I
	L = J
e:
	aC = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if aC == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	cB = m.G1
	Fn5788(m, cB+11806, ac, cB+2753)
	a = m.M
	if L != 0 {
		goto T
	}
	s = 0
	t = N
	u = O
	v = K
	w = P
f:
	if u == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if w == 0 {
		n = s
		k = v
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		n = s
		k = v
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		n = s
		k = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = s
	k = v
	goto b
U:
	if x == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
p:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	cT = m.G5
	if i != cT {
		goto R
	}
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		n = a7
		k = b
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	n = a9
	k = b
	goto b
C:
	if l2 != 1 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	i = ag
	goto p
D:
	aL = 0
	cO = m.G1
	cP = Fn5889(m, l3, l1+l2<<2, b+56, aL, b+52, l2, aJ, cO+11845, aL)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cP < aL {
		goto U
	}
	if l2 != 0 {
		i = x
		goto p
	}
	if x != 0 {
		i = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 11845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 122704
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+122245, b+32)
	a = m.M
	goto a
P:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto D
E:
	if 1073741823 < a2 {
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		goto f
	}
	cC = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC
	if cC != 0 {
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = m.G9
	cY = m.G1
	if bd == cX {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	cZ = m.G33
	if bd != cZ {
		goto Y
	}
X:
	bf = m.Env.PyDict_Size(m, i)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		Q = i
		aP = bf
		aQ = 1
		goto F
	}
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + bh
	Q = i
	aP = bf
	aQ = bh
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q != 0 {
		bp = Q
		bq = aP
		br = aQ
		goto G
	}
	bn = 0
Z:
	bo = 0
	N = bo
	O = bo
	K = b
	P = bn
	ac = 791
	L = ai
	goto e
G:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	j = bp
	c = b
	d = al
	o = al
	g = ai
	c3 = bq
	c4 = br
	c5 = b + 60
	p = al
aa:
	c6 = Fn5906(m, j, c3, c+76, c+72, c+68, c4)
	a = m.M
	switch c6 + 1 {
	case 0:
		au = j
		av = o
		aw = p
		ax = c
		ay = d
		az = 791
		aA = g
		goto ab
	case 1:
		goto ac
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aR = c7
ad:
	B = *(*int32)(unsafe.Add(a, uint32(aR)))
	if B == 0 {
		goto ae
	}
	c8 = m.G5
	if B != c8 {
		goto af
	}
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bw != 0 {
		aR = bw
		goto ad
	}
	aS = 0
	C = aS
	f = aS
	h = aS
ag:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bz
	bA = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	db = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, da, aU, db)
	a = m.M
	if R == bz {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		l = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bB + 1
	l = R
H:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G27
	if df == dg {
		goto ai
	}
	S = l
	bI = 0
	bJ = -2147483647
	bK = c5
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	bL = 0
	dh = Fn5779(m, S, bK, bJ, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dh
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T == 0 {
		goto ak
	}
	if d == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bS
	if f == bS {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if h == 0 {
		a1 = T
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		a1 = T
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		E = T
		goto g
	}
	cu = T
al:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a1 = cu
J:
	E = a1
g:
	dt = m.Env.PyDict_SetItem(m, g, z, E)
	a = m.M
	if 0 <= dt {
		d = E
		o = e
		p = z
		goto aa
	}
	V = j
	W = c
	X = E
	Y = 796
	Z = e
	aa = g
	ab = z
h:
	au = V
	av = Z
	aw = ab
	ax = W
	ay = X
	az = Y
	aA = aa
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cv {
		F = av
		G = aw
		r = ax
		H = ay
		I = az
		J = aA
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cw
	if cw != 0 {
		F = av
		G = aw
		r = ax
		H = ay
		I = az
		J = aA
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	G = aw
	r = ax
	H = ay
	I = az
	J = aA
	goto l
K:
	bp = y
	bq = 0
	br = bi
	goto G
Y:
	if be == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bi = 0
	y = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), bi)
	a = m.M
	if y != 0 {
		goto an
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bn = bj
	goto Z
i:
	Q = aj
	aP = ak
	aQ = 0
	goto F
am:
	c2 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	aj = c2
	ak = 0
	goto i
an:
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c0 = m.G29
	if bk == c0 {
		goto K
	}
	c1 = m.G28
	if bk == c1 {
		goto K
	}
	aN = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aO = 0
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		aj = aN
		ak = aO
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		aj = aN
		ak = aO
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aj = aN
	ak = aO
	goto i
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs <= 1073741823 {
		goto ao
	}
	s = g
	t = o
	u = p
	v = c
	w = d
	goto f
af:
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bx + 1
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = by + 1
aq:
	c9 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	f = aT
	h = c9
	goto ag
c:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aW
	U = *(*int32)(unsafe.Add(a, uint32(A)+88))
	di = m.G10
	if U == aW {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = *(*int32)(unsafe.Add(a, uint32(di)))
	if D != q {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aq = U
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
at:
	if d == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = C
	if ar == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if h == 0 {
		E = e
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		E = e
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci == 0 {
		cu = e
		goto al
	}
	E = e
	goto g
ah:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto au
	}
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bC, dd)
	a = m.M
	if de == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bD = Fn5791(m, aU)
	a = m.M
	if bD == 0 {
		goto c
	}
	l = bD
	goto H
ai:
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
av:
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	S = aV
	bI = am
	bJ = 2
	bK = c + 56
	goto aj
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ao == 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b0
	if b0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
j:
	cj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = C
	if as == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	at = 793
	if h == 0 {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	V = j
	W = c
	X = d
	Y = at
	Z = e
	aa = g
	ab = z
	goto h
ar:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if b1&67108864 == 0 {
		goto ax
	}
	dk = Fn5955(m, D, q)
	a = m.M
	a0 = dk
N:
	if a0 == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ap = ds
O:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = b6
	if ap == b6 {
		goto w
	}
	aq = ap
	goto as
ax:
	dl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	if -1 < dm {
		goto k
	}
	if -1 < b1 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if dn&1073741824 == 0 {
		goto k
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if do&64 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aX == 0 {
		goto ay
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if b2 < 1 {
		goto j
	}
	aY = aX + 16
	b3 = b2
az:
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dp == q {
		ap = U
		goto O
	}
	b4 = b3 + -1
	if b4 == 0 {
		goto j
	}
	aY = aY + 4
	b3 = b4
	goto az
k:
	dr = m.Env.PyErr_GivenExceptionMatches(m, D, q)
	a = m.M
	a0 = dr
	goto N
ay:
	aZ = D
aA:
	if aZ == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if b5 != q {
		aZ = b5
		goto aA
	}
	ap = U
	goto O
aB:
	dq = m.G15
	a0 = base.B2i32(q == dq)
	goto N
ao:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	aD = g
	aE = o
	aF = p
	aG = c
	aH = d
	a2 = ct
	a3 = g
	goto E
T:
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = 0
	aE = N
	aF = O
	aG = K
	aH = P
	a2 = du
	a3 = L
	goto E
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cr, b, aD, aE, d, cs, aj, ak, aF, aG, aH, ct, aI, cu, h int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR, i, aS, aT, aU, cv, cw int32
	var c, aV, aW, Q, R, cx, cy, cz, aX, aY, al, aZ, a0, cA, am, S int32
	var G, an, ao, ap, e, a1, a2, a3, cB, a4, cC, cD, cE, a5, cF, cG int32
	var a6, cH, a7, a8, a9, t, ba, bb, cI, cJ, aq, ar, bc, bd, cK, T int32
	var U, H, as, at, k, be, bf, bg, V, W, X, l, n, cL, f, bh int32
	var bi, bj, j, bk, bl, I, bm, bn, bo, bp, bq, br, cM, cN, cO, cP int32
	var o, cQ, cR, bs, bt, bu, cS, cT, bv, bw, cU, au, cV, J, bx, by int32
	var cW, cX, cY, bz, g, bA, bB, bC, bD, cZ, c0, c1, c2, u, av, c3 int32
	var c4, Y, aw, bE, bF, bG, bH, bI, bJ, K, bK, c5, Z, bL, bM, bN int32
	var bO, bP, bQ, L, bR, c6, ax, bS, bT, bU, c7, bV, bW, c8, c9, ay int32
	var az, aA, aB, bX, bY, bZ, B, C, b0, b1, v, w, x, y, z, b2 int32
	var b3, b4, b5, D, E, p, F, N, aa, b6, b7, ab, b8, b9, ca, cb int32
	var cc, da, ac, ad, ae, af, aC, cd, q, r, A, s, ce, cf, cg, ch int32
	var ci, cj, ag, ck, cl, cm, cn, ah, db, dc, dd, co, cp, cq, O int32
	var de int64
	_, _, _ = cz, cE, dd
	ai = 0
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aD = 1
	if aD < l2 {
		goto R
	}
	aE = aD
S:
	d = m.Env.PyTuple_FromArray(m, l1+4, aE+-1)
	a = m.M
	if d == 0 {
		O = ai
		goto c
	}
	cs = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto v
	}
	if l2 == 0 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
T:
	aG = 1
	if l2 < aG {
		goto V
	}
	aH = aG
W:
	ct = m.G1
	aI = 0
	cu = Fn6643(m, l3, l1+l2<<2, b+72, 0, b+68, aH, aj, ct+59381, aI)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu < aI {
		goto X
	}
	if 0 < l2 {
		i = h
		goto h
	}
	aJ = (1 - l2) & 7
	if aJ == 0 {
		aO = l2
		goto Y
	}
	aK = l2
	aL = aJ
Z:
	if h == 0 {
		goto w
	}
	aM = aK + 1
	aN = aL + -1
	if aN != 0 {
		aK = aM
		aL = aN
		goto Z
	}
	aO = aM
Y:
	if uint32(l2+6) < 7 {
		i = h
		goto h
	}
	aP = aO + -1
aa:
	if h == 0 {
		goto w
	}
	aQ = aP + 8
	if aQ != 0 {
		aP = aQ
		goto aa
	}
	i = h
h:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, cw, b+72, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	Q = 0
	D = Q
	E = Q
	p = Q
	F = Q
	N = 132
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cc = m.G1
	Fn6592(m, cc+59355, N, cc+1845)
	a = m.M
	if c != 0 {
		goto ad
	}
	q = D
	r = E
	A = 0
	s = F
e:
	if q == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		O = A
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		O = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = A
c:
	m.G0 = b + 96
	return O
R:
	aE = l2
	goto S
a:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cq = m.G1
	Fn6592(m, cq+59355, 131, cq+1845)
	a = m.M
	O = ai
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 59381
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah + 122704
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ah+122245, b+48)
	a = m.M
	goto a
z:
	if 1073741823 < aC {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	cd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ac
	r = ad
	A = ae
	s = af
	goto e
ac:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		a0 = al
		goto ae
	}
	aZ = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = aZ
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cA {
		goto af
	}
	am = 0
	ay = am
	az = am
	aA = a0
	aB = am
ag:
	if 1073741823 < aA {
		goto A
	}
	bX = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY <= 1073741823 {
		goto ah
	}
	q = ay
	r = az
	A = c
	s = aB
	goto e
X:
	if h == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 59381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 122704
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, R+122245, b)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	i = P
	goto h
V:
	aH = l2
	goto W
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if y == 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = e
	E = v
	p = w
	F = x
	N = z
	goto d
C:
	v = an
	w = 0
	x = ao
	y = b0
	z = b1
	goto f
b:
	v = j
	w = B
	x = f
	y = k
	z = C
	goto f
D:
	B = I
	C = 136
	goto b
af:
	S = 0
	G = S
	an = S
	ao = S
	ap = S
ak:
	e = *(*int32)(unsafe.Add(a, uint32(d+16+ap<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
al:
	if G == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if e != cB {
		goto am
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 19817
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, a4+122409, b+32)
	a = m.M
an:
	b0 = 0
	b1 = 134
	goto C
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e
	az = l
	aA = c9
	aB = n
	goto ag
E:
	bg = ap + 1
	V = an
	W = b + 88
	X = ao
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	l = V
	n = X
ap:
	cL = Fn6669(m, k, be, b+92, b+88, b+84, bf)
	a = m.M
	switch cL + 1 {
	case 0:
		v = l
		w = 0
		x = n
		y = k
		z = 134
		goto f
	case 1:
		goto aq
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == bj {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	bm = 135
	bn = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if bn < I {
		B = I
		C = bm
		goto b
	}
	if bn != 1 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bq == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto F
	}
	cM = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	o = cM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		B = I
		C = bm
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	if cR&536870912 == bu {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&32 == 0 {
		goto t
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cU, au, cV)
	a = m.M
	if J == bv {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	g = J
I:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == 0 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto J
	}
	cZ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	u = cZ
K:
	av = 136
	if u != 0 {
		goto as
	}
	v = j
	w = g
	x = f
	y = k
	z = av
	goto f
L:
	k = t
	be = 0
	bf = 0
	goto E
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G9
	cG = m.G1
	if a5 == cF {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[84])))
	cH = m.G33
	if a5 != cH {
		goto au
	}
at:
	a7 = m.Env.PyDict_Size(m, e)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto av
	}
	H = e
	as = a7
	at = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H != 0 {
		k = H
		be = as
		bf = at
		goto E
	}
	goto an
au:
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto ax
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	b0 = ba
	b1 = 134
	goto C
av:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + a9
	H = e
	as = a7
	at = a9
	goto M
g:
	H = T
	as = U
	at = 0
	goto M
aw:
	cK = m.Env.PyObject_GetIter(m, e)
	a = m.M
	T = cK
	U = 0
	goto g
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = m.G29
	if bb == cI {
		goto L
	}
	cJ = m.G28
	if bb == cJ {
		goto L
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		T = aq
		U = ar
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		T = aq
		U = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = aq
	U = ar
	goto g
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < c8 {
		G = e
		an = l
		ao = n
		ap = bg
		goto ak
	}
	goto ao
ay:
	B = bU
	C = 138
	goto b
t:
	bU = 0
	c7 = m.Env.PyObject_SetItem(m, c, f, j)
	a = m.M
	if bU <= c7 {
		l = j
		n = f
		goto ap
	}
	goto ay
F:
	if bp == 0 {
		goto az
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cN != 0 {
		cO = Fn6595(m, c, f)
		a = m.M
		o = cO
		goto G
	}
az:
	cP = Fn6596(m, c, f)
	a = m.M
	o = cP
	goto G
ar:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aA
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, by, cX)
	a = m.M
	if cY == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bz = Fn6594(m, au)
	a = m.M
	if bz == 0 {
		goto D
	}
	g = bz
	goto I
J:
	if bB == 0 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if c0 != 0 {
		c1 = Fn6595(m, c, f)
		a = m.M
		u = c1
		goto K
	}
aB:
	c2 = Fn6596(m, c, f)
	a = m.M
	u = c2
	goto K
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G27
	if c3 == c4 {
		goto aC
	}
	bI = -2147483646
	bJ = 0
	K = g
	bK = b + 76
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	c5 = Fn6585(m, K, bK, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		goto aE
	}
	B = 0
	C = av
	goto b
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE + 1
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bI = 3
	bJ = Y
	K = aw
	bK = b + 72
	goto aD
aE:
	bR = 0
	c6 = m.Env.PyObject_SetItem(m, c, f, L)
	a = m.M
	if c6 < bR {
		B = bR
		C = av
		goto b
	}
	ax = b + 84
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		V = j
		W = ax
		X = f
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		V = j
		W = ax
		X = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	V = j
	W = ax
	X = f
	goto q
ah:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	ac = ay
	ad = az
	ae = c
	af = aB
	aC = bZ
	goto z
ad:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = D
	ad = E
	ae = 0
	af = F
	aC = da
	goto z
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, aJ, cc, O, aK, ag, aL, ah, aM, cd, ce, ai, aN, aj, aO int32
	var P, cf, cg, ch, ci, cj, aP, ak, al, aQ, ck, aR, aS, am, o, p int32
	var cl, cm, cn, co, aT, h, c, an, v, cp, ao, j, cq, aU, ap, aV int32
	var aq, aW, cr, ar, q, r, as, aX, aY, e, cs, aZ, a0, ct, w, at int32
	var a1, au, a2, a3, a4, a5, x, a6, av, aw, ax, cu, cv, ay, a7, cw int32
	var cx, cy, cz, az, a8, cA, cB, y, a9, Q, z, ba, bb, aA, cC, cD int32
	var f, d, bc, bd, be, cE, cF, cG, R, cH, cI, cJ, bf, s, bg, cK int32
	var cL, cM, bh, bi, cN, cO, S, aB, bj, bk, bl, bm, bn, A, aC, bo int32
	var cP, cQ, t, bp, bq, br, bs, bt, bu, T, bv, bw, aD, bx, by, U int32
	var bz, bA, bB, bC, bD, bE, B, C, aE, aF, D, E, F, G, aG, bF int32
	var bG, bH, bI, V, cR, cS, cT, bJ, aH, cU, bK, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, W, k, H, c6, c7, I, bL, bM, bN, c8 int32
	var c9, J, bO, bP, u, bQ, bR, l, g, X, bS, bT, Y, bU, bV, Z int32
	var bW, bX, bY, bZ, b0, aI, b1, aa, ab, b2, b3, i, n, ac, b4, b5 int32
	var K, ad, da, db, dc, ae, b6, b7, af, b8, b9, ca, L, N int32
	var dd int64
	_, _ = ch, dc
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	dd = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto u
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto v
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 37755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, P+122245, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ca = m.G1
	Fn6726(m, ca+37724, 312, ca+1482)
	a = m.M
	L = b
	N = 0
e:
	m.G0 = L + 96
	return N
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 37755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27185
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+122245, b+32)
	a = m.M
	goto c
N:
	K = o + 2
	goto b
O:
	K = o + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ao = cp
P:
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j == 0 {
		goto Q
	}
	cq = m.G5
	if j != cq {
		goto R
	}
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aU != 0 {
		ao = aU
		goto P
	}
	ap = 0
	ar = ap
	q = ap
	r = ap
S:
	as = 314
	aX = 0
	aY = m.Env.PyObject_Size(m, c)
	a = m.M
	if aY == -1 {
		aE = as
		goto l
	}
	e = m.Env.PyLong_FromSsize_t(m, aY)
	a = m.M
	if e == 0 {
		aE = as
		goto l
	}
	cs = m.G5
	if e == cs {
		goto w
	}
	aZ = 1
	if e == h {
		z = aZ
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = m.G24
	if a0 != ct {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w != at {
		goto U
	}
	x = int32(uint32(w) >> 3)
V:
	if x == 0 {
		z = aZ
		goto g
	}
	if x == 1 {
		goto W
	}
	a6 = x<<2 + 8
	av = h + a6
	aw = x
	ax = e + a6
X:
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(av)))
	ay = cu - cv
	if uint32(aw) < 2 {
		y = ay
		goto x
	}
	a7 = -4
	if ay == 0 {
		av = av + a7
		aw = aw + -1
		ax = ax + a7
		goto X
	}
	y = ay
x:
	if y != 0 {
		goto Y
	}
	z = 1
g:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if z != 0 {
		goto Z
	}
	aA = 315
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[87])))
	f = Fn6722(m, cD)
	a = m.M
	if f == 0 {
		aE = aA
		goto l
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	bc = 0
	B = bc
	C = bc
h:
	D = 316
	E = B
	F = f
	G = C
i:
	aG = D
	bF = E
	bG = 0
	bH = F
	bI = G
ab:
	Fn6709(m, bF)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn6709(m, bG)
	a = m.M
	Fn6709(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	Fn6709(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn6826(m, v, cS)
	a = m.M
	if cT == V {
		l = aG
		g = aX
		goto a
	}
	bJ = m.G1
	Fn6726(m, bJ+37724, aG, bJ+1482)
	a = m.M
	Fn6824(m, v, b+92, b+88, b+84)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G26
	if aH != cU {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		k = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
	k = c
z:
	H = 320
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[88])))
	I = m.Env.PyUnicode_Concat(m, c7, k)
	a = m.M
	if I != 0 {
		goto ad
	}
	l = H
	g = k
a:
	Fn6828(m, v, q, ar, r)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b0 = m.G1
	Fn6726(m, b0+37724, l, b0+1482)
	a = m.M
	aI = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == aI {
		i = b
		n = aI
		goto q
	}
	aa = b1
	ab = aI
ae:
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		i = b
		n = ab
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		i = b
		n = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = b
	n = ab
q:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ac == 0 {
		L = i
		N = n
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		L = i
		N = n
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		L = i
		N = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = i
	N = n
	goto e
A:
	aP = (2 - l2) & 3
	if aP == 0 {
		am = l2
		goto af
	}
	ak = l2
	al = b + 64 + l2<<2
	aQ = aP
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if ck == 0 {
		K = ak
		goto b
	}
	aR = ak + 1
	aS = aQ + -1
	if aS != 0 {
		ak = aR
		al = al + 4
		aQ = aS
		goto ag
	}
	am = aR
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = am
	p = b + 64 + am<<2
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if cl == 0 {
		K = o
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cm != 0 {
		goto ai
	}
	K = o + 1
	goto b
K:
	ci = m.G1
	cj = Fn6817(m, l3, aK, b+72, b+64, l2, O, ci+37755)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto A
u:
	if l2 != 2 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto f
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	cd = m.G1
	ce = Fn6817(m, l3, aK, b+72, b+64, l2, O, cd+37755)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto v
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cn == 0 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if co == 0 {
		goto O
	}
	aT = o + 4
	if aT != 2 {
		o = aT
		p = p + 16
		goto ah
	}
	goto f
R:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aV + 1
an:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
ao:
	cr = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	ar = j
	q = aq
	r = cr
	goto S
l:
	aF = 0
	D = aE
	E = aF
	F = aF
	G = aF
	goto i
j:
	z = int32(uint32(Q^-1) >> 31)
	goto g
W:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = cA - cB
	goto x
B:
	a8 = 0
	if a8 <= az {
		z = az
		goto g
	}
	D = as
	E = 0
	F = a8
	G = e
	goto i
w:
	cy = m.Env.PyObject_RichCompare(m, e, h, int32(5))
	a = m.M
	cz = Fn6724(m, cy)
	a = m.M
	az = cz
	goto B
T:
	cw = m.G25
	if a0 != cw {
		goto w
	}
	cx = Fn6859(m, e, h)
	a = m.M
	az = cx
	goto B
U:
	a1 = 3
	au = w & a1
	a2 = at & a1
	if !(uint32(au) <= uint32(a2)) {
		Q = -1
		goto j
	}
	if !(uint32(a2) <= uint32(au)) {
		Q = 1
		goto j
	}
	a3 = 3
	a4 = int32(uint32(w) >> (uint(a3) % 32))
	a5 = (a4 - int32(uint32(at)>>(uint(a3)%32))) * (1 - au)
	if a5 != 0 {
		Q = a5
		goto j
	}
	x = a4
	goto V
Y:
	if w&2 != 0 {
		goto ap
	}
	a9 = y
aq:
	Q = a9
	goto j
ap:
	a9 = 0 - y
	goto aq
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
ar:
	by = *(*int32)(unsafe.Add(a, uint32(v)+92))
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	if U == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aa = c
	ab = c
	goto ae
aa:
	bd = 0
	be = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	cF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	cG = m.Env.PyDict_SetItem(m, d, cE, cF)
	a = m.M
	if cG < bd {
		B = d
		C = bd
		goto h
	}
	R = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[91])))
	cJ = m.Env.PyDict_SetItem(m, d, cI, h)
	a = m.M
	if cJ < R {
		B = d
		C = R
		goto h
	}
	bf = m.Env.PyObject_Size(m, c)
	a = m.M
	if bf == -1 {
		B = d
		C = R
		goto h
	}
	s = m.Env.PyLong_FromSsize_t(m, bf)
	a = m.M
	if s == 0 {
		B = d
		C = R
		goto h
	}
	bg = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	cM = m.Env.PyDict_SetItem(m, d, cL, s)
	a = m.M
	if !(bg <= cM) {
		aG = 316
		bF = d
		bG = s
		bH = f
		bI = bg
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cO = m.G27
	if cN == cO {
		goto as
	}
	bn = -2147483646
	A = f
	aC = 0
	bo = b + 76
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	t = Fn6723(m, A, bo, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn6709(m, aC)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if t != 0 {
		goto au
	}
	bu = 0
	D = aA
	E = bu
	F = bu
	G = br
	goto i
as:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj + 1
av:
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bn = 3
	A = S
	aC = aB
	bo = b + 72
	goto at
au:
	T = 0
	Fn6759(m, t, T, T, T)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	D = aA
	E = aD
	F = T
	G = aD
	goto i
ac:
	cV = m.G24
	if aH != cV {
		goto ax
	}
	cW = m.G24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = cY
H:
	if W == 0 {
		l = 320
		g = aX
		goto a
	}
	k = W
	goto z
ax:
	cZ = m.G25
	if aH == cZ {
		c0 = m.G25
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)+44))
		c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		W = c2
		goto H
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[94])))
	c5 = m.Env.PyObject_Format(m, c, c4)
	a = m.M
	W = c5
	goto H
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	J = Fn6723(m, c9, b+76, -2147483647)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if J == 0 {
		l = H
		g = bN
		goto a
	}
	u = 0
	Fn6759(m, J, u, u, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		l = H
		g = u
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		l = H
		g = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = H
	g = u
	goto a
}
func Fn7049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, U, bT, B, av, V, aw, W, ax, X, ay, Y, az, bU, bV int32
	var Z, aA, aa, aB, ab, aC, ac, aD, C, bW, bX, bY, bZ, b0, aE, aF int32
	var ad, aG, ae, b1, aH, aI, af, q, r, b2, b3, b4, b5, aJ, aK, b6 int32
	var b7, j, c, ag, aL, b8, b9, ca, cb, aM, cc, cd, d, ce, aN, aO int32
	var cf, cg, t, u, aP, aQ, ah, ai, aR, aS, D, l, n, E, e, aT int32
	var aU, aV, aW, ch, ci, aX, cj, aY, ck, aZ, cl, aj, cm, a0, a1, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s, ak, cy, cz, al, am int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, F, o, a2, a3, g int32
	var h, an, cL, a4, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, G int32
	var a5, a6, k, H, cX, cY, cZ, c0, a7, c1, c2, c3, a8, ao, ap, aq int32
	var ar, a9, v, ba, bb, bc, bd, be, bf, c4, c5, w, bg, bh, bi, bj int32
	var bk, bl, x, I, y, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, f int32
	var i, bw, c6, as, at, au, bx, J, by, bz, p, K, bA, bB, L, bC int32
	var bD, N, bE, bF, O, bG, bH, z, P, c7, c8, c9, Q, bI, bJ, R int32
	var bK, bL, S, bM, bN, T, bO, bP, bQ, A int32
	var bR, da, db int64
	_, _ = bY, c9
	bS = m.G0
	b = bS - 128
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	U = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	da = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	if l3 == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto t
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 26943
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27185
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, C+122245, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bQ = m.G1
	Fn6988(m, bQ+26911, 104, bQ+2097)
	a = m.M
	A = 0
e:
	m.G0 = b + 128
	return A
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 26943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27185
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, P+122245, b+32)
	a = m.M
	goto c
R:
	z = r + 2
	goto b
S:
	z = r + 3
	goto b
f:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aL {
		goto T
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aL + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&16 == 0 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aM == 0 {
		goto x
	}
	cc = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ag, c)
	a = m.M
	d = cc
U:
	ce = m.G5
	if d != 0 {
		goto V
	}
	f = ce
	i = 116
a:
	bw = m.G1
	Fn6988(m, bw+26911, i, bw+2097)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	as = c6
	at = f
	au = 0
W:
	if 1073741823 < as {
		goto y
	}
	bx = as + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	if d == 0 {
		p = au
		goto k
	}
	J = au
X:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		p = J
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		p = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = J
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		A = p
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		A = p
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = p
	goto e
z:
	aE = 0
	aF = (aE - l2) & 3
	if aF == aE {
		af = l2
		goto Y
	}
	ad = b + 64 + l2<<2
	aG = aF
	ae = l2
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b1 == 0 {
		z = ae
		goto b
	}
	aH = ae + 1
	aI = aG + -1
	if aI != 0 {
		ad = ad + 4
		aG = aI
		ae = aH
		goto Z
	}
	af = aH
Y:
	if uint32(l2+-1) < 3 {
		goto f
	}
	q = b + 64 + af<<2
	r = af
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2 == 0 {
		z = r
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b3 != 0 {
		goto ab
	}
	z = r + 1
	goto b
O:
	bZ = m.G1
	b0 = Fn7028(m, l3, av, b+96, b+64, l2, B, bZ+26943)
	a = m.M
	if b0 < 0 {
		goto c
	}
	goto z
t:
	if l2 != 4 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bU = m.G1
	bV = Fn7028(m, l3, av, b+96, b+64, l2, B, bU+26943)
	a = m.M
	if bV < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto z
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto v
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto w
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b4 == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b5 == 0 {
		goto S
	}
	aJ = 4
	aK = r + aJ
	if aK != aJ {
		q = q + 16
		r = aK
		goto aa
	}
	goto f
x:
	cd = m.Env.PyObject_GetAttr(m, ag, c)
	a = m.M
	d = cd
	goto U
V:
	aN = m.G5
	if d == aN {
		o = aN
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G27
	if cf == cg {
		goto al
	}
	D = b + 100
	l = 0
	n = d
	E = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	e = Fn6987(m, n, D, E)
	a = m.M
	if l == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	ch = m.G5
	if e != 0 {
		goto am
	}
	f = ch
	i = 119
	goto a
B:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	f = e
	i = bu
	goto a
C:
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	if x == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bq = 122
	if y == 0 {
		f = e
		i = bq
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		f = e
		i = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	bt = 122
	if bs != 0 {
		f = e
		i = bt
		goto a
	}
	bu = bt
	bv = y
	goto B
s:
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = Fn7050(m, b+96, c1+c2+c3+52, a8<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a8)>>(uint(aq)%32))&ar|(a7<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a7)>>(uint(aq)%32))&ar)|(a9<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a9)>>(uint(aq)%32))&ar))
	a = m.M
	if v == 0 {
		x = g
		I = h
		y = k
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	w = Fn6987(m, c5, b+92, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bi = 121
	if w == 0 {
		f = e
		i = bi
		goto a
	}
	Fn7051(m, w)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		f = e
		i = bi
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	bl = 121
	if bk != 0 {
		f = e
		i = bl
		goto a
	}
	bu = bl
	bv = w
	goto B
I:
	x = a5
	I = a6
	y = 0
	goto C
g:
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G26
	if an != cL {
		goto an
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		k = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a4 + 1
	k = j
	goto s
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		J = o
		goto X
	}
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	as = a3
	at = o
	au = o
	goto W
al:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
ap:
	ah = 2
	ai = b + 96
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		D = ai
		l = u
		n = t
		E = ah
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		D = ai
		l = u
		n = t
		E = ah
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ai
	l = u
	n = t
	E = ah
	goto p
am:
	ci = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aX {
		goto J
	}
	cj = m.G5
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = aY
	if aY != 0 {
		goto J
	}
	ck = m.G5
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
J:
	aZ = m.G5
	if e == aZ {
		o = aZ
		goto o
	}
	cl = m.Env.PyObject_IsInstance(m, e, j)
	a = m.M
	switch cl + 1 {
	case 0:
		f = e
		i = 120
		goto a
	case 1:
	default:
		o = e
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G26
	if aj != cm {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 <= 1073741823 {
		goto ar
	}
	g = c
	h = c
	goto g
as:
	cA = m.G24
	if ak != cA {
		goto at
	}
	cB = m.G24
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = cD
K:
	if F != 0 {
		g = F
		h = s
		goto g
	}
	a5 = 0
	a6 = s
	goto I
L:
	if 1073741823 < am {
		g = c
		h = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	g = c
	h = al
	goto g
aq:
	cn = m.G24
	if aj != cn {
		goto au
	}
	co = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = cq
M:
	if s != 0 {
		goto av
	}
	f = e
	i = 122
	goto a
ar:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	al = c
	am = a1
	goto L
au:
	cr = m.G25
	if aj == cr {
		cs = m.G25
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = cu
		goto M
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	s = cx
	goto M
av:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G26
	if ak != cy {
		goto as
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	al = s
	am = cz
	goto L
at:
	cE = m.G25
	if ak == cE {
		cF = m.G25
		cG = *(*int32)(unsafe.Add(a, uint32(cF)+44))
		cH = m.T0[cG].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = cH
		goto K
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[102])))
	cK = m.Env.PyObject_Format(m, c, cJ)
	a = m.M
	F = cK
	goto K
an:
	cM = m.G24
	if an != cM {
		goto aw
	}
	cN = m.G24
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = cP
N:
	if G != 0 {
		k = G
		goto s
	}
	a5 = g
	a6 = h
	goto I
aw:
	cQ = m.G25
	if an == cQ {
		cR = m.G25
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
		cT = m.T0[cS].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		G = cT
		goto N
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[102])))
	cW = m.Env.PyObject_Format(m, j, cV)
	a = m.M
	G = cW
	goto N
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var v, b, w, x, l, f, g, d, e, n, o, h, i, y, p, q int32
	var z, j, r, k, s, A, B, C, t, u, D, E, F, G, H, c int32
	_ = F
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if x&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	z = Fn7425(m, e, l2, f, b+12)
	a = m.M
	switch z + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	C = m.Env.PyDict_SetItem(m, l3, e, B)
	a = m.M
	if C == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn7426(m, l0, l2, l3, l4, l5)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55929
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, u+122660, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l7 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+A<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn7427(m, l0, l2, l4, l5, l6, l7)
	a = m.M
	c = H
	goto b
}
func Fn7619(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, K, L, b7, N, O, c, P, Q, b8, R, S, d, T, U, b9 int32
	var V, W, e, X, Y, ca, Z, aa, f, ab, ac, cb, ad, ae, g, af int32
	var ag, cc, ah, ai, h, aj, ak, cd, al, am, i, an, ao, ce, ap, aq int32
	var j, ar, as, cf, at, au, k, av, aw, cg, ax, ay, l, az, aA, ch int32
	var aB, aC, n, aD, aE, ci, aF, aG, o, aH, aI, cj, aJ, aK, p, aL int32
	var aM, ck, aN, aO, q, aP, aQ, cl, aR, aS, r, aT, aU, cm, aV, aW int32
	var s, aX, aY, cn, aZ, a0, t, a1, a2, co, a3, a4, u, a5, a6, cp int32
	var a7, a8, v, a9, ba, cq, bb, bc, w, bd, be, cr, bf, bg, x, bh int32
	var bi, cs, bj, bk, y, bl, bm, ct, bn, bo, z, bp, bq, cu, br, bs int32
	var A, bt, bu, cv, bv, bw, B, bx, by, cw, bz, bA, C, bB, bC, cx int32
	var bD, bE, D, bF, bG, cy, bH, bI, E, bJ, bK, cz, bL, bM, F, bN int32
	var bO, cA, bP, bQ, G, bR, bS, cB, bT, bU, H, bV, bW, cC, bX, bY int32
	var I, bZ, b0, cD, b1, b2, J, b3, b4, cE, b5, b6 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		b7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b7))) = L + 1
	}
	if b == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		b8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b8))) = Q + 1
	}
	if c == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		b9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b9))) = U + 1
	}
	if d == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		ca = m.G5
		*(*int32)(unsafe.Add(a, uint32(ca))) = Y + 1
	}
	if e == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		cb = m.G5
		*(*int32)(unsafe.Add(a, uint32(cb))) = ac + 1
	}
	if f == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		cc = m.G5
		*(*int32)(unsafe.Add(a, uint32(cc))) = ag + 1
	}
	if g == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		cd = m.G5
		*(*int32)(unsafe.Add(a, uint32(cd))) = ak + 1
	}
	if h == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		ce = m.G5
		*(*int32)(unsafe.Add(a, uint32(ce))) = ao + 1
	}
	if i == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		cf = m.G5
		*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
	}
	if j == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
	} else {
		cg = m.G5
		*(*int32)(unsafe.Add(a, uint32(cg))) = aw + 1
	}
	if k == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ay
			if ay != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
	}
	if l == 0 {
	} else {
		aB = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aC
			if aC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = aE + 1
	}
	if n == 0 {
	} else {
		aF = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aG
			if aG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = aI + 1
	}
	if o == 0 {
	} else {
		aJ = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aJ {
		} else {
			aK = aJ + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aK
			if aK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = aM + 1
	}
	if p == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aN {
		} else {
			aO = aN + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aO
			if aO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = aQ + 1
	}
	if q == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aR {
		} else {
			aS = aR + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aS
			if aS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = aU + 1
	}
	if r == 0 {
	} else {
		aV = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aV {
		} else {
			aW = aV + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aW
			if aW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = aY + 1
	}
	if s == 0 {
	} else {
		aZ = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aZ {
		} else {
			a0 = aZ + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = a0
			if a0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
	}
	if t == 0 {
	} else {
		a3 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a3 {
		} else {
			a4 = a3 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a4
			if a4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = a6 + 1
	}
	if u == 0 {
	} else {
		a7 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a7 {
		} else {
			a8 = a7 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a8
			if a8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = ba + 1
	}
	if v == 0 {
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < bb {
		} else {
			bc = bb + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bc
			if bc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = be + 1
	}
	if w == 0 {
	} else {
		bf = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < bf {
		} else {
			bg = bf + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bg
			if bg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = bi + 1
	}
	if x == 0 {
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bj {
		} else {
			bk = bj + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bk
			if bk != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = bm + 1
	}
	if y == 0 {
	} else {
		bn = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bn {
		} else {
			bo = bn + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bo
			if bo != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = bq + 1
	}
	if z == 0 {
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < br {
		} else {
			bs = br + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bs
			if bs != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = bu + 1
	}
	if A == 0 {
	} else {
		bv = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bv {
		} else {
			bw = bv + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bw
			if bw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = by + 1
	}
	if B == 0 {
	} else {
		bz = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bz {
		} else {
			bA = bz + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bA
			if bA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = bC + 1
	}
	if C == 0 {
	} else {
		bD = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bD {
		} else {
			bE = bD + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bE
			if bE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = bG + 1
	}
	if D == 0 {
	} else {
		bH = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bH {
		} else {
			bI = bH + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bI
			if bI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
	} else {
		cz = m.G5
		*(*int32)(unsafe.Add(a, uint32(cz))) = bK + 1
	}
	if E == 0 {
	} else {
		bL = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bL {
		} else {
			bM = bL + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bM
			if bM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
	} else {
		cA = m.G5
		*(*int32)(unsafe.Add(a, uint32(cA))) = bO + 1
	}
	if F == 0 {
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bP {
		} else {
			bQ = bP + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bQ
			if bQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
	} else {
		cB = m.G5
		*(*int32)(unsafe.Add(a, uint32(cB))) = bS + 1
	}
	if G == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bT {
		} else {
			bU = bT + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bU
			if bU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
	} else {
		cC = m.G5
		*(*int32)(unsafe.Add(a, uint32(cC))) = bW + 1
	}
	if H == 0 {
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bX {
		} else {
			bY = bX + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = bY
			if bY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
	} else {
		cD = m.G5
		*(*int32)(unsafe.Add(a, uint32(cD))) = b0 + 1
	}
	if I == 0 {
	} else {
		b1 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b1 {
		} else {
			b2 = b1 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b2
			if b2 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
	} else {
		cE = m.G5
		*(*int32)(unsafe.Add(a, uint32(cE))) = b4 + 1
	}
	if J == 0 {
	} else {
		b5 = *(*int32)(unsafe.Add(a, uint32(J)))
		if 1073741823 < b5 {
		} else {
			b6 = b5 + -1
			*(*int32)(unsafe.Add(a, uint32(J))) = b6
			if b6 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, J)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b1, b, n, R, S, ab, b2, b3, ac, b4, ad, b5, ae, af, ag int32
	var b6, ah, b7, ai, aj, ak, b8, al, b9, am, an, ao, ca, ap, cb, aq int32
	var ar, as, cc, at, cd, au, av, aw, ce, ax, cf, ay, az, cg, aA, aB int32
	var T, ch, ci, cj, ck, u, cl, cm, cn, v, co, cp, cq, c, aC, aD int32
	var cr, U, cs, o, aE, aF, ct, cu, cv, aG, d, cw, aH, cx, aI, cy int32
	var cz, e, aJ, aK, aL, cA, cB, V, W, aM, aN, aO, aP, h, f, aQ int32
	var aR, cC, g, aS, p, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cD, cE int32
	var X, Y, a2, a3, a4, a5, i, q, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, Z, j, k, l, bf, bg, bh, bi, bj, bk, w, bl, bm, r, bn int32
	var s, x, bo, bp, y, bq, br, z, bs, bt, A, bu, bv, B, bw, bx int32
	var C, by, bz, D, bA, bB, E, bC, bD, F, bE, bF, bG, bH, cF, cG int32
	var cH, cI, cJ, G, bI, bJ, H, bK, bL, I, bM, bN, J, bO, bP, K int32
	var bQ, bR, L, bS, bT, N, bU, bV, O, bW, bX, P, bY, bZ, b0, t int32
	var Q, cK, cL, cM, cN, cO int64
	_, _, _, _ = ck, cn, cq, cJ
	aa = 0
	b1 = m.G0
	b = b1 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	n = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	if l3 == aa {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto a
	}
	if R == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 122704
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, u+122245, b+16)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if J == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if K == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if L == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if N == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if O == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if P == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	b0 = m.G1
	Fn8389(m, b0+68616, 303, b0+1881)
	a = m.M
	t = 0
c:
	m.G0 = b + 192
	return t
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
A:
	bH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bG)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bH+107563, b+80)
	a = m.M
	goto a
O:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
P:
	aD = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cr, U, cs)
	a = m.M
	if o == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		d = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	d = o
B:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[111])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto R
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	e = cy
S:
	if e != 0 {
		goto T
	}
	aJ = 0
	j = aJ
	k = d
	l = aJ
C:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if l == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	w = 332
	if j == 0 {
		r = w
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		r = w
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		r = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = w
d:
	bn = m.G1
	Fn8389(m, bn+68616, r, bn+1881)
	a = m.M
	s = 0
U:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if B == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if C == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if D == 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if E == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if F == 0 {
		t = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		t = s
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = s
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 122704
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, v+122245, b+48)
	a = m.M
	goto a
y:
	if l2 != 1 {
		goto N
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 68643
	ch = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+107563, b)
	a = m.M
	goto a
z:
	b2 = m.G1
	b3 = Fn8446(m, l3, l1+l2<<2, b+96, b+144, l2, R, b2+68643)
	a = m.M
	if b3 < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ac != 0 {
		af = ac
		goto W
	}
	b4 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ad {
		goto X
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = ae
W:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ag != 0 {
		aj = ag
		goto Y
	}
	b6 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ah {
		goto Z
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ah + 1
Z:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = ai
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ak != 0 {
		an = ak
		goto aa
	}
	b8 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < al {
		goto ab
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	an = am
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ao != 0 {
		ar = ao
		goto ac
	}
	ca = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ap {
		goto ad
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ap + 1
ad:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = aq
ac:
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if as != 0 {
		av = as
		goto ae
	}
	cc = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < at {
		goto af
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	av = au
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw != 0 {
		az = aw
		goto ag
	}
	ce = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ax {
		goto ah
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	az = ay
ag:
	if l2 != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cg == 0 {
		goto V
	}
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aA != 0 {
		goto aj
	}
	bG = b + 96 | 4
	goto A
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto z
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB != 0 {
		goto O
	}
	bG = b + 96 | 8
	goto A
E:
	Z = 0
	j = Z
	k = Z
	l = Z
	goto C
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto al
	}
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aF, cu)
	a = m.M
	if cv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aG = Fn8392(m, U)
	a = m.M
	if aG == 0 {
		goto E
	}
	d = aG
	goto B
R:
	cz = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	e = cz
	goto S
T:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G27
	if cA == cB {
		goto am
	}
	h = e
	f = 0
	aQ = b + 96 | 4
	aR = -2147483648
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cC = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[112])))
	if g == 0 {
		a0 = h
		a1 = f
		goto ao
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
ap:
	p = m.Env.PyObject_Vectorcall(m, h, aQ, aR, g)
	a = m.M
	if f == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if p != 0 {
		goto aq
	}
	aZ = 0
	a0 = aZ
	a1 = aZ
ao:
	j = a0
	k = 0
	l = a1
	goto C
am:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
as:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	h = V
	f = W
	aQ = b + 96
	aR = 1
	goto an
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G27
	if cD == cE {
		goto at
	}
	i = 0
	q = c
	a6 = b + 100
	a7 = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	a8 = Fn8382(m, q, a6, a7)
	a = m.M
	if i == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if a8 != 0 {
		s = a8
		goto U
	}
	r = 331
	goto d
at:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	i = Y
	q = X
	a6 = b + 96
	a7 = 2
	goto au
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, p, ca, P, ak, cb, cc, k, cd, al, ce, am, Q, an, cf int32
	var ao, cg, ap, R, aq, ch, ar, ci, as, S, at, cj, au, ck, av, T int32
	var aw, cl, ax, cm, ay, U, az, cn, aA, co, aB, V, aC, cp, aD, cq int32
	var aE, W, aF, cr, aG, cs, aH, ct, c, cu, aI, cv, aJ, cw, aK, cx int32
	var aL, cy, aM, cz, aN, cA, aO, cB, f, x, cC, cD, cE, aP, aQ, y int32
	var aR, aS, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ, a0, D, a1 int32
	var a2, E, a3, a4, a5, X, Y, Z, aa, ab, ac, ad, ae, a6, cF, af int32
	var cG, q, a7, a8, cH, cI, cJ, a9, d, ba, cK, ag, cL, r, bb, bc int32
	var cM, cN, cO, bd, g, cP, cQ, ah, ai, be, bf, bg, bh, h, l, bi int32
	var bj, cR, i, bk, aj, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, e int32
	var cS, bv, cT, cU, bw, bx, by, bz, cV, cW, cX, cY, n, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, s, t, u, v, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, o, bS, j, F, bT, bU, G, bV, bW, H, bX, bY, I int32
	var bZ, b0, J, b1, b2, K, b3, b4, L, b5, b6, N, b7, b8, w int32
	var O, cZ, c0, c1, c2 int64
	_ = cE
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	p = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cZ = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P <= -1 {
		goto a
	}
	if P == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	ak = 0
	cb = m.G1
	cc = Fn8994(m, l3, l1+l2<<2, b+64, b+32, ak, P, cb+27415)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cc < ak {
		goto L
	}
	if k != 0 {
		Q = k
		goto M
	}
	cd = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < al {
		goto N
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = al + 1
N:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	Q = am
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		R = an
		goto O
	}
	cf = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ao {
		goto P
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = ao + 1
P:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	R = ap
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		S = aq
		goto Q
	}
	ch = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ar {
		goto R
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ar + 1
R:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	S = as
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		T = at
		goto S
	}
	cj = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < au {
		goto T
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	T = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		U = aw
		goto U
	}
	cl = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ax {
		goto V
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	U = ay
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		V = az
		goto W
	}
	cn = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aA {
		goto X
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	V = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		W = aC
		goto Y
	}
	cp = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	W = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		X = aF
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		goto x
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aa
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aa:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	X = aH
	Y = Q
	Z = R
	aa = S
	ab = T
	ac = U
	ad = V
	ae = W
x:
	a6 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[118])))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[119])))
	cG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cF, af, cG)
	a = m.M
	if q == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		d = q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
	d = q
y:
	ba = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[118])))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ag, cL)
	a = m.M
	if r == 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		g = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	g = r
z:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G27
	if cP == cQ {
		goto ad
	}
	h = 0
	l = g
	bi = b + 64 | 4
	bj = -2147483648
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cR = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[121])))
	if i == 0 {
		bs = h
		bt = l
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bk + 1
ag:
	aj = m.Env.PyObject_Vectorcall(m, l, bi, bj, i)
	a = m.M
	if h == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aj != 0 {
		goto ah
	}
	br = 0
	bs = br
	bt = br
af:
	bE = bs
	bF = bt
	bG = 831
ai:
	s = bE
	t = bF
	u = 0
	v = bG
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if u == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if t == 0 {
		o = v
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		o = v
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		o = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = v
b:
	bS = m.G1
	Fn8890(m, bS+27400, o, bS+2197)
	a = m.M
	j = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		w = j
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		w = j
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		w = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = j
c:
	m.G0 = b + 112
	return w
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	a5 = m.G1
	Fn8890(m, a5+27400, 759, a5+2197)
	a = m.M
	w = 0
	goto c
L:
	if k == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 27415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, x+122245, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	ct = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(ct)))
	if c < 1073741824 {
		goto ak
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
al:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
am:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
an:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
ao:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
ap:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
aq:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
D:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
	ae = f
	goto x
ar:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if c == 1073741817 {
		goto D
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = c + 8
	goto D
as:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if c < 1073741818 {
		goto ar
	}
	goto aq
at:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if c != 1073741819 {
		goto as
	}
	goto ap
au:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if c < 1073741820 {
		goto at
	}
	goto ao
av:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	if c != 1073741821 {
		goto au
	}
	goto an
aw:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	if c < 1073741822 {
		goto av
	}
	goto am
ak:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if c != 1073741823 {
		goto aw
	}
	goto al
ab:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto E
	}
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a8, cI)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	o = 829
	goto b
E:
	a9 = Fn8893(m, af)
	a = m.M
	if a9 != 0 {
		d = a9
		goto y
	}
	o = 829
	goto b
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
F:
	bJ = 0
	s = bJ
	t = bJ
	u = bH
	v = bI
	goto aj
G:
	bH = 0
	bI = 831
	goto F
ac:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ay
	}
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bc, cN)
	a = m.M
	if cO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bd = Fn8893(m, ag)
	a = m.M
	if bd == 0 {
		goto G
	}
	g = bd
	goto z
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	h = ai
	l = ah
	bi = b + 64
	bj = 1
	goto ae
ah:
	bu = 829
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		bH = aj
		bI = bu
		goto F
	}
	cS = m.G26
	bv = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bv {
		goto aB
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = bv + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	cU = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cU
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz == 0 {
		goto I
	}
	cV = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = cV
J:
	if n != 0 {
		goto aC
	}
	bE = 0
	bF = e
	bG = bu
	goto ai
I:
	if bx == 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if cW != 0 {
		cX = Fn8898(m, d, e)
		a = m.M
		n = cX
		goto J
	}
aD:
	cY = Fn8899(m, d, e)
	a = m.M
	n = cY
	goto J
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		j = n
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = n
	goto g
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, X, ci, Y, Z, am, cj, ck, an, cl, ao, cm, ap, aq, ar int32
	var cn, as, co, at, au, av, cp, aw, cq, ax, ay, cr, G, cs, ct, cu int32
	var H, az, aA, aa, aB, cv, w, cw, aC, cx, aD, cy, ab, cz, I, cA int32
	var cB, cC, J, aE, aF, K, aG, aH, L, aI, aJ, aK, cD, cE, ac, cF int32
	var cG, j, cH, cI, ad, ae, aL, aM, aN, aO, p, aP, x, aQ, af, cJ int32
	var cK, q, aR, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var N, e, a4, a5, a6, cL, ag, cM, C, a7, a8, cN, cO, cP, a9, c int32
	var cQ, ba, bb, bc, bd, cR, cS, cT, cU, cV, cW, cX, f, ah, be, bf int32
	var cY, ai, cZ, D, bg, bh, c0, c1, c2, bi, i, c3, bj, c4, bk, c5 int32
	var c6, d, bl, bm, c7, c8, c9, da, bn, bo, bp, bq, br, bs, y, db int32
	var dc, aj, ak, bt, bu, bv, bw, bx, z, E, by, al, bz, bA, bB, bC int32
	var bD, bE, bF, bG, g, bH, bI, bJ, bK, dd, de, df, dg, A, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, k, l, n, o, bU, bV, bW, O, P int32
	var Q, R, S, bX, bY, r, s, t, u, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, h, b7, v, T, b8, b9, U, ca, cb, V, cc, cd, W, ce, cf int32
	var F int32
	var cg, dh, di int64
	_, _ = cu, cC
	ch = m.G0
	b = ch - 112
	m.G0 = b
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	X = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dh = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto g
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 6715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122704
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+122245, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aK = m.G1
	Fn8890(m, aK+6700, 887, aK+2197)
	a = m.M
	F = 0
d:
	m.G0 = b + 112
	return F
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		F = v
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		F = v
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		F = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = v
	goto d
a:
	b7 = m.G1
	Fn8890(m, b7+6700, h, b7+2197)
	a = m.M
	v = 0
	goto e
t:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	h = b5
	goto a
f:
	if r == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		h = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		h = t
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		h = t
		goto a
	}
	b5 = t
	b6 = u
	goto t
u:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		r = O
		s = P
		t = Q
		u = R
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		r = O
		s = P
		t = Q
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	r = O
	s = P
	t = Q
	u = R
	goto f
v:
	a6 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[118])))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[119])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ag, cM)
	a = m.M
	if C == 0 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
	c = C
w:
	cQ = m.G28
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto x
	}
	cR = m.G28
	cS = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, cR, N)
	a = m.M
	f = cS
y:
	ah = 0
	if f != 0 {
		goto U
	}
	be = 0
	bM = ah
	bN = be
	bO = be
V:
	k = bM
	l = bN
	n = bO
	o = 0
b:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bW = 916
	if o == 0 {
		r = k
		s = l
		t = bW
		u = n
		goto f
	}
	O = k
	P = l
	Q = bW
	R = n
	S = o
	goto u
A:
	cD = m.G5
	if ay != cD {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = cE
	e = aq
	a4 = au
	a5 = b + 68
	goto v
r:
	if l2 != 1 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	cv = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	if w < 1073741824 {
		goto Y
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cw
Z:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
B:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = cz
	e = ab
	a4 = ab
	a5 = b + 68
	goto v
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
s:
	cj = m.G1
	ck = Fn8994(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cj+6715)
	a = m.M
	if ck < 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an != 0 {
		aq = an
		goto aa
	}
	cl = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ao {
		goto ab
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ao + 1
ab:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = ap
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar != 0 {
		au = ar
		goto ac
	}
	cn = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < as {
		goto ad
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = as + 1
ad:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = at
ac:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		ay = av
		goto ae
	}
	cp = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aw {
		goto af
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aw + 1
af:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ay = ax
ae:
	if l2 != 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cr != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 6715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122704
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, G+122245, b+32)
	a = m.M
	goto g
R:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	goto s
ah:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	if 1073741821 < w {
		goto B
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = w + 3
	goto B
Y:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if w != 1073741823 {
		goto ah
	}
	goto Z
W:
	ac = 909
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[125])))
	j = Fn8875(m, cG)
	a = m.M
	if j == 0 {
		h = ac
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = m.G27
	if cH == cI {
		goto ai
	}
	p = 0
	aP = b + 68
	x = j
	aQ = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	af = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[128])))
	if q == 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
al:
	B = m.Env.PyObject_Vectorcall(m, x, aP, aQ, q)
	a = m.M
	Fn8862(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if B == 0 {
		h = ac
		goto a
	}
	aW = 0
	Fn8931(m, B, aW, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		h = ac
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	aZ = 909
	if aY != 0 {
		h = aZ
		goto a
	}
	b5 = aZ
	b6 = B
	goto t
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
am:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	p = ae
	aP = b + 64
	x = ad
	aQ = 2
	goto aj
ak:
	a0 = 0
	if p == a0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	a3 = 0
	O = a3
	P = a3
	Q = 909
	R = a0
	S = x
	goto u
T:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto F
	}
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a8, cO)
	a = m.M
	if cP != 0 {
		goto ao
	}
	h = 916
	goto a
F:
	a9 = Fn8893(m, ag)
	a = m.M
	if a9 != 0 {
		c = a9
		goto w
	}
	h = 916
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
x:
	if bb == 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cT != 0 {
		cU = m.G28
		cV = Fn8898(m, cU, N)
		a = m.M
		f = cV
		goto y
	}
ap:
	cW = m.G28
	cX = Fn8899(m, cW, N)
	a = m.M
	f = cX
	goto y
G:
	bT = 0
	k = ah
	l = bT
	n = bT
	o = f
	goto b
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		v = A
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		v = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = A
	goto e
U:
	bf = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[129])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ai, cZ)
	a = m.M
	if D == 0 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		i = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + 1
	i = D
I:
	c3 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[130])))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bk == 0 {
		goto as
	}
	c5 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, i, bj)
	a = m.M
	d = c5
at:
	if d != 0 {
		goto au
	}
	k = ah
	l = i
	n = 0
	o = f
	goto b
ar:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto av
	}
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bh, c1)
	a = m.M
	if c2 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bi = Fn8893(m, ai)
	a = m.M
	if bi == 0 {
		goto G
	}
	i = bi
	goto I
as:
	c6 = m.Env.PyObject_GetAttr(m, i, bj)
	a = m.M
	d = c6
	goto at
au:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	c7 = m.G22
	if e == c7 {
		goto K
	}
	c8 = m.G21
	if e == c8 {
		goto K
	}
	c9 = m.G5
	if e != c9 {
		goto aw
	}
K:
	da = m.G22
	bp = base.B2i32(e == da)
ax:
	if bp == 0 {
		goto ay
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		y = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
	y = e
L:
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = m.G27
	if db == dc {
		goto az
	}
	bx = -2147483646
	z = 0
	E = d
	by = a5
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	al = Fn8876(m, E, by, bx)
	a = m.M
	if z == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	bF = 0
	if al != 0 {
		goto aB
	}
	bG = 0
	k = bG
	l = bF
	n = bG
	o = f
	goto b
aw:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bn <= bo {
		bp = bo
		goto ax
	}
	k = bn
	l = 0
	n = d
	o = f
	goto b
ay:
	br = 0
	bs = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if bs != 0 {
		y = bs
		goto L
	}
	k = br
	l = 0
	n = d
	o = f
	goto b
az:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bx = 3
	z = ak
	E = aj
	by = b + 64
	goto aA
aB:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		k = al
		l = bF
		n = 0
		o = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+56))
	if bJ == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto P
	}
	dd = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	A = dd
Q:
	if A != 0 {
		goto aq
	}
	bL = 0
	bM = bL
	bN = bL
	bO = g
	goto V
P:
	if bI == 0 {
		goto aE
	}
	de = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if de != 0 {
		df = Fn8898(m, c, g)
		a = m.M
		A = df
		goto Q
	}
aE:
	dg = Fn8899(m, c, g)
	a = m.M
	A = dg
	goto Q
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, ay, b6, J, az, ad, aA, ae, aB, b7, b8, af, aC, ag, aD int32
	var K, b9, ca, cb, cc, cd, aE, ah, ai, aF, ce, aG, aH, aj, w, x int32
	var cf, cg, ch, ci, aI, k, L, N, cj, ak, r, ck, aJ, al, aK, am int32
	var aL, cl, y, i, j, cm, aM, cn, aN, co, cp, c, aO, aP, cq, cr int32
	var d, aQ, aR, aS, aT, aU, aV, aW, cs, ct, cu, cv, z, aX, aY, aZ int32
	var a0, an, a1, a2, a3, a4, a5, a6, ao, a7, a8, a9, ba, bb, bc, l int32
	var bd, cw, O, s, n, cx, be, cy, cz, cA, cB, cC, ap, bf, bg, aq int32
	var cD, bh, ar, bi, cE, cF, as, P, cG, at, cH, B, bj, bk, cI, cJ int32
	var cK, bl, e, au, t, bm, cL, cM, cN, cO, cP, C, D, bn, bo, av int32
	var aw, bp, bq, u, o, Q, R, br, cQ, cR, E, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, f, g, h, bC, S, bD, bE, bF, bG, bH, bI int32
	var F, T, bJ, bK, p, A, q, G, U, bL, bM, V, bN, bO, bP, bQ int32
	var bR, bS, bT, ax, W, X, bU, bV, v, Y, bW, bX, Z, bY, bZ, H int32
	var aa, cS, cT, cU, ab, b0, b1, ac, b2, b3, b4, I int32
	var cV int64
	_, _ = cb, cU
	b5 = m.G0
	b = b5 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	cV = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	if l3 == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto A
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto B
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 45579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+122245, b)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	b4 = m.G1
	Fn8890(m, b4+45555, 2213, b4+2197)
	a = m.M
	I = 0
e:
	m.G0 = b + 96
	return I
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 45579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, aa+122245, b+32)
	a = m.M
	goto c
S:
	H = w + 2
	goto b
T:
	H = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ak = cj
U:
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		goto V
	}
	ck = m.G5
	if r != ck {
		goto W
	}
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aJ != 0 {
		ak = aJ
		goto U
	}
	al = 0
	y = al
	i = al
	j = al
X:
	cm = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aN == 0 {
		goto Y
	}
	co = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, L, aM)
	a = m.M
	c = co
Z:
	if c != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	bd = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cw = m.G39
	O = 2226
	if bd != 0 {
		goto ab
	}
	f = 0
	g = l
	h = O
a:
	bC = *(*int32)(unsafe.Add(a, uint32(N)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = y
	if S == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	F = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == F {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = f
	A = F
	q = g
	G = h
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bT = m.G1
	Fn8890(m, bT+45555, G, bT+2197)
	a = m.M
	ax = 0
	if A == ax {
		v = ax
		goto s
	}
	W = ax
	X = A
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		v = W
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		v = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	v = W
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		I = v
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		I = v
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		I = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = v
	goto e
C:
	aE = (2 - l2) & 3
	if aE == 0 {
		aj = l2
		goto ad
	}
	ah = l2
	ai = b + 56 + l2<<2
	aF = aE
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ce == 0 {
		H = ah
		goto b
	}
	aG = ah + 1
	aH = aF + -1
	if aH != 0 {
		ah = aG
		ai = ai + 4
		aF = aH
		goto ae
	}
	aj = aG
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aj
	x = b + 56 + aj<<2
af:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if cf == 0 {
		H = w
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cg != 0 {
		goto ag
	}
	H = w + 1
	goto b
P:
	cc = m.G1
	cd = Fn8994(m, l3, az, b+64, b+56, l2, J, cc+45579)
	a = m.M
	if cd < 0 {
		goto c
	}
	goto C
A:
	if l2 != 2 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto f
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	b7 = m.G1
	b8 = Fn8994(m, l3, az, b+64, b+56, l2, J, b7+45579)
	a = m.M
	if b8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto B
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ch == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if ci == 0 {
		goto T
	}
	aI = w + 4
	if aI != 2 {
		w = aI
		x = x + 16
		goto af
	}
	goto f
W:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aK + 1
al:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
am:
	cl = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = am
	j = cl
	goto X
Y:
	cp = m.Env.PyObject_GetAttr(m, L, aM)
	a = m.M
	c = cp
	goto Z
i:
	P = m.G1
	Fn8890(m, P+45555, 2226, P+2197)
	a = m.M
	Fn9006(m, N, b+84, b+88, b+92)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	at = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	cH = *(*int32)(unsafe.Add(a, uint32(at)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cG, at, cH)
	a = m.M
	if B == 0 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		e = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj + 1
	e = B
D:
	au = 2228
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		f = e
		g = l
		h = au
		goto a
	}
	bm = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[135])))
	cN = m.Env.PyDict_SetItem(m, t, cM, k)
	a = m.M
	if bm <= cN {
		goto ao
	}
	f = e
	g = t
	h = au
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	W = ao
	X = z
	goto ac
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	if d == aS {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aV == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto G
	}
	cs = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = cs
H:
	if z == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	if i == an {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	ao = m.Env.PyNumber_TrueDivide(m, L, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		goto ap
	}
	a7 = 0
	p = a7
	A = z
	q = a7
	G = 2230
	goto h
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	if d == ba {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
G:
	if aU == 0 {
		goto ar
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if ct != 0 {
		cu = Fn8898(m, c, d)
		a = m.M
		z = cu
		goto H
	}
ar:
	cv = Fn8899(m, c, d)
	a = m.M
	z = cv
	goto H
ab:
	s = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cw)))
	if s == n {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if be&67108864 == 0 {
		goto as
	}
	cy = Fn9088(m, s, n)
	a = m.M
	as = cy
L:
	if as != 0 {
		goto i
	}
	f = 0
	g = l
	h = O
	goto a
as:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if -1 < cA {
		goto j
	}
	if -1 < be {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cB&1073741824 == 0 {
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cC&64 == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ap == 0 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 1 <= bf {
		goto au
	}
	f = 0
	g = l
	h = O
	goto a
j:
	cF = m.Env.PyErr_GivenExceptionMatches(m, s, n)
	a = m.M
	as = cF
	goto L
at:
	ar = s
av:
	if ar == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bi == n {
		goto i
	}
	ar = bi
	goto av
au:
	bg = bf
	aq = ap + 16
ax:
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cD == n {
		goto i
	}
	bh = bg + -1
	if bh != 0 {
		bg = bh
		aq = aq + 4
		goto ax
	}
	f = 0
	g = l
	h = O
	goto a
aw:
	cE = m.G15
	as = base.B2i32(n == cE)
	goto L
M:
	f = 0
	g = l
	h = 2228
	goto a
an:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto ay
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bk, cJ)
	a = m.M
	if cK == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bl = Fn8893(m, at)
	a = m.M
	if bl == 0 {
		goto M
	}
	e = bl
	goto D
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = m.G27
	if cO == cP {
		goto az
	}
	u = e
	o = bm
	Q = -2147483645
	R = b + 64 | 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	br = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	E = Fn8876(m, u, R, Q)
	a = m.M
	if o == 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	by = 0
	if E == by {
		goto z
	}
	bz = 0
	Fn8931(m, E, bz, bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	f = by
	g = 0
	h = au
	goto a
az:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
aB:
	av = 4
	aw = b + 64
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		u = C
		o = D
		Q = av
		R = aw
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		u = C
		o = D
		Q = av
		R = aw
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = C
	o = D
	Q = av
	R = aw
	goto x
}
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b3, b, i, P, Q, ap, R, b4, b5, aq, b6, ar, b7, as, S int32
	var at, b8, au, b9, av, T, aw, ca, ax, cb, ay, U, az, cc, aA, cd int32
	var aB, V, aC, ce, aD, cf, aE, W, aF, cg, aG, ch, aH, X, aI, ci int32
	var aJ, cj, aK, Y, aL, ck, aM, cl, aN, Z, aO, cm, aP, cn, aQ, aa int32
	var aR, co, aS, cp, aT, ab, aU, cq, aV, cr, aW, ac, aX, ad, aY, aZ int32
	var ae, I, cs, j, ct, a0, cu, a1, cv, cw, cx, k, cy, a2, cz, a3 int32
	var cA, cB, cC, l, cD, a4, cE, a5, cF, cG, cH, a6, cI, t, af, ag int32
	var n, cJ, a7, a8, cK, cL, cM, ah, J, a9, ba, bb, bc, u, v, w int32
	var x, y, K, z, A, B, ai, C, bd, L, be, cN, bf, bg, f, cO int32
	var cP, bh, bi, bj, bk, bl, c, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, cQ, aj, cR, D, bw, bx, cS, cT, cU, by, g, cV, cW, ak, al int32
	var bz, bA, bB, bC, bD, E, o, bE, bF, bG, bH, bI, bJ, bK, d, bL int32
	var cX, cY, cZ, bM, c0, c1, c2, F, bN, c3, c4, c5, c6, e, G, c7 int32
	var bO, bP, bQ, bR, bS, bT, bU, c8, N, am, bV, p, q, bW, r, h int32
	var bX, bY, an, O, bZ, b0, b1, b2 int32
	var H, c9, da, db, dc, dd, de, s int64
	_, _ = cM, cO
	ao = 0
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	i = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	if l3 == ao {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto k
	}
	if P == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16441
	cJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	if -1 < l2 {
		goto A
	}
	a7 = n + 6849
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if -1 < l2 {
		goto C
	}
	a8 = n + 27185
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, n+122245, b)
	a = m.M
k:
	ah = 0
E:
	J = *(*int32)(unsafe.Add(a, uint32(b+80+ah)))
	if J == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
c:
	bb = ah + 4
	if bb != 44 {
		ah = bb
		goto E
	}
	bc = m.G1
	Fn9830(m, bc+16417, 175, bc+2063)
	a = m.M
	b2 = 0
F:
	m.G0 = b + 128
	return b2
d:
	bd = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[145])))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
	if be < 1 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cN != 48 {
		goto m
	}
	bf = m.G1
	bg = be + -1
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[146]))) = bg
	f = *(*int32)(unsafe.Add(a, uint32(bf+995652+bg<<2)+1492))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	cO = m.Env.PyObject_Init(m, f, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bm + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bo + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bp + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = br + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bt + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bu + 1
P:
	bv = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[147])))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[148])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aj, cR)
	a = m.M
	if D == 0 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		g = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	g = D
n:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G27
	if cV == cW {
		goto R
	}
	bD = b + 36
	E = g
	o = 0
	bE = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bF = 0
	bG = Fn9827(m, E, bD, bE, bF)
	a = m.M
	if o == bF {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if bG != 0 {
		goto T
	}
	p = 196
	q = c
a:
	bW = m.G1
	Fn9830(m, bW+16417, p, bW+2063)
	a = m.M
	r = 0
	h = q
b:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = 0
U:
	O = *(*int32)(unsafe.Add(a, uint32(b+80+an)))
	if O == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	b1 = an + 4
	if b1 != 44 {
		an = b1
		goto U
	}
	b2 = r
	goto F
j:
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		goto z
	}
l:
	R = 0
	b4 = m.G1
	b5 = Fn9948(m, l3, l1+l2<<2, b+32, R, b+80, l2, P, b4+16441, R)
	a = m.M
	if b5 < R {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		S = aq
		goto X
	}
	b6 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ar {
		goto Y
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ar + 1
Y:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	S = as
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		T = at
		goto Z
	}
	b8 = m.G22
	au = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < au {
		goto aa
	}
	b9 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b9))) = au + 1
aa:
	av = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	T = av
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		U = aw
		goto ab
	}
	ca = m.G22
	ax = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ax {
		goto ac
	}
	cb = m.G22
	*(*int32)(unsafe.Add(a, uint32(cb))) = ax + 1
ac:
	ay = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	U = ay
ab:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az != 0 {
		V = az
		goto ad
	}
	cc = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aA {
		goto ae
	}
	cd = m.G22
	*(*int32)(unsafe.Add(a, uint32(cd))) = aA + 1
ae:
	aB = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	V = aB
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		W = aC
		goto af
	}
	ce = m.G21
	aD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aD {
		goto ag
	}
	cf = m.G21
	*(*int32)(unsafe.Add(a, uint32(cf))) = aD + 1
ag:
	aE = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	W = aE
af:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF != 0 {
		X = aF
		goto ah
	}
	cg = m.G21
	aG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aG {
		goto ai
	}
	ch = m.G21
	*(*int32)(unsafe.Add(a, uint32(ch))) = aG + 1
ai:
	aH = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	X = aH
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		Y = aI
		goto aj
	}
	ci = m.G21
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aJ {
		goto ak
	}
	cj = m.G21
	*(*int32)(unsafe.Add(a, uint32(cj))) = aJ + 1
ak:
	aK = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	Y = aK
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		Z = aL
		goto al
	}
	ck = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aM {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aM + 1
am:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Z = aN
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		aa = aO
		goto an
	}
	cm = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aP {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP + 1
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aa = aQ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		ab = aR
		goto ap
	}
	co = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
aq:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	ab = aT
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU != 0 {
		u = ab
		v = aU
		w = V
		x = T
		y = U
		K = S
		z = W
		A = X
		B = Y
		ai = Z
		C = aa
		goto d
	}
	cq = m.G21
	aV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aV {
		goto ar
	}
	cr = m.G21
	*(*int32)(unsafe.Add(a, uint32(cr))) = aV + 1
ar:
	aW = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	u = ab
	v = aW
	w = V
	x = T
	y = U
	K = S
	z = W
	A = X
	B = Y
	ai = Z
	C = aa
	goto d
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	cs = m.G22
	j = *(*int32)(unsafe.Add(a, uint32(cs)))
	if j < 1073741824 {
		goto at
	}
	ct = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
au:
	cu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
q:
	cw = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	cx = m.G21
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	if k < 1073741824 {
		goto av
	}
	cy = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
aw:
	cz = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
r:
	cB = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(cC)))
	if l < 1073741824 {
		goto ax
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
ay:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
s:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = m.G21
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a6 {
		goto az
	}
	cI = m.G21
	*(*int32)(unsafe.Add(a, uint32(cI))) = a6 + 1
az:
	t = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	af = m.G22
	ag = m.G5
	u = ag
	v = t
	w = af
	x = af
	y = af
	K = I
	z = t
	A = t
	B = t
	ai = ag
	C = ag
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	I = ae
	goto g
V:
	ad = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		I = ad
		goto g
	}
	aZ = aY
	ae = ad
	goto t
W:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aX < 1073741824 {
		aZ = aX
		ae = ac
		goto t
	}
	I = ac
	goto g
aA:
	a1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a1))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	if 1073741821 < j {
		goto q
	}
	cv = m.G22
	*(*int32)(unsafe.Add(a, uint32(cv))) = j + 3
	goto q
at:
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a0))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if j != 1073741823 {
		goto aA
	}
	goto au
aB:
	a3 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a3))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if 1073741821 < k {
		goto r
	}
	cA = m.G21
	*(*int32)(unsafe.Add(a, uint32(cA))) = k + 3
	goto r
av:
	a2 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a2))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	if k != 1073741823 {
		goto aB
	}
	goto aw
aC:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	if 1073741821 < l {
		goto s
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = l + 3
	goto s
ax:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if l != 1073741823 {
		goto aC
	}
	goto ay
A:
	a7 = n + 6388
	goto B
C:
	a8 = n + 122704
	goto D
m:
	cP = *(*int32)(unsafe.Add(a, uint32(L)+152))
	bh = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if bh != 0 {
		c = bh
		goto G
	}
	bi = 175
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		p = bi
		q = bj
		goto a
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	p = bi
	q = bl
	goto a
Q:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto u
	}
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bx, cT)
	a = m.M
	if cU != 0 {
		goto aD
	}
	p = 196
	q = c
	goto a
u:
	by = Fn9836(m, aj)
	a = m.M
	if by != 0 {
		g = by
		goto n
	}
	p = 196
	q = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bA + 1
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bD = b + 32
	E = ak
	o = al
	bE = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bG
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		p = 198
		q = c
		goto a
	}
	bL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[149])))
	cY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[150])))
	cZ = m.Env.PyDict_SetItem(m, d, cX, cY)
	a = m.M
	if cZ < 0 {
		goto h
	}
	bM = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[151])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[152])))
	c2 = m.Env.PyDict_SetItem(m, d, c0, c1)
	a = m.M
	if c2 < 0 {
		goto h
	}
	F = m.G1
	bN = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[153])))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	e = Fn9823(m, F+879280, bN, c3, c, c4, c5, c6)
	a = m.M
	if e == bN {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	if G == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	c7 = m.G5
	if K != c7 {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto aH
	}
	r = e
	h = c
	goto b
w:
	if 1073741823 < am {
		r = N
		h = c
		goto b
	}
	bV = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		r = N
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = N
	h = c
	goto b
aG:
	bT = Fn9959(m, e, K)
	a = m.M
	if bT != 0 {
		goto aI
	}
	bU = m.G1
	Fn9830(m, bU+16417, 239, bU+2063)
	a = m.M
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	N = bT
	am = c8
	goto w
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bS = m.G1
	Fn9830(m, bS+16417, 198, bS+2063)
	a = m.M
	r = 0
	h = c
	goto b
aH:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	N = e
	am = bP
	goto w
}
