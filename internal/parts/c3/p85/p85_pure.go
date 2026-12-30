//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p84"
	"unsafe"
)

func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 23337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+23314, 366, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+23314, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 367
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 367
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+23337)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 23337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 367
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 371
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+23314, 371, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 373
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 373
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 373
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 23290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+23267, 376, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+23267, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 377
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 377
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+23290)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 23290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 377
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 381
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+23267, 381, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[6])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 383
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 383
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 383
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 24350
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+24327, 386, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+24327, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 393
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 393
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+24350)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 24350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 393
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 397
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+24327, 397, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[8])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 399
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 399
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 399
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 24303
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+24280, 402, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+24280, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 409
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 409
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+24303)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 24303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 409
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 413
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+24280, 413, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 415
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 415
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 415
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 25488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+25465, 418, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+25465, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 419
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 419
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+25488)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 25488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 419
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 423
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+25465, 423, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[12])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 425
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 425
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 425
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 25439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+25416, 428, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+25416, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 429
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 429
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+25439)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 25439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 429
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G38
	U = 433
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+25416, 433, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 435
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 435
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 435
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 24667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+88888, b)
	a = m.M
c:
	aF = m.G1
	Fn1227(m, aF+24644, 438, aF+1069)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn1227(m, bS+24644, y, bS+1069)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 439
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 439
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+24667)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 24667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn1230(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 439
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G28
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn1223(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G13
	U = 443
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn1367(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn1227(m, V+24644, 443, V+1069)
	a = m.M
	Fn1364(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[16])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 445
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1230(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 445
	goto a
E:
	bm = Fn1230(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 445
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G28
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn1223(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn1264(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aZ, b, W, t, X, G, Y, H, Z, I, aa, a0, a1, J, ab int32
	var K, ac, L, ad, u, a2, a3, a4, a5, a6, ae, af, N, O, a7, P int32
	var Q, j, k, a8, a9, ba, bb, ag, R, e, ah, S, bc, ai, bd, aj int32
	var be, bf, f, ak, v, bg, al, bh, am, bi, bj, c, w, an, bk, bl int32
	var bm, bn, T, ao, ap, h, aq, bo, ar, bp, as, bq, br, g, at, o int32
	var U, d, bs, bt, bu, bv, au, av, aw, ax, ay, az, aA, aB, bw, bx int32
	var x, aC, aD, aE, aF, i, aG, l, n, aH, y, p, q, aI, aJ, aK int32
	var aL, z, aM, aN, A, aO, aP, B, aQ, aR, r, C, by, bz, bA, D int32
	var aS, aT, E, aU, aV, F, aW, aX, aY, s int32
	var bB, bC int64
	_, _ = a4, bA
	V = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == V {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 53895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+88888, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aY = m.G1
	Fn1227(m, aY+53872, 512, aY+1069)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 53895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 18628
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+88888, b+32)
	a = m.M
	goto d
D:
	r = k + 2
	goto c
E:
	r = k + 3
	goto c
F:
	r = l2 + O
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[19])))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto H
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	f = be
I:
	ak = 0
	v = 513
	if f == ak {
		goto h
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto J
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	c = bi
K:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto L
	}
	if 1073741823 < w {
		goto r
	}
	an = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bk = m.G11
	if c == bk {
		goto s
	}
	bl = m.G12
	if c == bl {
		goto s
	}
	bm = m.G5
	if c != bm {
		goto M
	}
s:
	bn = m.G11
	ap = base.B2i32(c == bn)
N:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto O
	}
	if 1073741823 < h {
		goto t
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bo = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[21])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if as == 0 {
		goto P
	}
	bq = m.T0[as].(func(*base.Module, int32, int32) int32)(m, S, ar)
	a = m.M
	g = bq
Q:
	at = 0
	if g == at {
		l = at
		n = v
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	if o == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		U = g
		goto u
	}
	d = g
b:
	bs = m.G11
	if d == bs {
		goto v
	}
	bt = m.G12
	if d == bt {
		goto v
	}
	bu = m.G5
	if d != bu {
		goto R
	}
v:
	bv = m.G11
	az = base.B2i32(d == bv)
S:
	if az != 0 {
		goto T
	}
	i = e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
U:
	y = i
	p = d
	q = i
V:
	if p == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		s = q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		s = q
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		s = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = q
	goto f
x:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto W
	}
	N = b + 80 + l2<<2
	O = 0
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a7 == 0 {
		goto F
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto X
	}
	Q = l2 + P
W:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + Q<<2
	k = Q
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto Z
	}
	r = k + 1
	goto c
A:
	a5 = m.G1
	a6 = Fn1354(m, l3, X, b+64, b+80, l2, t, a5+53895)
	a = m.M
	if a6 < 0 {
		goto d
	}
	goto x
o:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a0 = m.G1
	a1 = Fn1354(m, l3, X, b+64, b+80, l2, t, a0+53895)
	a = m.M
	if a1 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto q
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto E
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto Y
	}
	goto g
H:
	bf = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	f = bf
	goto I
a:
	aH = m.G1
	Fn1227(m, aH+53872, n, aH+1069)
	a = m.M
	y = e
	p = l
	q = ak
	goto V
h:
	l = 0
	n = v
	goto a
J:
	bj = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	c = bj
	goto K
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = T
		n = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = T
		n = v
		goto a
	}
	ay = c
	goto y
L:
	if 1073741823 < w {
		goto h
	}
	av = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av == 0 {
		ay = f
		goto y
	}
	goto h
M:
	T = 0
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < T {
		goto ag
	}
	ap = ao
	goto N
u:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = U
	goto b
O:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	U = c
	goto u
P:
	br = m.Env.PyObject_GetAttr(m, S, ar)
	a = m.M
	g = br
	goto Q
R:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		az = au
		goto S
	}
	l = d
	n = 514
	goto a
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		l = d
		n = 515
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = x
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	goto k
}
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, j, I, o, bN, bO, i, bP, af, bQ, ag, J, ah, bR int32
	var ai, bS, aj, K, ak, bT, al, bU, am, L, an, bV, ao, bW, ap, N int32
	var aq, bX, ar, bY, as, O, at, bZ, au, b0, av, P, aw, b1, ax, b2 int32
	var ay, Q, az, b3, aA, b4, aB, R, aC, b5, aD, b6, aE, b7, c, b8 int32
	var aF, b9, aG, ca, aH, cb, aI, cc, aJ, cd, aK, ce, aL, cf, aM, cg int32
	var d, p, ch, ci, cj, aN, aO, q, aP, aQ, r, aR, aS, s, aT, aU int32
	var t, aV, aW, u, aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, a5 int32
	var S, T, U, V, W, X, Y, Z, aa, a6, ck, ab, cl, k, a7, a8 int32
	var cm, cn, co, a9, f, cp, cq, ac, ad, ba, bb, bc, bd, e, g, be int32
	var bf, bg, cr, h, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, l, y, bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC int32
	var bD, D, bE, bF, E, bG, bH, F, bI, bJ, G, bK, bL, n int32
	var H, cs, ct, cu, cv, cw int64
	_ = cj
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	j = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ae {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	o = 0
	bN = m.G1
	bO = Fn1888(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+59518, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO < o {
		goto D
	}
	if i != 0 {
		J = i
		goto E
	}
	bP = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < af {
		goto F
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = af + 1
F:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	J = ag
E:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		K = ah
		goto G
	}
	bR = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ai {
		goto H
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ai + 1
H:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	K = aj
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		L = ak
		goto I
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto J
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
J:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	L = am
I:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		N = an
		goto K
	}
	bV = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ao {
		goto L
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao + 1
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	N = ap
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		O = aq
		goto M
	}
	bX = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ar {
		goto N
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ar + 1
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	O = as
M:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at != 0 {
		P = at
		goto O
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto P
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
P:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	P = av
O:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		Q = aw
		goto Q
	}
	b1 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ax {
		goto R
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ax + 1
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Q = ay
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		R = az
		goto S
	}
	b3 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aA {
		goto T
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aA + 1
T:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	R = aB
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC != 0 {
		S = J
		T = aC
		U = K
		V = L
		W = N
		X = O
		Y = P
		Z = Q
		aa = R
		goto x
	}
	b5 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aD {
		goto U
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aD + 1
U:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	S = J
	T = aE
	U = K
	V = L
	W = N
	X = O
	Y = P
	Z = Q
	aa = R
x:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[28])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[29])))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ab, cl)
	a = m.M
	if k == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	f = k
y:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G28
	if cp == cq {
		goto W
	}
	e = 0
	g = f
	be = b + 80 | 4
	bf = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bg = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	if h == 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
Z:
	bi = m.Env.PyObject_Vectorcall(m, g, be, bf, h)
	a = m.M
	if e == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if bi == 0 {
		goto b
	}
	l = bi
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		n = l
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		n = l
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = l
c:
	m.G0 = b + 128
	return n
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	a5 = m.G1
	Fn1783(m, a5+59492, 656, a5+2303)
	a = m.M
	n = 0
	goto c
D:
	if i == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+88888, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	if c < 1073741824 {
		goto ab
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
ac:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
ad:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
ae:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
af:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
ag:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
ah:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
ai:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
B:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	goto x
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	if 1073741815 < c {
		goto B
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = c + 9
	goto B
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if c != 1073741817 {
		goto aj
	}
	goto ai
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if c < 1073741818 {
		goto ak
	}
	goto ah
am:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	if c != 1073741819 {
		goto al
	}
	goto ag
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	if c < 1073741820 {
		goto am
	}
	goto af
ao:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	if c != 1073741821 {
		goto an
	}
	goto ae
ap:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if c < 1073741822 {
		goto ao
	}
	goto ad
ab:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	if c != 1073741823 {
		goto ap
	}
	goto ac
b:
	bt = m.G1
	Fn1783(m, bt+59492, 690, bt+2303)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn1799(m, ab)
	a = m.M
	if a9 == 0 {
		goto b
	}
	f = a9
	goto y
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	e = ad
	g = ac
	be = b + 80
	bf = 1
	goto X
Y:
	if e == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bq, b, af, y, ag, N, ah, O, ai, P, aj, br, bs, Q, ak int32
	var R, al, S, am, z, bt, bu, bv, bw, bx, an, ao, T, U, by, V int32
	var W, l, n, bz, bA, bB, bC, ap, f, bD, aq, bE, bF, bG, X, A int32
	var ar, as, j, bH, at, B, au, C, av, aw, ax, ay, bI, bJ, bK, bL int32
	var az, g, bM, bN, d, h, aA, bO, bP, bQ, Y, bR, aB, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, o, i, aC, b4, b5, b6, aD int32
	var p, aE, aF, b7, b8, Z, aa, aG, aH, aI, aJ, aK, q, aL, ab, r int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, b9, ca, cb, cc, aV, cd, ce int32
	var cf, aW, ac, cg, s, ch, t, ci, e, aX, aY, u, aZ, D, a0, cj int32
	var ck, a1, a2, cl, a3, cm, cn, a4, a5, a6, co, cp, cq, cr, cs, v int32
	var a7, a8, a9, ba, c, bb, ad, bc, E, F, bd, be, k, G, bf, bg int32
	var H, bh, bi, w, I, ct, cu, cv, J, bj, bk, K, bl, bm, L, bn int32
	var bo, bp, x int32
	var cw, cx int64
	_, _, _, _, _, _, _, _ = bv, bG, bK, bQ, cb, cf, cs, cv
	ae = 0
	bq = m.G0
	b = bq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	af = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	if l3 == ae {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z + 49959
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+88888, b+96)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if K == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if L == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bp = m.G1
	Fn2215(m, bp+49912, 1931, bp+741)
	a = m.M
	x = 0
e:
	m.G0 = b + 208
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I + 49959
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I + 18628
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, I+88888, b+128)
	a = m.M
	goto c
H:
	w = n + 2
	goto b
I:
	w = n + 3
	goto b
J:
	w = l2 + U
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD != 0 {
		goto K
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 40665
	bE = m.G19
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, aq+48262, b)
	a = m.M
	c = 1933
a:
	bb = m.G1
	Fn2215(m, bb+49912, c, bb+741)
	a = m.M
	ad = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bc == ad {
		k = ad
		goto i
	}
	E = ad
	F = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		k = E
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		k = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = E
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if G == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if H == 0 {
		x = k
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		x = k
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = k
	goto e
q:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto M
	}
	T = b + 184 + l2<<2
	U = 0
N:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if by == 0 {
		goto J
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto N
	}
	W = l2 + V
M:
	if uint32(l2) < 3 {
		goto f
	}
	l = b + 184 + W<<2
	n = W
O:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if bz == 0 {
		w = n
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bA != 0 {
		goto P
	}
	w = n + 1
	goto b
E:
	bw = m.G1
	bx = Fn2322(m, l3, ag, b+160, b+184, l2, y, bw+49959)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	br = m.G1
	bs = Fn2322(m, l3, ag, b+160, b+184, l2, y, br+49959)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	goto o
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = N
	goto p
P:
	bB = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bC == 0 {
		goto I
	}
	ap = n + 4
	if ap != 3 {
		l = l + 16
		n = ap
		goto O
	}
	goto f
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+184))
	A = 1933
	ar = *(*int32)(unsafe.Add(a, uint32(b)+192))
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	j = Fn2414(m, ar, as)
	a = m.M
	if j == 0 {
		c = A
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = Fn2336(m, bH, j, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto r
	}
	au = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	if C == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ax != 0 {
		goto X
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay + 40661
	bI = m.G19
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ay+48262, b+16)
	a = m.M
	c = 1934
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if v == 0 {
		c = g
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		c = g
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
u:
	v = 0
	goto s
l:
	c = 1936
	goto a
v:
	co = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = m.G1
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, cp+52105, b+64)
	a = m.M
	goto l
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		c = s
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
W:
	if 1073741823 < B {
		c = A
		goto a
	}
	a4 = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = A
	goto a
X:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = Fn2384(m, bL, ax)
	a = m.M
	if !(0 <= az) {
		c = 1934
		goto a
	}
	if az == 0 {
		goto Z
	}
	g = 1935
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	d = Fn2197(m, bN)
	a = m.M
	if d == 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if h != 0 {
		goto aa
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA + 40661
	bO = m.G19
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+48262, b+80)
	a = m.M
	goto u
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aT != 0 {
		goto ab
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 28139
	b9 = m.G19
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aU+48262, b+32)
	a = m.M
	goto l
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = m.G10
	if Y != bR {
		goto ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		i = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+48))
	o = bS
