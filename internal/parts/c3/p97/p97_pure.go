//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p96"
	"unsafe"
)

func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 28818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+99579, b)
	a = m.M
c:
	aF = m.G1
	Fn1806(m, aF+28795, 428, aF+1136)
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
	Fn1806(m, bS+28795, y, bS+1136)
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
	b7 = m.G18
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
	bY = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+28818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 28818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+99579, b+32)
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
	ah = Fn1809(m, ag)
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
	cj = m.G23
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
	x = Fn1802(m, D, aX, aY)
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
	ck = m.G26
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
	cm = Fn1946(m, u, o)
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
	Fn1806(m, V+28795, 433, V+1136)
	a = m.M
	Fn1943(m, B, b+76, b+68, b+72)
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
	cf = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1809(m, am)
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
	cs = m.G21
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G18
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
	bm = Fn1809(m, at)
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
	cE = m.G23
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
	I = Fn1802(m, v, X, W)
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
	Fn1843(m, I, bA, bA)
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
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 28046
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+99579, b)
	a = m.M
c:
	aF = m.G1
	Fn1806(m, aF+28023, 438, aF+1136)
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
	Fn1806(m, bS+28023, y, bS+1136)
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
	b7 = m.G18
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
	bY = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+28046)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 28046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+99579, b+32)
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
	ah = Fn1809(m, ag)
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
	cj = m.G23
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
	x = Fn1802(m, D, aX, aY)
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
	ck = m.G15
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
	cm = Fn1946(m, u, o)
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
	Fn1806(m, V+28023, 443, V+1136)
	a = m.M
	Fn1943(m, B, b+76, b+68, b+72)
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
	cf = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn1809(m, am)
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
	cs = m.G21
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G18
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
	bm = Fn1809(m, at)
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
	cE = m.G23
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
	I = Fn1802(m, v, X, W)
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
	Fn1843(m, I, bA, bA)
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
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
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
	bO = Fn2467(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+66684, o)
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
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[12])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[13])))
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
	cq = m.G23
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
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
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
	Fn2362(m, a5+66658, 656, a5+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 66684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+99579, b)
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
	Fn2362(m, bt+66658, 690, bt+2486)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn2378(m, ab)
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
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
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
	bO = Fn2467(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+68367, o)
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
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[12])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[13])))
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
	cq = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bg = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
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
	Fn2362(m, a5+68341, 856, a5+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68367
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+99579, b)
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
	Fn2362(m, bt+68341, 891, bt+2486)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn2378(m, ab)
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
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cw = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z + 55819
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 20997
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+99579, b+96)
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
	Fn2794(m, bp+55772, 1931, bp+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I + 55819
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I + 20997
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, I+99579, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 45640
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, aq+54049, b)
	a = m.M
	c = 1933
a:
	bb = m.G1
	Fn2794(m, bb+55772, c, bb+779)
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
	bx = Fn2901(m, l3, ag, b+160, b+184, l2, y, bw+55819)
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
	bs = Fn2901(m, l3, ag, b+160, b+184, l2, y, br+55819)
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
	j = Fn2993(m, ar, as)
	a = m.M
	if j == 0 {
		c = A
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = Fn2915(m, bH, j, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay + 45636
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ay+54049, b+16)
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
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, cp+58385, b+64)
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
	az = Fn2963(m, bL, ax)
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
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[20])))
	d = Fn2776(m, bN)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA + 45636
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+54049, b+80)
	a = m.M
	goto u
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aT != 0 {
		goto ab
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 31632
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aU+54049, b+32)
	a = m.M
	goto l
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = m.G14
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = Fn2942(m, b+160, 3, b6+38, aD<<25>>31+int32(uint32(aD)>>2)&7)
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
	b8 = m.G23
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
	r = Fn2784(m, q, aL, aK, 0)
	a = m.M
	Fn2762(m, ab)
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
	Fn2831(m, r, aQ, aQ)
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
	bT = m.G12
	if Y == bT {
		bU = m.G12
		bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
		bW = m.T0[bV].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = bW
		goto m
	}
	bX = m.G34
	if Y == bX {
		bY = m.G34
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
		b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = b0
		goto m
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[23])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 62175
		cd = m.G4
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, aV+99830, b+48)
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
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	ct = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 30071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 20997
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, y+99579, b)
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
	Fn3764(m, bB+30004, 351, bB+1116)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 30071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 20997
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+99579, b+32)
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
	m.Env.PyErr_SetString(m, bS, bQ+41105)
	a = m.M
x:
	bs = m.G1
	Fn3764(m, bs+30004, 352, bs+1116)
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
	bK = Fn3804(m, l3, ag, b+64, b+56, l2, x, bJ+30071)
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
	bF = Fn3804(m, l3, ag, b+64, b+56, l2, x, bE+30071)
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
	A = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[26])))
	U = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[28])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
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
	Fn3764(m, bo+30004, 354, bo+1116)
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
	cg = Fn3805(m, p, i)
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
	cm = m.G21
	ad = base.B2i32(i == cm)
	goto G
an:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	ae = bq
	G = g
	goto F
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, B, ad, O, ae, P, af, bH, ag, bI, Q, ah, R int32
	var ai, C, bJ, bK, bL, bM, aj, bN, ak, S, T, al, bO, am, an, U int32
	var n, o, bP, bQ, bR, bS, ao, ap, bT, bU, bV, V, bW, r, aq, ar int32
	var bX, bY, bZ, as, h, b0, at, b1, au, b2, b3, l, av, aw, e, D int32
	var ax, b4, b5, b6, b7, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, b8 int32
	var W, b9, s, aI, aJ, ca, cb, cc, aK, f, cd, aL, ce, aM, cf, cg int32
	var d, E, aN, aO, ch, X, ci, t, aP, aQ, cj, ck, cl, aR, i, cm int32
	var aS, cn, aT, co, cp, j, aU, aV, cq, cr, Y, Z, aW, aX, aY, aZ int32
	var u, a0, p, a1, a2, v, a3, a4, a5, a6, cs, ct, aa, ab, a7, a8 int32
	var a9, ba, q, bb, w, bc, bd, k, be, bf, bg, bh, bi, bj, x, bk int32
	var bl, y, bm, bn, bo, bp, bq, br, F, bs, bt, bu, G, H, c, bv int32
	var g, I, bw, bx, J, by, bz, z, K, cu, cv, cw, L, bA, bB, N int32
	var bC, bD, bE, A int32
	var cx int64
	_, _ = bL, cw
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	cx = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 29446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 20997
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, C+99579, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	bE = m.G1
	Fn4056(m, bE+29439, 1561, bE+2134)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 29446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 20997
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, K+99579, b+32)
	a = m.M
	goto d
L:
	z = n + 2
	goto c
M:
	z = n + 3
	goto c
g:
	ap = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34])))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, V, bW)
	a = m.M
	if r == 0 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		h = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	h = r
p:
	b0 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if au == 0 {
		goto O
	}
	b2 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	l = b2
P:
	if l != 0 {
		goto Q
	}
	F = h
R:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto S
	}
	c = 1567
a:
	bv = m.G1
	Fn4056(m, bv+29439, c, bv+2134)
	a = m.M
	g = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		A = g
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		A = g
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		A = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = g
	goto f
q:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto T
	}
	S = l2
	T = b + 72 + l2<<2
	al = ak
U:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if bO == 0 {
		z = S
		goto c
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto U
	}
	U = am
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = U
	o = b + 72 + U<<2
V:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == 0 {
		z = n
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bQ != 0 {
		goto W
	}
	z = n + 1
	goto c
I:
	bM = m.G1
	aj = 0
	bN = Fn4199(m, l3, ad, b+56, b+72, l2, B, bM+29446, aj)
	a = m.M
	if bN < aj {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bH = m.G1
	ag = 0
	bI = Fn4199(m, l3, ad, b+56, b+72, l2, B, bH+29446, ag)
	a = m.M
	if bI < ag {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
W:
	bR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bR == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bS == 0 {
		goto M
	}
	ao = n + 4
	if ao != 2 {
		n = ao
		o = o + 16
		goto V
	}
	goto g
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto r
	}
	bX = m.G18
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, ar, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	c = 1567
	goto a
r:
	as = Fn4080(m, V)
	a = m.M
	if as != 0 {
		h = as
		goto p
	}
	c = 1567
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
O:
	b3 = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	l = b3
	goto P
h:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = G
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	e = Fn4265(m, bT, l)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto ac
	}
	if 1073741823 < D {
		goto t
	}
	ax = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b4 = m.G9
	if e == b4 {
		goto u
	}
	b5 = m.G10
	if e == b5 {
		goto u
	}
	b6 = m.G5
	if e != b6 {
		goto ad
	}
u:
	b7 = m.G9
	aB = base.B2i32(e == b7)
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aB != 0 {
		goto af
	}
	aE = m.G9
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		g = aE
		goto b
	}
	aG = m.G9
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	g = aG
	goto b
ac:
	if D <= 1073741823 {
		goto ag
	}
	c = 1567
	goto a
ad:
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ay {
		aB = ay
		goto ae
	}
	F = e
	goto R
ag:
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	aA = 1567
	if az == 0 {
		G = aA
		H = l
		goto h
	}
	c = aA
	goto a
af:
	aH = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[33])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[36])))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b8, W, b9)
	a = m.M
	if s == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		f = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	f = s
w:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto ai
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	d = cf
aj:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto ak
	}
	if 1073741823 < E {
		goto x
	}
	aN = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33])))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ch, X, ci)
	a = m.M
	if t == 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		i = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	i = t
y:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[38])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto am
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	j = co
an:
	if j == 0 {
		y = i
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cr = m.G23
	if cq == cr {
		goto ao
	}
	u = j
	a0 = b + 60
	p = 0
	a1 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	a2 = 0
	v = Fn4081(m, u, a0, a1, a2)
	a = m.M
	if p == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if v == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G23
	if cs == ct {
		goto aq
	}
	q = 0
	bb = b + 60
	w = d
	bc = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bd = 0
	k = Fn4081(m, w, bb, bc, bd)
	a = m.M
	if q == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if k != 0 {
		goto as
	}
	c = 1567
	goto a
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	c = 1567
	goto a
E:
	aK = Fn4080(m, W)
	a = m.M
	if aK != 0 {
		f = aK
		goto w
	}
	c = 1567
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ai:
	cg = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	d = cg
	goto aj
z:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bo = 1568
	if y == 0 {
		c = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		c = bo
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	br = 1568
	if bq == 0 {
		G = br
		H = y
		goto h
	}
	c = br
	goto a
l:
	y = 0
	goto z
ak:
	if E <= 1073741823 {
		goto au
	}
	c = 1567
	goto a
al:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto av
	}
	cj = m.G18
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aR = Fn4080(m, X)
	a = m.M
	if aR == 0 {
		goto l
	}
	i = aR
	goto y
am:
	cp = m.Env.PyObject_GetAttr(m, i, aS)
	a = m.M
	j = cp
	goto an
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	u = Y
	a0 = b + 56
	p = Z
	a1 = 2
	goto ap
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	q = ab
	bb = b + 56
	w = aa
	bc = 2
	goto ar
as:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	if x == 1073741823 {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = k
	goto b
au:
	bk = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	bl = 1567
	if bk != 0 {
		c = bl
		goto a
	}
	G = bl
	H = f
	goto h
S:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 1567
	if bt != 0 {
		c = bu
		goto a
	}
	G = bu
	H = F
	goto h
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, I, bx, J, K, aa, L, ab, N, ac, O, ad, P, by, bz int32
	var ae, bA, r, af, s, bB, bC, Q, ag, bD, R, bE, ah, S, ai, aj int32
	var t, ak, al, T, U, am, V, an, bF, u, ao, W, bG, X, ap, o int32
	var bH, aq, ar, bI, bJ, bK, d, f, as, bL, bM, bN, at, Y, bO, bP int32
	var au, bQ, bR, av, bS, bT, aw, ax, ay, bU, bV, az, aA, aB, bW, aC int32
	var bX, aD, bY, bZ, e, b0, aE, b1, aF, Z, b2, b3, aG, b4, b5, b6 int32
	var b7, aH, c, aI, aJ, aK, aL, aM, aN, b8, b9, g, aO, aP, ca, cb int32
	var cc, cd, aQ, aR, aS, aT, aU, aV, aW, ce, cf, cg, ch, ci, cj, ck int32
	var l, cl, cm, v, aX, aY, aZ, a0, n, cn, a1, co, cp, cq, a2, a3 int32
	var a4, cr, a5, cs, w, x, a6, a7, k, j, a8, a9, h, i, ba, y int32
	var p, bb, bc, z, bd, be, A, bf, bg, B, bh, bi, C, bj, bk, bl int32
	var D, ct, cu, cv, E, bm, bn, F, bo, bp, G, bq, br, H, bs, bt int32
	var bu, q int32
	var bv, cw, cx int64
	_, _, _, _ = bH, bK, ci, cv
	bw = m.G0
	b = bw - 128
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	I = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cw = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	bH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto L
	}
	aq = o + 4790
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto N
	}
	ar = 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+99579, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bu = m.G1
	Fn5423(m, bu+70348, 201, bu+1681)
	a = m.M
	q = 0
f:
	m.G0 = b + 128
	return q
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 20997
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, D+99579, b+48)
	a = m.M
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
P:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[43])))
	if bN == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
Q:
	Y = 202
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
	au = Fn5569(m, d, bP)
	a = m.M
	if au < 0 {
		k = Y
		j = d
		goto b
	}
	if au != 0 {
		goto u
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	av = Fn5569(m, d, bR)
	a = m.M
	if av < 0 {
		k = Y
		j = d
		goto b
	}
	if av != 0 {
		goto u
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[42])))
	aw = Fn5569(m, d, bT)
	a = m.M
	if aw < 0 {
		k = Y
		j = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if aw != 0 {
		goto d
	}
	bU = m.G37
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	az = 0
	Fn5457(m, bV, az, az)
	a = m.M
	h = f
	i = 202
a:
	ba = m.G1
	Fn5423(m, ba+70348, i, ba+1681)
	a = m.M
	y = h
	p = 0
R:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		q = p
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	goto f
o:
	ah = 1
	switch l2 + -2 {
	case 0:
		al = ah
		T = 0
		goto x
	case 1:
		aj = ah
		goto y
	case 2:
		goto S
	default:
		goto K
	}
p:
	P = 0
	by = m.G1
	bz = Fn5541(m, l3, l1+l2<<2, b+80, P, b+112, l2, J, by+70504, P)
	a = m.M
	if bz < P {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae != 0 {
		s = ae
		goto T
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	s = r
T:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto V
	}
	bC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
V:
	if 1 < uint32(l2) {
		d = s
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		bl = l2
		goto t
	}
	R = l2 + 1
	if R == 2 {
		d = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+R<<2)))
	if bE == 0 {
		bl = R
		goto t
	}
	d = s
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	goto r
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if T != 0 {
		W = T
		goto ad
	}
	bF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[42])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	W = u
ad:
	if al == 0 {
		d = W
		goto c
	}
	bG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	d = W
	goto c
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	al = aj
	T = t
	goto x
S:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	aj = 0
	goto y
L:
	aq = o + 5543
	goto M
N:
	ar = 2
	goto O
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	h = f
	i = k
	goto a
d:
	bW = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[44])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aD == 0 {
		goto ai
	}
	bY = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bY
aj:
	if e != 0 {
		goto ak
	}
	h = f
	i = 203
	goto a
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
ai:
	bZ = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bZ
	goto aj
ak:
	b0 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aF == 0 {
		goto al
	}
	Z = 203
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+10430)
	a = m.M
	if b3 != 0 {
		k = Z
		j = e
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		c = aG
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		k = Z
		j = e
		goto b
	}
	b5 = m.G1
	b6 = m.G19
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+41256)
	a = m.M
	k = Z
	j = e
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
am:
	aN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g = m.Env.PyObject_VectorcallMethod(m, b9, b+80, int32(-2147483646), int32(0))
	a = m.M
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
	if g != 0 {
		goto an
	}
	h = c
	i = 204
	goto a
al:
	aH = m.Env.PyObject_Call(m, e, aE, int32(0))
	a = m.M
	if aH != 0 {
		c = aH
		goto A
	}
	k = 203
	j = e
	goto b
an:
	ca = m.G9
	if g == ca {
		goto E
	}
	cb = m.G10
	if g == cb {
		goto E
	}
	cc = m.G5
	if g != cc {
		goto ao
	}
E:
	cd = m.G9
	aR = base.B2i32(g == cd)
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if aR != 0 {
		goto aq
	}
	n = c
n:
	cn = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto ar
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[50])))
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a4 {
		goto G
	}
	cr = m.G14
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = a5
	if a5 != 0 {
		goto G
	}
	cs = m.G14
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if a3 == 0 {
		goto as
	}
	y = n
	p = a3
	goto R
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = c
		i = w
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		h = c
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = c
	i = w
	goto a
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ap
	}
	w = 204
	x = g
	goto H
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aV == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 0 {
		goto au
	}
at:
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = m.G1
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, cf+58385, b+32)
	a = m.M
	h = c
	i = 206
	goto a
au:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[48])))
	l = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	if l == 0 {
		h = c
		i = 206
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[49])))
	v = m.Env.PyNumber_Add(m, cm, l)
	a = m.M
	if v == 0 {
		w = 206
		x = l
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		n = v
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		n = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = v
	goto n
as:
	h = n
	i = 207
	goto a
}
func Fn5643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bH, b, P, Q, R, ac, S, ad, T, bI, bJ, ae, bK, af, bL int32
	var ag, u, ah, bM, ai, bN, aj, v, ak, bO, al, bP, am, w, bQ, U int32
	var bR, V, an, W, ao, bS, k, bT, ap, bU, aq, bV, x, y, bW, bX int32
	var bY, o, e, p, bZ, ar, as, c, b0, at, b1, b2, au, av, b3, aw int32
	var b4, ax, b5, b6, ay, b7, az, b8, aA, b9, ca, aB, cb, cc, cd, ce int32
	var aC, aD, aE, aF, cf, X, cg, q, aG, aH, ch, ci, cj, aI, g, ck int32
	var cl, Y, Z, aJ, aK, aL, aM, r, aN, l, aO, aa, h, aP, aQ, aR int32
	var aS, s, f, cm, aT, cn, aU, co, cp, aV, aW, aX, cq, aY, cr, aZ int32
	var cs, ct, j, a0, a1, z, cu, cv, a2, a3, i, a4, a5, cw, a6, cx int32
	var a7, cy, cz, a8, A, a9, ba, bb, bc, bd, be, B, C, bf, bg, bh int32
	var bi, d, bj, n, D, bk, bl, E, bm, bn, F, bo, bp, G, bq, br int32
	var H, bs, bt, bu, I, cA, cB, cC, J, bv, bw, K, bx, by, L, bz int32
	var bA, N, bB, bC, O, bD, bE, bF, t int32
	var bG, cD, cE, cF int64
	_, _ = bY, cC
	ab = 0
	bH = m.G0
	b = bH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	P = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == ab {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 20997
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, y+99579, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bF = m.G1
	Fn5423(m, bF+75832, 439, bF+1681)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+99579, b+32)
	a = m.M
	goto f
e:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if at == 0 {
		goto G
	}
	b1 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, o)
	a = m.M
	au = b1
H:
	av = 0
	if av <= au {
		goto I
	}
	d = 447
a:
	bj = m.G1
	Fn5423(m, bj+75832, d, bj+1681)
	a = m.M
	n = av
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		t = n
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		t = n
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = n
	goto d
p:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	bS = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	if k < 1073741824 {
		goto L
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
M:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
u:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	o = x
	e = x
	p = x
	goto e
q:
	T = 0
	bI = m.G1
	bJ = Fn5541(m, l3, l1+l2<<2, b+64, T, b+96, l2, Q, bI+76841, T)
	a = m.M
	if bJ < T {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		u = ae
		goto N
	}
	bK = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < af {
		goto O
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	u = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		v = ah
		goto P
	}
	bM = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ai {
		goto Q
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	v = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		w = ak
		goto R
	}
	bO = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto S
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	w = am
R:
	if 1 < uint32(l2) {
		o = v
		e = w
		p = u
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bQ == 0 {
		bu = l2
		goto s
	}
	U = l2 + 1
	if U == 2 {
		o = v
		e = w
		p = u
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bR == 0 {
		bu = U
		goto s
	}
	o = v
	e = w
	p = u
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto q
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto r
V:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	if 1073741821 < k {
		goto u
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = k + 3
	goto u
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if k != 1073741823 {
		goto V
	}
	goto M
G:
	b2 = m.Env.PyObject_SetAttr(m, c, ar, o)
	a = m.M
	au = b2
	goto H
I:
	b3 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[57])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ax == 0 {
		goto W
	}
	b5 = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, as)
	a = m.M
	ay = b5
X:
	if 0 <= ay {
		goto Y
	}
	d = 448
	goto a
W:
	b6 = m.Env.PyObject_SetAttr(m, c, aw, as)
	a = m.M
	ay = b6
	goto X
Y:
	b7 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[58])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aA == 0 {
		goto Z
	}
	b9 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, p)
	a = m.M
	aB = b9
aa:
	if 0 <= aB {
		goto ab
	}
	d = 449
	goto a
Z:
	ca = m.Env.PyObject_SetAttr(m, c, az, p)
	a = m.M
	aB = ca
	goto aa
ab:
	cb = m.G9
	if e == cb {
		goto v
	}
	cc = m.G10
	if e == cc {
		goto v
	}
	cd = m.G5
	if e != cd {
		goto ac
	}
v:
	ce = m.G9
	aD = base.B2i32(e == ce)
ad:
	if aD == 0 {
		goto ae
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
	f = e
b:
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[59])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aU == 0 {
		goto af
	}
	co = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, f)
	a = m.M
	aV = co
ag:
	if 0 <= aV {
		goto ah
	}
	B = 450
	C = f
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		d = B
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		d = B
		goto a
	}
	bh = B
	bi = C
aj:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	d = bh
	goto a
ac:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ad
	}
	d = 450
	goto a
ae:
	aF = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[61])))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, X, cg)
	a = m.M
	if q == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		g = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
	g = q
w:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = m.G23
	if ck == cl {
		goto al
	}
	r = g
	aN = b + 68
	l = 0
	aO = -2147483648
am:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn5418(m, r, aN, aO, aa)
	a = m.M
	if l == aa {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if h != 0 {
		goto an
	}
	d = 450
	goto a
ak:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto y
	}
	ch = m.G18
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aH, ci)
	a = m.M
	if cj != 0 {
		goto ao
	}
	d = 450
	goto a
y:
	aI = Fn5426(m, X)
	a = m.M
	if aI != 0 {
		g = aI
		goto w
	}
	d = 450
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
al:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	r = Y
	aN = b + 64
	l = Z
	aO = 1
	goto am
an:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	if s == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
af:
	cp = m.Env.PyObject_SetAttr(m, c, aT, f)
	a = m.M
	aV = cp
	goto ag
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[57])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aZ == 0 {
		goto ar
	}
	cs = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	j = cs
as:
	a0 = 454
	if j == 0 {
		d = a0
		goto a
	}
	a1 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[62])))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[63])))
	cv = m.Env.PyObject_GetOptionalAttr(m, j, cu, b+64)
	a = m.M
	if cv != 0 {
		goto at
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		i = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	i = z
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cw = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[64])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if a7 == 0 {
		goto au
	}
	cy = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, i)
	a = m.M
	a8 = cy
av:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 < 0 {
		goto aw
	}
	if 1073741823 < A {
		goto D
	}
	a9 = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		n = ba
		goto t
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	n = bc
	goto t
ar:
	ct = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	j = ct
	goto as
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		i = a3
		goto B
	}
	B = 454
	C = j
	goto ai
au:
	cz = m.Env.PyObject_SetAttr(m, c, a6, i)
	a = m.M
	a8 = cz
	goto av
aw:
	if 1073741823 < A {
		d = a0
		goto a
	}
	bd = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = 454
	if bd != 0 {
		d = be
		goto a
	}
	bh = be
	bi = i
	goto aj
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cE = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aR = j + 4790
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto K
	}
	aS = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, j+99579, b)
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
	Fn6649(m, bT+75451, 46, bT+1841)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+99579, b+32)
	a = m.M
	goto e
d:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[72])))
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
	Fn6649(m, bt+75451, d, bt+1841)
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
	bX = Fn6781(m, l3, l1+l2<<2, b+64, b+96, l2, Y, bW+76841)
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
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[69])))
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
	u = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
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
	w = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[71])))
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
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[69])))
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
	E = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[70])))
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
	F = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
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
	aR = j + 5543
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
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[73])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[74])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[75])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[76])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[77])))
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
	cw = m.G23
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
	f = Fn6647(m, p, bf, bg)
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
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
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
	cs = m.G18
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a9, ct)
	a = m.M
	if cu != 0 {
		goto aE
	}
	d = 59
	goto a
E:
	ba = Fn6652(m, ak)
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
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bG, b, bH, U, V, at, W, bI, bJ, t, H, bK, bL, bM, I int32
	var au, f, u, bN, bO, bP, J, bQ, bR, bS, av, aw, d, X, bT, ax int32
	var bU, ay, bV, bW, g, az, aA, aB, aC, bX, bY, Y, h, aD, Z, aE int32
	var aF, aG, aH, bZ, b0, aI, aJ, aK, K, b1, aL, aa, c, L, ab, j int32
	var l, b2, b3, aM, b4, ac, aN, ad, aO, ae, aP, af, aQ, aR, b5, b6 int32
	var b7, aS, aT, b8, aU, b9, aV, ca, cb, aW, k, N, aX, aY, aZ, cc int32
	var ag, cd, y, a0, a1, ce, cf, cg, a2, n, ch, ci, ah, ai, a3, a4 int32
	var a5, a6, a7, z, x, a8, a9, e, ba, bb, bc, bd, O, cj, P, ck int32
	var Q, cl, cm, cn, co, cp, cq, cr, cs, ct, aj, v, be, bf, bg, cu int32
	var cv, cw, R, bh, bi, bj, S, ak, cx, cy, cz, bk, bl, cA, cB, cC int32
	var i, bm, bn, bo, bp, al, am, an, cD, bq, cE, br, cF, cG, ao, ap int32
	var aq, ar, A, o, w, B, bs, bt, bu, bv, p, q, r, s, bw, C int32
	var D, E, F, bx, by, bz, bA, bB, bC, T, bD, bE, bF, G int32
	var cH int64
	_, _ = bM, bS
	as = 0
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	bH = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == as {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 19513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 100125
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+99579, b)
	a = m.M
c:
	bF = m.G1
	Fn7086(m, bF+19479, 150, bF+964)
	a = m.M
	G = 0
e:
	m.G0 = b + 80
	return G
u:
	if F == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if E == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if C == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		G = D
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		G = D
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		G = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = D
	goto e
a:
	bw = m.G1
	Fn7086(m, bw+19479, q, bw+964)
	a = m.M
	C = p
	D = u
	E = r
	F = s
	goto u
d:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if o == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = A
	q = B
	r = h
	s = d
	goto a
k:
	A = ap
	o = 0
	w = aq
	B = ar
	goto d
w:
	ap = k
	aq = c
	ar = 157
	goto k
x:
	cD = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[80])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if br == 0 {
		goto J
	}
	cF = m.T0[br].(func(*base.Module, int32, int32) int32)(m, f, bq)
	a = m.M
	ao = cF
K:
	if ao == 0 {
		goto L
	}
	C = am
	D = ao
	E = al
	F = an
	goto u
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto N
	}
	X = 0
	p = X
	q = 153
	r = X
	s = X
	goto a
O:
	if t == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
l:
	u = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[80])))
	bP = m.Env.PyObject_HasAttrWithError(m, f, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		p = u
		q = 152
		r = u
		s = u
		goto a
	case 1:
		goto M
	default:
		al = u
		am = u
		an = u
		goto x
	}
s:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	f = I
	goto l
t:
	W = 0
	bI = m.G1
	bJ = Fn7271(m, l3, l1+l2<<2, b+64, W, b+56, l2, U, bI+19513, W)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ < W {
		goto O
	}
	if l2 != 0 {
		f = t
		goto l
	}
	if t != 0 {
		f = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 19513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 100125
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, H+99579, b+32)
	a = m.M
	goto c
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto t
N:
	bT = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[81])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ay == 0 {
		goto R
	}
	bV = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	g = bV
S:
	az = 154
	if g != 0 {
		goto T
	}
	aA = 0
	p = aA
	q = az
	r = aA
	s = d
	goto a
R:
	bW = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	g = bW
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
U:
	aC = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Y = 0
	h = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), Y)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto m
	}
	Z = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aF = Z
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE
V:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		p = Y
		q = az
		r = 0
		s = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = m.G31
	if aH == bZ {
		goto W
	}
	b0 = m.G32
	if aH != b0 {
		goto X
	}
W:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		aa = aI
		c = h
		L = aI
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
	aK = 0
	aa = aK
	c = h
	L = aK
y:
	ab = b + 68
	j = 0
	l = aa
n:
	if L != 0 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G31
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != b3 {
		goto Z
	}
	if aM <= l {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b4+l<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aN < 1073741824 {
		ae = ac
		aP = aN
		goto z
	}
	af = ac
A:
	k = af
	N = l + 1
aa:
	if j == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aZ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[84])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[85])))
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ag, cd)
	a = m.M
	if y == 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		n = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	n = y
B:
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = m.G23
	if ch == ci {
		goto ac
	}
	a7 = -2147483647
	z = n
	x = 0
	a8 = ab
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a9 = 0
	e = Fn7097(m, z, a8, a7, a9)
	a = m.M
	if x == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	O = 157
	if e == 0 {
		ap = k
		aq = c
		ar = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[86])))
	if P == 0 {
		goto ae
	}
	ck = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[87])))
	switch Q + -128 {
	case 0:
		goto af
	case 1:
		aj = Q
		goto q
	case 2:
		goto ag
	default:
	}
	if Q != 8 {
		aj = Q
		goto q
	}
	cl = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	i = cl
b:
	if i == 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		j = k
		l = N
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		j = k
		l = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = k
	l = N
	goto n
X:
	K = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if K == 0 {
		p = Y
		q = 156
		r = h
		s = d
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	if aL != 0 {
		aa = -1
		c = K
		L = aL
		goto y
	}
	ap = 0
	aq = K
	ar = 156
	goto k
f:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	b8 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[80])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aV == 0 {
		goto ah
	}
	ca = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, f, aU, d)
	a = m.M
	aW = ca
ai:
	if aW < 0 {
		goto aj
	}
	al = h
	am = j
	an = d
	goto x
Y:
	aQ = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aQ != 0 {
		k = aQ
		N = l
		goto aa
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto f
	}
	b5 = m.G27
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn7137(m, aR, b6)
	a = m.M
	if b7 != 0 {
		goto ak
	}
	A = j
	o = 0
	w = c
	B = 156
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	af = ae
	goto A
Z:
	if aM <= l {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		af = ad
		goto A
	}
	ae = ad
	aP = aO
	goto z
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	cb = m.Env.PyObject_SetAttr(m, f, aU, d)
	a = m.M
	aW = cb
	goto ai
aj:
	p = j
	q = 159
	r = h
	s = d
	goto a
ab:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto al
	}
	ce = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a1, cf)
	a = m.M
	if cg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	a2 = Fn7102(m, ag)
	a = m.M
	if a2 == 0 {
		goto w
	}
	n = a2
	goto B
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	a7 = 2
	z = ah
	x = ai
	a8 = b + 64
	goto ad
af:
	cC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, d, b+60, 1)
	a = m.M
	i = cC
	goto b
r:
	bj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	if ak != cx {
		goto ao
	}
	bk = 24
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(S+bk)))
	if bl == 0 {
		goto G
	}
	cA = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, ab, -2147483646, 0)
	a = m.M
	i = cA
	goto b
q:
	if aj&1 == 0 {
		goto r
	}
	v = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if v == 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[87]))))
	if cu&2 == 0 {
		goto ar
	}
	cv = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	R = cv
as:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		i = R
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = R
	goto b
ae:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[88])))
	if co != 0 {
		goto r
	}
	cp = Fn7295(m)
	a = m.M
	if cp < 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[86])))
	if cr == 0 {
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[87])))
	aj = ct
	goto q
ag:
	cm = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+60, 1, 0)
	a = m.M
	i = cm
	goto b
ar:
	cw = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = cw
	goto as
G:
	cB = m.Env.PyObject_VectorcallDict(m, S, ab, int32(-2147483646), int32(0))
	a = m.M
	i = cB
	goto b
ao:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cy&8 == 0 {
		goto G
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bk = cz
	goto ap
J:
	cG = m.Env.PyObject_GetAttr(m, f, bq)
	a = m.M
	ao = cG
	goto K
L:
	p = am
	q = 160
	r = al
	s = an
	goto a
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	cv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 20997
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, z+99579, b+48)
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
	Fn8629(m, bQ+10807, 212, bQ+2648)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 20997
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, H+99579, b+80)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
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
	Fn8629(m, br+10807, bo, br+2648)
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
	b0 = Fn8691(m, l3, ag, b+128, X, b+112, l2, y, bZ+10824, X)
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
	bV = Fn8691(m, l3, ag, b+128, S, b+112, l2, y, bU+10824, S)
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
	Fn8629(m, bm+10807, 214, bm+2648)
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
	Fn8629(m, bj+10807, 214, bj+2648)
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
	co = Fn8727(m)
	a = m.M
	if co != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto aj
	}
	ba = 20997
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, a9+42843, b+32)
	a = m.M
ai:
	bb = 0
	if f != 0 {
		r = bb
		s = bb
		goto A
	}
	bc = m.G1
	Fn8629(m, bc+10807, 214, bc+2648)
	a = m.M
	goto p
Q:
	a5 = m.G1
	Fn8629(m, a5+10807, 213, a5+2648)
	a = m.M
	h = ab
	goto f
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G32
	if aD == b9 {
		goto al
	}
	ca = m.G31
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[95])))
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
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+99663, b)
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
	aL = 20997
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + aL
	cg = m.G26
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aK+42843, b+16)
	a = m.M
	goto g
au:
	aL = 100125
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
	cl = Fn8726(m, ck, 2)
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
	ba = 100125
	goto ak
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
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
	bK = Fn9042(m, l3, l1+l2<<2, b+56, b+72, aj, P, bJ+16591)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 16591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 20997
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, L+99579, b+32)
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
	Fn8917(m, bG+16582, 270, bG+2374)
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
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[98])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[99])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[100])))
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
	Fn8917(m, bt+16582, c, bt+2374)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 20997
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, F+99579, b)
	a = m.M
	goto g
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bV = m.G18
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, at, bW)
	a = m.M
	if bX != 0 {
		goto ag
	}
	c = 272
	goto a
u:
	au = Fn8930(m, X)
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
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98])))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[101])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[102])))
	b4 = m.G10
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
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+10430)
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
	cb = m.G19
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+41256)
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
	cf = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aQ, cg)
	a = m.M
	if ch != 0 {
		goto aq
	}
	c = 274
	goto a
E:
	aR = Fn8930(m, Y)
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[103])))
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
	co = m.G9
	if g == co {
		goto G
	}
	cp = m.G10
	if g == cp {
		goto G
	}
	cq = m.G5
	if g != cq {
		goto at
	}
G:
	cr = m.G9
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
	cu = m.Env.Py_EnterRecursiveCall(m, ct+10430)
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
	cx = m.G19
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+41256)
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
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, U, bw, z, V, G, W, H, X, I, bx, by, J, Y, K int32
	var Z, A, bz, bA, bB, L, bC, bD, aa, N, O, ab, bE, ac, ad, P int32
	var q, r, bF, bG, bH, bI, ae, af, e, c, bJ, Q, bK, u, ag, ah int32
	var bL, bM, bN, ai, n, aj, ak, al, bO, am, bP, an, bQ, bR, i, bS int32
	var ao, bT, ap, bU, bV, aq, ar, as, bW, at, bX, au, bY, bZ, j, b0 int32
	var av, b1, aw, b2, b3, ax, ay, az, b4, aA, b5, aB, b6, b7, k, b8 int32
	var aC, b9, aD, ca, cb, aE, aF, aG, o, cc, aH, cd, aI, ce, cf, aJ int32
	var aK, aL, l, cg, aM, ch, aN, aO, aP, ci, cj, ck, aQ, cl, aR, cm int32
	var cn, aS, aT, aU, aV, co, R, cp, v, aW, aX, cq, cr, cs, aY, f int32
	var ct, cu, S, T, aZ, a0, a1, a2, s, a3, w, a4, a5, p, a6, a7 int32
	var a8, a9, cv, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, bi, g int32
	var h, bj, bk, d, bl, t, B, bm, bn, C, bo, bp, x, D, cz, cA int32
	var cB, E, bq, br, F, bs, bt, bu, y int32
	var cC int64
	_, _ = bB, cB
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	cC = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto l
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+99579, b)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bu = m.G1
	Fn9343(m, bu+76082, 963, bu+2269)
	a = m.M
	y = 0
g:
	m.G0 = b + 80
	return y
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 20997
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, D+99579, b+32)
	a = m.M
	goto e
E:
	x = q + 2
	goto c
F:
	x = q + 3
	goto c
h:
	af = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[106])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if u == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	n = u
n:
	aj = m.Env.PyObject_IsInstance(m, e, n)
	a = m.M
	if aj != -1 {
		goto H
	}
	g = 964
	h = n
b:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		d = g
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
a:
	bl = m.G1
	Fn9343(m, bl+76082, d, bl+2269)
	a = m.M
	t = 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = t
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		y = t
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		y = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = t
	goto g
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto I
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
J:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if bE == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto J
	}
	P = ac
I:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = P
	r = b + 72 + P<<2
K:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		x = q
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto L
	}
	x = q + 1
	goto c
B:
	L = 0
	bC = m.G1
	bD = Fn9435(m, l3, V, b+56, L, b+72, l2, z, bC+76841, L)
	a = m.M
	if bD < L {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	bx = m.G1
	by = Fn9435(m, l3, V, b+56, I, b+72, l2, z, bx+76841, I)
	a = m.M
	if by < I {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
L:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto F
	}
	ae = q + 4
	if ae != 2 {
		q = ae
		r = r + 16
		goto K
	}
	goto h
G:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bL = m.G18
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ah, bM)
	a = m.M
	if bN != 0 {
		goto Q
	}
	d = 964
	goto a
q:
	ai = Fn9362(m, Q)
	a = m.M
	if ai != 0 {
		n = ai
		goto n
	}
	d = 964
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if aj == 0 {
		goto R
	}
	bO = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[108])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if an == 0 {
		goto S
	}
	bQ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	i = bQ
T:
	if i != 0 {
		goto U
	}
	d = 965
	goto a
d:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		t = bg
		goto o
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	t = bi
	goto o
s:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
R:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto V
	}
	d = 969
	goto a
S:
	bR = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	i = bR
	goto T
U:
	bS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if ap == 0 {
		goto W
	}
	bU = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bU
X:
	if 0 <= aq {
		goto Y
	}
	g = 965
	h = i
	goto b
W:
	bV = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bV
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[109])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto Z
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	j = bY
aa:
	if j != 0 {
		goto ab
	}
	d = 966
	goto a
Z:
	bZ = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	j = bZ
	goto aa
ab:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aw == 0 {
		goto ac
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, j)
	a = m.M
	ax = b2
ad:
	if 0 <= ax {
		goto ae
	}
	g = 966
	h = j
	goto b
ac:
	b3 = m.Env.PyObject_SetAttr(m, c, av, j)
	a = m.M
	ax = b3
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[110])))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto af
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	k = b6
ag:
	if k != 0 {
		goto ah
	}
	d = 967
	goto a
af:
	b7 = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	k = b7
	goto ag
ah:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto ai
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, k)
	a = m.M
	aE = ca
aj:
	if 0 <= aE {
		goto ak
	}
	g = 967
	h = k
	goto b
ai:
	cb = m.Env.PyObject_SetAttr(m, c, aC, k)
	a = m.M
	aE = cb
	goto aj
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		bf = k
		goto s
	}
	goto d
V:
	cc = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[108])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aI == 0 {
		goto al
	}
	ce = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, o)
	a = m.M
	aJ = ce