m:
	if o == 0 {
		goto u
	}
	i = o
ad:
	aC = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = Fn2363(m, b+160, 3, b6+38, aD<<25>>31+int32(uint32(aD)>>2)&7)
	a = m.M
	if p == 0 {
		v = i
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G28
	if b7 == b8 {
		goto ae
	}
	aK = -2147483647
	q = d
	aL = b + 204
	ab = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	r = Fn2205(m, q, aL, aK, 0)
	a = m.M
	Fn2183(m, ab)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r == 0 {
		c = g
		goto a
	}
	aQ = 0
	Fn2252(m, r, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		c = g
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = g
	goto a
ac:
	bT = m.G26
	if Y == bT {
		bU = m.G26
		bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
		bW = m.T0[bV].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = bW
		goto m
	}
	bX = m.G27
	if Y == bX {
		bY = m.G27
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
		b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = b0
		goto m
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	b3 = m.Env.PyObject_Format(m, h, b2)
	a = m.M
	o = b3
	goto m
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = 2
	q = Z
	aL = b + 200
	ab = aa
	goto af
ab:
	cc = m.G5
	if aT == cc {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 55404
		cd = m.G4
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, aV+89139, b+48)
		a = m.M
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if ac == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cg == 0 {
		goto v
	}
	s = 1936
	ch = m.G5
	t = m.Env.PySlice_New(m, as, ar, ch)
	a = m.M
	if t == 0 {
		c = s
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, X, t)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if e == 0 {
		c = s
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	D = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aZ <= D {
		goto B
	}
	if D <= aZ>>1 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D + 1
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(cj+D<<2))) = e
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cl = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < a3 {
		goto aj
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = a3 + 1
aj:
	cn = m.G5
	E = cn
	F = X
	goto L
B:
	ck = m.Env.PyList_Append(m, u, e)
	a = m.M
	if ck == -1 {
		goto Y
	}
	goto C
	goto C
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, ag, bE, B, ah, P, ai, Q, aj, bF, bG, R, ak, S, al int32
	var C, bH, bI, bJ, bK, bL, am, T, U, an, bM, ao, ap, V, q, r int32
	var bN, bO, bP, bQ, aq, ar, d, as, D, bR, W, k, bS, at, X, au int32
	var Y, av, bT, s, f, g, bU, aw, bV, ax, bW, bX, c, ay, az, bY int32
	var bZ, t, aA, aB, b0, b1, e, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, x, aP, Z, aQ, aR, aS, u, E, aT, aU, aV, aW int32
	var b2, F, l, i, b3, aX, b4, b5, b6, b7, b8, aa, aY, ab, aZ, b9 int32
	var a0, ac, a1, ca, cb, ad, ae, v, a2, cc, cd, j, a3, a4, a5, a6 int32
	var ce, cf, a7, cg, ch, ci, cj, a8, ck, cl, y, a9, ba, cm, bb, bc int32
	var h, w, bd, G, be, bf, bg, bh, bi, bj, H, bk, bl, I, bm, bn int32
	var J, bo, bp, bq, br, bs, af, bt, n, o, bu, bv, p, K, bw, bx int32
	var z, L, cn, co, cp, N, by, bz, O, bA, bB, bC, A int32
	var cq int64
	_, _, _ = bJ, cj, cp
	bD = m.G0
	b = bD - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	if l3 == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto y
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto z
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 18628
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, C+88888, b+16)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bC = m.G1
	Fn3185(m, bC+26622, 251, bC+1049)
	a = m.M
	A = 0
g:
	m.G0 = b + 112
	return A
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 18628
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, L+88888, b+48)
	a = m.M
	goto e
N:
	z = q + 2
	goto a
O:
	z = q + 3
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)+92))
	W = bR
P:
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
		goto Q
	}
	bS = m.G5
	if k != bS {
		goto R
	}
Q:
	at = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if at != 0 {
		W = at
		goto P
	}
	X = 0
	s = X
	f = X
	g = X
S:
	bU = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ax == 0 {
		goto T
	}
	bW = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	c = bW
U:
	if c == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bZ, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if t == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e = m.Env.PyObject_VectorcallMethod(m, b1, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if e == aI {
		goto A
	}
	if f == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= x {
		n = e
		o = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	if x == 1073741823 {
		n = e
		o = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		n = e
		o = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = e
	o = d
i:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		p = n
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		p = n
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		A = p
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		A = p
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		A = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = p
	goto g
F:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 88 + l2<<2
	an = am
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if bM == 0 {
		z = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto Z
	}
	V = ao
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 88 + V<<2
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if bN == 0 {
		z = q
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bO != 0 {
		goto ab
	}
	z = q + 1
	goto a
K:
	bK = m.G1
	bL = Fn3225(m, l3, ah, b+72, b+88, l2, B, bK+26650)
	a = m.M
	if bL < 0 {
		goto e
	}
	goto F
y:
	if l2 != 2 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	goto h
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bF = m.G1
	bG = Fn3225(m, l3, ah, b+72, b+88, l2, B, bF+26650)
	a = m.M
	if bG < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	goto z
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bP == 0 {
		goto N
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bQ == 0 {
		goto O
	}
	aq = q + 4
	if aq != 2 {
		q = aq
		r = r + 16
		goto aa
	}
	goto h
R:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ah:
	bT = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	s = k
	f = Y
	g = bT
	goto S
T:
	bX = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	c = bX
	goto U
b:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == u {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(D)+88))
	b2 = m.G46
	F = 253
	if aW == aV {
		h = u
		w = F
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	if l == i {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if aX&67108864 == 0 {
		goto ai
	}
	b4 = Fn3226(m, l, i)
	a = m.M
	ad = b4
G:
	if ad == 0 {
		h = u
		w = F
		goto c
	}
q:
	ae = m.G1
	Fn3185(m, ae+26622, 253, ae+1049)
	a = m.M
	Fn3228(m, D, b+108, b+104, b+100)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	j = m.Env.PyObject_VectorcallMethod(m, cd, b+72, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	a5 = 255
	if j == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = m.G10
	if a6 == ce {
		goto I
	}
	cf = m.G5
	if j == cf {
		goto I
	}
	a7 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, a7+18399, b)
	a = m.M
	h = j
	w = a5
c:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = s
	if G == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bs = m.G1
	Fn3185(m, bs+26622, w, bs+1049)
	a = m.M
	af = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == af {
		p = af
		goto o
	}
	n = af
	o = bt
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto b
	}
	Z = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		aR = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ
ak:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < b6 {
		goto j
	}
	if -1 < aX {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if b7&1073741824 == 0 {
		goto j
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if b8&64 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aa == 0 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aY < 1 {
		h = u
		w = F
		goto c
	}
	ab = aa + 16
	aZ = aY
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b9 == i {
		goto q
	}
	a0 = aZ + -1
	if a0 == 0 {
		h = u
		w = F
		goto c
	}
	ab = ab + 4
	aZ = a0
	goto am
j:
	cb = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	ad = cb
	goto G
al:
	ac = l
an:
	if ac == 0 {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a1 != i {
		ac = a1
		goto an
	}
	goto q
ao:
	ca = m.G18
	ad = base.B2i32(i == ca)
	goto G
d:
	h = 0
	w = a5
	goto c
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ck = m.G46
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	y = Fn3178(m, cl, b+76, -2147483647, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if y == 0 {
		goto d
	}
	cm = m.G5
	Fn3229(m, y, cm)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
}
func Fn3285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, af, bD, x, ag, N, ah, O, ai, bE, bF, P, aj, Q, ak int32
	var y, bG, bH, bI, bJ, bK, al, R, S, am, bL, an, ao, T, q, r int32
	var bM, bN, bO, bP, ap, k, bQ, bR, bS, z, aq, bT, ar, as, A, U int32
	var bU, bV, bW, at, au, bX, bY, f, av, aw, ax, bZ, b0, g, ay, V int32
	var az, aA, aB, l, b1, W, n, b2, aC, X, aD, Y, aE, b3, d, o int32
	var e, b4, aF, b5, aG, b6, b7, c, aH, b8, aI, b9, aJ, ca, cb, s int32
	var cc, cd, B, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, Z, aZ, a0, a1, t, ce, p, i, cf, a2, cg, ch, ci, cj int32
	var ck, aa, a3, a4, ab, cl, a5, ac, a6, cm, cn, ad, co, C, a7, D int32
	var a8, a9, ba, E, bb, bc, bd, be, bf, bg, bh, F, bi, bj, bk, bl int32
	var bm, bn, bo, cp, bp, bq, ae, G, br, bs, j, h, H, bt, bu, I int32
	var bv, bw, u, J, cq, cr, cs, K, bx, by, L, bz, bA, bB, v, w int32
	var ct int64
	_, _ = bI, cs
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	ct = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	if l3 == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto v
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto w
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 18628
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, y+88888, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bB = m.G1
	Fn3185(m, bB+26583, 351, bB+1049)
	a = m.M
	v = 0
	w = b
f:
	m.G0 = w + 80
	return v
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 26650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+88888, b+32)
	a = m.M
	goto d
L:
	u = q + 2
	goto c
M:
	u = q + 3
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto N
	}
	bQ = m.G1
	bR = m.G6
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+36336)
	a = m.M
x:
	bs = m.G1
	Fn3185(m, bs+26583, 352, bs+1049)
	a = m.M
	j = 0
	h = b
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if H == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if I == 0 {
		v = j
		w = h
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		v = j
		w = h
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		v = j
		w = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = j
	w = h
	goto f
y:
	al = (2 - l2) & 3
	if al == 0 {
		T = l2
		goto O
	}
	R = l2
	S = b + 56 + l2<<2
	am = al
P:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL == 0 {
		u = R
		goto c
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto P
	}
	T = an
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = T
	r = b + 56 + T<<2
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if bM == 0 {
		u = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bN != 0 {
		goto R
	}
	u = q + 1
	goto c
I:
	bJ = m.G1
	bK = Fn3225(m, l3, ag, b+64, b+56, l2, x, bJ+26650)
	a = m.M
	if bK < 0 {
		goto d
	}
	goto y
v:
	if l2 != 2 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto g
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	bE = m.G1
	bF = Fn3225(m, l3, ag, b+64, b+56, l2, x, bE+26650)
	a = m.M
	if bF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto w
R:
	bO = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bO == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bP == 0 {
		goto M
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto Q
	}
	goto g
N:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
W:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = b + 68
	as = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	U = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[46])))
	if U != bU {
		goto X
	}
	at = 24
Y:
	au = *(*int32)(unsafe.Add(a, uint32(A+at)))
	if au == 0 {
		goto z
	}
	bX = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ar, -2147483646, 0)
	a = m.M
	f = bX
Z:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if f == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto m
	}
	V = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		aA = V
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto m
	}
	aA = az
ab:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto x
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	W = b1
ac:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto ad
	}
	b2 = m.G5
	if n != b2 {
		goto ae
	}
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aC != 0 {
		W = aC
		goto ac
	}
	X = 0
	d = X
	o = X
	e = X