am:
	if 0 <= aJ {
		goto an
	}
	g = 969
	h = o
	goto b
al:
	cf = m.Env.PyObject_SetAttr(m, c, aH, o)
	a = m.M
	aJ = cf
	goto am
an:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	l = m.Env.PyList_New(m, int32(2))
	a = m.M
	if l == 0 {
		d = 970
		goto a
	}
	cg = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aM {
		goto ao
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		goto ap
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP + 1
ap:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cj
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[109])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aR == 0 {
		goto aq
	}
	cm = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = cm
ar:
	if 0 <= aS {
		goto as
	}
	g = 970
	h = l
	goto b
aq:
	cn = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = cn
	goto ar
as:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if v == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	f = v
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G23
	if ct == cu {
		goto au
	}
	s = 0
	a3 = b + 60
	w = f
	a4 = -2147483648
av:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	p = Fn9355(m, w, a3, a4)
	a = m.M
	if s == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if p != 0 {
		goto aw
	}
	d = 971
	goto a
at:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto z
	}
	cq = m.G18
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto ax
	}
	d = 971
	goto a
z:
	aY = Fn9362(m, R)
	a = m.M
	if aY != 0 {
		f = aY
		goto x
	}
	d = 971
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
au:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	s = T
	a3 = b + 56
	w = S
	a4 = 1
	goto av
aw:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[110])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto aA
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, p)
	a = m.M
	bc = cx
aB:
	if 0 <= bc {
		goto aC
	}
	g = 971
	h = p
	goto b
aA:
	cy = m.Env.PyObject_SetAttr(m, c, ba, p)
	a = m.M
	bc = cy
	goto aB
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto d
	}
	bf = p
	goto s
}
func Fn10136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bJ, c, bK, Y, Z, av, aa, bL, bM, p, H, bN, bO, bP, I int32
	var aw, t, bQ, ax, bR, ay, bS, J, bT, bU, bV, az, aA, bW, n, aB int32
	var b, K, aC, aD, aE, aF, bX, bY, h, aG, aH, ab, bZ, b0, b1, b2 int32
	var aI, aJ, aK, aL, aM, aN, b3, b4, i, aO, aP, b5, b6, b7, b8, aQ int32
	var aR, aS, aT, b9, ca, aU, cb, d, aV, aW, cc, q, cd, aX, ce, u int32
	var ac, aY, ad, aZ, a0, a1, a2, v, a3, ae, af, ag, cf, cg, ah, a4 int32
	var ch, ci, cj, ck, ai, cl, w, L, cm, cn, co, a5, r, cp, cq, x int32
	var N, a6, cr, cs, y, a7, a8, aj, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, bh, bi, ct, cu, z, bj, P, bk, cv, j, cw, bl, cx, ak, cy int32
	var bm, k, cz, cA, cB, cC, cD, Q, bn, bo, cE, A, al, bp, am, bq int32
	var br, bs, bt, B, bu, an, ao, ap, cF, cG, aq, bv, cH, cI, C, cJ int32
	var cK, D, bw, R, bx, cL, cM, by, cN, cO, E, ar, bz, bA, bB, S int32
	var T, U, e, f, bC, cP, g, bD, bE, as, V, at, W, bF, o, l int32
	var X, bG, bH, bI, F, G int32
	var cQ int64
	var s float64
	_, _ = bP, bV
	au = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	bK = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cQ
	if l3 == au {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 5803
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+99579, c)
	a = m.M
c:
	bI = m.G1
	Fn9973(m, bI+5733, 197, bI+2323)
	a = m.M
	F = 0
	G = c
e:
	m.G0 = G + 64
	return F
s:
	if n == 0 {
		goto f
	}
	aB = 0
	b = Fn10127(m, n, 1, aB)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == aB {
		goto O
	}
	if 1073741823 < K {
		goto t
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aD = m.G5
	if b == aD {
		g = aD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 1
P:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	h = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	ab = 201
	if h == 0 {
		e = b
		f = ab
		goto a
	}
	bZ = m.G9
	if h == bZ {
		goto v
	}
	b0 = m.G10
	if h == b0 {
		goto v
	}
	b1 = m.G5
	if h != b1 {
		goto Q
	}
v:
	b2 = m.G9
	aJ = base.B2i32(h == b2)
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
S:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aN
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	i = m.Env.PyObject_VectorcallMethod(m, b4, c+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if i == 0 {
		e = b
		f = ab
		goto a
	}
	b5 = m.G9
	if i == b5 {
		goto z
	}
	b6 = m.G10
	if i == b6 {
		goto z
	}
	b7 = m.G5
	if i != b7 {
		goto T
	}
z:
	b8 = m.G9
	aR = base.B2i32(i == b8)
U:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aR == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = m.G12
	if b9 != ca {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		d = b
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 1
	d = b
B:
	if d != 0 {
		goto W
	}
	e = b
	f = 202
a:
	bC = m.G1
	Fn9973(m, bC+5733, f, bC+2323)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cP
	V = 0
	at = e
	W = c
X:
	if 1073741823 < as {
		o = V
		l = W
		goto g
	}
	bF = as + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bF
	if bF != 0 {
		o = V
		l = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = V
	l = W
g:
	X = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if X == 0 {
		F = o
		G = l
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		F = o
		G = l
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		F = o
		G = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = o
	G = l
	goto e
Y:
	bW = m.Env.PyObject_GetAttr(m, t, ax)
	a = m.M
	n = bW
	goto s
Z:
	if p == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
m:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115])))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto Y
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, t, ax)
	a = m.M
	n = bS
	goto s
q:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	t = I
	goto m
r:
	aa = 0
	bL = m.G1
	bM = Fn10103(m, l3, l1+l2<<2, c+56, aa, c+52, l2, Y, bL+5803, aa)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < aa {
		goto Z
	}
	if l2 != 0 {
		t = p
		goto m
	}
	if p != 0 {
		t = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 5803
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+99579, c+32)
	a = m.M
	goto c
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	goto r
b:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		o = g
		l = c
		goto g
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	as = bE
	V = g
	at = g
	W = c
	goto X
n:
	e = d
	f = 205
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = T
	f = U
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	by = 206
	cN = m.G26
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	E = Fn9963(m, cO, c+60, -2147483647)
	a = m.M
	if E != 0 {
		goto ac
	}
	e = d
	f = by
	goto a
i:
	cv = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[117])))
	cw = m.G5
	if j == cw {
		goto C
	}
	if d == j {
		g = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G34
	if bl != cx {
		goto ad
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(ak) {
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.F64_le(s, base.F64_convert_i32_s(cy*(1-ak&3))) != 0 {
		g = d
		goto b
	}
	goto d
D:
	if bk == 0 {
		goto d
	}
	goto i
j:
	bk = base.B2i32(P < 1)
	goto D
o:
	if z == 0 {
		goto i
	}
	if u&2 != 0 {
		goto af
	}
	bj = z
ag:
	P = bj
	goto j
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ct - cu
	goto o
ai:
	if 1073741823 < N {
		e = b
		f = w
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	bi = 204
	if bh == 0 {
		S = r
		T = b
		U = bi
		goto h
	}
	e = b
	f = bi
	goto a
E:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		e = b
		f = ab
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	bg = 201
	if bf == 0 {
		S = O
		T = b
		U = bg
		goto h
	}
	e = b
	f = bg
	goto a
f:
	bd = m.G1
	Fn9973(m, bd+5733, 199, bd+2323)
	a = m.M
	o = 0
	l = c
	goto g
O:
	if 1073741823 < K {
		goto f
	}
	bc = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
Q:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		O = h
		goto E
	}
	aJ = aI
	goto R
x:
	cl = m.G1
	w = 204
	L = m.Env.PyObject_Repr(m, b)
	a = m.M
	if L == 0 {
		e = b
		f = w
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[118])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	co = m.G14
	if cn == co {
		r = L
		goto aj
	}
	a5 = Fn10138(m, L, cm)
	a = m.M
	if a5 == 0 {
		e = b
		f = w
		goto a
	}
	r = a5
aj:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[119])))
	x = m.Env.PyUnicode_Concat(m, cq, r)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if x == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto F
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	y = Fn9963(m, cs, c+60, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if y == 0 {
		e = b
		f = w
		goto a
	}
	aj = 0
	Fn10006(m, y, aj, aj, aj)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		e = b
		f = w
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	bb = 204
	if ba == 0 {
		S = y
		T = b
		U = bb
		goto h
	}
	e = b
	f = bb
	goto a
T:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aQ < 0 {
		O = i
		goto E
	}
	aR = aQ
	goto U
V:
	cb = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = cb
	goto B
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[120])))
	cd = m.G5
	if q == cd {
		goto I
	}
	if q == d {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G12
	if aX != ce {
		goto ak
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != ac {
		goto al
	}
	v = int32(uint32(u) >> 3)
am:
	if v == 0 {
		goto i
	}
	if v == 1 {
		goto ah
	}
	a3 = v<<2 + 8
	ae = q + a3
	af = v
	ag = d + a3
an:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cf - cg
	if uint32(af) < 2 {
		z = ah
		goto o
	}
	a4 = -4
	if ah == 0 {
		ae = ae + a4
		af = af + -1
		ag = ag + a4
		goto an
	}
	z = ah
	goto o
J:
	if 0 <= ai {
		bk = ai
		goto D
	}
	goto n
I:
	cj = m.Env.PyObject_RichCompare(m, q, d, int32(1))
	a = m.M
	ck = Fn10117(m, cj)
	a = m.M
	ai = ck
	goto J
ak:
	ch = m.G34
	if aX != ch {
		goto I
	}
	ci = Fn10137(m, q, d)
	a = m.M
	ai = ci
	goto J
al:
	aY = 3
	ad = u & aY
	aZ = ac & aY
	if !(uint32(ad) <= uint32(aZ)) {
		P = -1
		goto j
	}
	if !(uint32(aZ) <= uint32(ad)) {
		P = 1
		goto j
	}
	a0 = 3
	a1 = int32(uint32(u) >> (uint(a0) % 32))
	a2 = (a1 - int32(uint32(ac)>>(uint(a0)%32))) * (1 - ad)
	if a2 != 0 {
		P = a2
		goto j
	}
	v = a1
	goto am
af:
	bj = 0 - z
	goto ag
K:
	if bx != 0 {
		g = d
		goto b
	}
	goto d
k:
	bx = base.B2i32(R < 1)
	goto K
p:
	if D == 0 {
		g = d
		goto b
	}
	if A&2 != 0 {
		goto ao
	}
	bw = D
ap:
	R = bw
	goto k
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = cJ - cK
	goto p
l:
	if C < 0 {
		goto n
	}
	bx = C
	goto K
C:
	cH = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	cI = Fn10117(m, cH)
	a = m.M
	C = cI
	goto l
ad:
	cE = m.G12
	if bl != cE {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A != al {
		goto ar
	}
	B = int32(uint32(A) >> 3)
as:
	if B == 0 {
		g = d
		goto b
	}
	if B == 1 {
		goto aq
	}
	bu = B<<2 + 8
	an = d + bu
	ao = B
	ap = j + bu
at:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = cF - cG
	if uint32(ao) < 2 {
		D = aq
		goto p
	}
	bv = -4
	if aq == 0 {
		an = an + bv
		ao = ao + -1
		ap = ap + bv
		goto at
	}
	D = aq
	goto p
ae:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto au
	}
	if base.F64_le(s, float64(0)) != 0 {
		g = d
		goto b
	}
	goto d
au:
	bm = ak & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto d
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		g = d
		goto b
	}
aw:
	k = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	if k == 0 {
		goto n
	}
	cz = m.G9
	if k == cz {
		goto L
	}
	cA = m.G10
	if k == cA {
		goto L
	}
	cB = m.G5
	if k != cB {
		goto ax
	}
L:
	cC = m.G9
	Q = base.B2i32(k == cC)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		C = Q
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		C = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = Q
	goto l
av:
	if bm == 0 {
		g = d
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto aw
ax:
	cD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	Q = cD
	goto ay
ar:
	bp = 3
	am = A & bp
	bq = al & bp
	if !(uint32(am) <= uint32(bq)) {
		R = -1
		goto k
	}
	if !(uint32(bq) <= uint32(am)) {
		R = 1
		goto k
	}
	br = 3
	bs = int32(uint32(A) >> (uint(br) % 32))
	bt = (bs - int32(uint32(al)>>(uint(br)%32))) * (1 - am)
	if bt != 0 {
		R = bt
		goto k
	}
	B = bs
	goto as
ao:
	bw = 0 - D
	goto ap
ac:
	ar = 0
	Fn10006(m, E, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(bz <= 1073741823) {
		e = d
		f = by
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	bB = 206
	if bA != 0 {
		e = d
		f = bB
		goto a
	}
	S = E
	T = d
	U = bB
	goto h
}
func Fn10173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bH, b, bI, T, U, ai, V, bJ, bK, o, J, bL, bM, bN, K int32
	var aj, f, ak, al, bO, bP, p, g, am, an, L, bQ, bR, bS, ao, ap int32
	var bT, bU, bV, bW, aq, ar, as, at, bX, au, bY, W, bZ, v, av, aw int32
	var b0, b1, b2, ax, b3, X, b4, w, ay, az, b5, b6, b7, aA, h, b8 int32
	var aB, b9, aC, ca, cb, j, N, aD, cc, cd, Y, Z, aE, aF, aG, aH int32
	var aI, r, x, aJ, e, aK, aL, aM, aN, aO, ce, aa, cf, y, aP, aQ int32
	var cg, ch, ci, aR, aS, aT, aU, k, cj, aV, ck, aW, cl, cm, q, aX int32
	var aY, aZ, a0, a1, a2, cn, co, a3, cp, cq, z, ab, a4, a5, a6, l int32
	var cr, a7, cs, a8, ct, cu, n, O, P, Q, a9, ba, bb, bc, cv, cw int32
	var ac, ad, bd, be, bf, bg, A, bh, s, bi, cx, cy, i, bj, bk, bl int32
	var bm, cz, cA, cB, cC, bn, bo, bp, bq, br, ae, cD, cE, bs, cF, cG int32
	var B, R, bt, bu, bv, af, ag, bw, bx, by, C, D, E, bz, bA, F int32
	var G, H, c, d, bB, t, u, bC, bD, S, bE, bF, bG, I int32
	var cH int64
	_, _ = bN, bS
	ah = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bI = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ah {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 4938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 100125
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, L+99579, b)
	a = m.M
b:
	bG = m.G1
	Fn9973(m, bG+4925, 546, bG+2323)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
e:
	if t == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		I = u
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = u
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = u
	goto d
a:
	bB = m.G1
	Fn9973(m, bB+4925, c, bB+2323)
	a = m.M
	t = d
	u = 0
	goto e
I:
	bT = m.G9
	if g == bT {
		goto n
	}
	bU = m.G10
	if g == bU {
		goto n
	}
	bV = m.G5
	if g != bV {
		goto J
	}
n:
	bW = m.G9
	ar = base.B2i32(g == bW)
K:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bX = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[124])))
	if ar == 0 {
		goto L
	}
	bY = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[129])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, W, bZ)
	a = m.M
	if v == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		l = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	l = v