af:
	b4 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aG == 0 {
		goto ag
	}
	b6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, z, aF)
	a = m.M
	c = b6
ah:
	if c == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ai:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[49])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto aj
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	s = ca
ak:
	if s == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if B == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if d == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if e == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto b
	}
am:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp <= 1073741823 {
		goto an
	}
	j = g
	h = b
	goto h
z:
	bY = m.Env.PyObject_VectorcallDict(m, A, ar, int32(-2147483646), int32(0))
	a = m.M
	f = bY
	goto Z
X:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if bV&8 == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)+28))
	at = bW
	goto Y
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ap:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	d = Y
	o = n
	e = b3
	goto af
ag:
	b7 = m.Env.PyObject_GetAttr(m, z, aF)
	a = m.M
	c = b7
	goto ah
F:
	if 1073741823 < ae {
		j = G
		h = b
		goto h
	}
	br = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		j = G
		h = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = G
	h = b
	goto h
a:
	t = *(*int32)(unsafe.Add(a, uint32(l)+88))
	ce = m.G54
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int32)(unsafe.Add(a, uint32(ce)))
	if p != i {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	D = t
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = o
	if E == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg == 0 {
		goto am
	}
	goto b
aj:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	s = cb
	goto ak
al:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	Z = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		a0 = Z
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ
as:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = o
	if F == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bo = m.G1
	Fn3185(m, bo+26583, 354, bo+1049)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = cp
	G = 0
	goto F
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if a2&67108864 == 0 {
		goto at
	}
	cg = Fn3226(m, p, i)
	a = m.M
	ad = cg
G:
	if ad == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+88))
	C = co
H:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = a7
	if C == a7 {
		goto p
	}
	D = C
	goto ar
at:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if -1 < ci {
		goto j
	}
	if -1 < a2 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if cj&1073741824 == 0 {
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ck&64 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if aa == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if a3 < 1 {
		goto i
	}
	a4 = a3
	ab = aa + 16
av:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cl == i {
		C = t
		goto H
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto i
	}
	a4 = a5
	ab = ab + 4
	goto av
j:
	cn = m.Env.PyErr_GivenExceptionMatches(m, p, i)
	a = m.M
	ad = cn
	goto G
au:
	ac = p
aw:
	if ac == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a6 != i {
		ac = a6
		goto aw
	}
	C = t
	goto H
ax:
	cm = m.G18
	ad = base.B2i32(i == cm)
	goto G
an:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	ae = bq
	G = g
	goto F
}
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b3, b, b4, ad, ae, ao, b5, ap, b6, v, X, b7, b8, b9, Y int32
	var aq, af, ar, ca, ag, cb, I, as, Z, cc, cd, ce, at, au, av, cf int32
	var cg, ch, aw, e, ci, ax, cj, ay, ck, cl, f, aa, az, cm, cn, ah int32
	var ai, aA, aB, aC, aD, A, J, aE, aF, aG, c, aH, aI, aJ, aK, co int32
	var aL, cp, aM, cq, cr, h, aj, cs, aN, ct, aO, cu, cv, w, aP, aQ int32
	var aR, d, aS, aT, aU, aV, cw, aW, cx, aX, cy, cz, i, aY, cA, aZ int32
	var cB, a0, cC, cD, x, a1, a2, j, a3, a4, a5, a6, cE, a7, cF, a8 int32
	var cG, cH, k, cI, a9, cJ, ba, cK, cL, y, bb, B, bc, bd, be, bf int32
	var cM, bg, cN, bh, cO, cP, z, ab, bi, bj, bk, bl, bm, cQ, ak, cR int32
	var K, bn, bo, cS, cT, cU, bp, bq, br, bs, g, cV, cW, al, am, bt int32
	var bu, bv, bw, L, C, bx, by, bz, bA, bB, bC, bD, bE, bF, N, O int32
	var P, Q, bG, bH, D, E, F, G, H, bI, bJ, bK, bL, bM, bN, bO int32
	var l, n, o, p, R, bP, bQ, q, r, s, t, bR, S, T, U, V int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, u, ac, b0, b1, b2, W int32
	var cX int64
	_, _ = b9, ce
	an = 0
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b4 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 52503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 89434
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, Z+88888, b)
	a = m.M
b:
	b2 = m.G1
	Fn3477(m, b2+52496, 1439, b2+1979)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		W = u
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		W = u
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		W = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	W = u
	goto e
s:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if V == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	if T == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if S == 0 {
		u = U
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		u = U
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		u = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = U
	goto c
a:
	bR = m.G1
	Fn3477(m, bR+52496, s, bR+1979)
	a = m.M
	S = q
	T = r
	U = 0
	V = t
	goto s
d:
	R = 0
	if l == R {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = R
	r = n
	s = o
	t = p
	goto a
u:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	l = bL
	n = bM
	o = bN
	p = bO
	goto d
f:
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		l = E
		n = F
		o = G
		p = H
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		l = E
		n = F
		o = G
		p = H
		goto d
	}
	bK = D
	bL = E
	bM = F
	bN = G
	bO = H
	goto u
i:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		l = O
		n = P
		o = Q
		p = d
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		l = O
		n = P
		o = Q
		p = d
		goto d
	}
	bK = N
	bL = O
	bM = P
	bN = Q
	bO = d
	goto u
v:
	N = B
	O = bF
	P = j
	Q = 1448
	goto i
j:
	q = ab
	r = j
	s = 1449
	t = d
	goto a
k:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G28
	if cV == cW {
		goto N
	}
	L = g
	C = 0
	bx = b + 64 | 4
	by = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bz = 0
	bA = Fn3502(m, L, bx, by, bz)
	a = m.M
	if C == bz {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto w
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if bA == 0 {
		goto j
	}
	S = ab
	T = j
	U = bA
	V = d
	goto s
x:
	u = 0
	goto c
m:
	bs = m.G1
	Fn3477(m, bs+52496, 1445, bs+1979)
	a = m.M
	goto x
n:
	ci = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto P
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	f = ck
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto R
	}
	if 1073741823 < aa {
		goto y
	}
	az = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = m.G28
	if cm == cn {
		goto S
	}
	A = 0
	J = f
	aE = b + 68
	aF = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aG = 0
	c = Fn3502(m, J, aE, aF, aG)
	a = m.M
	if A == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if c == 0 {
		goto m
	}
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto U
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cq
V:
	if h != 0 {
		goto W
	}
	aj = 0
	q = aj
	r = aj
	s = 1446
	t = aj
	goto a
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto Y
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, av, cg)
	a = m.M
	if ch == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aw = Fn3501(m, ag)
	a = m.M
	if aw == 0 {
		goto m
	}
	e = aw
	goto n
Z:
	if v == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	ar = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	ag = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ag, cb)
	a = m.M
	if I == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		e = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	e = I
	goto n
q:
	if l2 != 1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	af = Y
	goto p
r:
	b5 = m.G1
	ap = 0
	b6 = Fn3620(m, l3, l1+l2<<2, b+64, b+60, l2, ad, b5+52503, ap)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b6 < ap {
		goto Z
	}
	if l2 != 0 {
		af = v
		goto p
	}
	if v != 0 {
		af = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 52503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 89434
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, X+88888, b+32)
	a = m.M
	goto b
L:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto r
P:
	cl = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	f = cl
	goto Q
R:
	if 1073741823 < aa {
		goto A
	}
	bq = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = m.G1
	Fn3477(m, br+52496, 1445, br+1979)
	a = m.M
	goto x
S:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + 1
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	A = ai
	J = ah
	aE = b + 64
	aF = 2
	goto T
U:
	cr = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cr
	goto V
W:
	cs = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[55])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aO == 0 {
		goto ae
	}
	cu = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	w = cu
af:
	aP = 1446
	aQ = 0
	if w != 0 {
		goto ag
	}
	aR = 0
	D = h
	E = aR
	F = aQ
	G = aP
	H = aR
	goto f
ae:
	cv = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	w = cv
	goto af
ag:
	d = Fn3745(m, h, w)
	a = m.M
	if d == 0 {
		D = h
		E = w
		F = aQ
		G = aP
		H = 0
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aX == 0 {
		goto ah
	}
	cy = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	i = cy
ai:
	if i != 0 {
		goto aj
	}
	aY = 0
	q = aY
	r = aY
	s = 1447
	t = d
	goto a
ah:
	cz = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	i = cz
	goto ai
aj:
	cA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[55])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a0 == 0 {
		goto ak
	}
	cC = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	x = cC
al:
	a1 = 1447
	if x != 0 {
		goto am
	}
	a2 = 0
	N = i
	O = a2
	P = a2
	Q = a1
	goto i
ak:
	cD = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	x = cD
	goto al
am:
	j = Fn3745(m, i, x)
	a = m.M
	if j == 0 {
		N = i
		O = x
		P = 0
		Q = a1
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	cE = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[56])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a8 == 0 {
		goto an
	}
	cG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	k = cG
ao:
	if k != 0 {
		goto ap
	}
	q = 0
	r = j
	s = 1448
	t = d
	goto a
an:
	cH = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	k = cH
	goto ao
ap:
	cI = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[57])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if ba == 0 {
		goto aq
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	y = cK
ar:
	bb = 1448
	if y != 0 {
		goto as
	}
	D = k
	E = 0
	F = j
	G = bb
	H = d
	goto f
aq:
	cL = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	y = cL
	goto ar
as:
	B = Fn3746(m, k, y)
	a = m.M
	if B == 0 {
		D = k
		E = y
		F = j
		G = bb
		H = d
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[55])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto at
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	z = cO
au:
	if z != 0 {
		goto av
	}
	bF = 0
	goto v
at:
	cP = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	z = cP
	goto au
av:
	ab = Fn3745(m, B, z)
	a = m.M
	if ab == 0 {
		bF = z
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	bm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[51])))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[58])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if K == 0 {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		g = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	g = K
	goto k
aw:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto ax
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bo, cT)
	a = m.M
	if cU == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bp = Fn3501(m, ak)
	a = m.M
	if bp != 0 {
		g = bp
		goto k
	}
	goto j
N:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
az:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	L = al
	C = am
	bx = b + 64
	by = 4
	goto O
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, r, bV, ao, Y, Z, ap, aa, aq, ab, ar, ac, as, ad, at int32
	var bW, bX, au, bY, s, av, t, aw, bZ, u, ax, v, ay, b0, w, az int32
	var x, aA, y, aB, z, b1, ae, b2, g, A, aC, aD, B, aE, aF, aG int32
	var C, aH, af, ag, ah, ai, aI, aj, aJ, b3, D, aK, aL, b4, E, aM int32
	var aN, b5, F, aO, aP, G, aQ, j, b6, aR, aS, b7, b8, b9, k, l int32
	var n, H, ca, aT, aU, c, cb, aV, cc, cd, aW, aX, ce, aY, cf, aZ int32
	var cg, ch, a0, ci, a1, cj, a2, ck, cl, a3, cm, a4, cn, a5, co, cp int32
	var a6, a7, cq, ak, cr, o, a8, a9, cs, ct, cu, ba, e, cv, cw, al int32
	var am, bb, bc, bd, be, bf, h, p, bg, f, bh, bi, bj, bk, I, cx int32
	var bl, cy, bm, cz, cA, bn, J, bo, bp, bq, br, bs, d, bt, i, K int32
	var bu, bv, L, bw, bx, N, by, bz, O, bA, bB, P, bC, bD, Q, bE int32
	var bF, bG, R, cB, cC, cD, S, bH, bI, T, bJ, bK, U, bL, bM, V int32
	var bN, bO, W, bP, bQ, X, bR, bS, bT, q int32
	var an, cE, cF, cG int64
	_, _, _ = b6, b9, cD
	bU = m.G0
	b = bU - 128
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cE = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aR = j + 4318
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto K
	}
	aS = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, j+88888, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	bT = m.G1
	Fn5875(m, bT+67116, 46, bT+1686)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 18628
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+88888, b+32)
	a = m.M
	goto e
d:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[66])))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aV == 0 {
		goto M
	}
	cc = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, aU)
	a = m.M
	aW = cc
N:
	aX = 0
	if aX <= aW {
		goto O
	}
	d = 55
a:
	bt = m.G1
	Fn5875(m, bt+67116, d, bt+1686)
	a = m.M
	i = aX
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		q = i
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		q = i
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = i
	goto c
q:
	g = 0
	switch l2 + -2 {
	case 0:
		af = g
		ag = g
		ah = g
		goto y
	case 1:
		aF = g
		aG = g
		goto z
	case 2:
		aD = g
		goto A
	case 3:
		goto P
	default:
		goto H
	}
r:
	bW = m.G1
	bX = Fn6007(m, l3, l1+l2<<2, b+64, b+96, l2, Y, bW+68419)
	a = m.M
	if bX < 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au != 0 {
		t = au
		goto Q
	}
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[63])))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	t = s
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		v = aw
		goto S
	}
	bZ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = u
S:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		x = ay
		goto U
	}
	b0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[65])))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	x = w
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA != 0 {
		z = aA
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	z = y
W:
	if 1 < uint32(l2) {
		k = x
		l = v
		n = t
		H = z
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b1 == 0 {
		bG = l2
		goto w
	}
	ae = l2 + 1
	if ae == 2 {
		k = x
		l = v
		n = t
		H = z
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+96+ae<<2)))
	if b2 == 0 {
		bG = ae
		goto w
	}
	k = x
	l = v
	n = t
	H = z
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto u
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	if ah != 0 {
		aL = ah
		goto af
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[63])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aL = D
af:
	if ag != 0 {
		aN = ag
		goto ah
	}
	b4 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[64])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aN = E
ah:
	if af != 0 {
		aP = af
		goto aj
	}
	b5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[65])))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	aP = F
aj:
	G = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	k = aP
	l = aN
	n = aL
	H = G
	goto d
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	af = aF
	ag = aG
	ah = C
	goto y
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	aF = aD
	aG = B
	goto z
P:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aD = A
	goto A
I:
	aR = j + 5029
	goto J
K:
	aS = 2
	goto L
M:
	cd = m.Env.PyObject_SetAttr(m, c, aT, aU)
	a = m.M
	aW = cd
	goto N
O:
	ce = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[67])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aZ == 0 {
		goto ap
	}
	cg = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, n)
	a = m.M
	a0 = cg
aq:
	if 0 <= a0 {
		goto ar
	}
	d = 56
	goto a
ap:
	ch = m.Env.PyObject_SetAttr(m, c, aY, n)
	a = m.M
	a0 = ch
	goto aq
ar:
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a2 == 0 {
		goto as
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, l)
	a = m.M
	a3 = ck
at:
	if 0 <= a3 {
		goto au
	}
	d = 57
	goto a
as:
	cl = m.Env.PyObject_SetAttr(m, c, a1, l)
	a = m.M
	a3 = cl
	goto at
au:
	cm = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[69])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if a5 == 0 {
		goto av
	}
	co = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a6 = co
aw:
	if 0 <= a6 {
		goto ax
	}
	d = 58
	goto a
av:
	cp = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a6 = cp
	goto aw
ax:
	a7 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ak, cr)
	a = m.M
	if o == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		e = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	e = o
B:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G28
	if cv == cw {
		goto az
	}
	bf = b + 68
	h = 0
	p = e
	bg = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	f = Fn5873(m, p, bf, bg)
	a = m.M
	if h == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	I = 59
	if f == 0 {
		d = I
		goto a
	}
	cx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[72])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if bm == 0 {
		goto aB
	}
	cz = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, f)
	a = m.M
	bn = cz
aC:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if bn < 0 {
		goto aD
	}
	if 1073741823 < J {
		goto D
	}
	bo = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		i = bp
		goto x
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	i = br
	goto x
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto E
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a9, ct)
	a = m.M
	if cu != 0 {
		goto aE
	}
	d = 59
	goto a
E:
	ba = Fn5878(m, ak)
	a = m.M
	if ba != 0 {
		e = ba
		goto B
	}
	d = 59
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
az:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bf = b + 64
	h = am
	p = al
	bg = 2
	goto aA
aB:
	cA = m.Env.PyObject_SetAttr(m, c, bl, f)
	a = m.M
	bn = cA
	goto aC
aD:
	if 1073741823 < J {
		d = I
		goto a
	}
	bs = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = I
	goto a
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, N, bT, y, ag, O, ah, P, ai, Q, aj, R, ak, S, bU int32
	var bV, T, al, U, am, V, an, W, ao, z, bW, bX, bY, X, bZ, b0 int32
	var ap, aq, Y, ar, Z, b1, as, at, aa, i, j, b2, b3, b4, b5, au int32
	var av, aw, ax, b6, d, ab, k, ay, az, b7, b8, aA, c, aB, aC, aD int32
	var b9, ca, aE, aF, A, aG, cb, aH, ac, aI, aJ, n, cc, cd, ce, cf int32
	var aK, aL, cg, ch, ci, B, aM, ad, aN, aO, ae, aP, o, p, aQ, aR int32
	var e, aS, aT, cj, af, f, q, ck, cl, aU, aV, aW, aX, aY, g, l int32
	var aZ, cm, cn, C, a0, a1, a2, a3, a4, a5, a6, a7, a8, co, a9, ba int32
	var cp, cq, cr, bb, bc, r, s, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, t, u, v, bu, bv, bw, bx, by int32
	var bz, h, D, bA, bB, E, bC, bD, F, bE, bF, G, bG, bH, w, H int32
	var cs, ct, cu, I, bI, bJ, J, bK, bL, K, bM, bN, L, bO, bP, bQ int32
	var x int32
	var bR, cv, cw int64
	_, _, _, _, _ = bY, cf, ci, cr, cu
	bS = m.G0
	b = bS - 160
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	N = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	cv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	if l3 == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto s
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 9914
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 18628
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, z+88888, b+48)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bQ = m.G1
	Fn7211(m, bQ+9897, 212, bQ+2436)
	a = m.M
	x = 0
d:
	m.G0 = b + 160
	return x
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 9914
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 18628
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, H+88888, b+80)
	a = m.M
	goto b
O:
	w = j + 2
	goto a
P:
	w = j + 3
	goto a
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ab = 0
	k = m.Env.PySet_New(m, ab)
	a = m.M
	if k == ab {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b6
	az = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aA = 0
	c = m.Env.PyObject_VectorcallMethod(m, b8, b+128, int32(-2147483642), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c != 0 {
		goto S
	}
	bo = 214
	bp = 0
	bq = aA
T:
	br = m.G1
	Fn7211(m, br+9897, bo, br+2436)
	a = m.M
	bs = bp
	bt = bq
U:
	t = bs
	u = 0
	v = bt
V:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if t == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if v == 0 {
		h = u
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		h = u
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		x = h
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		x = h
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = h
	goto d
y:
	ap = 0
	aq = (ap - l2) & 3
	if aq == ap {
		aa = l2
		goto W
	}
	Y = b + 112 + l2<<2
	ar = aq
	Z = l2
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b1 == 0 {
		w = Z
		goto a
	}
	as = Z + 1
	at = ar + -1
	if at != 0 {
		Y = Y + 4
		ar = at
		Z = as
		goto X
	}
	aa = as
W:
	if uint32(l2+-1) < 3 {
		goto e
	}
	i = b + 112 + aa<<2
	j = aa
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b2 == 0 {
		w = j
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b3 != 0 {
		goto Z
	}
	w = j + 1
	goto a
L:
	X = 0
	bZ = m.G1
	b0 = Fn7273(m, l3, ag, b+128, X, b+112, l2, y, bZ+9914, X)
	a = m.M
	if b0 < X {
		goto b
	}
	goto y
s:
	if l2 != 4 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	goto e
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = 0
	bU = m.G1
	bV = Fn7273(m, l3, ag, b+128, S, b+112, l2, y, bU+9914, S)
	a = m.M
	if bV < S {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto u
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto v
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if b4 == 0 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if b5 == 0 {
		goto P
	}
	au = 4
	av = j + au
	if av != au {
		i = i + 16
		j = av
		goto Y
	}
	goto e
p:
	bn = 0
	bs = bn
	bt = bn
	goto U
g:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bm = m.G1
	Fn7211(m, bm+9897, 214, bm+2436)
	a = m.M
	goto p
A:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if r == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bj = m.G1
	Fn7211(m, bj+9897, 214, bj+2436)
	a = m.M
	goto p
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	co = Fn7309(m)
	a = m.M
	if co != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto aj
	}
	ba = 18628
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	cp = m.G38
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, a9+37992, b+32)
	a = m.M
ai:
	bb = 0
	if f != 0 {
		r = bb
		s = bb
		goto A
	}
	bc = m.G1
	Fn7211(m, bc+9897, 214, bc+2436)
	a = m.M
	goto p
Q:
	a5 = m.G1
	Fn7211(m, a5+9897, 213, a5+2436)
	a = m.M
	h = ab
	goto f
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G21
	if aD == b9 {
		goto al
	}
	ca = m.G20
	if aD != ca {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 2 {
		n = aE
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		aH = aF
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = cb
an:
	ac = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aI <= 1073741823 {
		aO = A
		ae = ac
		aP = aI
		goto F
	}
	o = A
	p = ac
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		g = o
		l = p
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = o
		aX = c
		aY = p
		goto H
	}
	g = o
	l = p
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	C = m.Env.PyObject_VectorcallMethod(m, cn, b+128, int32(-2147483644), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if C != 0 {
		goto ap
	}
	bo = 215
	bp = g
	bq = l
	goto T
H:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	g = aW
	l = aY
	goto h
am:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	f = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if f != 0 {
		goto aq
	}
	a6 = 0
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	o = aO
	p = ae
	goto G
ar:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
as:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aN {
		o = B
		p = ad
		goto G
	}
	aO = B
	ae = ad
	aP = aN
	goto F
E:
	if n < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cc = m.G1
	cd = m.G38
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+88972, b)
	a = m.M
	goto g
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 2 {
		goto ar
	}
	n = aJ
	goto E
at:
	if n < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aK = m.G1
	if n == 1 {
		goto au
	}
	aL = 18628
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + aL
	cg = m.G38
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aK+37992, b+16)
	a = m.M
	goto g
au:
	aL = 89434
	goto av
aq:
	q = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if q == 0 {
		a6 = 1
		goto C
	}
	ck = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cl = Fn7308(m, ck, 2)
	a = m.M
	if cl < 0 {
		r = q
		s = e
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		g = f
		l = q
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		g = f
		l = q
		goto h
	}
	aW = f
	aX = e
	aY = q
	goto H
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aw:
	t = g
	u = g
	v = l
	goto V
aj:
	ba = 89434
	goto ak
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bH, b, ad, ae, i, af, bI, P, Q, ag, R, ah, ai, aj, bJ int32
	var bK, ak, S, T, al, bL, am, an, U, u, v, bM, bN, bO, bP, ao int32
	var V, ap, W, aq, F, bQ, bR, bS, ar, q, j, bT, X, bU, y, as int32
	var at, bV, bW, bX, au, k, bY, av, bZ, aw, b0, b1, r, ax, ay, az int32
	var aA, aB, s, aC, d, aD, aE, w, e, b2, b3, b4, b5, b6, aF, b7 int32
	var b8, aG, b9, ca, cb, cc, aH, G, aI, aJ, aK, aL, aM, aN, aO, cd int32
	var Y, ce, z, aP, aQ, cf, cg, ch, aR, l, ci, aS, cj, aT, ck, cl int32
	var f, aU, aV, aW, cm, cn, g, aX, Z, aY, aZ, a0, co, cp, cq, cr int32
	var a1, a2, a3, a4, t, a5, n, a6, a7, cs, a8, ct, cu, a9, cv, cw int32
	var cx, cy, ba, bb, H, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var I, J, bn, bo, o, h, p, bp, bq, A, B, br, bs, aa, ab, c int32
	var bt, cz, x, C, bu, bv, K, bw, bx, by, bz, D, L, cA, cB, cC int32
	var N, bA, bB, O, bC, bD, bE, bF, bG, E int32
	var cD int64
	_, _ = bS, cC
	ac = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = 2
	if ad < l2 {
		goto L
	}
	ae = ad
M:
	i = m.Env.PyTuple_FromArray(m, l1+8, ae+-2)
	a = m.M
	if i == 0 {
		E = ac
		goto d
	}
	af = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto n
	}
	if P == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
N:
	ai = 2
	if l2 < ai {
		goto R
	}
	aj = ai
S:
	bJ = m.G1
	bK = Fn7624(m, l3, l1+l2<<2, b+56, b+72, aj, P, bJ+14539)
	a = m.M
	if bK < 0 {
		goto n
	}
	if 1 < l2 {
		goto e
	}
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto T
	}
	S = b + 72 + l2<<2
	T = l2
	al = ak
U:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL == 0 {
		D = T
		goto f
	}
	am = T + 1
	an = al + -1
	if an != 0 {
		S = S + 4
		T = am
		al = an
		goto U
	}
	U = am
T:
	if uint32(l2+1) < 3 {
		goto e
	}
	u = b + 72 + U<<2
	v = U
V:
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if bM == 0 {
		D = v
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bN != 0 {
		goto W
	}
	D = v + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 18628
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, L+88888, b+32)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bG = m.G1
	Fn7499(m, bG+14530, 270, bG+2191)
	a = m.M
	E = ac
d:
	m.G0 = b + 80
	return E
L:
	ae = l2
	goto M
X:
	D = v + 2
	goto f
Y:
	D = v + 3
	goto f
e:
	ar = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bT, X, bU)
	a = m.M
	if y == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		k = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	k = y
p:
	bY = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[83])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aw == 0 {
		goto aa
	}
	b0 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	r = b0
ab:
	if r != 0 {
		goto ac
	}
	o = 0
	h = k
	p = 272
b:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if o == 0 {
		c = p
		goto a
	}
	A = o
	B = p
r:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		c = B
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		c = B
		goto a
	}
	aa = A
	ab = B
s:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
a:
	bt = m.G1
	Fn7499(m, bt+14530, c, bt+2191)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = cz
	C = 0
t:
	if x == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= by {
		E = C
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		E = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = C
	goto d
m:
	if l2 < 2 {
		goto ad
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto e
R:
	aj = l2
	goto S
W:
	bO = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bO == 0 {
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bP == 0 {
		goto Y
	}
	ao = v + 4
	if ao != 2 {
		u = u + 16
		v = ao
		goto V
	}
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 18628
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, F+88888, b)
	a = m.M
	goto g
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, at, bW)
	a = m.M
	if bX != 0 {
		goto ag
	}
	c = 272
	goto a
u:
	au = Fn7512(m, X)
	a = m.M
	if au != 0 {
		k = au
		goto p
	}
	c = 272
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aa:
	b1 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	r = b1
	goto ab
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = m.Env.PySequence_Contains(m, r, j)
	a = m.M
	if !(0 <= az) {
		A = r
		B = 272
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if az != 1 {
		goto ah
	}
	s = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto ai
	}
	c = 273
	goto a
x:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		c = J
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo == 0 {
		aa = I
		ab = J
		goto s
	}
	c = J
	goto a
h:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if bk <= 1073741823 {
		goto aj
	}
	c = 275
	goto a
c:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		x = j
		C = bh
		goto t
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	x = j
	C = bj
	goto t
y:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto c
ah:
	aO = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[82])))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Y, ce)
	a = m.M
	if z == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		l = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	l = z
z:
	ci = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aT == 0 {
		goto al
	}
	ck = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	f = ck
am:
	if f != 0 {
		goto an
	}
	o = 0
	h = l
	p = 274
	goto b
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	d = m.Env.PyNumber_Add(m, s, i)
	a = m.M
	if d == 0 {
		A = s
		B = 273
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	w = 273
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		o = 0
		h = d
		p = w
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	b4 = m.G12
	b5 = m.Env.PyDict_SetItem(m, e, b3, b4)
	a = m.M
	if b5 < 0 {
		o = e
		h = d
		p = w
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+64))
	if aF == 0 {
		goto ap
	}
	b7 = m.G1
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+9520)
	a = m.M
	if b8 != 0 {
		o = e
		h = d
		p = w
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, j, d, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		G = aG
		goto B
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 != 0 {
		o = e
		h = d
		p = w
		goto b
	}
	ca = m.G1
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+36487)
	a = m.M
	o = e
	h = d
	p = w
	goto b
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN == 0 {
		bg = G
		goto y
	}
	goto c
ap:
	aH = m.Env.PyObject_Call(m, j, d, e)
	a = m.M
	if aH == 0 {
		o = e
		h = d
		p = w
		goto b
	}
	G = aH
	goto B
ak:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto E
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aQ, cg)
	a = m.M
	if ch != 0 {
		goto aq
	}
	c = 274
	goto a
E:
	aR = Fn7512(m, Y)
	a = m.M
	if aR != 0 {
		l = aR
		goto z
	}
	c = 274
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
al:
	cl = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	f = cl
	goto am
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, cn, b+56, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto l
	}
	Z = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		aZ = Z
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY
as:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		c = 274
		goto a
	}
	co = m.G11
	if g == co {
		goto G
	}
	cp = m.G12
	if g == cp {
		goto G
	}
	cq = m.G5
	if g != cq {
		goto at
	}
G:
	cr = m.G11
	a2 = base.B2i32(g == cr)
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if a2 != 0 {
		goto c
	}
	t = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if t != 0 {
		goto av
	}
	c = 275
	goto a
at:
	a1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto au
	}
	I = g
	J = 274
	goto x
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	n = m.Env.PyNumber_Add(m, t, i)
	a = m.M
	if n == 0 {
		I = t
		J = 275
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+64))
	if a8 == 0 {
		goto ax
	}
	ct = m.G1
	cu = m.Env.Py_EnterRecursiveCall(m, ct+9520)
	a = m.M
	if cu != 0 {
		goto h
	}
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, j, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		H = a9
		goto J
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto h
	}
	cw = m.G1
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+36487)
	a = m.M
	goto h
J:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto c
	}
	bg = H
	goto y
ax:
	ba = 0
	bb = m.Env.PyObject_Call(m, j, n, ba)
	a = m.M
	if bb == ba {
		goto h
	}
	H = bb
	goto J
aj:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	bm = 275
	if bl != 0 {
		c = bm
		goto a
	}
	aa = n
	ab = bm
	goto s
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bU, b, P, Q, R, am, S, an, T, ao, U, ap, V, aq, bV int32
	var bW, ar, bX, as, bY, at, t, au, bZ, av, b0, aw, u, b1, W, b2 int32
	var X, b3, z, ax, ay, A, az, Y, Z, aa, aA, ab, aB, ac, aC, b4 int32
	var aD, b5, aE, ad, b6, aF, b7, aG, v, b8, aH, aI, b9, ca, cb, l int32
	var n, cc, aJ, ae, af, e, cd, aK, ce, cf, aL, aM, cg, aN, ch, aO int32
	var ci, cj, aP, aQ, ck, ag, cl, w, aR, aS, cm, cn, co, aT, c, cp int32
	var ah, ai, B, cq, cr, cs, aU, o, ct, cu, p, aV, aW, cv, cw, aj int32
	var ak, aX, aY, aZ, a0, q, a1, f, a2, cx, h, a3, g, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, cy, bd, cz, be, cA, cB, bf, C, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, r, i, j, k, bp, bq, br, bs, bt int32
	var bu, bv, bw, d, bx, s, D, by, bz, E, bA, bB, F, bC, bD, G int32
	var bE, bF, H, bG, bH, al, I, cC, cD, cE, J, bI, bJ, K, bK, bL int32
	var L, bM, bN, N, bO, bP, O, bQ, bR, bS, x int32
	var bT, cF, cG, cH int64
	_, _, _ = b8, cb, cE
	y = 0
	bU = m.G0
	b = bU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	P = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	if l3 == y {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	b8 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto N
	}
	aH = v + 4318
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 3 {
		goto P
	}
	aI = 5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, v+88888, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bS = m.G1
	Fn7499(m, bS+65150, 549, bS+2191)
	a = m.M
	x = 0
d:
	m.G0 = b + 128
	return x
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, I+88888, b+32)
	a = m.M
	goto e
b:
	cc = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[90])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aK == 0 {
		goto R
	}
	ce = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, e, aJ, af)
	a = m.M
	aL = ce
S:
	aM = 0
	if aM <= aL {
		goto T
	}
	d = 550
a:
	bx = m.G1
	Fn7499(m, bx+65150, d, bx+2191)
	a = m.M
	s = aM
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		x = s
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		x = s
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		x = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = s
	goto d
s:
	switch l2 + -3 {
	case 0:
		Y = y
		Z = 0
		goto z
	case 1:
		ay = y
		goto A
	case 2:
		goto U
	default:
		goto M
	}
t:
	bV = m.G1
	bW = Fn7624(m, l3, l1+l2<<2, b+96, b+64, l2, Q, bV+68419)
	a = m.M
	if bW < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		t = ar
		goto V
	}
	bX = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < as {
		goto W
	}
	bY = m.G11
	*(*int32)(unsafe.Add(a, uint32(bY))) = as + 1
W:
	at = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	t = at
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		u = au
		goto X
	}
	bZ = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto Y
	}
	b0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
Y:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	u = aw
X:
	if 2 < uint32(l2) {
		l = u
		n = t
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if b1 != 0 {
		goto Z
	}
	al = l2
	goto j
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto v
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto w
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	goto x
Z:
	W = l2 + 1
	if W == 3 {
		l = u
		n = t
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if b2 == 0 {
		al = W
		goto j
	}
	X = l2 + 2
	if X == 3 {
		l = u
		n = t
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if b3 == 0 {
		al = X
		goto j
	}
	l = u
	n = t
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if Z != 0 {
		ad = Z
		goto ai
	}
	b4 = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aD {
		goto aj
	}
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b5))) = aD + 1
aj:
	aE = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	ad = aE
ai:
	if Y != 0 {
		l = Y
		n = ad
		goto b
	}
	b6 = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aF {
		goto ak
	}
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
ak:
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	l = aG
	n = ad
	goto b
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	Y = ay
	Z = A
	goto z
U:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	ay = z
	goto A
N:
	aH = v + 5029
	goto O
P:
	aI = 3
	goto Q
R:
	cf = m.Env.PyObject_SetAttr(m, e, aJ, af)
	a = m.M
	aL = cf
	goto S
T:
	cg = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[91])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aO == 0 {
		goto an
	}
	ci = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, e, aN, ae)
	a = m.M
	aP = ci
ao:
	if 0 <= aP {
		goto ap
	}
	d = 551
	goto a
an:
	cj = m.Env.PyObject_SetAttr(m, e, aN, ae)
	a = m.M
	aP = cj
	goto ao
ap:
	aQ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81])))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if w == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		c = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	c = w
B:
	cp = m.G1
	ah = 0
	ai = 557
	B = m.Env.PyObject_Repr(m, e)
	a = m.M
	if B != 0 {
		goto ar
	}
	r = c
	i = ai
	j = ah
	k = 0
o:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if k == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		d = i
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		d = i
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		d = i
		goto a
	}
	bv = i
	bw = j
as:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto D
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aS, cn)
	a = m.M
	if co != 0 {
		goto at
	}
	d = 552
	goto a