p:
	cr = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[130])))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a8 == 0 {
		goto N
	}
	ct = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	n = ct
O:
	if n != 0 {
		goto P
	}
	O = 548
	P = 0
	Q = l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		c = O
		d = P
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba == 0 {
		F = O
		G = P
		H = Q
		goto c
	}
	c = O
	d = P
	goto a
R:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
S:
	al = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = 0
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483646), p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto I
	}
	c = 547
	d = p
	goto a
l:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	f = K
	goto g
m:
	V = 0
	bJ = m.G1
	bK = Fn10103(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bJ+4938, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < V {
		goto R
	}
	if l2 != 0 {
		f = o
		goto g
	}
	if o != 0 {
		f = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 4938
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+99579, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto m
c:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = F
	d = G
	goto a
h:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		c = C
		d = D
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		c = C
		d = D
		goto a
	}
	F = C
	G = D
	H = E
	goto c
J:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto K
	}
	C = 547
	D = 0
	E = g
	goto h
r:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = ag
		u = bw
		goto e
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = ag
	u = by
	goto e
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G23
	if cv == cw {
		goto V
	}
	A = n
	bh = b + 68
	s = 0
	bi = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	i = Fn9963(m, A, bh, bi)
	a = m.M
	if s == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if i != 0 {
		goto X
	}
	c = 548
	d = 0
	goto a
L:
	b3 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[125])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, au, X, b4)
	a = m.M
	if w == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		h = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	h = w
u:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[126])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto Z
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	j = ca
aa:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto ab
	}
	if 1073741823 < N {
		goto v
	}
	aD = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G23
	if cc == cd {
		goto ac
	}
	aI = b + 68
	r = 0
	x = j
	aJ = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = Fn9963(m, x, aI, aJ)
	a = m.M
	if r == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if e != 0 {
		goto ae
	}
	c = 551
	d = 0
	goto a
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	b0 = m.G18
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aw, b1)
	a = m.M
	if b2 != 0 {
		goto af
	}
	c = 548
	d = p
	goto a
x:
	ax = Fn9980(m, W)
	a = m.M
	if ax != 0 {
		l = ax
		goto p
	}
	c = 548
	d = p
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Y:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto y
	}
	b5 = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, az, b6)
	a = m.M
	if b7 != 0 {
		goto ag
	}
	c = 551
	d = p
	goto a
y:
	aA = Fn9980(m, X)
	a = m.M
	if aA != 0 {
		h = aA
		goto u
	}
	c = 551
	d = p
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	cb = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	j = cb
	goto aa
k:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[127])))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto ah
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, k, aV)
	a = m.M
	q = cl
ai:
	if q != 0 {
		goto aj
	}
	C = 552
	D = e
	E = k
	goto h
ab:
	if N <= 1073741823 {
		goto ak
	}
	c = 551
	d = p
	goto a
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
al:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aI = b + 64
	r = Z
	x = Y
	aJ = 2
	goto ad
ae:
	aO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[124])))
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if y == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		k = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	k = y
	goto k
an:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto A
	}
	cg = m.G18
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto ao
	}
	c = 552
	d = e
	goto a
A:
	aR = Fn9980(m, aa)
	a = m.M
	if aR != 0 {
		k = aR
		goto k
	}
	c = 552
	d = e
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aS = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 551
	aU = 0
	if aS != 0 {
		c = aT
		d = aU
		goto a
	}
	F = aT
	G = aU
	H = h
	goto c