D:
	aT = Fn7512(m, ag)
	a = m.M
	if aT != 0 {
		c = aT
		goto B
	}
	d = 552
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[93])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cs = m.G10
	if cr == cs {
		o = B
		goto E
	}
	aU = Fn7674(m, B, cq)
	a = m.M
	if aU != 0 {
		o = aU
		goto E
	}
	r = c
	i = ai
	j = ah
	k = 0
	goto o
E:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[94])))
	p = m.Env.PyUnicode_Concat(m, cu, o)
	a = m.M
	if p == 0 {
		r = c
		i = ai
		j = ah
		k = o
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G28
	if cv == cw {
		goto au
	}
	q = c
	a1 = b + 96 | 4
	f = 0
	a2 = -2147483644
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cx = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[95])))
	if h == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
ax:
	g = m.Env.PyObject_Vectorcall(m, q, a1, a2, h)
	a = m.M
	if f == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	bc = 552
	if g == 0 {
		d = bc
		goto a
	}
	cy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[96])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if be == 0 {
		goto ay
	}
	cA = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, e, bd, g)
	a = m.M
	bf = cA
az:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf < 0 {
		goto aA
	}
	if 1073741823 < C {
		goto J
	}
	bg = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		s = bh
		goto y
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	s = bj
	goto y
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	q = aj
	a1 = b + 96
	f = ak
	a2 = 5
	goto av
aw:
	bm = 0
	if f == bm {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	r = q
	i = 552
	j = p
	k = bm
	goto o
ay:
	cB = m.Env.PyObject_SetAttr(m, e, bd, g)
	a = m.M
	bf = cB
	goto az
aA:
	if 1073741823 < C {
		d = bc
		goto a
	}
	bk = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	bl = 552
	if bk == 0 {
		bv = bl
		bw = g
		goto as
	}
	d = bl
	goto a
}
func Fn8996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bD, d, bE, W, X, au, bF, bG, s, H, bH, bI, bJ, I, av int32
	var g, f, aw, J, bK, bL, bM, ax, ay, bN, az, bO, aA, bP, bQ, t int32
	var bR, bS, bT, aB, aC, aD, aE, bU, aF, bV, aG, bW, bX, c, aH, bY int32
	var Y, bZ, y, aI, aJ, b0, b1, b2, aK, i, b3, aL, b4, aM, b5, b6 int32
	var b, z, aN, aO, A, b7, aP, b8, b9, Z, aQ, ca, aa, aR, ab, j int32
	var cb, cc, cd, ce, cf, K, aS, aT, cg, aU, ch, L, ac, aV, aW, aX int32
	var aY, aZ, B, a0, ad, ae, af, ci, cj, ag, a1, ck, ah, a2, cl, ai int32
	var a3, aj, k, cm, cn, co, cp, cq, N, a4, a5, cr, cs, ct, cu, cv int32
	var a6, cw, cx, cy, cz, cA, a7, cB, cC, cD, cE, l, cF, cG, cH, cI int32
	var cJ, O, a8, a9, ak, al, q, ba, cK, cL, am, e, bb, bc, bd, be int32
	var cM, bf, cN, bg, cO, cP, n, cQ, bh, cR, bi, cS, cT, u, bj, bk int32
	var bl, cU, cV, cW, bm, bn, bo, bp, an, ao, ap, v, o, r, w, x int32
	var bq, br, bs, bt, P, Q, R, bu, bv, C, S, bw, bx, by, aq, cX int32
	var ar, T, U, as, bz, p, h, V, bA, bB, bC, D, E int32
	var cY int64
	var cZ, c0, F, G float64
	_, _ = bJ, bM
	at = 0
	bD = m.G0
	d = bD - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = at
	bE = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cY
	if l3 == at {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 80450
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 89434
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, J+88888, d)
	a = m.M
d:
	bC = m.G1
	Fn8860(m, bC+80440, 276, bC+2241)
	a = m.M
	D = 0
	E = d
h:
	m.G0 = E + 80
	return D
e:
	V = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if V == 0 {
		D = p
		E = h
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		D = p
		E = h
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		D = p
		E = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	D = p
	E = h
	goto h
H:
	bN = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[98])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aA == 0 {
		goto I
	}
	bP = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	t = bP
J:
	if t != 0 {
		goto K
	}
	aB = 0
L:
	aC = 0
	v = aC
	o = aB
	r = f
	w = aC
	x = 277
g:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if o == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if v == 0 {
		C = w
		S = x
		goto k
	}
	P = v
	Q = w
	R = x
M:
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		C = Q
		S = R
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		C = Q
		S = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = Q
	S = R
k:
	bw = m.G1
	Fn8860(m, bw+80440, S, bw+2241)
	a = m.M
	if C != 0 {
		aq = C
		goto s
	}
	p = 0
	h = d
	goto e
N:
	if s == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
l:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto H
	}
	aw = m.G1
	Fn8860(m, aw+80440, 277, aw+2241)
	a = m.M
	p = 0
	h = d
	goto e
p:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = I
	g = I
	goto l
q:
	bF = m.G1
	bG = Fn8960(m, l3, l1+l2<<2, d+64, d+76, l2, W, bF+80450)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bG < 0 {
		goto N
	}
	if l2 != 0 {
		g = s
		goto l
	}
	if s != 0 {
		g = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H + 80450
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H + 89434
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, H+88888, d+32)
	a = m.M
	goto d
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = X
	goto q
I:
	bQ = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	t = bQ
	goto J
t:
	if 1073741823 < ar {
		p = T
		h = U
		goto e
	}
	bz = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bz
	if bz != 0 {
		p = T
		h = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	p = T
	h = U
	goto e
s:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cX
	T = 0
	U = d
	as = aq
	goto t
u:
	by = m.G1
	Fn8860(m, by+80440, bx, by+2241)
	a = m.M
	aq = f
	goto s
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bU = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[99])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aG == 0 {
		goto R
	}
	bW = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	c = bW
S:
	if c != 0 {
		goto T
	}
	bx = 278
	goto u
K:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[98])))
	bT = m.Env.PyDict_SetItem(m, f, bS, t)
	a = m.M
	if 0 <= bT {
		goto Q
	}
	aB = t
	goto L
R:
	bX = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	c = bX
	goto S
T:
	aH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[100])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[101])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bY, Y, bZ)
	a = m.M
	if y == 0 {
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		i = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	i = y
w:
	b3 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102])))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aM == 0 {
		goto V
	}
	b5 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	b = b5
W:
	z = 278
	if b == 0 {
		an = i
		ao = c
		ap = z
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G27
	if A != b7 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = m.G27
	if aP != b8 {
		goto Y
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(cZ, c0) != 0 {
		goto b
	}
	e = 1
a:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	if e == 0 {
		goto i
	}
	cM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[99])))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bg == 0 {
		goto Z
	}
	cO = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	n = cO
aa:
	if n != 0 {
		goto ab
	}
	bx = 281
	goto u
m:
	v = 0
	o = an
	r = ao
	w = f
	x = ap
	goto g
A:
	an = 0
	ao = c
	ap = 278
	goto m
U:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn8866(m, Y)
	a = m.M
	if aK == 0 {
		goto A
	}
	i = aK
	goto w
V:
	b6 = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	b = b6
	goto W
n:
	e = base.B2i32(am != 0)
	goto a
b:
	e = 0
	goto a
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = cK - cL
	goto n
c:
	ba = 0
	if q < ba {
		v = b
		o = ba
		r = c
		w = f
		x = z
		goto g
	}
	e = q
	goto a
o:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	q = al
	goto c
f:
	l = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if l != 0 {
		goto ae
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
X:
	cg = m.G26
	if A != cg {
		goto af
	}
	if c == b {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G26
	if aU != ch {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != ac {
		goto ah
	}
	B = int32(uint32(L) >> 3)
ai:
	if B != 0 {
		goto aj
	}
	e = 0
	goto a
Y:
	b9 = m.G26
	if aP != b9 {
		goto f
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Z) {
		goto ak
	}
	aQ = 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_eq(F, base.F64_convert_i32_s(ca*(aQ-Z&3))) != 0 {
		goto b
	}
	e = aQ
	goto a
ak:
	aa = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		e = aa
		goto a
	}
	aR = Z & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto al
	}
	ab = 1
	if uint32(ab) < uint32(aR) {
		e = ab
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		e = ab
		goto a
	}
am:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if j != 0 {
		goto an
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
al:
	if aR == 0 {
		e = aa
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		e = aa
		goto a
	}
	goto am
an:
	cb = m.G11
	if j == cb {
		goto B
	}
	cc = m.G12
	if j == cc {
		goto B
	}
	cd = m.G5
	if j != cd {
		goto ao
	}
B:
	ce = m.G11
	K = base.B2i32(j == ce)
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		q = K
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT == 0 {
		ak = j
		al = K
		goto o
	}
	q = K
	goto c
ao:
	cf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	K = cf
	goto ap
af:
	cr = m.G10
	if A != cr {
		goto aq
	}
	if c == b {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = m.G10
	if cs != ct {
		goto f
	}
	cu = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(cu == 0)
	goto a
ag:
	ck = m.G27
	if aU != ck {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ah) {
		goto ar
	}
	a2 = 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(G, base.F64_convert_i32_s(cl*(a2-ah&3))) != 0 {
		e = a2
		goto a
	}
	goto b
ah:
	aV = 3
	aW = L & aV
	if aW != ac&aV {
		e = 1
		goto a
	}
	aX = 1
	aY = 3
	aZ = int32(uint32(L) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ac)>>(uint(aY)%32)) != 0)&base.B2i32(aW != aX) != 0 {
		e = aX
		goto a
	}
	B = aZ
	goto ai
aj:
	if B == 1 {
		goto ad
	}
	a0 = B<<2 + 8
	ad = B
	ae = c + a0
	af = b + a0
as:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = ci - cj
	if uint32(ad) < 2 {
		am = ag
		goto n
	}
	a1 = -4
	if ag == 0 {
		ad = ad + -1
		ae = ae + a1
		af = af + a1
		goto as
	}
	am = ag
	goto n
ar:
	ai = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		e = ai
		goto a
	}
	a3 = ah & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto at
	}
	aj = 1
	if uint32(aj) < uint32(a3) {
		e = aj
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		e = aj
		goto a
	}
au:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if k != 0 {
		goto av
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
at:
	if a3 == 0 {
		e = ai
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		e = ai
		goto a
	}
	goto au
av:
	cm = m.G11
	if k == cm {
		goto C
	}
	cn = m.G12
	if k == cn {
		goto C
	}
	co = m.G5
	if k != co {
		goto aw
	}
C:
	cp = m.G11
	N = base.B2i32(k == cp)
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		q = N
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 == 0 {
		ak = k
		al = N
		goto o
	}
	q = N
	goto c
aw:
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = cq
	goto ax
aq:
	cv = m.G32
	if A != cv {
		goto ay
	}
	if c == b {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = m.G32
	if a6 != cw {
		goto az
	}
	cx = Fn8997(m, c, b)
	a = m.M
	e = cx
	goto a
ay:
	cA = m.G41
	if A != cA {
		goto f
	}
	if c == b {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = m.G41
	if a7 != cB {
		goto aA
	}
	cC = Fn8999(m, c, b)
	a = m.M
	e = cC
	goto a
az:
	cy = m.G41
	if a6 != cy {
		goto f
	}
	cz = Fn8998(m, c, b)
	a = m.M
	e = cz
	goto a
aA:
	cD = m.G32
	if a7 != cD {
		goto f
	}
	cE = Fn9000(m, c, b)
	a = m.M
	e = cE
	goto a
ae:
	cF = m.G11
	if l == cF {
		goto D
	}
	cG = m.G12
	if l == cG {
		goto D
	}
	cH = m.G5
	if l != cH {
		goto aB
	}
D:
	cI = m.G11
	O = base.B2i32(l == cI)
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		q = O
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		q = O
		goto c
	}
	ak = l
	al = O
	goto o
aB:
	cJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	O = cJ
	goto aC
i:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo <= 1073741823 {
		goto aD
	}
	p = f
	h = d
	goto e
Z:
	cP = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	n = cP
	goto aa
ab:
	cQ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[103])))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bi == 0 {
		goto aE
	}
	cS = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, n, bh)
	a = m.M
	u = cS
aF:
	if u != 0 {
		goto aG
	}
	P = n
	Q = f
	R = 281
	goto M
aE:
	cT = m.Env.PyObject_GetAttr(m, n, bh)
	a = m.M
	u = cT
	goto aF
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bl = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[99])))
	cW = m.Env.PyDict_SetItem(m, f, cV, u)
	a = m.M
	if !(bl <= cW) {
		an = bl
		ao = u
		ap = 281
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto i
aD:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	ar = bp
	T = f
	U = d
	as = f
	goto t
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ad, bL, O, P, ae, Q, af, R, bM, bN, bO, bP, ag, bQ int32
	var bR, bS, B, bT, bU, bV, C, ah, ai, S, aj, ak, T, al, bW, am int32
	var bX, bY, bZ, an, u, b0, ao, b1, x, b2, ap, aq, ar, b3, b4, b5 int32
	var D, as, at, au, b6, j, av, aw, b7, b8, b9, ax, c, ay, U, az int32
	var aA, aB, ca, cb, cc, cd, aC, aD, ce, aE, cf, aF, cg, ch, k, ci int32
	var cj, ck, cl, aG, aH, aI, aJ, aK, cm, aL, cn, aM, co, cp, f, cq int32
	var aN, cr, aO, cs, ct, i, V, s, aP, aQ, aR, W, cu, cv, aS, aT int32
	var aU, aV, cw, X, E, aW, g, cx, aX, cy, aY, cz, cA, e, cB, cC int32
	var cD, cE, aZ, a0, a1, v, a2, t, z, Y, d, cF, a3, cG, cH, cI int32
	var cJ, F, a4, a5, Z, cK, G, a6, a7, a8, h, cL, a9, cM, cN, ba int32
	var cO, aa, cP, cQ, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var cR, bn, bo, bp, r, l, n, o, p, q, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, y, ab, ac, bA, bB, bC, bD, H, I, J, K, bE int32
	var bF, w, L, bG, bH, N, bI, bJ, A int32
	var cS int64
	_, _, _ = bV, b2, b5
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cS = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 79869
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ap = x + 4318
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto U
	}
	aq = 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto W
	}
	ar = x + 18628
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, x+88888, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	au = m.G1
	Fn9206(m, au+79280, 487, au+2134)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
u:
	av = 490
	if j != 0 {
		goto Y
	}
	ab = 0
	ac = av
v:
	bA = m.G1
	Fn9206(m, bA+79280, ac, bA+2134)
	a = m.M
	H = 0
	I = ab
w:
	if I == 0 {
		w = H
		goto j
	}
	J = H
	K = I
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		w = J
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		w = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = J
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		A = w
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = w
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = w
	goto f
aa:
	b6 = m.Env.PyObject_GetAttr(m, u, an)
	a = m.M
	j = b6
	goto u
g:
	bZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ao == 0 {
		goto aa
	}
	b1 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, u, an)
	a = m.M
	j = b1
	goto u
r:
	switch l2 + -1 {
	case 0:
		ak = 1
		goto x
	case 1:
		goto ab
	default:
		goto R
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
s:
	R = 0
	bM = m.G1
	bN = Fn9333(m, l3, l1+l2<<2, b+64, R, b+56, l2, O, bM+79869, R)
	a = m.M
	if bN < R {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bO != 0 {
		goto ac
	}
	bP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ag {
		goto ad
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ag + 1
ad:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
ac:
	if l2 != 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+88888, b+32)
	a = m.M
	goto h
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	goto s
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto t
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if ak == 0 {
		goto g
	}
	bW = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < am {
		goto ah
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = am + 1
ah:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	goto g
ab:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	ak = 0
	goto x
S:
	ap = x + 5029
	goto T
U:
	aq = 1
	goto V
W:
	ar = x + 89434
	goto X
y:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC <= 1073741823 {
		goto aj
	}
	H = bB
	I = c
	goto w
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
ak:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ax = 0
	c = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto l
	}
	U = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		aA = U
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto l
	}
	aA = az
al:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if c == 0 {
		ab = ax
		ac = av
		goto v
	}
	ca = m.G11
	if c == ca {
		goto z
	}
	cb = m.G12
	if c == cb {
		goto z
	}
	cc = m.G5
	if c != cc {
		goto am
	}
z:
	cd = m.G11
	aD = base.B2i32(c == cd)
an:
	if aD == 0 {
		goto y
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[108])))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aF == 0 {
		goto ao
	}
	cg = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, u, aE)
	a = m.M
	k = cg
ap:
	if k == 0 {
		goto A
	}
	ci = m.G11
	if k == ci {
		goto B
	}
	cj = m.G12
	if k == cj {
		goto B
	}
	ck = m.G5
	if k != ck {
		goto aq
	}
B:
	cl = m.G11
	aI = base.B2i32(k == cl)
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if aI != 0 {
		goto y
	}
	cm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[109])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aM == 0 {
		goto as
	}
	co = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = co
at:
	if f != 0 {
		goto au
	}
	y = 492
c:
	ab = c
	ac = y
	goto v
A:
	y = 491
	goto c
am:
	aC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aC < 0 {
		goto A
	}
	aD = aC
	goto an
ao:
	ch = m.Env.PyObject_GetAttr(m, u, aE)
	a = m.M
	k = ch
	goto ap
a:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if n == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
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
	if p == 0 {
		y = o
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		y = o
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		y = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = o
	goto c
av:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G21
	if cu != cv {
		goto aw
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto ax
	}
	g = i
p:
	cx = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[110])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aY == 0 {
		goto ay
	}
	cz = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	e = cz
az:
	if e == 0 {
		goto E
	}
	cB = m.G11
	if e == cB {
		goto F
	}
	cC = m.G12
	if e == cC {
		goto F
	}
	cD = m.G5
	if e != cD {
		goto aA
	}
F:
	cE = m.G11
	a1 = base.B2i32(e == cE)
aB:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 != 0 {
		goto aC
	}
	if 1073741823 < v {
		goto G
	}
	a2 = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		d = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
	if z == 1073741823 {
		d = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	if z == 0 {
		Y = t
		goto H
	}
	d = t
b:
	cF = m.G1
	a3 = m.G5
	cG = m.G13
	if d != a3 {
		goto aD
	}
	bj = cF + 48097
	bk = 0
	bl = a3
	bm = cG
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, cR, bj)
	a = m.M
	r = f
	l = bk
	n = g
	o = s
	p = 0
	q = bl
	goto a
I:
	W = 0
	r = aP
	l = W
	n = W
	o = aQ
	p = aR
	q = W
	goto a
aq:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ar
	}
	aP = k
	aQ = 491
	aR = aG
	goto I
as:
	cp = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cp
	goto at
au:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto aF
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	i = cs
aG:
	V = 0
	s = 492
	if i != 0 {
		goto av
	}
	aP = f
	aQ = s
	aR = V
	goto I
aF:
	ct = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	i = ct
	goto aG
J:
	if 1073741823 < X {
		g = E
		goto p
	}
	aW = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		g = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = E
	goto p
aw:
	aU = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if aU != 0 {
		goto aH
	}
	aV = 0
	r = f
	l = i
	n = aV
	o = s
	p = V
	q = aV
	goto a
ax:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	X = aT
	E = i
	goto J
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	X = cw
	E = aU
	goto J
ay:
	cA = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	e = cA
	goto az
E:
	bp = 0
	r = f
	l = bp
	n = g
	o = s
	p = V
	q = bp
	goto a
aA:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto aB
	}
	r = f
	l = 0
	n = g
	o = s
	p = e
	q = aZ
	goto a
H:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = Y
	goto b
aC:
	if 1073741823 < v {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		d = e
		goto b
	}
	Y = e
	goto H
K:
	bo = 0
	r = f
	l = bo
	n = g
	o = s
	p = bo
	q = d
	goto a
L:
	bn = 0
	r = f
	l = h
	n = g
	o = s
	p = bn
	q = bn
	goto a
q:
	J = bc
	K = c
	goto Z
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G9
	if cH != cI {
		goto aI
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ != 1 {
		goto aJ
	}
	h = d
d:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if a9 == 0 {
		goto aK
	}
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+9520)
	a = m.M
	if cN != 0 {
		goto L
	}
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, f, g, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		bc = ba
		goto M
	}
	cO = m.G1
	aa = 0
	cP = m.G16
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == aa {
		goto aL
	}
	r = f
	l = h
	n = g
	o = s
	p = 0
	q = aa
	goto a
N:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = a8
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cK = m.G9
	G = Fn9204(m, cK, b+68, -2147483647, Z)
	a = m.M
	if G == Z {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		h = G
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		h = G
		goto d
	}
	a8 = G
	goto N
aJ:
	F = m.Env.PyDict_Copy(m, d)
	a = m.M
	if F == 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		h = F
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 == 0 {
		a8 = F
		goto N
	}
	h = F
	goto d
aL:
	bj = cO + 36487
	bk = h
	bl = aa
	bm = cP
	goto aE
M:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto P
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
aK:
	bb = m.Env.PyObject_Call(m, f, g, h)
	a = m.M
	if bb == 0 {
		goto L
	}
	bc = bb
	goto M
aj:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	H = bD
	I = c
	goto w
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, P, bN, Q, R, ah, S, ai, T, aj, U, ak, bO, bP, al int32
	var bQ, am, bR, an, v, ao, bS, ap, bT, aq, w, bU, V, bV, W, x int32
	var ar, as, y, at, X, Y, Z, au, aa, av, bW, aw, bX, ax, ab, bY int32
	var ay, bZ, az, p, b0, aA, aB, b1, b2, b3, c, q, b4, l, aC, b5 int32
	var aD, b6, z, b7, d, aE, aF, b8, b9, ca, cb, cc, aG, aH, aI, cd int32
	var ce, cf, aJ, e, cg, aK, ch, aL, ci, cj, g, A, aM, ck, cl, ac int32
	var ad, aN, aO, aP, aQ, aR, r, n, aS, B, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, f, cm, a1, cn, a2, co, cp, h, C, a3, cq, cr, ae, af int32
	var a4, a5, a6, a7, a8, s, o, a9, ba, D, bb, bc, bd, be, cs, ct int32
	var bf, cu, bg, bh, i, bi, cv, cw, bj, bk, bl, cx, bm, cy, bn, bo int32
	var bp, ag, j, k, bq, E, t, br, bs, F, bt, bu, G, bv, bw, H int32
	var bx, by, I, bz, bA, bB, J, cz, cA, cB, K, bC, bD, L, bE, bF int32
	var N, bG, bH, O, bI, bJ, bK, u int32
	var bL, cC, cD int64
	_, _, _ = b0, b3, cB
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	P = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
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
		goto t
	case 3:
		goto u
	case 4:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9771
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto N
	}
	aA = p + 4318
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 2 {
		goto P
	}
	aB = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+88888, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bK = m.G1
	Fn9467(m, bK+9755, 1871, bK+2593)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 9771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, J+88888, b+32)
	a = m.M
	goto g
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
R:
	b5 = m.G5
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[115])))
	z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[116])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, b6, z, b7)
	a = m.M
	if c != b5 {
		goto S
	}
	if d == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		f = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
	f = d
w:
	cm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a2 == 0 {
		goto U
	}
	co = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = co
V:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto W
	}
	if 1073741823 < C {
		goto x
	}
	a3 = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = m.G28
	if cq == cr {
		goto X
	}
	a8 = b + 68
	s = h
	o = 0
	a9 = -2147483648
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	D = Fn9476(m, s, a8, a9)
	a = m.M
	if o == ba {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cs = m.G5
	if D != 0 {
		goto Z
	}
	j = 1879
	k = cs
a:
	bq = m.G1
	Fn9467(m, bq+9755, j, bq+2593)
	a = m.M
	E = k
	t = 0
aa:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		u = t
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		u = t
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = t
	goto e
q:
	W = 0
	switch l2 + -2 {
	case 0:
		X = W
		Y = W
		goto A
	case 1:
		as = W
		goto B
	case 2:
		goto ab
	default:
		goto M
	}
r:
	bO = m.G1
	bP = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bO+9771)
	a = m.M
	if bP < 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		v = al
		goto ac
	}
	bQ = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < am {
		goto ad
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = am + 1
ad:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	v = an
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		w = ao
		goto ae
	}
	bS = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ap {
		goto af
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap + 1
af:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	w = aq
ae:
	if 1 < uint32(l2) {
		c = v
		q = w
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto v
	}
	V = l2 + 1
	if V == 2 {
		c = v
		q = w
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bV == 0 {
		bB = V
		goto v
	}
	c = v
	q = w
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		ab = X
		goto am
	}
	bW = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aw {
		goto an
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aw + 1
an:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ab = ax
am:
	if Y != 0 {
		c = ab
		q = Y
		goto b
	}
	bY = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ay {
		goto ao
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay + 1
ao:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	c = ab
	q = az
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	X = y
	Y = as
	goto A
ab:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	as = x
	goto B
N:
	aA = p + 5029
	goto O
P:
	aB = 2
	goto Q
o:
	j = ag
	k = c
	goto a
C:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ag = bo
	goto o
W:
	cx = m.G5
	if C <= 1073741823 {
		goto ar
	}
	j = 1879
	k = cx
	goto a
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bj = m.Env.PyObject_VectorcallMethod(m, cw, b+64, int32(-2147483644), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bj == 0 {
		goto at
	}
	E = i
	t = bj
	goto aa
E:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = bh
	goto c
S:
	if d == 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
	e = d
F:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[117])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto av
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	g = ci
aw:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto ax
	}
	if 1073741823 < A {
		goto G
	}
	aM = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = m.G28
	if ck == cl {
		goto ay
	}
	aR = b + 68
	r = g
	n = 0
	aS = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	B = Fn9476(m, r, aR, aS)
	a = m.M
	if n == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		i = B
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		i = B
		goto c
	}
	bh = B
	goto E
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto I
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.G5
	cb = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if cb != 0 {
		goto aA
	}
	j = 1879
	k = ca
	goto a
I:
	cc = m.G5
	aG = Fn9486(m, z)
	a = m.M
	if aG != 0 {
		f = aG
		goto w
	}
	j = 1879
	k = cc
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
f:
	ag = 1881
	goto o
au:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto aB
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aJ = Fn9486(m, z)
	a = m.M
	if aJ == 0 {
		goto f
	}
	e = aJ
	goto F
av:
	cj = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	g = cj
	goto aw
ax:
	if 1073741823 < A {
		goto f
	}
	aZ = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = 1881
	if aZ == 0 {
		bo = a0
		bp = e
		goto C
	}
	ag = a0
	goto o
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	aR = b + 64
	r = ac
	n = ad
	aS = 2
	goto az
U:
	cp = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = cp
	goto V
X:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	a8 = b + 64
	s = ae
	o = af
	a9 = 1
	goto Y
Z:
	ct = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bf {
		i = D
		goto c
	}
	cu = m.G5
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = bg
	if bg != 0 {
		i = D
		goto c
	}
	bh = D
	goto E
at:
	j = 1883
	k = i
	goto a
ar:
	bm = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	cy = m.G5
	bn = 1879
	if bm != 0 {
		j = bn
		k = cy
		goto a
	}
	bo = bn
	bp = f
	goto C
}
func Fn9971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ax, bU, Q, ay, ak, az, al, aA, am, bV, bW, an, aB, ao int32
	var aC, R, bX, bY, bZ, ap, b0, b1, aD, aq, ar, aE, b2, aF, aG, as int32
	var A, B, b3, b4, b5, b6, aH, b7, j, aI, b8, b9, aJ, aK, S, aL int32
	var ca, aM, T, aN, aO, G, cb, cc, cd, ce, aP, aQ, cf, cg, ch, aR int32
	var U, aS, V, aT, g, ci, at, C, au, aU, cj, ck, aV, aW, aX, aY int32
	var aZ, cl, a0, a1, cm, cn, co, W, a2, d, c, n, cp, cq, cr, a3 int32
	var a4, a5, X, av, cs, ct, cu, a6, a7, cv, cw, i, a8, a9, cx, ba int32
	var cy, bb, cz, cA, e, Y, bc, bd, cB, cC, be, bf, f, cD, cE, cF int32
	var cG, cH, cI, cJ, bg, bh, cK, bi, h, cL, bj, aw, cM, cN, bk, cO int32
	var cP, cQ, cR, bl, Z, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var o, p, q, r, s, k, bx, by, t, u, v, w, x, bz, bA, H int32
	var I, J, K, aa, ab, ac, ad, bB, bC, L, N, ae, bD, bE, bF, D int32
	var E, F, bG, bH, y, z, bI, bJ, l, af, bK, bL, ag, bM, bN, O int32
	var ah, cS, cT, cU, ai, bO, bP, aj, bQ, bR, bS, P int32
	var cV int64
	_, _, _, _, _ = bZ, ce, ch, co, cU
	bT = m.G0
	b = bT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	ax = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	if l3 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto p
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 18628
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, R+88888, b+48)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	bS = m.G1
	Fn9872(m, bS+80237, 96, bS+2403)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 18628
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ah+88888, b+80)
	a = m.M
	goto d
N:
	O = A + 2
	goto b
O:
	O = A + 3
	goto b
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = m.G21
	if aI == b8 {
		goto P
	}
	b9 = m.G20
	if aI != b9 {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aJ != 2 {
		G = aJ
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		aM = aK
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = ca
R:
	T = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		d = T
		c = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	d = T
	c = S
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto S
	}
	cp = m.G1
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+36336)
	a = m.M
T:
	bF = m.G1
	Fn9872(m, bF+80237, 98, bF+2403)
	a = m.M
	D = d
	E = c
	F = 0
m:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		y = D
		z = F
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		y = D
		z = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = D
	z = F
n:
	if y == 0 {
		l = z
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		l = z
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		l = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		P = l
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bM {
		P = l
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN
	if bN != 0 {
		P = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	P = l
	goto f
s:
	aD = (2 - l2) & 3
	if aD == 0 {
		as = l2
		goto U
	}
	aq = l2
	ar = b + 104 + l2<<2
	aE = aD
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b2 == 0 {
		O = aq
		goto b
	}
	aF = aq + 1
	aG = aE + -1
	if aG != 0 {
		aq = aF
		ar = ar + 4
		aE = aG
		goto V
	}
	as = aF
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = as
	B = b + 104 + as<<2
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b3 == 0 {
		O = A
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if b4 != 0 {
		goto X
	}
	O = A + 1
	goto b
K:
	ap = 0
	b0 = m.G1
	b1 = Fn9955(m, l3, ay, b+112, ap, b+104, l2, Q, b0+80291, ap)
	a = m.M
	if b1 < ap {
		goto d
	}
	goto s
p:
	if l2 != 2 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	goto g
q:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	am = 0
	bV = m.G1
	bW = Fn9955(m, l3, ay, b+112, am, b+104, l2, Q, bV+80291, am)
	a = m.M
	if bW < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	goto q
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if b5 == 0 {
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if b6 == 0 {
		goto O
	}
	aH = A + 4
	if aH != 2 {
		A = aH
		B = B + 16
		goto W
	}
	goto g
j:
	bD = m.G1
	Fn9872(m, bD+80237, ae, bD+2403)
	a = m.M
	bE = 0
	if N != 0 {
		D = L
		E = N
		F = bE
		goto m
	}
	y = L
	z = bE
	goto n
t:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bB {
		L = aa
		N = ac
		ae = ad
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC
	if bC != 0 {
		L = aa
		N = ac
		ae = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	L = aa
	N = ac
	ae = ad
	goto j
k:
	if I == 0 {
		L = H
		N = J
		ae = K
		goto j
	}
	aa = H
	ab = I
	ac = J
	ad = K
	goto t
c:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		H = t
		I = u
		J = v
		K = x
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		H = t
		I = u
		J = v
		K = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = t
	I = u
	J = v
	K = x
	goto k
a:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if r == 0 {
		H = o
		I = p
		J = q
		K = s
		goto k
	}
	t = o
	u = p
	v = q
	w = r
	x = s
	goto c
v:
	l = 0
	goto i
Q:
	g = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if g == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	C = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if C != 0 {
		goto ac
	}
	aX = 0
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cl = Fn9965(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	a0 = m.G1
	if C != 0 {
		goto af
	}
	a1 = 18628
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + a1
	cm = m.G38
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, a0+37992, b+32)
	a = m.M
ae:
	if C == 0 {
		goto w
	}
	W = 0
	o = W
	p = W
	q = W
	r = W
	s = 97
	k = C
	goto a
ah:
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
ai:
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		d = V
		c = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
	d = V
	c = U
	goto h
r:
	if G < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cb = m.G1
	cc = m.G38
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+88972, b)
	a = m.M
y:
	aR = m.G1
	Fn9872(m, aR+80237, 97, aR+2403)
	a = m.M
	goto v
P:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aO == 2 {
		goto ah
	}
	G = aO
	goto r
aj:
	if G < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aP = m.G1
	if G == 1 {
		goto ak
	}
	aQ = 18628
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	cf = m.G38
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aP+37992, b+16)
	a = m.M
	goto y
ak:
	aQ = 89434
	goto al
w:
	a2 = m.G1
	Fn9872(m, a2+80237, 97, a2+2403)
	a = m.M
	goto v
ac:
	au = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if au == 0 {
		aX = 1
		goto ad
	}
	aU = 0
	cj = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ck = Fn9964(m, cj, 2)
	a = m.M
	if !(aU <= ck) {
		o = 0
		p = g
		q = aU
		r = au
		s = 97
		k = C
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	d = au
	c = C
	goto h
af:
	a1 = 89434
	goto ag
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	a4 = b + 116
	a5 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	av = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	if av != cs {
		goto an
	}
	a6 = 24
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(X+a6)))
	if a7 == 0 {
		goto A
	}
	cv = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, X, a4, -2147483646, 0)
	a = m.M
	i = cv
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if i == 0 {
		goto T
	}
	cx = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[124])))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bb == 0 {
		goto aq
	}
	cz = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, i, ba)
	a = m.M
	e = cz
ar:
	Y = 98
	if e != 0 {
		goto as
	}
	t = d
	u = 0
	v = c
	w = i
	x = Y
	goto c
A:
	cw = m.Env.PyObject_VectorcallDict(m, X, a4, int32(-2147483646), int32(0))
	a = m.M
	i = cw
	goto ap
an:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(av)+85)))
	if ct&8 == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(av)+28))
	a6 = cu
	goto ao
aq:
	cA = m.Env.PyObject_GetAttr(m, i, ba)
	a = m.M
	e = cA
	goto ar
as:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G21
	if cB != cC {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		f = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	f = c
D:
	cD = m.G5
	if d != cD {
		goto au
	}
	cE = m.G1
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+48097)
	a = m.M
	cH = m.G5
	t = cH
	u = e
	v = c
	w = f
	x = Y
	goto c
at:
	bf = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bf != 0 {
		f = bf
		goto D
	}
	aa = d
	ab = e
	ac = c
	ad = 98
	goto t
au:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G9
	if cI != cJ {
		goto av
	}
	bg = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bg != 0 {
		h = bg
		goto E
	}
	t = d
	u = e
	v = c
	w = f
	x = Y
	goto c
E:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if bj == 0 {
		goto aw
	}
	aw = 98
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+9520)
	a = m.M
	if cN != 0 {
		o = d
		p = e
		q = c
		r = f
		s = aw
		k = h
		goto a
	}
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, e, f, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bk != 0 {
		Z = bk
		goto F
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO != 0 {
		o = d
		p = e
		q = c
		r = f
		s = aw
		k = h
		goto a
	}
	cP = m.G1
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+36487)
	a = m.M
	o = d
	p = e
	q = c
	r = f
	s = aw
	k = h
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	cK = m.G9
	bi = Fn9866(m, cK, b+116, -2147483647)
	a = m.M
	if bi == bh {
		t = d
		u = e
		v = c
		w = f
		x = Y
		goto c
	}
	h = bi
	goto E
F:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		D = d
		E = c
		F = bu
		goto m
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	D = d
	E = c
	F = bw
	goto m
aw:
	bl = m.Env.PyObject_Call(m, e, f, h)
	a = m.M
	if bl != 0 {
		Z = bl
		goto F
	}
	o = d
	p = e
	q = c
	r = f
	s = 98
	k = h
	goto a
}