ah:
	cm = m.Env.PyObject_GetAttr(m, k, aV)
	a = m.M
	q = cm
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	aZ = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if aZ == -1 {
		O = 552
		P = e
		Q = q
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if aZ == 0 {
		ag = e
		goto r
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	a3 = 553
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	z = Fn9963(m, cq, b+68, -2147483647)
	a = m.M
	if z == a2 {
		c = a3
		d = e
		goto a
	}
	ab = 0
	Fn10006(m, z, ab, ab, ab)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		c = a3
		d = e
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	a6 = 553
	if a5 == 0 {
		F = a6
		G = e
		H = z
		goto c
	}
	c = a6
	d = e
	goto a
N:
	cu = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	n = cu
	goto O
V:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
ap:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = ac
	bh = b + 64
	s = ad
	bi = 3
	goto W
X:
	cz = m.G9
	if i == cz {
		goto E
	}
	cA = m.G10
	if i == cA {
		goto E
	}
	cB = m.G5
	if i != cB {
		goto ar
	}
E:
	cC = m.G9
	bp = base.B2i32(i == cC)
as:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if bp != 0 {
		ag = 0
		goto r
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	bs = 549
	cF = m.G26
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	B = Fn9963(m, cG, b+68, -2147483647)
	a = m.M
	if B == ae {
		c = bs
		d = ae
		goto a
	}
	R = 0
	Fn10006(m, B, R, R, R)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		c = bs
		d = R
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	bv = 549
	af = 0
	if bu == af {
		F = bv
		G = af
		H = B
		goto c
	}
	c = bv
	d = af
	goto a
ar:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn <= bo {
		bp = bo
		goto as
	}
	C = 548
	D = bn
	E = i
	goto h
}
func Fn10414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cY = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 90375
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 100125
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, J+99579, d)
	a = m.M
d:
	bC = m.G1
	Fn10278(m, bC+90365, 276, bC+2424)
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
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[134])))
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
	Fn10278(m, bw+90365, S, bw+2424)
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
	Fn10278(m, aw+90365, 277, aw+2424)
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
	bG = Fn10378(m, l3, l1+l2<<2, d+64, d+76, l2, W, bF+90375)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H + 90375
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H + 100125
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, H+99579, d+32)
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
	Fn10278(m, by+90365, bx, by+2424)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[135])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[134])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[136])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[137])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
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
	b7 = m.G34
	if A != b7 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = m.G34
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
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[135])))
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
	b0 = m.G18
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn10284(m, Y)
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
	cg = m.G12
	if A != cg {
		goto af
	}
	if c == b {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G12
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
	b9 = m.G12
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
	cb = m.G9
	if j == cb {
		goto B
	}
	cc = m.G10
	if j == cc {
		goto B
	}
	cd = m.G5
	if j != cd {
		goto ao
	}
B:
	ce = m.G9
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
	cr = m.G14
	if A != cr {
		goto aq
	}
	if c == b {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = m.G14
	if cs != ct {
		goto f
	}
	cu = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(cu == 0)
	goto a
ag:
	ck = m.G34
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
	cm = m.G9
	if k == cm {
		goto C
	}
	cn = m.G10
	if k == cn {
		goto C
	}
	co = m.G5
	if k != co {
		goto aw
	}
C:
	cp = m.G9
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
	cv = m.G13
	if A != cv {
		goto ay
	}
	if c == b {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = m.G13
	if a6 != cw {
		goto az
	}
	cx = Fn10415(m, c, b)
	a = m.M
	e = cx
	goto a
ay:
	cA = m.G36
	if A != cA {
		goto f
	}
	if c == b {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = m.G36
	if a7 != cB {
		goto aA
	}
	cC = Fn10417(m, c, b)
	a = m.M
	e = cC
	goto a
az:
	cy = m.G36
	if a6 != cy {
		goto f
	}
	cz = Fn10416(m, c, b)
	a = m.M
	e = cz
	goto a
aA:
	cD = m.G13
	if a7 != cD {
		goto f
	}
	cE = Fn10418(m, c, b)
	a = m.M
	e = cE
	goto a
ae:
	cF = m.G9
	if l == cF {
		goto D
	}
	cG = m.G10
	if l == cG {
		goto D
	}
	cH = m.G5
	if l != cH {
		goto aB
	}
D:
	cI = m.G9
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
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[139])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[135])))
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
func Fn10846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cS = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[141])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 89794
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ap = x + 4790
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
	ar = x + 20997
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, x+99579, b)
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
	Fn10624(m, au+89078, 487, au+2289)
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
	Fn10624(m, bA+89078, ac, bA+2289)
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
	an = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[142])))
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
	bN = Fn10751(m, l3, l1+l2<<2, b+64, R, b+56, l2, O, bM+89794, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+99579, b+32)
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
	ap = x + 5543
	goto T
U:
	aq = 1
	goto V
W:
	ar = x + 100125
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[143])))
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
	ca = m.G9
	if c == ca {
		goto z
	}
	cb = m.G10
	if c == cb {
		goto z
	}
	cc = m.G5
	if c != cc {
		goto am
	}
z:
	cd = m.G9
	aD = base.B2i32(c == cd)
an:
	if aD == 0 {
		goto y
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[144])))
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
	ci = m.G9
	if k == ci {
		goto B
	}
	cj = m.G10
	if k == cj {
		goto B
	}
	ck = m.G5
	if k != ck {
		goto aq
	}
B:
	cl = m.G9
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
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[145])))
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
	cv = m.G32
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
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[146])))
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
	cB = m.G9
	if e == cB {
		goto F
	}
	cC = m.G10
	if e == cC {
		goto F
	}
	cD = m.G5
	if e != cD {
		goto aA
	}
F:
	cE = m.G9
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
	cG = m.G15
	if d != a3 {
		goto aD
	}
	bj = cF + 53884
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
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[147])))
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
	cI = m.G11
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
	cN = m.Env.Py_EnterRecursiveCall(m, cM+10430)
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
	cP = m.G19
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
	cK = m.G11
	G = Fn10622(m, cK, b+68, -2147483647, Z)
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
	bj = cO + 41256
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
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, F, bI, t, V, G, W, H, X, I, Y, J, Z, bJ, bK int32
	var K, aa, L, ab, N, ac, O, ad, u, bL, bM, bN, bO, bP, ae, af int32
	var P, ag, Q, bQ, ah, ai, R, i, j, bR, bS, bT, bU, aj, ak, bV int32
	var al, am, g, an, c, bW, ao, bX, bY, ap, aq, bZ, ar, b0, as, b1 int32
	var b2, at, b3, au, b4, av, b5, b6, aw, ax, b7, S, b8, o, ay, az int32
	var b9, ca, cb, aA, e, cc, aB, cd, aC, ce, cf, f, cg, aD, ch, aE int32
	var ci, cj, k, ck, cl, T, U, aF, aG, aH, aI, p, l, aJ, aK, h int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, cm, aU, cn, aV, co, cp, aW int32
	var v, aX, aY, aZ, a0, cq, a1, cr, cs, a2, a3, a4, a5, ct, a6, cu int32
	var cv, a7, a8, a9, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, q int32
	var bi, bj, bk, bl, bm, bn, d, bo, n, w, bp, bq, x, br, bs, y int32
	var bt, bu, z, bv, bw, r, A, cz, cA, cB, B, bx, by, C, bz, bA int32
	var D, bB, bC, E, bD, bE, bF, s int32
	var bG, cC, cD int64
	_, _ = bN, cB
	bH = m.G0
	b = bH - 112
	m.G0 = b
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	F = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 20997
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, u+99579, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bF = m.G1
	Fn10885(m, bF+75772, 1326, bF+2805)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 20997
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, A+99579, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ao == 0 {
		goto G
	}
	bX = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	ap = bX
H:
	aq = 0
	if aq <= ap {
		goto I
	}
	d = 1327
a:
	bo = m.G1
	Fn10885(m, bo+75772, d, bo+2805)
	a = m.M
	n = aq
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		s = n
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		s = n
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = n
	goto e
s:
	ae = 0
	af = (ae - l2) & 3
	if af == ae {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ag = af
	Q = l2
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		r = Q
		goto b
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto K
	}
	R = ah
J:
	if uint32(l2+-1) < 3 {
		goto f
	}
	i = b + 96 + R<<2
	j = R
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bR == 0 {
		r = j
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bS != 0 {
		goto M
	}
	r = j + 1
	goto b
B:
	bO = m.G1
	bP = Fn11038(m, l3, V, b+64, b+96, l2, t, bO+76841)
	a = m.M
	if bP < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bJ = m.G1
	bK = Fn11038(m, l3, V, b+64, b+96, l2, t, bJ+76841)
	a = m.M
	if bK < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bT == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bU == 0 {
		goto F
	}
	aj = 4
	ak = j + aj
	if ak != aj {
		i = i + 16
		j = ak
		goto L
	}
	goto f
G:
	bY = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	ap = bY
	goto H
I:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[152])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if as == 0 {
		goto V
	}
	b1 = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, am)
	a = m.M
	at = b1
W:
	if 0 <= at {
		goto X
	}
	d = 1328
	goto a
V:
	b2 = m.Env.PyObject_SetAttr(m, c, ar, am)
	a = m.M
	at = b2
	goto W
X:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[153])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if av == 0 {
		goto Y
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, an)
	a = m.M
	aw = b5
Z:
	if 0 <= aw {
		goto aa
	}
	d = 1329
	goto a
Y:
	b6 = m.Env.PyObject_SetAttr(m, c, au, an)
	a = m.M
	aw = b6
	goto Z
aa:
	ax = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[154])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[155])))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b7, S, b8)
	a = m.M
	if o == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		e = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
	e = o
t:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[156])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aC == 0 {
		goto ac
	}
	ce = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g, aB)
	a = m.M
	f = ce
ad:
	if f != 0 {
		goto ae
	}
	q = 1330
af:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if f == 0 {
		d = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = q
		goto a
	}
	bm = q
	bn = f
ag:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	d = bm
	goto a
ab:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto v
	}
	b9 = m.G18
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, az, ca)
	a = m.M
	if cb != 0 {
		goto ah
	}
	d = 1330
	goto a
v:
	aA = Fn10904(m, S)
	a = m.M
	if aA != 0 {
		e = aA
		goto t
	}
	d = 1330
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	cf = m.Env.PyObject_GetAttr(m, g, aB)
	a = m.M
	f = cf
	goto ad
ae:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[157])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ai
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, g, aD)
	a = m.M
	k = ci
aj:
	if k != 0 {
		goto ak
	}
	q = 1331
	goto af
ai:
	cj = m.Env.PyObject_GetAttr(m, g, aD)
	a = m.M
	k = cj
	goto aj
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G23
	if ck == cl {
		goto al
	}
	p = e
	l = 0
	aJ = b + 68
	aK = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn10894(m, p, aJ, aK)
	a = m.M
	if l == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aT = 1330
	if h == 0 {
		d = aT
		goto a
	}
	cm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[158])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aV == 0 {
		goto an
	}
	co = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = co
ao:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW < 0 {
		goto ap
	}
	if 1073741823 < v {
		goto z
	}
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[160])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a1 == 0 {
		goto aq
	}
	cr = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, aZ)
	a = m.M
	a2 = cr
ar:
	if 0 <= a2 {
		goto as
	}
	d = 1332
	goto a
al:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
at:
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
au:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = T
	l = U
	aJ = b + 64
	aK = 3
	goto am
an:
	cp = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = cp
	goto ao
ap:
	if 1073741823 < v {
		d = aT
		goto a
	}
	bg = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	bh = 1330
	if bg != 0 {
		d = bh
		goto a
	}
	bm = bh
	bn = h
	goto ag
aq:
	cs = m.Env.PyObject_SetAttr(m, c, a0, aZ)
	a = m.M
	a2 = cs
	goto ar
as:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[161])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a6 == 0 {
		goto av
	}
	cu = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cu
aw:
	if 0 <= a7 {
		goto ax
	}
	d = 1333
	goto a
av:
	cv = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cv
	goto aw
ax:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[159])))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[162])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto ay
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a9)
	a = m.M
	bc = cx
az:
	if 0 <= bc {
		goto aA
	}
	d = 1334
	goto a
ay:
	cy = m.Env.PyObject_SetAttr(m, c, ba, a9)
	a = m.M
	bc = cy
	goto az
aA:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		n = bd
		goto r
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	n = bf
	goto r
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, f, bV, bW, ae, bX, bY, bZ, n, af, ag, b0, Q, b1, A int32
	var ah, ai, b2, b3, b4, aj, h, b5, ak, b6, al, b7, b8, t, am, an int32
	var b9, ca, ao, ap, aq, ar, as, R, at, au, av, cb, S, cc, B, aw int32
	var ax, cd, ce, cf, ay, i, cg, az, ch, aA, ci, cj, j, aB, aC, ck int32
	var cl, T, U, aD, aE, aF, aG, aH, C, aI, u, cm, c, aJ, aK, aL int32
	var aM, aN, cn, co, aO, aP, K, aQ, cp, aR, V, aS, aT, D, cq, cr int32
	var cs, ct, aU, aV, aW, cu, cv, cw, L, aX, W, aY, aZ, X, a0, E int32
	var F, a1, a2, e, a3, a4, cx, Y, o, G, cy, cz, a5, a6, a7, a8 int32
	var a9, H, I, Z, ba, bb, N, bc, bd, be, bf, bg, cA, bh, bi, cB int32
	var cC, cD, bj, bk, bl, k, bm, bn, cE, aa, cF, J, bo, bp, cG, cH int32
	var cI, bq, l, cJ, br, cK, bs, cL, cM, v, bt, bu, cN, cO, g, bv int32
	var bw, bx, by, cP, cQ, cR, cS, bz, q, r, bA, bB, bC, bD, bE, ab int32
	var bF, cT, bG, O, bH, bI, bJ, bK, bL, bM, w, s, p, x, bN, bO int32
	var bP, bQ, y, z, bR, bS, d, ac, cU, bT, P, ad int32
	_, _, _ = ct, cw, cD
	bU = m.G0
	b = bU - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bV {
	case 0:
		goto N
	case 1:
		goto O
	default:
		ad = 0
	}
k:
	m.G0 = b + 48
	return ad
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11301(m, l0)
	a = m.M
	ad = P
	goto k
a:
	ac = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cU == ac {
		P = ac
		goto e
	}
	bT = m.G1
	Fn11384(m)
	a = m.M
	Fn11290(m, bT+223, d, bT+2615)
	a = m.M
	P = ac
	goto e
f:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		d = y
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		d = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = y
	goto a
c:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if p == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if x == 0 {
		d = w
		goto a
	}
	y = w
	z = x
	goto f
m:
	bM = 0
	w = 66
	s = n
	p = bM
	x = bM
	goto c
n:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if bC == 0 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bF {
		bG = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF + 1
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = cT
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ad = bG
	goto k
d:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		d = r
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = r
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bm + 1
R:
	bn = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[163])))
	aa = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[164])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aa, cF)
	a = m.M
	if J == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		l = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bo + 1
	l = J
p:
	cJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bs == 0 {
		goto T
	}
	cL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l, br)
	a = m.M
	v = cL
U:
	if v != 0 {
		goto V
	}
	w = 67
	s = l
	p = 0
	x = k
	goto c
q:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto b
O:
	if l2 != 0 {
		goto W
	}
	d = 68
	goto a
N:
	bW = m.G5
	if l2 == bW {
		goto X
	}
	ae = 45
	if l2 == 0 {
		d = ae
		goto a
	}
	bX = m.G1
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+25810)
	a = m.M
	d = ae
	goto a
X:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
Y:
	ag = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[163])))
	Q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Q, b1)
	a = m.M
	if A == 0 {
		goto Z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		h = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	h = A
r:
	b5 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[165])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if al == 0 {
		goto aa
	}
	b7 = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	t = b7
ab:
	if t != 0 {
		goto ac
	}
	w = 66
	s = n
	p = h
	x = 0
	goto c
Z:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ad
	}
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ai, b3)
	a = m.M
	if b4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aj = Fn11297(m, Q)
	a = m.M
	if aj == 0 {
		goto m
	}
	h = aj
	goto r
aa:
	b8 = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	t = b8
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	ao = m.Env.PyObject_VectorcallMethod(m, ca, b+40, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if ao == 0 {
		d = 66
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	if au != 0 {
		goto b
	}
	bl = R
	goto q
W:
	av = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[163])))
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[164])))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cb, S, cc)
	a = m.M
	if B == 0 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		i = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	i = B
v:
	cg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[167])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aA == 0 {
		goto af
	}
	ci = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, i, az)
	a = m.M
	j = ci
ag:
	if j != 0 {
		goto ah
	}
	y = 69
	z = i
	goto f
ae:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto w
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, ax, ce)
	a = m.M
	if cf != 0 {
		goto ai
	}
	d = 69
	goto a
w:
	ay = Fn11297(m, S)
	a = m.M
	if ay != 0 {
		i = ay
		goto v
	}
	d = 69
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	cj = m.Env.PyObject_GetAttr(m, i, az)
	a = m.M
	j = cj
	goto ag
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G23
	if ck == cl {
		goto aj
	}
	aH = b + 44
	C = j
	aI = -2147483647
	u = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	c = Fn11284(m, C, aH, aI)
	a = m.M
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto al
	}
	d = 69
	goto a
aj:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aH = b + 40
	C = T
	aI = 2
	u = U
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G32
	if aN == cn {
		goto ao
	}
	co = m.G31
	if aN != co {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		D = aO
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		aR = aP
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cp
aq:
	V = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS <= 1073741823 {
		aZ = K
		X = V
		a0 = aS
		goto B
	}
	E = K
	F = V
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		H = E
		I = F
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		a7 = c
		a8 = E
		a9 = F
		goto D
	}
	H = E
	I = F
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	if N == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd == 0 {
		bl = N
		goto q
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cA = Fn11383(m)
	a = m.M
	if cA != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bh = m.G1
	if o != 0 {
		goto as
	}
	bi = 20997
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + bi
	cB = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bh+42843, b+32)
	a = m.M
ar:
	bj = 69
	if o == 0 {
		d = bj
		goto a
	}
	bk = 0
	w = bj
	s = o
	p = bk
	x = bk
	goto c
D:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	H = a8
	I = a9
	goto g
ap:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto au
	}
	q = c
	r = 69
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	E = aZ
	F = X
	goto C
av:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
aw:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= aY {
		E = L
		F = W
		goto C
	}
	aZ = L
	X = W
	a0 = aY
	goto B
A:
	if D < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cq = m.G1
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+99663, b)
	a = m.M
	q = c
	r = 69
	goto d
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto av
	}
	D = aT
	goto A
ax:
	aU = 69
	if D < 0 {
		q = c
		r = aU
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aV = m.G1
	if D == 1 {
		goto ay
	}
	aW = 20997
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cu = m.G26
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aV+42843, b+16)
	a = m.M
	q = c
	r = aU
	goto d
ay:
	aW = 100125
	goto az
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		be = 0
		goto F
	}
	G = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G == 0 {
		be = 1
		goto F
	}
	cy = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn11382(m, cy, 2)
	a = m.M
	if !(0 <= cz) {
		w = 69
		s = o
		p = G
		x = e
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		H = o
		I = G
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		H = o
		I = G
		goto g
	}
	a7 = e
	a8 = o
	a9 = G
	goto D
as:
	bi = 100125
	goto at
S:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto I
	}
	cG = m.G18
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bp, cH)
	a = m.M
	if cI != 0 {
		goto aA
	}
	y = 67
	z = k
	goto f
I:
	bq = Fn11297(m, aa)
	a = m.M
	if bq != 0 {
		l = bq
		goto p
	}
	y = 67
	z = k
	goto f
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
T:
	cM = m.Env.PyObject_GetAttr(m, l, br)
	a = m.M
	v = cM
	goto U
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	g = m.Env.PyObject_VectorcallMethod(m, cO, b+40, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if g == 0 {
		d = 67
		goto a
	}
	cP = m.G9
	if g == cP {
		goto M
	}
	cQ = m.G10
	if g == cQ {
		goto M
	}
	cR = m.G5
	if g != cR {
		goto aB
	}
M:
	cS = m.G9
	bC = base.B2i32(g == cS)
	goto n
aB:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bz {
		bC = bz
		goto n
	}
	q = g
	r = 67
	goto d
P:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		P = bJ
		goto e
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	P = bL
	goto e
}
func Fn11389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 90216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 20997
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, R+99579, b+48)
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
	Fn11290(m, bS+90162, 96, bS+2615)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 90216
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 20997
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ah+99579, b+80)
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
	b8 = m.G32
	if aI == b8 {
		goto P
	}
	b9 = m.G31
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
	m.Env.PyErr_SetString(m, cr, cp+41105)
	a = m.M
T:
	bF = m.G1
	Fn11290(m, bF+90162, 98, bF+2615)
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
	b1 = Fn11373(m, l3, ay, b+112, ap, b+104, l2, Q, b0+90216, ap)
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
	bW = Fn11373(m, l3, ay, b+112, am, b+104, l2, Q, bV+90216, am)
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
	Fn11290(m, bD+90162, ae, bD+2615)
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
	cl = Fn11383(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	a0 = m.G1
	if C != 0 {
		goto af
	}
	a1 = 20997
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + a1
	cm = m.G26
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, a0+42843, b+32)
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
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+99663, b)
	a = m.M
y:
	aR = m.G1
	Fn11290(m, aR+90162, 97, aR+2615)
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
	aQ = 20997
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aP+42843, b+16)
	a = m.M
	goto y
ak:
	aQ = 100125
	goto al
w:
	a2 = m.G1
	Fn11290(m, a2+90162, 97, a2+2615)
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
	ck = Fn11382(m, cj, 2)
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
	a1 = 100125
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
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[170])))
	av = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[171])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[172])))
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
	cC = m.G32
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
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+53884)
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
	cJ = m.G11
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
	cN = m.Env.Py_EnterRecursiveCall(m, cM+10430)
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
	cQ = m.G19
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+41256)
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
	cK = m.G11
	bi = Fn11284(m, cK, b+116, -2147483647)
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
