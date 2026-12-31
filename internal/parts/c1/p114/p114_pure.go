//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p113"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a2, b, a3, E, F, R, G, a4, a5, k, x, a6, a7, a8, y int32
	var S, H, T, a9, I, ba, q, U, z, bb, bc, bd, V, W, X, be int32
	var bf, bg, Y, d, bh, Z, bi, aa, bj, bk, g, A, ab, bl, bm, J int32
	var K, ac, ad, ae, af, p, r, ag, ah, L, c, ai, aj, ak, al, am int32
	var bn, N, bo, s, an, ao, bp, bq, br, ap, h, bs, bt, O, P, aq int32
	var ar, as, at, i, au, e, av, bu, l, aw, f, ax, ay, az, aA, aB int32
	var aC, aD, bv, bw, bx, B, aE, aF, aG, aH, aI, aJ, by, bz, aK, aL int32
	var aM, aN, aO, t, C, aP, aQ, aR, aS, aT, n, o, aU, u, v, aV int32
	var aW, aX, aY, j, D, aZ, a0, a1, w int32
	var bA int64
	_, _ = a8, bd
	Q = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	a3 = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == Q {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106951
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+106331, b)
	a = m.M
b:
	a1 = m.G1
	Fn277(m, a1+89221, 434, a1+2009)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = j
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		w = j
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
m:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if v == 0 {
		j = u
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		j = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
	goto c
a:
	aU = m.G1
	Fn277(m, aU+89221, n, aU+2009)
	a = m.M
	u = 0
	v = o
	goto m
e:
	n = 436
	o = 0
	goto a
o:
	j = 0
	goto c
f:
	aT = m.G1
	Fn277(m, aT+89221, 435, aT+2009)
	a = m.M
	goto o
g:
	bh = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aa == 0 {
		goto D
	}
	bj = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	g = bj
E:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto F
	}
	if 1073741823 < A {
		goto p
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G32
	if bl == bm {
		goto G
	}
	p = 0
	r = g
	ag = b + 68
	ah = -2147483648
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn261(m, r, ag, ah, L)
	a = m.M
	if p == L {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if c == 0 {
		goto f
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if s == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		h = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	h = s
r:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = m.G32
	if bs == bt {
		goto J
	}
	i = h
	au = b + 68
	e = 0
	av = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bu = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	if l == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
M:
	f = m.Env.PyObject_Vectorcall(m, i, au, av, l)
	a = m.M
	if e == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if f == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
N:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483645), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if B != 0 {
		goto O
	}
	n = 437
	o = f
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn278(m, I)
	a = m.M
	if Y == 0 {
		goto f
	}
	d = Y
	goto g
R:
	if k == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, I, ba)
	a = m.M
	if q == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	d = q
	goto g
k:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	H = y
	goto j
l:
	G = 0
	a4 = m.G1
	a5 = Fn411(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, a4+89497, G)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < G {
		goto R
	}
	if l2 != 0 {
		H = k
		goto j
	}
	if k != 0 {
		H = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106951
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+106331, b+32)
	a = m.M
	goto b
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
D:
	bk = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	g = bk
	goto E
F:
	if 1073741823 < A {
		goto v
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aS = m.G1
	Fn277(m, aS+89221, 435, aS+2009)
	a = m.M
	goto o
G:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	p = K
	r = J
	ag = b + 64
	ah = 1
	goto H
I:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto W
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ap = Fn278(m, N)
	a = m.M
	if ap == 0 {
		goto e
	}
	h = ap
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	i = O
	au = b + 64
	e = P
	av = 1
	goto K
L:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	t = 0
	C = 436
	if e == t {
		n = C
		o = t
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		n = C
		o = t
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		n = C
		o = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = C
	o = t
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483647), aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aK != 0 {
		u = aK
		v = f
		goto m
	}
	n = 438
	o = f
	goto a
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ae, bh, z, af, R, ag, S, ah, bi, bj, T, ai, U, aj int32
	var A, bk, bl, bm, bn, bo, ak, V, W, al, bp, am, an, X, k, l int32
	var bq, br, bs, bt, ao, bu, ap, i, Y, bv, aq, bw, bx, e, ar, by int32
	var bz, as, at, au, av, aw, B, bA, ax, bB, Z, C, D, E, ay, F int32
	var c, q, g, h, bC, bD, az, bE, aa, aA, ab, aB, ac, aC, ad, aD int32
	var aE, bF, bG, bH, aF, aG, aH, d, r, aI, aJ, bI, aK, bJ, aL, bK int32
	var bL, j, aM, aN, aO, bM, aP, bN, aQ, bO, bP, f, bQ, bR, aR, G int32
	var aS, bS, bT, bU, bV, aT, H, aU, aV, aW, aX, aY, aZ, I, s, J int32
	var K, a0, a1, n, o, p, a2, a3, t, u, a4, v, w, a5, a6, L int32
	var a7, a8, N, a9, ba, x, O, bW, bX, bY, P, bb, bc, Q, bd, be int32
	var bf, y int32
	var bZ int64
	_, _ = bm, bY
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bZ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 95910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+106331, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bf = m.G1
	Fn1193(m, bf+95881, 539, bf+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 95910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29040
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, O+106331, b+32)
	a = m.M
	goto b
F:
	x = k + 2
	goto a
G:
	x = k + 3
	goto a
e:
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aq == 0 {
		goto H
	}
	bw = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Y, ap)
	a = m.M
	e = bw
I:
	if e != 0 {
		goto J
	}
	t = 0
	u = 541
f:
	a4 = m.G1
	Fn1193(m, a4+95881, u, a4+2429)
	a = m.M
	v = t
	w = 0
K:
	if v == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		y = w
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		y = w
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = w
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 72 + l2<<2
	al = ak
M:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == 0 {
		x = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto M
	}
	X = am
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = X
	l = b + 72 + X<<2
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq == 0 {
		x = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if br != 0 {
		goto O
	}
	x = k + 1
	goto a
C:
	bn = m.G1
	bo = Fn1234(m, l3, af, b+56, b+72, l2, z, bn+95910)
	a = m.M
	if bo < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bi = m.G1
	bj = Fn1234(m, l3, af, b+56, b+72, l2, z, bi+95910)
	a = m.M
	if bj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto s
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bt == 0 {
		goto G
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto N
	}
	goto e
H:
	bx = m.Env.PyObject_GetAttr(m, Y, ap)
	a = m.M
	e = bx
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G11
	if ar == by {
		goto T
	}
	bz = m.G13
	if ar != bz {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	F = 0
	c = e
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto X
	}
	if az <= h {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		ac = aa
		aC = aA
		goto u
	}
	ad = aa
v:
	d = ad
	r = h + 1
Y:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bI = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[10])))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aL == 0 {
		goto Z
	}
	bK = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	n = d
	o = 542
	p = c
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		t = n
		u = o
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		t = n
		u = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = n
	u = o
	goto f
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if K == 0 {
		t = I
		u = J
		goto f
	}
	n = I
	o = J
	p = K
	goto o
x:
	if 1073741823 < Z {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	c = D
	q = E
	goto m
U:
	av = 0
	aw = 541
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B != 0 {
		goto ac
	}
	I = av
	s = e
	J = aw
	K = 0
	goto p
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	Z = at
	C = au
	D = e
	E = au
	goto x
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		I = av
		s = e
		J = aw
		K = B
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bB
	C = -1
	D = B
	E = ax
	goto x
y:
	I = d
	s = aY
	J = aZ
	K = c
	goto p
ad:
	aY = f
	aZ = 543
	goto y
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
ae:
	v = g
	w = i
	goto K
W:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		d = aD
		r = h
		goto Y
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn1272(m, aE, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	n = g
	o = 541
	p = c
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto v
X:
	if az <= h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto v
	}
	ac = ab
	aC = aB
	goto u
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
Z:
	bL = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bL
	goto aa
ab:
	aM = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= aM) {
		aY = j
		aZ = 542
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aM != 0 {
		g = d
		h = r
		goto g
	}
	bM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aQ == 0 {
		goto ag
	}
	bO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bO
ah:
	if f != 0 {
		goto ai
	}
	n = d
	o = 543
	p = c
	goto o
ag:
	bP = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bP
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if bQ != bR {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR <= G {
		goto B
	}
	if G <= aR>>1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS+G<<2))) = d
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		g = d
		h = r
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		g = d
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = d
	h = r
	goto g
q:
	goto ad
aj:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto i
B:
	bT = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto q
	goto q
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, G, bm, H, I, aa, J, ab, K, ac, L, ad, bn, bo, ae int32
	var bp, af, bq, ag, N, ah, br, ai, bs, aj, O, ak, bt, al, bu, am int32
	var P, bv, t, bw, bx, by, u, an, ao, j, v, ap, aq, w, ar, as int32
	var at, x, au, Q, R, S, T, av, bz, aw, bA, ax, U, bB, ay, bC int32
	var az, V, bD, aA, bE, aB, k, d, l, aC, bF, bG, W, bH, p, aD int32
	var n, bI, aE, aF, aG, bJ, bK, bL, y, aH, aI, z, aJ, aK, A, aL int32
	var aM, aN, aO, bM, bN, bO, aP, e, aQ, aR, aS, aT, X, bP, bQ, bR int32
	var bS, q, aU, aV, B, Y, c, aW, aX, aY, aZ, bT, Z, bU, r, a0 int32
	var a1, bV, bW, bX, a2, f, bY, a3, a4, a5, a6, a7, a8, a9, ba, g int32
	var h, i, bb, o, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj int32
	var s int32
	var bk, bZ, b0 int64
	_, _, _ = by, bI, bL
	bl = m.G0
	b = bl - 112
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	G = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12596
	bI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	aE = n + 7696
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto F
	}
	aF = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto H
	}
	aG = n + 29040
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+106331, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aN = m.G1
	Fn1541(m, aN+12582, 139, aN+1088)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		s = o
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		s = o
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = o
	goto c
a:
	Fn1526(m, g)
	a = m.M
	Fn1526(m, h)
	a = m.M
	bb = m.G1
	Fn1541(m, bb+12582, i, bb+1088)
	a = m.M
	o = 0
	goto i
t:
	ba = 0
	g = ba
	h = ba
	i = 162
	goto a
m:
	aQ = 0
	aR = Fn1589(m, d, e)
	a = m.M
	if aQ <= aR {
		goto J
	}
	g = e
	h = aQ
	i = 162
	goto a
K:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto L
	}
	bM = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aO, bN)
	a = m.M
	if bO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aP = Fn1543(m, W)
	a = m.M
	if aP == 0 {
		goto t
	}
	e = aP
	goto m
d:
	aC = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16])))
	bH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, W, bH)
	a = m.M
	if p == 0 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
	e = p
	goto m
o:
	j = 0
	switch l2 + -1 {
	case 0:
		Q = j
		R = j
		S = j
		goto u
	case 1:
		as = j
		at = j
		goto v
	case 2:
		aq = j
		goto w
	case 3:
		goto M
	default:
		goto C
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
p:
	bn = m.G1
	bo = Fn1588(m, l3, l1+l2<<2, b+64, b+96, l2, H, bn+12596)
	a = m.M
	if bo < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		N = ae
		goto N
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto O
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	N = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		O = ah
		goto P
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto Q
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	O = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		P = ak
		goto R
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto S
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	P = am
R:
	if l2 != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv != 0 {
		k = N
		d = O
		l = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 12596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, t+106331, b+32)
	a = m.M
	goto e
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		U = Q
		goto Y
	}
	bz = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aw {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aw + 1
Z:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	U = ax
Y:
	if R != 0 {
		V = R
		goto aa
	}
	bB = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ay {
		goto ab
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ay + 1
ab:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	V = az
aa:
	if S != 0 {
		k = U
		d = V
		l = S
		goto d
	}
	bD = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto ac
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	k = U
	d = V
	l = aB
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	Q = x
	R = at
	S = as
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	as = aq
	at = w
	goto v
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aq = v
	goto w
D:
	aE = n + 8377
	goto E
F:
	aF = 1
	goto G
H:
	aG = n + 106951
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aR == 0 {
		goto ag
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	bR = m.G34
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = Fn1568(m, bS, b+68, -2147483647)
	a = m.M
	if q == X {
		goto n
	}
	Fn1590(m, q)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	g = X
	h = 0
	i = 163
	goto a
ag:
	B = 164
	Y = 0
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		g = 0
		h = Y
		i = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aZ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15])))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	bU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Z, bU)
	a = m.M
	if r == 0 {
		goto ak
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	f = r
y:
	bY = m.Env.PyObject_SetItem(m, f, bF, c)
	a = m.M
	if 0 <= bY {
		goto al
	}
	g = c
	h = f
	i = B
	goto a
ak:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto am
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, a1, bW)
	a = m.M
	if bX == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a2 = Fn1543(m, Z)
	a = m.M
	if a2 == 0 {
		g = c
		h = Y
		i = B
		goto a
	}
	f = a2
	goto y
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		o = a7
		goto i
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	o = a9
	goto i
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, W, a6, w, X, D, Y, E, Z, a7, a8, F, aa, G, ab int32
	var x, a9, ba, bb, bc, bd, ac, H, I, ad, be, ae, af, J, o, p int32
	var bf, bg, bh, bi, ag, bj, ah, r, f, bk, ai, bl, bm, c, aj, ak int32
	var bn, bo, bp, bq, al, am, an, i, ao, br, K, ap, bs, bt, d, aq int32
	var bu, L, bv, s, ar, as, bw, bx, by, at, g, bz, bA, N, O, au int32
	var av, aw, ax, t, ay, q, az, h, aA, aB, aC, aD, aE, bB, bC, aF int32
	var e, aG, aH, bD, aI, bE, bF, aJ, bG, bH, aK, aL, aM, aN, aO, P int32
	var Q, R, S, T, U, V, aP, j, k, l, n, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, z, aY, aZ, u, A, bI, bJ, bK, B, a0, a1, C int32
	var a2, a3, a4, v int32
	var bL int64
	_, _ = bb, bK
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 72811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29040
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+106331, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a4 = m.G1
	Fn1541(m, a4+72758, 318, a4+1088)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 72811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29040
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106331, b+32)
	a = m.M
	goto c
E:
	u = o + 2
	goto a
F:
	u = o + 3
	goto a
f:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto G
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bl
H:
	aj = 329
	if c != 0 {
		goto I
	}
	ak = 0
	P = ak
	Q = ak
	R = aj
q:
	S = 0
	T = P
	U = Q
	V = R
r:
	aP = m.G1
	Fn1541(m, aP+72758, V, aP+1088)
	a = m.M
	j = S
	k = T
	l = U
	n = 0
h:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		v = n
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		v = n
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = n
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	ad = ac
K:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be == 0 {
		u = H
		goto a
	}
	ae = H + 1
	af = ad + -1
	if af != 0 {
		H = ae
		I = I + 4
		ad = af
		goto K
	}
	J = ae
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = J
	p = b + 56 + J<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == 0 {
		u = o
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bg != 0 {
		goto M
	}
	u = o + 1
	goto a
B:
	bc = m.G1
	bd = Fn1588(m, l3, X, b+64, b+56, l2, w, bc+72811)
	a = m.M
	if bd < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a7 = m.G1
	a8 = Fn1588(m, l3, X, b+64, b+56, l2, w, a7+72811)
	a = m.M
	if a8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto p
M:
	bh = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bi == 0 {
		goto F
	}
	ag = o + 4
	if ag != 2 {
		o = ag
		p = p + 16
		goto L
	}
	goto f
G:
	bm = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bm
	goto H
I:
	bn = m.G26
	if c == bn {
		goto t
	}
	bo = m.G14
	if c == bo {
		goto t
	}
	bp = m.G5
	if c != bp {
		goto R
	}
t:
	bq = m.G26
	an = base.B2i32(c == bq)
S:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 0 {
		goto T
	}
	if 1073741823 < i {
		goto u
	}
	ao = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[22])))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[22])))
	d = bt
b:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	g = s
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G32
	if bz == bA {
		goto V
	}
	t = g
	ay = b + 68
	q = 0
	az = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = Fn1568(m, t, ay, az)
	a = m.M
	if q == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if h == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aF = 0
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e != 0 {
		goto Y
	}
	S = aF
	T = d
	U = h
	V = 332
	goto r
n:
	P = d
	Q = 0
	R = 330
	goto q
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	P = 0
	Q = al
	R = aj
	goto q
R:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		goto Z
	}
	an = am
	goto S
T:
	if 1073741823 < i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto aa
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	at = Fn1543(m, L)
	a = m.M
	if at == 0 {
		goto n
	}
	g = at
	goto v
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = N
	ay = b + 64
	q = O
	az = 3
	goto W
Y:
	bD = m.G5
	if e != bD {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = m.G5
	if aI <= 1073741823 {
		goto ae
	}
	j = bE
	k = d
	l = h
	n = r
	goto h
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aK == 0 {
		goto ag
	}
	j = e
	k = d
	l = h
	n = aK
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	bF = m.G5
	j = bF
	k = d
	l = h
	n = r
	goto h
ag:
	S = e
	T = d
	U = h
	V = 335
	goto r
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, R, a7, D, E, S, F, T, G, a8, a9, U, ba, V, bb int32
	var W, H, bc, v, bd, be, bf, w, X, Y, x, Z, I, J, aa, bg int32
	var ab, bh, ac, j, d, bi, bj, ad, h, ae, K, bk, bl, bm, af, k int32
	var ag, ah, o, bn, ai, aj, ak, bo, bp, bq, y, al, am, an, ao, L int32
	var br, bs, bt, z, ap, aq, ar, as, c, at, au, bu, N, bv, s, av int32
	var aw, bw, bx, by, ax, ay, e, bz, az, bA, aA, bB, bC, g, A, aB int32
	var bD, bE, O, P, aC, aD, aE, aF, t, p, aG, aH, f, aI, aJ, aK int32
	var aL, aM, aN, aO, bF, bG, aP, aQ, Q, aR, aS, aT, q, r, aU, aV int32
	var aW, aX, l, n, aY, aZ, a0, a1, i, B, a2, a3, C, a4, a5, u int32
	var bH int64
	_, _, _ = bf, bn, bq
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bH = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68967
	bn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ai = o + 7696
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto E
	}
	aj = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto G
	}
	ak = o + 29040
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, o+106331, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	an = m.G1
	Fn2591(m, an+68945, 850, an+2886)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		u = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
e:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if n == 0 {
		i = l
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		i = l
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = l
	goto b
r:
	l = 0
	n = aX
	goto e
I:
	if 1073741823 < A {
		goto s
	}
	aV = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aW = m.G1
	Fn2591(m, aW+68945, 864, aW+2886)
	a = m.M
	aX = c
	goto r
a:
	aU = m.G1
	Fn2591(m, aU+68945, q, aU+2886)
	a = m.M
	aX = r
	goto r
j:
	bz = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[36])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aA == 0 {
		goto J
	}
	bB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	g = bB
K:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto I
	}
	if 1073741823 < A {
		goto t
	}
	aB = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G32
	if bD == bE {
		goto L
	}
	t = g
	p = 0
	aG = -2147483647
	aH = ad
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn2583(m, t, aH, aG)
	a = m.M
	if p == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aM = 864
	if f == 0 {
		q = aM
		r = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
N:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), aO)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto l
	}
	Q = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		aS = Q
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
O:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aP != 0 {
		l = aP
		n = c
		goto e
	}
	q = aM
	r = c
	goto a
P:
	ay = m.G1
	Fn2591(m, ay+68945, 858, ay+2886)
	a = m.M
	i = 0
	goto b
Q:
	if k == h {
		goto R
	}
	c = k
m:
	if c != h {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		l = j
		n = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	l = j
	n = c
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[28])))
	ad = b + 68
	h = Fn2583(m, bj, ad, -2147483648)
	a = m.M
	if h == 0 {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	K = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	af = 0
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483644), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if k != 0 {
		goto Q
	}
	q = 859
	r = af
	goto a
n:
	switch l2 + -1 {
	case 0:
		I = 0
		goto w
	case 1:
		goto U
	default:
		goto B
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
o:
	G = 0
	a8 = m.G1
	a9 = Fn2694(m, l3, l1+l2<<2, b+64, G, b+56, l2, D, a8+68967, G)
	a = m.M
	if a9 < G {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U != 0 {
		H = U
		goto V
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto W
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
W:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	H = W
V:
	if l2 != 0 {
		j = H
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 106951
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+106331, b+32)
	a = m.M
	goto g
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I != 0 {
		j = I
		goto f
	}
	bg = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ab {
		goto aa
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab + 1
aa:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	j = ac
	goto f
U:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	I = x
	goto w
C:
	ai = o + 8377
	goto D
E:
	aj = 1
	goto F
G:
	ak = o + 106951
	goto H
R:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	L = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if z == 0 {
		q = 861
		r = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		c = z
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = z
	goto m
S:
	au = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, N, bv)
	a = m.M
	if s == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		e = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	e = s
	goto j
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto y
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aw, bx)
	a = m.M
	if by != 0 {
		goto ae
	}
	q = 864
	r = c
	goto a
y:
	ax = Fn2594(m, N)
	a = m.M
	if ax != 0 {
		e = ax
		goto j
	}
	q = 864
	r = c
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	bC = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	g = bC
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = O
	p = P
	aG = 2
	aH = b + 64
	goto M
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a6, b, aa, s, ab, F, ac, G, ad, H, ae, I, a7, a8, J int32
	var af, K, ag, L, ah, t, a9, ba, bb, N, bc, bd, ai, aj, O, P int32
	var be, Q, R, j, k, bf, bg, bh, bi, ak, c, al, bj, l, bk, bl int32
	var bm, am, an, ao, bn, S, bo, o, ap, aq, bp, bq, br, ar, d, bs int32
	var as, bt, at, bu, bv, e, u, au, bw, bx, T, U, av, aw, ax, ay int32
	var az, p, n, aA, h, aB, aC, aD, aE, V, by, bz, v, w, aF, aG int32
	var aH, aI, bA, bB, aJ, aK, aL, aM, aN, aO, aP, f, g, aQ, aR, W int32
	var bC, x, X, Y, aS, i, y, aT, aU, z, aV, aW, A, aX, aY, q int32
	var B, bD, bE, bF, C, aZ, a0, D, a1, a2, E, a3, a4, a5, r int32
	var bG, bH int64
	_, _ = bb, bF
	Z = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == Z {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29040
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+106331, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a5 = m.G1
	Fn2925(m, a5+63762, 157, a5+873)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 63877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29040
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+106331, b+32)
	a = m.M
	goto c
E:
	q = k + 2
	goto b
F:
	q = k + 3
	goto b
G:
	q = l2 + P
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[40])))
	bm = m.Env.PyObject_HasAttrWithError(m, c, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		f = 166
		g = c
		goto a
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	i = c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		r = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		r = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be == 0 {
		goto G
	}
	Q = P + 1
	if aj^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + R<<2
	k = R
M:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		q = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto N
	}
	q = k + 1
	goto b
B:
	N = 0
	bc = m.G1
	bd = Fn3010(m, l3, ab, b+64, N, b+80, l2, s, bc+63877, N)
	a = m.M
	if bd < N {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a7 = m.G1
	a8 = Fn3010(m, l3, ab, b+64, I, b+80, l2, s, a7+63877, I)
	a = m.M
	if a8 < I {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
N:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto F
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto M
	}
	goto f
r:
	if 1073741823 < X {
		i = x
		goto i
	}
	aS = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		i = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = x
	goto i
s:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	x = aR
	X = bC
	Y = W
	goto r
a:
	aQ = m.G1
	Fn2925(m, aQ+63762, f, aQ+873)
	a = m.M
	aR = 0
	W = g
	goto s
I:
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, S, bo)
	a = m.M
	if o == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	d = o
t:
	bs = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if at == 0 {
		goto V
	}
	bu = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bu
W:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto X
	}
	if 1073741823 < u {
		goto u
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G32
	if bw == bx {
		goto Y
	}
	az = b + 68
	p = e
	n = 0
	aA = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn2918(m, p, az, aA)
	a = m.M
	if n == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	V = 169
	if h == 0 {
		f = V
		g = c
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	v = m.Env.PyUnicode_Join(m, bz, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto aa
	}
	if 1073741823 < w {
		goto w
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aJ == 0 {
		goto ac
	}
	aR = aJ
	W = v
	goto s
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	x = c
	X = an
	Y = c
	goto r
m:
	f = 169
	g = c
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ad
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ar = Fn2928(m, S)
	a = m.M
	if ar == 0 {
		goto m
	}
	d = ar
	goto t
V:
	bv = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bv
	goto W
z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto m
X:
	aN = 169
	if 1073741823 < u {
		f = aN
		g = c
		goto a
	}
	aO = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		f = aN
		g = c
		goto a
	}
	aP = d
	goto z
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
af:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	az = b + 64
	p = T
	n = U
	aA = 2
	goto Z
aa:
	if 1073741823 < w {
		f = V
		g = c
		goto a
	}
	aM = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM == 0 {
		aP = h
		goto z
	}
	f = V
	g = c
	goto a
ac:
	f = 170
	g = v
	goto a
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bm, bn, ac, G, bo, bp, bq, br, H, ad, bs, bt, ae, bu, I int32
	var af, bv, bw, n, o, ag, bx, by, ah, ai, aj, ak, v, bz, al, am int32
	var an, bA, bB, ao, ap, bC, bD, r, s, d, f, h, c, bE, bF, aq int32
	var bG, J, ar, K, as, L, at, N, au, av, bH, bI, bJ, aw, ax, ay int32
	var az, bK, w, O, aA, bL, aB, bM, P, aC, bN, bO, aD, x, aE, aF int32
	var y, aG, z, aH, aI, aJ, Q, aK, aL, aM, bP, bQ, p, R, aN, aO int32
	var aP, bR, bS, bT, bU, bV, bW, bX, bY, aQ, aR, bZ, q, g, aS, aT int32
	var b0, aU, b1, b2, b3, S, A, T, aV, b4, aW, B, aX, aY, b5, e int32
	var aZ, b6, b7, b8, b9, t, U, a0, a1, ca, a2, cb, cc, cd, ce, cf int32
	var a3, cg, a4, ch, u, a5, ci, a6, a7, a8, a9, C, V, ba, cj, bb int32
	var W, bc, ck, bd, D, be, bf, bg, X, Y, Z, aa, ab, bh, i, j int32
	var k, l, E, cl, bi, F, bj int32
	var cm, cn, bk, bl int64
	var co float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bm {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		bj = 0
	}
D:
	return bj
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	bj = F
	goto D
a:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, l)
	a = m.M
	Fn3045(m, k)
	a = m.M
	E = 0
	Fn3045(m, E)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cl == E {
		F = E
		goto d
	}
	bi = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, bi+19880, j, bi+1860)
	a = m.M
	F = E
	goto d
h:
	bh = 0
	i = bh
	j = aa
	k = ab
	l = bh
	goto a
i:
	i = X
	j = Y
	k = 0
	l = Z
	goto a
o:
	X = c
	Y = 110
	Z = d
	goto i
p:
	i = g
	j = bg
	k = 0
	l = d
	goto a
e:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto E
	}
	bg = 117
	goto p
q:
	aa = 119
	ab = 0
	goto h
r:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		F = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	F = a9
	goto d
b:
	h = r
	c = s
F:
	if f != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto H
	}
	if aq <= h {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bG+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar < 1073741824 {
		L = J
		at = ar
		goto s
	}
	N = J
t:
	y = h + 1
	aG = N
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	if z == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G27
	bQ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[46])))
	if aM != bP {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		g = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 1
	g = p
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b0 == 0 {
		goto M
	}
	aU = 112
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[47])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.Env.PyNumber_Add(m, b2, b3)
	a = m.M
	if S == 0 {
		bg = aU
		goto p
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto N
	}
	i = g
	j = aU
	k = S
	l = d
	goto a
O:
	X = ap
	Y = 117
	Z = ao
	goto i
C:
	if l2 == 0 {
		goto q
	}
	goto r
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = bD
	s = ap
	d = ao
	f = bC
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto P
	}
	X = an
	Y = 112
	Z = am
	goto i
z:
	bn = m.G5
	if l2 == bn {
		goto Q
	}
	ac = 107
	G = 0
	if l2 == G {
		aa = ac
		ab = G
		goto h
	}
	bo = m.G1
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+38697)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[48])))
	n = bw
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = m.G11
	if ag == bx {
		goto T
	}
	by = m.G13
	if ag != by {
		goto U
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 1073741823 {
		goto V
	}
	r = 0
	s = n
	d = o
	f = 0
	goto b
U:
	aj = 110
	ak = 0
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto W
	}
	i = n
	j = aj
	k = ak
	l = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = 0
	r = ai
	s = n
	d = o
	f = ai
	goto b
W:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if al == 0 {
		i = n
		j = aj
		k = ak
		l = v
		goto a
	}
	r = -1
	s = n
	d = v
	f = al
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = bA
	s = an
	d = am
	f = bB
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bK == 0 {
		goto r
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bL
X:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	bM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[47])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[47])))
	aD = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return w
G:
	au = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		y = h
		aG = au
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn3083(m, av, bI)
	a = m.M
	if bJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	N = L
	goto t
H:
	if aq <= h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		N = K
		goto t
	}
	L = K
	at = as
	goto s
c:
	if q == 0 {
		goto o
	}
	g = q
	goto v
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aa
	}
	aR = aQ
ab:
	bZ = m.Env.PyLong_FromLong(m, aR+1)
	a = m.M
	q = bZ
	goto c
K:
	bW = m.G25
	if aM != bW {
		goto ac
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	q = bX
	goto c
L:
	aO = R & 2
	aP = int32(uint32(R) >> 3)
	if aP == 1 {
		goto Z
	}
	if aP != 2 {
		goto ad
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bk = cm<<30 | cn
	if aO != 0 {
		goto ae
	}
	bl = bk
af:
	bR = m.Env.PyLong_FromLongLong(m, bl+1)
	a = m.M
	q = bR
	goto c
ad:
	bS = m.G27
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	q = bV
	goto c
ae:
	bl = 0 - bk
	goto af
ac:
	bY = m.Env.PyNumber_Add(m, c, p)
	a = m.M
	q = bY
	goto c
aa:
	aR = 0 - aQ
	goto ab
M:
	b5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	if e == aZ {
		goto l
	}
	b6 = m.G5
	if e == b6 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G33
	if b7 != b8 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = t & 32
	a0 = int32(uint32(t)>>2) & 7
	if a0 == 1 {
		goto ah
	}
	if a0 != 2 {
		goto ai
	}
	if U == 0 {
		goto aj
	}
	if t&64 != 0 {
		goto ak
	}
	a1 = 28
al:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e+a1))))
	u = ca
g:
	if u == 92 {
		goto l
	}
	goto e
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		aW = T
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = b4
am:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	h = y
	c = g
	goto F
ag:
	a5 = 0
	ci = m.Env.PyObject_RichCompare(m, e, aZ, int32(2))
	a = m.M
	a6 = Fn3167(m, ci)
	a = m.M
	if a5 <= a6 {
		goto an
	}
	i = g
	j = 114
	k = a5
	l = d
	goto a
ai:
	if U == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	a3 = 28
aq:
	a4 = e + a3
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(a4)))
	u = ch
	goto g
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	u = cf
	goto g
ah:
	if U == 0 {
		goto as
	}
	if t&64 != 0 {
		goto at
	}
	a2 = 28
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	u = cb
	goto g
ak:
	a1 = 20
	goto al
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	u = cd
	goto g
at:
	a2 = 20
	goto au
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = cg
	goto ar
ap:
	a3 = 20
	goto aq
an:
	if a6 == 0 {
		goto e
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		bb = V
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = cj
av:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bb
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = ck
aw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return C
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a9, b, ba, L, N, S, bb, bc, l, C, bd, be, bf, D, T int32
	var i, U, bg, bh, j, bi, bj, e, u, V, W, X, bk, O, bl, v int32
	var Y, E, bm, bn, bo, Z, aa, ab, bp, bq, br, ac, g, bs, ad, bt int32
	var ae, bu, bv, d, af, ag, bw, ah, bx, ai, by, bz, h, bA, aj, bB int32
	var ak, bC, bD, q, al, am, bE, bF, P, Q, an, ao, ap, aq, w, ar int32
	var r, as, at, c, au, av, aw, ax, ay, az, bG, bH, bI, bJ, aA, aB int32
	var aC, aD, aE, aF, n, aG, bK, aH, bL, aI, bM, bN, k, bO, aJ, bP int32
	var aK, bQ, bR, o, aL, aM, aN, aO, aP, aQ, bS, bT, x, aR, y, z int32
	var A, aS, aT, F, G, aU, aV, aW, aX, aY, s, t, H, I, aZ, a0 int32
	var J, a1, a2, a3, f, a4, a5, p, K, a6, a7, a8, B int32
	var bU int64
	_, _ = bf, bo
	R = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	ba = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == R {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 75799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106951
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, E+106331, b)
	a = m.M
b:
	a8 = m.G1
	Fn3552(m, a8+75780, 376, a8+3459)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		B = p
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		B = p
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		B = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = p
	goto d
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		p = f
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = f
	goto e
p:
	a3 = m.G1
	Fn3552(m, a3+75780, a2, a3+3459)
	a = m.M
	f = 0
	goto a
h:
	a2 = 379
	goto p
f:
	a1 = m.G1
	Fn3552(m, a1+75780, J, a1+3459)
	a = m.M
	f = 0
	goto a
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		J = I
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		J = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
	goto f
c:
	if s == 0 {
		J = t
		goto f
	}
	H = s
	I = t
	goto q
r:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = aW
	t = aY
	goto c
s:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		s = d
		t = G
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		s = d
		t = G
		goto c
	}
	aW = d
	aX = F
	aY = G
	goto r
i:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		s = y
		t = A
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		s = y
		t = A
		goto c
	}
	aW = y
	aX = z
	aY = A
	goto r
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto G
	}
	if 1073741823 < n {
		goto u
	}
	aG = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[52])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aI == 0 {
		goto H
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	k = bM
I:
	if k != 0 {
		goto J
	}
	a2 = 381
	goto p
g:
	aE = m.G1
	Fn3552(m, aE+75780, 377, aE+3459)
	a = m.M
	p = 0
	goto e
K:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
j:
	bs = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ae == 0 {
		goto L
	}
	bu = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bu
M:
	if d != 0 {
		goto N
	}
	F = g
	G = 379
	goto s
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ab, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn3555(m, O)
	a = m.M
	if ac == 0 {
		goto h
	}
	g = ac
	goto j
Q:
	if l == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	U = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	j = Fn3540(m, bh, b+56, 1)
	a = m.M
	if j == 0 {
		goto g
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[50])))
	e = Fn3541(m, j, bj)
	a = m.M
	if e == 0 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto v
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	X = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, O, bl)
	a = m.M
	if v == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		g = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	g = v
	goto j
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	i = D
	goto k
o:
	bb = m.G1
	bc = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, L, bb+75799)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < 0 {
		goto Q
	}
	if l2 != 0 {
		i = l
		goto k
	}
	if l != 0 {
		i = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 75799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 106951
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+106331, b+32)
	a = m.M
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
L:
	bv = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bv
	goto M
N:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[52])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == 0 {
		goto T
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	h = by
U:
	if h != 0 {
		goto V
	}
	H = d
	I = 380
	goto q
T:
	bz = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	h = bz
	goto U
V:
	bA = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ak == 0 {
		goto W
	}
	bC = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bC
X:
	if q != 0 {
		goto Y
	}
	F = h
	G = 380
	goto s
W:
	bD = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bD
	goto X
Y:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G32
	if bE == bF {
		goto Z
	}
	w = d
	ar = b + 60
	r = 0
	as = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	at = 0
	c = Fn3548(m, w, ar, as, at)
	a = m.M
	if r == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c == 0 {
		goto h
	}
	bG = m.G26
	if c == bG {
		goto A
	}
	bH = m.G14
	if c == bH {
		goto A
	}
	bI = m.G5
	if c != bI {
		goto ab
	}
A:
	bJ = m.G26
	aF = base.B2i32(c == bJ)
	goto t
Z:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	w = P
	ar = b + 56
	r = Q
	as = 2
	goto aa
ab:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aF = aB
		goto t
	}
	y = aA
	z = c
	A = 379
	goto i
J:
	bO = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aK == 0 {
		goto ae
	}
	bQ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	o = bQ
af:
	aL = 381
	if o != 0 {
		goto ag
	}
	y = 0
	z = k
	A = aL
	goto i
G:
	if 1073741823 < n {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
H:
	bN = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	k = bN
	goto I
ae:
	bR = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	o = bR
	goto af
ag:
	aM = m.Env.PyObject_IsInstance(m, k, o)
	a = m.M
	if aM == -1 {
		y = o
		z = k
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bS = m.G26
	bT = m.G14
	if aM != 0 {
		goto ah
	}
	x = bS
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		f = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	f = x
	goto a
ah:
	x = bT
	goto ai
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Z, bm, x, aa, H, ab, I, ac, bn, bo, J, ad, K, ae int32
	var y, bp, bq, br, bs, bt, af, L, N, ag, bu, ah, ai, O, j, k int32
	var bv, bw, bx, by, aj, r, s, ak, bz, bA, al, am, z, bB, an, ao int32
	var c, P, e, d, bC, bD, ap, bE, Q, aq, R, ar, as, S, T, at int32
	var au, bF, bG, bH, av, aw, ax, ay, A, g, az, aA, aB, bI, U, bJ int32
	var t, aC, aD, bK, bL, bM, aE, f, bN, bO, V, W, aF, aG, aH, aI int32
	var l, h, aJ, aK, bP, i, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, X, n, Y, o, u, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, p, q, ba, bb, C, bc, bd, D, be, bf, v int32
	var E, bQ, bR, bS, F, bg, bh, G, bi, bj, bk, w int32
	var bT int64
	_, _ = br, bS
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bT = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 27889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+106331, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bk = m.G1
	Fn3552(m, bk+27870, 541, bk+3459)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 27889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29040
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+106331, b+32)
	a = m.M
	goto b
G:
	v = j + 2
	goto a
H:
	v = j + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = m.G11
	if ak == bz {
		goto I
	}
	bA = m.G13
	if ak != bA {
		goto J
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		am = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	am = 0
K:
	ao = 0
	c = s
	P = am
L:
	e = ao
	d = 0
h:
	if P != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto N
	}
	if ap <= e {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq < 1073741824 {
		as = aq
		S = Q
		goto q
	}
	T = Q
r:
	A = e + 1
	g = T
O:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[54])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, U, bJ)
	a = m.M
	if t == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	f = t
s:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto Q
	}
	l = f
	h = 0
	aJ = -2147483647
	aK = b + 68
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	if i == 0 {
		aT = l
		aU = h
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	B = m.Env.PyObject_Vectorcall(m, l, aK, aJ, i)
	a = m.M
	if h == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if B != 0 {
		goto U
	}
	aS = 0
	aT = aS
	aU = aS
S:
	X = 545
	n = aT
	Y = g
	o = aU
	u = c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	a7 = X
	a8 = Y
V:
	a9 = m.G1
	Fn3552(m, a9+27870, a7, a9+3459)
	a = m.M
	p = a8
	q = 0
x:
	if p == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = q
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		w = q
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto d
y:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto W
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
X:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu == 0 {
		v = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto X
	}
	O = ah
W:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = O
	k = b + 56 + O<<2
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		v = j
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto Z
	}
	v = j + 1
	goto a
D:
	bs = m.G1
	bt = Fn3650(m, l3, aa, b+64, b+56, l2, x, bs+27889)
	a = m.M
	if bt < 0 {
		goto b
	}
	goto y
o:
	if l2 != 2 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bn = m.G1
	bo = Fn3650(m, l3, aa, b+64, b+56, l2, x, bn+27889)
	a = m.M
	if bo < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto H
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto Y
	}
	goto e
z:
	a0 = 0
	X = aX
	n = a0
	Y = aY
	o = a0
	u = aZ
	goto v
J:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if z == 0 {
		a7 = 544
		a8 = 0
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if an != 0 {
		ao = -1
		c = z
		P = an
		goto L
	}
	aX = 544
	aY = 0
	aZ = z
	goto z
ae:
	aX = 545
	aY = g
	aZ = c
	goto z
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		p = d
		q = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	p = d
	q = r
	goto x
M:
	at = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if at != 0 {
		A = e
		g = at
		goto O
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto f
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3576(m, au, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	av = 0
	X = 544
	n = av
	Y = d
	o = av
	u = c
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	T = S
	goto r
N:
	if ap <= e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		T = R
		goto r
	}
	as = ar
	S = R
	goto q
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	goto ae
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aD, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn3555(m, U)
	a = m.M
	if aE == 0 {
		goto B
	}
	f = aE
	goto s
Q:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = V
	h = W
	aJ = 2
	aK = b + 64
	goto R
U:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		e = A
		d = g
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		e = A
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	d = g
	goto h
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, P, aY, s, Q, C, R, D, S, aZ, a0, E, T, F, U int32
	var t, a1, a2, a3, a4, a5, V, G, H, W, a6, X, Y, I, i, j int32
	var a7, a8, a9, ba, Z, bb, aa, bc, ab, bd, be, k, ac, ad, bf, bg int32
	var bh, bi, bj, ae, bk, J, bl, l, af, ag, bm, bn, bo, ah, d, bp int32
	var ai, bq, aj, br, bs, e, u, ak, bt, bu, v, g, al, am, an, ao int32
	var bv, bw, ap, bx, K, by, aq, h, n, ar, o, as, at, f, au, av int32
	var aw, ax, ay, az, aA, aB, aC, bz, bA, aD, aE, L, aF, aG, aH, aI int32
	var aJ, w, N, aK, aL, O, aM, c, aN, p, x, aO, aP, y, aQ, aR int32
	var q, z, bB, bC, bD, A, aS, aT, B, aU, aV, aW, r int32
	var bE int64
	_, _ = a3, bD
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29040
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+106331, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aW = m.G1
	Fn6104(m, aW+43606, 64, aW+2023)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29040
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+106331, b+32)
	a = m.M
	goto c
A:
	q = i + 2
	goto b
B:
	q = i + 3
	goto b
f:
	bb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[64])))
	if bc == 0 {
		goto m
	}
	ab = 65
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	k = Fn6095(m, be)
	a = m.M
	if k == 0 {
		c = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G5
	if k != bf {
		goto m
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn6156(m, bj, bh)
	a = m.M
	c = ab
a:
	aN = m.G1
	Fn6104(m, aN+43606, c, aN+2023)
	a = m.M
	p = 0
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		r = p
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 56 + l2<<2
	W = V
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 == 0 {
		q = G
		goto b
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto E
	}
	I = X
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		q = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto G
	}
	q = i + 1
	goto b
x:
	a4 = m.G1
	a5 = Fn6148(m, l3, Q, b+64, b+56, l2, s, a4+43678)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aZ = m.G1
	a0 = Fn6148(m, l3, Q, b+64, b+56, l2, s, aZ+43678)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto B
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto F
	}
	goto f
m:
	ae = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bk, J, bl)
	a = m.M
	if l == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	d = l
p:
	bp = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[68])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if aj == 0 {
		goto M
	}
	br = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = br
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto O
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G32
	if bt != bu {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	if ap == 0 {
		goto S
	}
	h = ap
	n = v
	ar = b + 64
	o = g
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
U:
	f = m.Env.PyObject_Vectorcall(m, n, ar, as, h)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 66
	if f == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
V:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	L = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aG = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if aD == 0 {
		c = aA
		goto a
	}
	p = aD
	goto C
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto u
	}
	bm = m.G20
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ag, bn)
	a = m.M
	if bo != 0 {
		goto X
	}
	c = 66
	goto a
u:
	ah = Fn6108(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto p
	}
	c = 66
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	bs = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bs
	goto N
O:
	O = 66
	if 1073741823 < u {
		c = O
		goto a
	}
	aM = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
v:
	N = 66
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = N
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = N
	goto a
S:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	w = v
	goto v
P:
	bx = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[69])))
	if aq == K {
		w = e
		goto v
	}
	h = aq
	n = e
	ar = b + 68
	o = K
	as = -2147483647
	goto T
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, bP, w, b, bQ, bR, as, bS, bT, bU, x, at, bV, bW, au, av int32
	var A, bX, aw, ax, ay, B, az, bY, bZ, b0, b1, aA, C, b2, b3, Y int32
	var Z, aa, ab, aB, aC, c, aD, y, aE, aF, d, j, ac, D, t, b4 int32
	var b5, aG, b6, ad, aH, ae, aI, aJ, af, ag, aK, E, aL, F, aM, aN int32
	var aO, b7, ah, b8, z, aP, aQ, b9, ca, cb, aR, aS, cc, cd, ce, aT int32
	var n, cf, aU, aV, aW, u, aX, ai, cg, ch, e, aY, aZ, aj, a0, ci int32
	var cj, a1, a2, a3, G, ck, a4, cl, a5, ak, a6, a7, a8, H, k, l int32
	var cm, cn, a9, co, al, ba, am, bb, an, bc, ao, bd, be, cp, cq, cr int32
	var I, o, J, bf, bg, K, ap, bh, cs, bi, ct, bj, cu, cv, L, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, N, bv, bw, O, bx, by int32
	var cw, bz, aq, cx, bA, cy, cz, P, bB, Q, ar, bC, cA, bD, R, bE int32
	var bF, bG, f, g, h, i, S, T, U, V, bH, bI, p, q, r, bJ int32
	var bK, bL, bM, s, cB, bN, bO, W, X int32
	v = 0
	bP = m.G0
	w = bP - 16
	m.G0 = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		X = v
	}
g:
	m.G0 = w + 16
	return X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	X = W
	goto g
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cB != 0 {
		goto H
	}
	W = 0
	goto c
d:
	if r == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if q == 0 {
		s = p
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		s = p
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		s = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = p
	goto b
o:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		p = S
		q = T
		r = V
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		p = S
		q = T
		r = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto d
a:
	if h == 0 {
		p = f
		q = g
		r = i
		goto d
	}
	S = f
	T = g
	U = h
	V = i
	goto o
p:
	bG = 0
	f = 2219
	g = bG
	h = c
	i = bG
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if O == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	cw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bA == 0 {
		goto I
	}
	cy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aq, bz)
	a = m.M
	P = cy
J:
	bB = 2221
	if P != 0 {
		goto K
	}
	f = bB
	g = N
	h = c
	i = 0
	goto a
r:
	f = 2223
	g = br
	h = bs
	i = 0
	goto a
s:
	d = aB
	j = aC
	ac = aD
	D = aE
	t = aF
t:
	switch ac {
	case 0:
		goto L
	default:
	}
	if D != 0 {
		goto M
	}
	H = d
	k = j
	l = t
N:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cn = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm != cn {
		goto O
	}
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba < 1073741824 {
		an = al
		bc = ba
		goto u
	}
	ao = al
v:
	bt = H
	bu = ao
	N = k
	bv = 0
	bw = l + 1
	goto q
j:
	aB = Y
	aC = Z
	c = aa
	aD = 0
	y = ab
	aE = v
	aF = v
	goto s
P:
	aB = b1
	aC = az
	c = ay
	aD = 1
	y = b0
	aE = bY
	aF = bZ
	goto s
Q:
	f = 2221
	g = az
	h = ay
	i = B
	goto a
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		br = C
		bs = aA
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b3
	Z = C
	aa = aA
	ab = b2
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	if l2 == B {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto P
E:
	bR = m.G5
	if l2 == bR {
		goto R
	}
	as = 2215
	if l2 == 0 {
		s = as
		goto b
	}
	bS = m.G1
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+38697)
	a = m.M
	s = as
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G11
	if at == bV {
		goto S
	}
	bW = m.G13
	if at != bW {
		goto T
	}
S:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		av = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	av = 0
U:
	Y = 0
	Z = v
	aa = x
	ab = av
	goto j
T:
	A = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if A == 0 {
		s = 2218
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if aw != 0 {
		Y = -1
		Z = v
		aa = A
		ab = aw
		goto j
	}
	ax = 0
	S = 2218
	T = ax
	U = A
	V = ax
	goto o
k:
	d = I
	j = o
	ac = 0
	t = J
	goto t
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		W = bo
		goto c
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	W = bq
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
W:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	br = 0
	bs = c
	goto r
e:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
M:
	bd = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bd != 0 {
		bt = d
		bu = bd
		N = j
		bv = D
		bw = t
		goto q
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		I = d
		o = j
		J = t
		goto e
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn6292(m, be, cq)
	a = m.M
	if cr != 0 {
		goto Y
	}
	f = 2220
	g = j
	h = c
	i = 0
	goto a
L:
	if y != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 != b5 {
		goto aa
	}
	if aG <= d {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b6+d<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH < 1073741824 {
		aJ = aH
		af = ad
		goto x
	}
	ag = ad
y:
	E = d + 1
	aL = ag
ab:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[74])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ah, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		n = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	n = z
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyObject_IsInstance(m, cf, n)
	a = m.M
	if aU != -1 {
		goto ad
	}
	f = 2219
	g = 0
	h = c
	i = n
	goto a
ac:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ae
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aS, cd)
	a = m.M
	if ce == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aT = Fn6258(m, ah)
	a = m.M
	if aT == 0 {
		goto p
	}
	n = aT
	goto z
af:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn6292(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto V
	}
	aR = 0
	f = 2218
	g = aR
	h = c
	i = aR
	goto a
Z:
	aK = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto af
	}
	E = d
	aL = aK
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
	ag = af
	goto y
aa:
	if aG <= d {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		ag = ae
		goto y
	}
	aJ = aI
	af = ae
	goto x
ad:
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
	if aU == 0 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
ag:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	e = m.Env.PyObject_VectorcallMethod(m, ch, w+8, int32(-2147483647), ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aj = 2220
	if e == 0 {
		f = aj
		g = 0
		h = c
		i = ai
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G11
	if a0 == ci {
		goto ah
	}
	cj = m.G13
	if a0 != cj {
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto aj
	}
	H = E
	k = e
	l = 0
	goto N
C:
	if 1073741823 < ak {
		goto D
	}
	a8 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	d = E
	j = a5
	ac = 1
	D = a6
	t = a7
	goto t
ai:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ak
	}
	f = aj
	g = 0
	h = c
	i = e
	goto a
aj:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = 0
	a5 = e
	ak = a2
	a6 = a3
	a7 = a3
	goto C
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	if a4 == 0 {
		f = aj
		g = G
		h = c
		i = e
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = G
	ak = cl
	a6 = a4
	a7 = -1
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
	ao = an
	goto v
O:
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+l<<2+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		ao = am
		goto v
	}
	an = am
	bc = bb
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	o = j
	J = t
	goto e
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		bi = ap
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = cs
al:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	ct = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bj {
		goto am
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = bj + 1
am:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = K
	goto g
I:
	cz = m.Env.PyObject_GetAttr(m, aq, bz)
	a = m.M
	P = cz
	goto J
K:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		f = bB
		g = N
		h = c
		i = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = P
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		bD = ar
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = cA
an:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	X = Q
	goto g
H:
	bN = 0
	Fn6696(m, bN)
	a = m.M
	bO = m.G1
	Fn6255(m, bO+6388, s, bO+2714)
	a = m.M
	W = bN
	goto c
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, B, a5, C, D, T, E, U, F, V, G, W, H, a6, a7 int32
	var X, a8, Y, a9, Z, i, ba, I, bb, J, bc, q, aa, K, L, ab int32
	var N, ac, r, ad, bd, ae, be, af, j, bf, ag, ah, bg, bh, bi, k int32
	var bj, d, l, n, o, f, bk, bl, bm, ai, aj, ak, s, O, bn, bo int32
	var bp, al, am, bq, br, c, an, ao, h, P, ap, Q, bs, g, aq, bt int32
	var bu, t, ar, as, at, au, av, aw, ax, ay, az, aA, bv, bw, u, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, e, aL, p, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, S, v, bx, by, bz, w, aU, aV, x, aW, aX int32
	var y, aY, aZ, z, a0, a1, a2, A int32
	var a3, bA, bB int64
	_, _, _ = bf, bi, bz
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61436
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29040
	bf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto E
	}
	ag = j + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 3 {
		goto G
	}
	ah = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+106331, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a2 = m.G1
	Fn6255(m, a2+61410, 3080, a2+2714)
	a = m.M
	A = 0
h:
	m.G0 = b + 112
	return A
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, v+106331, b+32)
	a = m.M
	goto d
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto I
	}
	bk = m.G1
	bl = m.G6
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+52997)
	a = m.M
	e = 3086
a:
	aL = m.G1
	Fn6255(m, aL+61410, e, aL+2714)
	a = m.M
	p = 0
s:
	if d == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		A = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		A = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = p
	goto h
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = bj
	l = k
	goto r
m:
	switch l2 + -3 {
	case 0:
		K = 0
		goto t
	case 1:
		goto J
	default:
		goto D
	}
n:
	H = 0
	a6 = m.G1
	a7 = Fn6687(m, l3, l1+l2<<2, b+64, H, b+96, l2, C, a6+61436, H)
	a = m.M
	if a7 < H {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		i = X
		goto K
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto L
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
L:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	i = Z
K:
	if 2 < uint32(l2) {
		k = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto M
	}
	S = l2
	goto i
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto q
M:
	I = l2 + 1
	if I == 3 {
		k = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bb == 0 {
		S = I
		goto i
	}
	J = l2 + 2
	if J == 3 {
		k = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		S = J
		goto i
	}
	k = i
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if K != 0 {
		d = r
		l = K
		goto r
	}
	bd = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ae {
		goto U
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ae + 1
U:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	k = af
	goto b
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	K = q
	goto t
E:
	ag = j + 8377
	goto F
G:
	ah = 3
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = b + 68
	ak = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	if O != bn {
		goto X
	}
	al = 24
Y:
	am = *(*int32)(unsafe.Add(a, uint32(s+al)))
	if am == 0 {
		goto u
	}
	bq = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aj, -2147483646, 0)
	a = m.M
	c = bq
Z:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	h = 3086
	if c == 0 {
		e = h
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto aa
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	Q = ap
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[81])))
	if g == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ac:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[82])))
	t = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if t == 0 {
		e = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ad:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if u != 0 {
		goto ae
	}
	e = 3087
	goto a
u:
	br = m.Env.PyObject_VectorcallDict(m, s, aj, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto Z
X:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bo&8 == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+28))
	al = bp
	goto Y
ab:
	if 1073741823 < Q {
		e = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aJ = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = h
		goto a
	}
	aJ = aI
af:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = h
	goto a
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		p = aF
		goto s
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	p = aH
	goto s
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, G, H, U, a5, a6, n, A, a7, a8, a9, B, V int32
	var b, ba, W, X, Y, C, bb, bc, bd, Z, aa, ab, be, p, bf, I int32
	var bg, bh, bi, bj, ac, f, bk, bl, bm, bn, bo, J, ad, ae, af, ag int32
	var bp, q, bq, K, br, bs, bt, bu, ah, g, bv, bw, bx, by, bz, L int32
	var ai, aj, ak, al, bA, r, bB, N, bC, bD, bE, bF, am, h, bG, bH int32
	var bI, bJ, bK, O, an, ao, ap, aq, bL, s, bM, P, bN, bO, bP, bQ int32
	var ar, i, bR, bS, bT, bU, bV, Q, as, at, au, av, aw, ax, bW, bX int32
	var ay, az, bY, bZ, aA, aB, aC, b0, b1, aD, b2, d, aE, aF, D, b3 int32
	var b4, aG, aH, aI, b5, b6, aJ, aK, aL, b7, b8, aM, aN, b9, ca, aO int32
	var R, aP, aQ, cb, cc, t, aR, aS, aT, aU, aV, aW, E, j, k, l int32
	var o, u, v, w, aX, S, x, y, aY, aZ, e, F, a0, a1, a2, z int32
	var cd int64
	_, _ = a9, bd
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 73298
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 106951
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, C+106331, c)
	a = m.M
d:
	a2 = m.G1
	Fn8042(m, a2+73284, 26, a2+1882)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if F == 0 {
		z = e
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		z = e
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		z = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = e
	goto f
H:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
I:
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
	bf = m.G5
	if p == bf {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G25
	if I == bg {
		goto i
	}
	bh = m.G27
	if I != bh {
		goto J
	}
	if b == p {
		goto a
	}
i:
	ac = 30
	f = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	if f == 0 {
		E = ac
		goto g
	}
	bk = m.G26
	if f == bk {
		goto r
	}
	bl = m.G14
	if f == bl {
		goto r
	}
	bm = m.G5
	if f != bm {
		goto K
	}
r:
	bn = m.G26
	J = base.B2i32(f == bn)
L:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if J < af {
		j = af
		k = b
		l = ac
		goto c
	}
	ag = J
M:
	if ag != 0 {
		goto a
	}
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[86])))
	bq = m.G5
	if q == bq {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = m.G25
	if K == br {
		goto h
	}
	bs = m.G27
	if K != bs {
		goto N
	}
	if b != q {
		goto h
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		e = aU
		goto b
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aW
	goto b
O:
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
k:
	ba = m.G5
	if b != ba {
		goto H
	}
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		e = W
		goto b
	}
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	e = Y
	goto b
p:
	if l2 != 1 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	b = B
	goto k
q:
	a5 = m.G1
	a6 = Fn8089(m, l3, l1+l2<<2, c+64, c+76, l2, G, a5+73298)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a6 < 0 {
		goto O
	}
	if l2 != 0 {
		b = n
		goto k
	}
	if n != 0 {
		b = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 73298
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 106951
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+106331, c+32)
	a = m.M
	goto d
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	goto q
l:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		e = y
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto b
e:
	Fn8030(m, v)
	a = m.M
	Fn8030(m, u)
	a = m.M
	aX = m.G1
	Fn8042(m, aX+73284, w, aX+1882)
	a = m.M
	S = 0
	if o == S {
		e = S
		goto b
	}
	x = o
	y = S
	goto l
c:
	o = 0
	u = j
	v = k
	w = l
	goto e
g:
	j = 0
	k = b
	l = E
	goto c
J:
	bi = m.G33
	if I != bi {
		goto i
	}
	if b == p {
		goto a
	}
	bj = m.Env.PyUnicode_Equal(m, b, p)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto M
K:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bo
	goto L
t:
	if al != 0 {
		goto a
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[87])))
	bB = m.G5
	if r == bB {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = m.G25
	if N == bC {
		goto m
	}
	bD = m.G27
	if N != bD {
		goto R
	}
	if b == r {
		goto a
	}
m:
	am = 30
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h == 0 {
		E = am
		goto g
	}
	bG = m.G26
	if h == bG {
		goto u
	}
	bH = m.G14
	if h == bH {
		goto u
	}
	bI = m.G5
	if h != bI {
		goto S
	}
u:
	bJ = m.G26
	O = base.B2i32(h == bJ)
T:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ap = 0
	if O < ap {
		j = ap
		k = b
		l = am
		goto c
	}
	aq = O
U:
	if aq != 0 {
		goto a
	}
	bL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
	bM = m.G5
	if s == bM {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G25
	if P == bN {
		goto n
	}
	bO = m.G27
	if P != bO {
		goto V
	}
	if b == s {
		goto a
	}
n:
	ar = 30
	i = m.Env.PyObject_RichCompare(m, b, s, int32(2))
	a = m.M
	if i == 0 {
		E = ar
		goto g
	}
	bR = m.G26
	if i == bR {
		goto w
	}
	bS = m.G14
	if i == bS {
		goto w
	}
	bT = m.G5
	if i != bT {
		goto W
	}
w:
	bU = m.G26
	Q = base.B2i32(i == bU)
X:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	au = 0
	if Q < au {
		j = au
		k = b
		l = ar
		goto c
	}
	av = Q
Y:
	if av != 0 {
		goto a
	}
	aw = 0
	ax = 30
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	ay = Fn8090(m, b, bX)
	a = m.M
	if ay < aw {
		j = aw
		k = b
		l = ax
		goto c
	}
	if ay != 0 {
		goto a
	}
	az = 0
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[90])))
	aA = Fn8090(m, b, bZ)
	a = m.M
	if aA < az {
		j = az
		k = b
		l = ax
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if aA != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = m.G27
	if b0 != b1 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	d = b
z:
	if d != 0 {
		goto ab
	}
	aE = 0
	j = aE
	k = aE
	l = 39
	goto c
h:
	ah = 30
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g == 0 {
		E = ah
		goto g
	}
	bv = m.G26
	if g == bv {
		goto A
	}
	bw = m.G14
	if g == bw {
		goto A
	}
	bx = m.G5
	if g != bx {
		goto ac
	}
A:
	by = m.G26
	L = base.B2i32(g == by)
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ak = 0
	if L < ak {
		j = ak
		k = b
		l = ah
		goto c
	}
	al = L
	goto t
N:
	bt = m.G33
	if K != bt {
		goto h
	}
	if b == q {
		goto a
	}
	bu = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	al = base.B2i32(bu != 0)
	goto t
ac:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bz
	goto ad
R:
	bE = m.G33
	if N != bE {
		goto m
	}
	if b == r {
		goto a
	}
	bF = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	aq = base.B2i32(bF != 0)
	goto U
S:
	bK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	O = bK
	goto T
V:
	bP = m.G33
	if P != bP {
		goto n
	}
	if b == s {
		goto a
	}
	bQ = m.Env.PyUnicode_Equal(m, b, s)
	a = m.M
	av = base.B2i32(bQ != 0)
	goto Y
W:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Q = bV
	goto X
Z:
	b2 = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = b2
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
	d = b
	goto z
ab:
	aF = 0
	D = 40
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	aG = Fn8091(m, d, b4)
	a = m.M
	if !(aF <= aG) {
		o = d
		u = aF
		v = 0
		w = D
		goto e
	}
	if aG != 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ae:
	aI = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[92])))
	aJ = Fn8092(m, d, b6, 204)
	a = m.M
	if aI <= aJ {
		goto af
	}
	o = d
	u = d
	v = aI
	w = D
	goto e
D:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		x = d
		y = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	x = d
	y = t
	goto l
C:
	cc = m.G14
	t = cc
	goto D
af:
	aK = 1
	if aJ != 0 {
		R = aK
		goto o
	}
	aL = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
	aM = Fn8092(m, d, b8, 205)
	a = m.M
	if aL <= aM {
		goto ag
	}
	o = d
	u = d
	v = aL
	w = D
	goto e
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cb = m.G26
	if R == 0 {
		t = cb
		goto D
	}
	goto C
ag:
	if aM != 0 {
		R = aK
		goto o
	}
	aN = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	aO = Fn8092(m, d, ca, 304)
	a = m.M
	if !(aN <= aO) {
		o = d
		u = d
		v = aN
		w = D
		goto e
	}
	R = base.B2i32(aO != 0)
	goto o
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, b, d, bR, bS, bT, bU, bV, i, at, bW, bX, bY, H, bZ, b0 int32
	var au, av, I, b1, aw, J, K, ab, ax, ay, b2, ac, g, j, b3, az int32
	var b4, ad, aA, ae, aB, af, aC, ag, q, aD, ah, aE, aF, b5, b6, b7 int32
	var r, aG, aH, aI, aJ, aK, c, h, aL, aM, aN, b8, b9, aO, aP, L int32
	var aQ, ca, aR, ai, aS, aT, u, cb, cc, cd, ce, aj, aU, aV, cf, cg int32
	var ch, N, aW, ak, aX, al, aY, aZ, v, w, a0, a1, e, a2, a3, ci int32
	var am, k, x, a4, cj, ck, a5, a6, a7, a8, a9, y, z, O, ba, bb int32
	var P, bc, bd, s, be, an, cl, cm, f, bf, bg, bh, bi, cn, co, bj int32
	var Q, bk, ao, bl, bm, bn, t, bo, bp, cp, cq, ap, aq, bq, br, R int32
	var S, bs, bt, T, U, bu, bv, bw, bx, cr, by, bz, cs, ct, cu, bA int32
	var bB, bC, bD, A, B, bE, C, D, E, F, G, V, W, X, Y, Z int32
	var bF, bG, l, n, o, p, bH, bI, bJ, bK, bL, bM, bN, bO, ar, cv int32
	var bP, aa, as int32
	_, _, _, _ = bY, ce, ch, cu
	bQ = m.G0
	b = bQ - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bR {
	case 0:
		goto H
	case 1:
		goto I
	default:
		as = 0
	}
q:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8170(m, l0)
	a = m.M
	as = aa
	goto q
a:
	ar = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == ar {
		aa = ar
		goto c
	}
	bP = m.G1
	Fn8350(m)
	a = m.M
	Fn8159(m, bP+37055, 268, bP+1010)
	a = m.M
	aa = ar
	goto c
d:
	if l == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
r:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = V
	n = W
	o = Y
	p = Z
	goto d
e:
	if E == 0 {
		l = C
		n = D
		o = F
		p = G
		goto d
	}
	V = C
	W = D
	X = E
	Y = F
	Z = G
	goto r
b:
	bE = 0
	C = A
	D = bE
	E = h
	F = bE
	G = B
	goto e
s:
	C = 0
	D = bA
	E = bB
	F = bC
	G = bD
	goto e
t:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cr = Fn8358(m)
	a = m.M
	if cr != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	by = m.G1
	if k != 0 {
		goto K
	}
	bz = 29040
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by + bz
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, by+55460, b+48)
	a = m.M
J:
	bA = 0
	bB = h
	bC = k
	bD = 0
	goto s
f:
	bu = 0
	bA = bu
	bB = T
	bC = bu
	bD = U
	goto s
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G13
	if aN == b8 {
		goto M
	}
	b9 = m.G11
	if aN != b9 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		u = aO
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ca
O:
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS <= 1073741823 {
		al = ai
		aY = L
		aZ = aS
		goto x
	}
	v = ai
	w = L
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		y = v
		z = w
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a7 = c
		a8 = v
		a9 = w
		goto z
	}
	y = v
	z = w
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if O == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if P == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = be + 1
P:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	f = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), an)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if f == 0 {
		T = h
		U = an
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
Q:
	bi = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bj = 0
	Q = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	ao = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		bm = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl
R:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if Q == 0 {
		T = h
		U = bj
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bo + 1
S:
	bp = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ap = 0
	aq = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483646), ap)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if aq == 0 {
		A = Q
		B = ap
		goto b
	}
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto T
	}
	C = Q
	D = 0
	E = h
	F = aq
	G = ap
	goto e
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aa = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aa = aK
	goto c
D:
	aE = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aE != 0 {
		c = aE
		h = q
		aL = aD
		aM = ah
		goto v
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		r = q
		goto h
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn8193(m, aF, b6)
	a = m.M
	if b7 != 0 {
		goto U
	}
	T = q
	U = 0
	goto f
o:
	b3 = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac != b3 {
		goto V
	}
	if az <= j {
		r = g
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b4+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aA < 1073741824 {
		af = ad
		aC = aA
		goto E
	}
	ag = ad
F:
	c = ag
	h = g
	aL = j + 1
	aM = 0
	goto v
I:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	if l2 == ab {
		T = K
		U = ab
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		q = K
		aD = ax
		ah = ay
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = b2
	g = K
	j = ax
	goto o
H:
	bS = m.G5
	if l2 == bS {
		goto W
	}
	if l2 == 0 {
		goto a
	}
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+38697)
	a = m.M
	goto a
W:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = at + 98141
		bW = m.G43
		bX = *(*int32)(unsafe.Add(a, uint32(bW)))
		bY = m.Env.PyErr_Format(m, bX, at+10539, b)
		a = m.M
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G11
	if H == bZ {
		goto X
	}
	b0 = m.G13
	if H != b0 {
		goto Y
	}
X:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		ac = H
		g = i
		j = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	ac = H
	g = i
	j = au
	goto o
Y:
	I = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if I == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	if aw != 0 {
		q = I
		aD = -1
		ah = aw
		goto D
	}
	J = 0
	V = J
	W = J
	X = I
	Y = J
	Z = J
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
	ag = af
	goto F
V:
	if az <= j {
		r = g
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+j<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		ag = ae
		goto F
	}
	af = ae
	aC = aB
	goto E
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	r = q
	goto h
z:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	y = a8
	z = a9
	goto g
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto Z
	}
	A = c
	B = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
	v = al
	w = aY
	goto y
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= aX {
		v = ak
		w = N
		goto y
	}
	al = ak
	aY = N
	aZ = aX
	goto x
w:
	if u < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cb = m.G1
	cc = m.G34
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+106415, b+16)
	a = m.M
	A = c
	B = 0
	goto b
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	u = aT
	goto w
ac:
	aj = 0
	if u < aj {
		A = c
		B = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aU = m.G1
	if u == 1 {
		goto ad
	}
	aV = 29040
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aV
	cf = m.G34
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aU+55460, b+32)
	a = m.M
	A = c
	B = aj
	goto b
ad:
	aV = 106951
	goto ae
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	k = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bv = 0
		goto t
	}
	x = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bv = 1
		goto t
	}
	a4 = 0
	cj = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ck = Fn8355(m, cj, 2)
	a = m.M
	if ck < a4 {
		C = a4
		D = x
		E = h
		F = k
		G = e
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		y = x
		z = k
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		y = x
		z = k
		goto g
	}
	a7 = e
	a8 = x
	a9 = k
	goto z
T:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = R
	goto q
K:
	bz = 106951
	goto L
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, aX, b, aY, I, J, Z, K, aZ, a0, k, x, a1, a2, a3, y int32
	var aa, f, q, r, a4, L, l, a5, ab, N, z, a6, a7, a8, ac, ad int32
	var ae, O, af, a9, g, h, i, ba, ag, bb, ah, bc, bd, d, be, ai int32
	var bf, aj, bg, bh, s, ak, al, P, am, an, ao, ap, aq, ar, Q, bi int32
	var bj, bk, R, t, as, bl, at, bm, bn, e, bo, au, bp, av, bq, br int32
	var S, aw, ax, bs, T, bt, bu, bv, bw, bx, A, ay, az, aA, by, U int32
	var aB, bz, bA, aC, bB, bC, bD, aD, bE, V, bF, bG, c, W, bH, aE int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, u, bT, bU, bV, B int32
	var v, C, aF, aG, n, aH, bW, bX, bY, aI, aJ, aK, aL, aM, bZ, o int32
	var j, D, aN, aO, E, aP, aQ, aR, X, F, G, aS, aT, p, H, aU int32
	var aV, aW, w int32
	var b0 int64
	_, _ = a3, a8
	Y = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	aY = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	if l3 == Y {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106951
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, z+106331, b)
	a = m.M
a:
	aW = m.G1
	Fn8845(m, aW+90194, 1044, aW+1770)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
n:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[99])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto w
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	d = bc
x:
	if d == 0 {
		goto o
	}
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto y
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	s = bg
z:
	if s == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if h == P {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if i == 0 {
		c = s
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		c = s
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		c = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = s
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G33
	if W != bH {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	n = c
C:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = Fn9060(m, b+56, 3, bY+36, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		goto D
	}
	o = 1052
	j = c
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aR = m.G1
	Fn8845(m, aR+90194, o, aR+1770)
	a = m.M
	X = 0
	if j == X {
		p = X
		goto i
	}
	F = X
	G = j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		p = F
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		p = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = F
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		w = p
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		w = p
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = p
	goto c
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
G:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
H:
	a9 = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = l
	h = O
	i = a9
	goto n
I:
	if k == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	L = a4
J:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto K
	}
	a5 = m.G5
	if l != a5 {
		goto F
	}
K:
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ab != 0 {
		L = ab
		goto J
	}
	N = 0
	g = N
	h = N
	i = N
	goto n
l:
	if l2 != 1 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	f = y
	goto j
m:
	K = 0
	aZ = m.G1
	a0 = Fn9006(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, aZ+90286, K)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < K {
		goto I
	}
	if l2 != 0 {
		f = k
		goto j
	}
	if k != 0 {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106951
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+106331, b+32)
	a = m.M
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
w:
	bd = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	d = bd
	goto x
N:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8836(m, t, bT, bU, bV)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8836(m, r, h, g, i)
	a = m.M
	v = 0
	C = 1049
	if B == v {
		o = C
		j = v
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		o = C
		j = v
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		o = C
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = C
	j = v
	goto b
o:
	Fn8804(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bi = m.G4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn8835(m, r, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	Fn8836(m, r, h, g, i)
	a = m.M
	o = 1046
	j = Q
	goto b
y:
	bh = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	s = bh
	goto z
O:
	R = m.G1
	Fn8845(m, R+90194, 1046, R+1770)
	a = m.M
	Fn9057(m, r, b+88, b+92, b+84)
	a = m.M
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8834(m, t, b+80, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if at == 0 {
		goto P
	}
	bm = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	e = bm
Q:
	if e == 0 {
		goto q
	}
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[103])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto R
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	S = bq
S:
	if S == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8804(m, bs)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8804(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8804(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aD = S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8804(m, bE)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8804(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8804(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn8836(m, r, h, g, i)
	a = m.M
	c = aD
	goto d
P:
	bn = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	e = bn
	goto Q
q:
	Fn8804(m, e)
	a = m.M
	bv = m.G4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn8835(m, t, bw)
	a = m.M
	if bx == 0 {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ay
	if A == ay {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	by = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	aC = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8836(m, t, bB, bC, bD)
	a = m.M
	aD = aC
	goto T
R:
	br = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	S = br
	goto S
A:
	bI = m.G27
	if W != bI {
		goto V
	}
	bJ = m.G27
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = bL
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		n = u
		goto C
	}
	o = 1052
	j = c
	goto b
V:
	bM = m.G25
	if W == bM {
		bN = m.G25
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = bP
		goto s
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105])))
	bS = m.Env.PyObject_Format(m, c, bR)
	a = m.M
	u = bS
	goto s
D:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	F = bZ
	G = c
	goto E
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, X, I, J, Y, K, Z, L, aa, bb, bc, ab, bd, ac int32
	var be, ad, t, bf, N, bg, u, ae, O, P, af, Q, ag, bh, ah, bi int32
	var ai, l, bj, aj, ak, bk, bl, bm, c, bn, bo, d, bp, bq, br, al int32
	var am, bs, v, bt, w, bu, bv, x, y, an, ao, bw, bx, R, h, ap int32
	var by, S, bz, n, aq, ar, bA, bB, bC, as, e, bD, at, bE, au, bF int32
	var bG, g, av, bH, aw, bI, ax, bJ, bK, i, bL, bM, T, U, ay, az int32
	var aA, aB, o, aC, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, z, k, V, aP, aQ, aR, aS, aT, W, q, r, aU, aV, f int32
	var A, aW, aX, B, aY, aZ, C, a0, a1, a2, D, bN, bO, bP, E, a3 int32
	var a4, F, a5, a6, G, a7, a8, a9, s int32
	var bQ, bR int64
	_, _, _ = bj, bm, bP
	H = 0
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == H {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70158
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aj = l + 7696
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto H
	}
	ak = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+106331, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	a9 = m.G1
	Fn9189(m, a9+70140, 381, a9+3054)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29040
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+106331, b+32)
	a = m.M
	goto e
a:
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bn {
		goto s
	}
	bp = m.G14
	if c == bp {
		goto s
	}
	bq = m.G5
	if c != bq {
		goto J
	}
s:
	br = m.G26
	am = base.B2i32(c == br)
K:
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[108])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	if w == 0 {
		goto M
	}
	bu = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	x = bu
N:
	if x == 0 {
		goto h
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto O
	}
	an = 0
	p = x
	z = an
	k = an
	V = 382
t:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aT = m.G1
	Fn9189(m, aT+70140, V, aT+3054)
	a = m.M
	W = 0
	if z == W {
		f = W
		goto d
	}
	q = z
	r = W
v:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		f = r
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		f = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		s = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		s = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = f
	goto c
n:
	switch l2 + -2 {
	case 0:
		O = H
		goto w
	case 1:
		goto P
	default:
		goto E
	}
o:
	bb = m.G1
	bc = Fn9340(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+70158)
	a = m.M
	if bc < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		t = ab
		goto Q
	}
	bd = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ac {
		goto R
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	t = ad
Q:
	if 1 < uint32(l2) {
		c = t
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bf == 0 {
		a2 = l2
		goto r
	}
	N = l2 + 1
	if N == 2 {
		c = t
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bg == 0 {
		a2 = N
		goto r
	}
	c = t
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		c = O
		goto a
	}
	bh = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto X
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	c = ai
	goto a
P:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	O = u
	goto w
F:
	aj = l + 8377
	goto G
H:
	ak = 2
	goto I
h:
	aO = m.G1
	Fn9189(m, aO+70140, 382, aO+3054)
	a = m.M
	f = 0
	goto d
J:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto h
	}
	am = al
	goto K
x:
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, S, bz)
	a = m.M
	if n == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	e = n
y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto aa
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bF
ab:
	av = 383
	if g != 0 {
		goto ac
	}
	p = e
	z = h
	k = 0
	V = av
	goto t
L:
	if w == 0 {
		goto ad
	}
	bw = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = bw
ae:
	if R == 0 {
		goto h
	}
	h = R
	goto x
M:
	bv = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	x = bv
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	h = y
	goto x
ad:
	bx = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	R = bx
	goto ae
l:
	aN = m.G1
	Fn9189(m, aN+70140, 383, aN+3054)
	a = m.M
	q = h
	r = 0
	goto v
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn9196(m, S)
	a = m.M
	if as == 0 {
		goto l
	}
	e = as
	goto y
aa:
	bG = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bG
	goto ab
ac:
	bH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[112])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ax == 0 {
		goto ah
	}
	bJ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	i = bJ
ai:
	if i == 0 {
		p = e
		z = h
		k = g
		V = av
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G32
	if bL == bM {
		goto aj
	}
	o = e
	aC = b + 80 | 4
	j = 0
	aD = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aE = Fn9182(m, o, aC, aD)
	a = m.M
	if j == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aE != 0 {
		q = h
		r = aE
		goto v
	}
	goto l
ah:
	bK = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	i = bK
	goto ai
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
al:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
am:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = T
	aC = b + 80
	j = U
	aD = 5
	goto ak
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, a3, b, d, a4, a5, K, a6, a7, a8, a9, h, L, ba, bb, bc int32
	var N, bd, be, bf, A, O, P, B, Q, l, R, bg, bh, bi, bj, S int32
	var bk, bl, bm, T, e, n, bn, bo, C, D, U, V, W, X, i, Y int32
	var o, Z, bp, f, aa, ab, ac, ad, ae, af, bq, br, bs, bt, ag, s int32
	var ah, ai, aj, ak, al, bu, am, t, an, bv, bw, bx, ao, by, bz, g int32
	var bA, bB, E, F, ap, aq, ar, as, at, j, au, p, bC, bD, q, av int32
	var aw, ax, ay, az, aA, aB, aC, G, aD, aE, u, v, aF, aG, H, aH int32
	var bE, aI, bF, aJ, aK, I, aL, bG, bH, k, bI, aM, aN, bJ, bK, bL int32
	var bM, r, aO, aP, aQ, aR, aS, w, aT, aU, J, aV, aW, bN, aX, aY int32
	var bO, x, y, aZ, a0, c, bP, a1, bQ, a2 int32
	_, _, _, _ = bc, bi, bx, bL
	z = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = z
	}
E:
	m.G0 = b + 80
	return a2
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = bQ
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9200(m, l0)
	a = m.M
	goto c
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto b
	}
	a1 = m.G1
	Fn9357(m)
	a = m.M
	Fn9189(m, a1+59941, c, a1+3054)
	a = m.M
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		c = y
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
j:
	I = aJ
	aL = aK
k:
	switch I {
	case 0:
		goto F
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	aL = bN
	goto k
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		aI = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = bE
H:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	aJ = 0
	aK = u
	goto j
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
e:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto G
	}
	c = 491
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if t != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 7252
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, an+67398, b+32)
	a = m.M
	c = 490
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = bu
	goto l
K:
	aJ = 1
	aK = z
	goto j
L:
	s = 489
	if e == 0 {
		c = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
D:
	if l2 != 0 {
		goto K
	}
	c = 493
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 490
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto M
	}
	K = 486
	if l2 == 0 {
		c = K
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+38697)
	a = m.M
	c = K
	goto a
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if h == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = L + 59139
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, L+67398, b)
		a = m.M
		c = 487
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if A == 0 {
		c = 487
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	B = m.Env.PyObject_Size(m, A)
	a = m.M
	if B == -1 {
		c = 488
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 57712
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, R+67398, b+16)
		a = m.M
		c = 489
		goto a
	}
	bj = m.G5
	if l == bj {
		am = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		T = B
		e = l
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	T = bk
	e = bm
O:
	n = m.Env.PyLong_FromSsize_t(m, T)
	a = m.M
	if n == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto P
	}
	i = 0
	Y = b + 68
	o = e
	Z = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f = Fn9182(m, o, Y, Z)
	a = m.M
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if f != 0 {
		goto R
	}
	c = 489
	goto a
P:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	i = D
	Y = b + 64
	o = C
	Z = 3
	goto Q
R:
	bq = m.G26
	if f == bq {
		goto s
	}
	br = m.G14
	if f == br {
		goto s
	}
	bs = m.G5
	if f != bs {
		goto U
	}
s:
	bt = m.G26
	aj = base.B2i32(f == bt)
	goto m
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		aj = ag
		goto m
	}
	x = f
	y = 489
	goto i
J:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		g = t
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	g = bz
V:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G32
	if bA == bB {
		goto W
	}
	at = b + 68
	j = 0
	au = -2147483646
	p = g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	q = Fn9182(m, p, at, au)
	a = m.M
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	az = 490
	if q == 0 {
		c = az
		goto a
	}
	aA = Fn9355(m, l0, q, b+76)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aA == 1 {
		goto I
	}
	if aA != 0 {
		c = az
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
W:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	at = b + 64
	j = F
	au = 3
	p = E
	goto X
x:
	x = k
	y = 493
	goto i
aa:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		goto b
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aY + 1
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bG == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = m.Env.PyLong_FromSsize_t(m, bH)
	a = m.M
	if k == 0 {
		c = 493
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	if aM == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 46442
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aN+67398, b+48)
		a = m.M
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = Fn9416(m, aM, bM, k)
	a = m.M
	if r == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aQ = Fn9355(m, l0, r, b+76)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aQ == 1 {
		goto ab
	}
	if aQ != 0 {
		c = 493
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = 1
	goto k
ab:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn10202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, E, ag, N, ah, O, ai, P, bf, bg, Q, aj, R int32
	var ak, F, bh, bi, bj, S, bk, bl, al, T, U, am, bm, an, ao, V int32
	var o, p, bn, bo, bp, bq, ap, W, X, Y, w, aq, G, br, bs, x int32
	var bt, y, d, ar, bu, as, bv, at, bw, bx, e, au, av, by, bz, c int32
	var aw, Z, ax, ay, az, aA, aB, k, bA, bB, f, j, z, aa, bC, q int32
	var aC, aD, A, r, aE, aF, aG, aH, bD, bE, ab, ac, aI, aJ, aK, aL int32
	var B, aM, ad, aN, s, aO, aP, aQ, aR, aS, aT, ae, aU, aV, aW, aX int32
	var aY, l, n, g, h, i, aZ, t, u, v, a0, a1, a2, a3, H, a4 int32
	var a5, I, a6, a7, C, J, bF, bG, bH, K, a8, a9, L, ba, bb, bc int32
	var D int32
	var bI int64
	_, _ = bj, bH
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 46603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29040
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, F+106331, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bc = m.G1
	Fn10013(m, bc+46578, 697, bc+1036)
	a = m.M
	D = 0
f:
	m.G0 = b + 96
	return D
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 46603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29040
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+106331, b+32)
	a = m.M
	goto d
C:
	C = o + 2
	goto c
D:
	C = o + 3
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	w = 699
	aq = m.Env.PyObject_Size(m, X)
	a = m.M
	if aq == -1 {
		goto o
	}
	G = m.Env.PyLong_FromSsize_t(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bs = m.G27
	if br == bs {
		d = G
		goto E
	}
	x = 0
	bt = Fn10203(m, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt < x {
		goto F
	}
	d = y
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[116])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == ar {
		goto G
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, W, as)
	a = m.M
	e = bw
H:
	au = 700
	if e == 0 {
		l = d
		n = au
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	Z = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		ay = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax
J:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if c == 0 {
		l = d
		n = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = Fn10145(m, c, d)
	a = m.M
	if aA <= aB {
		goto K
	}
	g = c
	h = d
	i = 701
a:
	aZ = m.G1
	Fn10013(m, aZ+46578, i, aZ+1036)
	a = m.M
	t = Y
	u = g
	v = h
p:
	if v == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		D = t
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		D = t
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		D = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = t
	goto f
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto L
	}
	T = l2
	U = b + 64 + l2<<2
	am = al
M:
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm == 0 {
		C = T
		goto c
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto M
	}
	V = an
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = V
	p = b + 64 + V<<2
N:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == 0 {
		C = o
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bo != 0 {
		goto O
	}
	C = o + 1
	goto c
z:
	S = 0
	bk = m.G1
	bl = Fn10114(m, l3, ag, b+72, S, b+64, l2, E, bk+46603, S)
	a = m.M
	if bl < S {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bf = m.G1
	bg = Fn10114(m, l3, ag, b+72, P, b+64, l2, E, bf+46603, P)
	a = m.M
	if bg < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bq == 0 {
		goto D
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto N
	}
	goto g
b:
	g = 0
	h = l
	i = n
	goto a
o:
	l = 0
	n = w
	goto b
F:
	if y == 0 {
		l = x
		n = w
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		l = x
		n = w
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		l = x
		n = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = x
	n = w
	goto b
G:
	bx = m.Env.PyObject_GetAttr(m, W, as)
	a = m.M
	e = bx
	goto H
K:
	if aB == 0 {
		goto T
	}
	k = 702
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[118])))
	f = Fn9994(m, bB)
	a = m.M
	if f == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	j = 0
	z = Fn10123(m, X, j, j, j, b+92, j, j, j)
	a = m.M
	if z == j {
		r = j
		goto r
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	bC = m.G42
	q = Fn9997(m, bC, b+76, -2147483647, aa)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if q == 0 {
		r = aa
		goto r
	}
	A = Fn10204(m, d, c)
	a = m.M
	if A != 0 {
		goto U
	}
	r = q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if r == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		g = c
		h = d
		i = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		g = c
		h = d
		i = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = c
	h = d
	i = k
	goto a
T:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto V
	}
	t = c
	u = c
	v = d
	goto p
U:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G32
	if bD == bE {
		goto W
	}
	B = f
	aM = b + 76
	ad = 0
	aN = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	s = Fn9997(m, B, aM, aN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn9980(m, ad)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if s == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	ae = 0
	Fn10050(m, s, ae, ae, ae)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = c
	h = d
	i = k
	goto a
W:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	B = ab
	aM = b + 72
	ad = ac
	aN = 3
	goto X
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	t = c
	u = c
	v = d
	goto p
}
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ab, bi, C, ac, N, ad, O, ae, P, bj, bk, Q, af, R int32
	var ag, D, bl, bm, bn, S, bo, bp, ah, T, U, ai, bq, aj, ak, V int32
	var q, r, br, bs, bt, bu, al, bv, u, s, am, h, bw, bx, g, an int32
	var ao, v, ap, by, W, bz, w, aq, ar, bA, bB, bC, as, bD, bE, bF int32
	var at, au, av, i, bG, X, j, bH, aw, Y, ax, Z, ay, bI, E, k int32
	var l, c, bJ, az, bK, aA, bL, bM, t, aB, F, aC, aD, aE, aF, aG int32
	var aH, aI, bN, bO, bP, G, aJ, aK, aL, bQ, bR, aM, aN, aO, aP, aQ int32
	var aR, n, aS, aT, aU, aV, aW, bS, aa, aX, bT, bU, x, aY, aZ, a0 int32
	var a1, a2, a3, a4, e, f, a5, y, z, o, p, a6, a7, d, H, a8 int32
	var a9, I, ba, bb, A, J, bV, bW, bX, K, bc, bd, L, be, bf, bg int32
	var B int32
	var bY int64
	_, _ = bn, bX
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29040
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+106331, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bg = m.G1
	Fn10013(m, bg+56053, 885, bg+1036)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29040
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+106331, b+32)
	a = m.M
	goto e
B:
	A = q + 2
	goto c
C:
	A = q + 3
	goto c
h:
	bv = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != u {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
E:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	v = 896
	if g == 0 {
		e = h
		f = v
		goto a
	}
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, by, W, bz)
	a = m.M
	if w == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		n = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	n = w
r:
	aS = m.Env.PySequence_Contains(m, n, g)
	a = m.M
	if aS < 0 {
		x = n
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if aS != 1 {
		goto G
	}
	bS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[124])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[124])))
	d = bU
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		B = d
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		B = d
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = d
	goto g
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	ai = ah
I:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if bq == 0 {
		A = T
		goto c
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto I
	}
	V = aj
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 72 + V<<2
J:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if br == 0 {
		A = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bs != 0 {
		goto K
	}
	A = q + 1
	goto c
y:
	S = 0
	bo = m.G1
	bp = Fn10114(m, l3, ac, b+56, S, b+72, l2, C, bo+56080, S)
	a = m.M
	if bp < S {
		goto e
	}
	goto v
o:
	if l2 != 2 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bj = m.G1
	bk = Fn10114(m, l3, ac, b+56, P, b+72, l2, C, bj+56080, P)
	a = m.M
	if bk < P {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
K:
	bt = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bu == 0 {
		goto C
	}
	al = q + 4
	if al != 2 {
		q = al
		r = r + 16
		goto J
	}
	goto h
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		d = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto b
i:
	if y == 0 {
		d = z
		goto b
	}
	o = y
	p = z
	goto d
a:
	a5 = m.G1
	Fn10013(m, a5+56053, f, a5+1036)
	a = m.M
	y = e
	z = 0
	goto i
G:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if x == 0 {
		e = h
		f = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		e = h
		f = v
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		e = h
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = h
	f = v
	goto a
x:
	x = 0
	goto s
D:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	bF = m.Env.PyObject_HasAttrWithError(m, u, bE)
	a = m.M
	switch bF + 1 {
	case 0:
		e = 0
		f = 901
		goto a
	case 1:
		goto P
	default:
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		d = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	d = av
	goto b
F:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Q
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	as = Fn10016(m, W)
	a = m.M
	if as != 0 {
		n = as
		goto r
	}
	goto x
P:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = bG
R:
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	if j == 0 {
		goto S
	}
	bH = m.G5
	if j != bH {
		goto T
	}
S:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aw != 0 {
		X = aw
		goto R
	}
	Y = 0
	E = Y
	k = Y
	l = Y
U:
	c = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if c != 0 {
		goto V
	}
	aI = 907
W:
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn10011(m, i, bO)
	a = m.M
	if bP == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aJ
	if G == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	Fn10012(m, i, k, E, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&16 == 0 {
		goto Y
	}
	aM = 913
	aN = m.Env.PyObject_Size(m, u)
	a = m.M
	if aN == -1 {
		e = c
		f = aM
		goto a
	}
	aO = m.Env.PyLong_FromSsize_t(m, aN)
	a = m.M
	if aO != 0 {
		y = c
		z = aO
		goto i
	}
	e = c
	f = aM
	goto a
T:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aa:
	bI = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	E = j
	k = Z
	l = bI
	goto U
V:
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[126])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aA == 0 {
		goto ab
	}
	bL = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	t = bL
ac:
	if t != 0 {
		goto ad
	}
	aI = 908
	goto W
ab:
	bM = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	t = bM
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	if F == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		o = c
		p = t
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		o = c
		p = t
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		o = c
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = t
	goto d
X:
	Fn10012(m, i, k, E, l)
	a = m.M
	e = c
	f = aI
	goto a
Y:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		y = c
		z = aP
		goto i
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	y = c
	z = aR
	goto i
}
func Fn10265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bf, b, c, K, L, n, N, O, bg, D, E, P, Q, R, bh int32
	var bi, k, S, T, U, V, W, X, Y, Z, aa, ab, w, ac, x, bj int32
	var bk, bl, p, ad, bm, F, bn, t, ae, af, bo, bp, bq, ag, f, br int32
	var ah, bs, ai, bt, bu, l, y, aj, bv, bw, G, H, ak, al, am, an int32
	var s, u, ao, ap, bx, by, aq, z, ar, as, at, au, av, aw, bz, ax int32
	var bA, I, bB, ay, bC, bD, d, J, q, az, aA, e, aB, aC, g, bE int32
	var aD, bF, bG, aE, bH, bI, bJ, bK, aF, A, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, a2, v, B, a3, a4, a5, a6, a7, a8, a9, C, bL, bM int32
	var bN, ba, bb, bc, bd, be, r int32
	var bO int64
	_, _ = bl, bN
	o = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == o {
		r = o
		goto d
	}
	K = 1
	if K < l2 {
		goto D
	}
	L = K
E:
	n = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if n != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = o
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		a9 = o
		goto i
	}
	r = o
d:
	m.G0 = b + 80
	return r
b:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	be = m.G1
	Fn10013(m, be+86534, 1609, be+1036)
	a = m.M
	r = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 106951
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+106331, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = a9
	goto d
F:
	bg = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	if l2 == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
G:
	Q = 1
	if l2 < Q {
		goto I
	}
	R = Q
J:
	bh = m.G1
	bi = Fn10114(m, l3, l1+l2<<2, b+64, c, b+60, R, D, bh+86808, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto K
	}
	if 0 < l2 {
		p = k
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto L
	}
	T = l2
	U = S
M:
	if k == 0 {
		goto l
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto M
	}
	X = V
L:
	if uint32(l2+6) < 7 {
		p = k
		goto e
	}
	Y = X + -1
N:
	if k == 0 {
		goto l
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto N
	}
	p = k
e:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, F, bn)
	a = m.M
	if t == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	f = t
n:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[129])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto P
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	l = bt
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto R
	}
	if 1073741823 < y {
		goto o
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto S
	}
	s = 0
	u = l
	ao = -2147483646
	ap = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	aq = 0
	z = Fn9997(m, u, ap, ao, aq)
	a = m.M
	if s == aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if z != 0 {
		goto U
	}
	j = 1610
a:
	a2 = m.G1
	Fn10013(m, a2+86534, j, a2+1036)
	a = m.M
	v = 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		r = v
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		r = v
		goto d
	}
	a9 = v
	goto i
D:
	L = l2
	goto E
m:
	if l2 < 1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	p = w
	goto e
I:
	R = l2
	goto J
K:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 106951
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+106331, b)
	a = m.M
	goto b
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	j = 1610
	goto a
s:
	ag = Fn10016(m, F)
	a = m.M
	if ag != 0 {
		f = ag
		goto n
	}
	j = 1610
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
P:
	bu = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	l = bu
	goto Q
t:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	j = a1
	goto a
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		j = J
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		j = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	aZ = 1611
	if aY != 0 {
		j = aZ
		goto a
	}
	a0 = i
	a1 = aZ
	goto t
R:
	if y <= 1073741823 {
		goto Y
	}
	j = 1610
	goto a
S:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
Z:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	s = H
	u = G
	ao = 3
	ap = b + 64
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[129])))
	bA = m.G78
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto ab
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	d = bC
ac:
	J = 1611
	if d == 0 {
		j = J
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto ad
	}
	az = 0
	h = az
	i = az
	goto c
ab:
	bD = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	d = bD
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	e = m.Env.PyNumber_Add(m, q, n)
	a = m.M
	if e == 0 {
		h = 0
		i = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if aD == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+14034)
	a = m.M
	if bG != 0 {
		h = e
		i = g
		goto c
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		A = aE
		goto y
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		h = e
		i = g
		goto c
	}
	bI = m.G1
	bJ = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53150)
	a = m.M
	h = e
	i = g
	goto c
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		v = aO
		goto q
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	v = aQ
	goto q
af:
	aF = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aF == 0 {
		h = e
		i = g
		goto c
	}
	A = aF
	goto y
Y:
	aR = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 1610
	if aR != 0 {
		j = aS
		goto a
	}
	a0 = f
	a1 = aS
	goto t
}
func Fn10398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, be, b, bf, G, H, ac, bg, bh, h, z, bi, bj, bk, A, ad int32
	var c, I, ae, af, bl, ag, B, bm, bn, bo, ah, ai, bp, J, C, K int32
	var d, aj, bq, ak, br, bs, bt, bu, p, L, al, am, bv, an, bw, bx int32
	var by, bz, bA, ao, bB, ap, bC, q, aq, bD, ar, r, as, at, e, au int32
	var bE, av, bF, bG, bH, bI, s, N, aw, ax, bJ, ay, bK, bL, bM, bN int32
	var bO, az, bP, aA, bQ, t, aB, bR, aC, u, aD, aE, aF, aG, aH, aI int32
	var bS, bT, bU, bV, bW, O, bX, bY, D, aJ, aK, aL, bZ, P, b0, v int32
	var aM, aN, b1, b2, b3, aO, f, aP, b4, Q, b5, w, aQ, aR, b6, b7 int32
	var b8, aS, i, b9, ca, R, S, aT, aU, aV, aW, j, x, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, T, U, V, W, a7, k, l, n, o int32
	var a8, a9, X, cb, Y, Z, E, aa, ba, g, F, bb, bc, bd, y int32
	var cc int64
	_, _, _ = bk, bo, bW
	ab = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bf = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == ab {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 62598
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 106951
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, B+106331, b+16)
	a = m.M
a:
	bd = m.G1
	Fn10294(m, bd+62585, 205, bd+2132)
	a = m.M
	y = 0
d:
	m.G0 = b + 96
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		y = g
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		y = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = g
	goto d
o:
	if 1073741823 < Z {
		g = E
		goto c
	}
	ba = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	if ba != 0 {
		g = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	g = E
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	E = c
	aa = c
	goto o
q:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = cb
	E = a9
	aa = X
	goto o
b:
	Fn10268(m, k)
	a = m.M
	Fn10268(m, n)
	a = m.M
	a8 = m.G1
	Fn10294(m, a8+62585, o, a8+2132)
	a = m.M
	a9 = 0
	X = l
	goto q
i:
	a7 = 0
	k = a7
	l = c
	n = a7
	o = W
	goto b
E:
	C = 210
	K = 0
	d = Fn10392(m, c, K, K)
	a = m.M
	if d != 0 {
		goto F
	}
	k = 0
	l = c
	n = K
	o = C
	goto b
r:
	if J <= 1073741823 {
		goto G
	}
	g = c
	goto c
H:
	if 1 < ag {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bp
	goto r
I:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		af = I
		goto J
	}
	ae = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
J:
	bl = m.G5
	if c == bl {
		J = af
		goto r
	}
	ag = m.Env.PyObject_Size(m, c)
	a = m.M
	if ag != -1 {
		goto H
	}
	W = 208
	goto i
m:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto j
n:
	bg = m.G1
	bh = Fn10386(m, l3, l1+l2<<2, b+80, b+76, l2, G, bg+62598)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 62598
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 106951
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106331, b+48)
	a = m.M
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
G:
	Y = J + 1
	goto p
F:
	aj = 0
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[132])))
	if d == ak {
		r = aj
		goto e
	}
	br = m.G5
	if d != br {
		goto M
	}
	r = 1
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if r != 0 {
		goto N
	}
	e = Fn10392(m, c, -1, 1)
	a = m.M
	if e == 0 {
		W = C
		goto i
	}
	au = 0
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132])))
	if e == av {
		u = au
		goto f
	}
	bF = m.G5
	if e != bF {
		goto O
	}
	u = 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if u == 0 {
		goto P
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Q
	}
	g = c
	goto c
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G33
	if bs != bt {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 1 {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = p & 32
	al = int32(uint32(p)>>2) & 7
	if al == 1 {
		goto T
	}
	if al != 2 {
		goto U
	}
	if L == 0 {
		goto V
	}
	if p&64 != 0 {
		goto W
	}
	am = 28
X:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+am))))
	q = bv
g:
	if q == 34 {
		r = aj
		goto e
	}
S:
	r = 1
	goto e
R:
	aq = 0
	bD = m.Env.PyObject_RichCompare(m, d, ak, int32(3))
	a = m.M
	ar = Fn10399(m, bD)
	a = m.M
	if ar < aq {
		k = d
		l = c
		n = aq
		o = C
		goto b
	}
	r = ar
	goto e
U:
	if L == 0 {
		goto Y
	}
	if p&64 != 0 {
		goto Z
	}
	ao = 28
aa:
	ap = d + ao
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = bC
	goto g
V:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	q = bA
	goto g
T:
	if L == 0 {
		goto ac
	}
	if p&64 != 0 {
		goto ad
	}
	an = 28
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+an))))
	q = bw
	goto g
W:
	am = 20
	goto X
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	q = by
	goto g
ad:
	an = 20
	goto ae
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = bB
	goto ab
Z:
	ao = 20
	goto aa
P:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aH == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 0 {
		goto ag
	}
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = m.G1
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+71358, b)
	a = m.M
	W = 217
	goto i
O:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G33
	if bG != bH {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI != 1 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = s & 32
	aw = int32(uint32(s)>>2) & 7
	if aw == 1 {
		goto aj
	}
	if aw != 2 {
		goto ak
	}
	if N == 0 {
		goto al
	}
	if s&64 != 0 {
		goto am
	}
	ax = 28
an:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+ax))))
	t = bJ
h:
	if t == 34 {
		u = au
		goto f
	}
ai:
	u = 1
	goto f
ah:
	aB = 0
	bR = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	aC = Fn10399(m, bR)
	a = m.M
	if aC < aB {
		k = e
		l = c
		n = aB
		o = C
		goto b
	}
	u = aC
	goto f
ak:
	if N == 0 {
		goto ao
	}
	if s&64 != 0 {
		goto ap
	}
	az = 28
aq:
	aA = e + az
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bQ
	goto h
al:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	t = bO
	goto h
aj:
	if N == 0 {
		goto as
	}
	if s&64 != 0 {
		goto at
	}
	ay = 28
au:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	t = bK
	goto h
am:
	ax = 20
	goto an
as:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	t = bM
	goto h
at:
	ay = 20
	goto au
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aA = bP
	goto ar
ap:
	az = 20
	goto aq
Q:
	Y = aF + 1
	goto p
ag:
	O = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	D = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	if D == 0 {
		k = O
		l = c
		n = 0
		o = 217
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, P, b0)
	a = m.M
	if v == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	f = v
v:
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[136])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Q, b5)
	a = m.M
	if w == 0 {
		goto aw
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	i = w
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G32
	if b9 == ca {
		goto ax
	}
	j = 0
	x = f
	aX = b + 84
	aY = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aZ = Fn10286(m, x, aX, aY)
	a = m.M
	if j == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aZ == 0 {
		goto az
	}
	a9 = aZ
	X = D
	goto q
l:
	k = T
	l = D
	n = U
	o = V
	goto b
z:
	T = O
	U = 0
	V = 223
	goto l
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto aA
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aN, b2)
	a = m.M
	if b3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aO = Fn10287(m, P)
	a = m.M
	if aO == 0 {
		goto z
	}
	f = aO
	goto v
A:
	T = O
	U = f
	V = 223
	goto l
aw:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aB
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aR, b7)
	a = m.M
	if b8 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aS = Fn10287(m, Q)
	a = m.M
	if aS == 0 {
		goto A
	}
	i = aS
	goto w
ax:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	j = S
	x = R
	aX = b + 80
	aY = 3
	goto ay
az:
	a6 = 0
	T = a6
	U = a6
	V = 223
	goto l
}
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, d, b, bN, bO, ar, bP, bQ, bR, k, as, bS, bT, bU, J, bV int32
	var bW, at, au, K, bX, av, A, L, aw, ax, ay, bY, Z, h, l, bZ int32
	var az, b0, aa, aA, ab, aB, aC, ac, ad, x, aD, ae, aE, aF, b1, b2 int32
	var b3, y, aG, aH, aI, aJ, aK, aL, n, aM, aN, N, aO, aP, aQ, b4 int32
	var af, b5, B, aR, aS, b6, b7, b8, aT, c, b9, aU, ag, ca, aV, cb int32
	var cc, f, O, aW, cd, aX, ce, aY, cf, cg, e, aZ, a0, a1, ch, a2 int32
	var ah, ci, a3, cj, ck, g, cl, a4, cm, a5, cn, co, i, a6, a7, cp int32
	var a8, ai, cq, a9, cr, cs, o, ct, cu, aj, ak, ba, bb, bc, bd, be int32
	var p, z, bf, cv, q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, P, bu, bv, al, am, an, ao, bw, bx, by, Q, C, D int32
	var E, F, G, H, I, R, S, T, U, V, W, X, bz, bA, r, s int32
	var t, u, v, w, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, ap int32
	var cw, bL, Y, aq int32
	_ = bU
	bM = m.G0
	d = bM - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto H
	case 1:
		goto I
	default:
		aq = 0
	}
o:
	m.G0 = d + 32
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10736(m, l0)
	a = m.M
	aq = Y
	goto o
a:
	ap = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == ap {
		Y = ap
		goto b
	}
	bL = m.G1
	Fn10926(m)
	a = m.M
	Fn10725(m, bL+37055, j, bL+3421)
	a = m.M
	Y = ap
	goto b
c:
	if t == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		j = s
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		j = s
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = s
	goto a
p:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = R
	s = S
	t = U
	u = V
	v = W
	w = X
	goto c
d:
	if E == 0 {
		r = C
		s = D
		t = F
		u = G
		v = H
		w = I
		goto c
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	X = I
	goto p
q:
	Q = 0
	C = Q
	D = bw
	E = bx
	F = Q
	G = Q
	H = Q
	I = by
	goto d
j:
	bw = an
	bx = ao
	by = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if N == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[138])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if B == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		c = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aR + 1
	c = B
s:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[139])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto K
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ag, aU)
	a = m.M
	f = cb
L:
	O = 368
	aW = 0
	if f != 0 {
		goto M
	}
	aZ = 0
N:
	al = aZ
	am = 0
t:
	C = al
	D = O
	E = n
	F = aW
	G = 0
	H = am
	I = c
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Y = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Y = aK
	goto b
v:
	aE = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aE != 0 {
		aL = aE
		n = x
		aM = aD
		aN = ae
		goto r
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		y = x
		goto e
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn10748(m, aF, b2)
	a = m.M
	if b3 != 0 {
		goto O
	}
	an = 369
	ao = x
	goto j
l:
	bZ = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z != bZ {
		goto P
	}
	if az <= l {
		y = h
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		aC = aA
		ac = aa
		goto w
	}
	ad = aa
x:
	aL = ad
	n = h
	aM = l + 1
	aN = 0
	goto r
I:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	if l2 != 0 {
		goto Q
	}
	bw = 368
	bx = L
	by = aw
	goto q
H:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	ar = 368
	if l2 == 0 {
		j = ar
		goto a
	}
	bP = m.G1
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+38697)
	a = m.M
	j = ar
	goto a
R:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = as + 98141
		bS = m.G43
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, as+10539, d)
		a = m.M
		j = 369
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G11
	if J == bV {
		goto S
	}
	bW = m.G13
	if J != bW {
		goto T
	}
S:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		Z = J
		h = k
		l = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	Z = J
	h = k
	l = at
	goto l
T:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K == 0 {
		j = 369
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if av != 0 {
		x = K
		aD = -1
		ae = av
		goto v
	}
	A = 0
	R = A
	S = 369
	T = K
	U = A
	V = A
	W = A
	X = A
	goto p
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		x = L
		aD = ax
		ae = ay
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Z = bY
	h = L
	l = ax
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto x
P:
	if az <= l {
		y = h
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto x
	}
	aC = aB
	ac = ab
	goto w
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = x
	goto e
y:
	an = 368
	ao = n
	goto j
J:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto U
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aS, b7)
	a = m.M
	if b8 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aT = Fn10732(m, af)
	a = m.M
	if aT == 0 {
		goto y
	}
	c = aT
	goto s
K:
	cc = m.Env.PyObject_GetAttr(m, ag, aU)
	a = m.M
	f = cc
	goto L
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[139])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto W
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, ah, a2)
	a = m.M
	g = cj
X:
	if g != 0 {
		goto Y
	}
	al = 0
	am = e
	goto t
M:
	cd = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aY == 0 {
		goto Z
	}
	cf = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, aX)
	a = m.M
	e = cf
aa:
	if e != 0 {
		goto V
	}
	aZ = f
	goto N
Z:
	cg = m.Env.PyObject_GetAttr(m, f, aX)
	a = m.M
	e = cg
	goto aa
W:
	ck = m.Env.PyObject_GetAttr(m, ah, a2)
	a = m.M
	g = ck
	goto X
Y:
	cl = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[139])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a5 == 0 {
		goto ab
	}
	cn = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cn
ac:
	if i == 0 {
		al = g
		am = e
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[140])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a9 == 0 {
		goto ad
	}
	cr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ai, a8)
	a = m.M
	o = cr
ae:
	if o != 0 {
		goto af
	}
	C = 0
	D = O
	E = n
	F = aW
	G = i
	H = e
	I = c
	goto d
ab:
	co = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = co
	goto ac
ad:
	cs = m.Env.PyObject_GetAttr(m, ai, a8)
	a = m.M
	o = cs
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if ct == cu {
		goto ag
	}
	be = d + 16 | 4
	p = 0
	z = c
	bf = -2147483648
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	cv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[141])))
	if q == 0 {
		C = o
		D = O
		E = n
		F = p
		G = i
		H = e
		I = z
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ai:
	bh = m.Env.PyObject_Vectorcall(m, z, be, bf, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if bh == 0 {
		an = O
		ao = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = bh
	goto o
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	be = d + 16
	p = ak
	z = aj
	bf = 1
	goto ah
}
func Fn12105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, B, U, H, V, I, W, bk, bl, J, X, K, Y int32
	var C, bm, bn, bo, bp, bq, Z, L, N, aa, br, ab, ac, O, v, w int32
	var bs, bt, bu, bv, ad, bw, ae, o, c, bx, af, by, bz, g, P, Q int32
	var bA, ag, bB, ah, bC, bD, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, bE, R, bF, y, as, at, bG, bH, bI, au, q, av, aw, ax, ay int32
	var az, aA, bJ, aB, bK, aC, bL, bM, d, x, S, aD, aE, aF, bN, aG int32
	var bO, aH, bP, bQ, e, bR, aI, bS, aJ, bT, bU, r, aK, aL, s, aM int32
	var aN, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, aS, b0, aT, b1, b2 int32
	var t, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i int32
	var j, k, a7, a8, l, n, a9, ba, u, D, bb, bc, z, E, b3, b4 int32
	var b5, F, bd, be, G, bf, bg, bh, A int32
	var b6 int64
	_, _ = bo, b5
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto k
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29040
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+106331, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn11782(m, bh+88162, 731, bh+1278)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29040
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+106331, b+32)
	a = m.M
	goto d
D:
	z = v + 2
	goto b
E:
	z = v + 3
	goto b
g:
	bw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if af == 0 {
		goto F
	}
	by = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	g = by
G:
	P = 733
	Q = 0
	if g == Q {
		a2 = P
		goto l
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[144])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ah == 0 {
		goto H
	}
	bC = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, ag)
	a = m.M
	p = bC
I:
	if p == 0 {
		aD = g
		aE = P
		goto m
	}
	ai = 0
	aj = Fn11989(m, g, p)
	a = m.M
	if aj < ai {
		h = g
		i = p
		j = ai
		k = P
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if aj == 0 {
		goto J
	}
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		n = c
		goto c
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	n = c
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		u = l
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		u = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = u
	goto f
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
L:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		z = L
		goto b
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto L
	}
	O = ab
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = O
	w = b + 72 + O<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs == 0 {
		z = v
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bt != 0 {
		goto N
	}
	z = v + 1
	goto b
A:
	bp = m.G1
	bq = Fn11968(m, l3, U, b+56, b+72, l2, B, bp+88323)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto p
j:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bk = m.G1
	bl = Fn11968(m, l3, U, b+56, b+72, l2, B, bk+88323)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
N:
	bu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bu == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bv == 0 {
		goto E
	}
	ad = v + 4
	if ad != 2 {
		v = ad
		w = w + 16
		goto M
	}
	goto g
F:
	bz = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	g = bz
	goto G
a:
	Fn11741(m, h)
	a = m.M
	Fn11741(m, i)
	a = m.M
	Fn11741(m, j)
	a = m.M
	a7 = m.G1
	Fn11782(m, a7+88162, k, a7+1278)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		u = Q
		goto i
	}
	l = Q
	n = a8
	goto c
q:
	h = 0
	i = a4
	j = a5
	k = a6
	goto a
l:
	a3 = 0
	a4 = a3
	a5 = a3
	a6 = a2
	goto q
H:
	bD = m.Env.PyObject_GetAttr(m, o, ag)
	a = m.M
	p = bD
	goto I
r:
	a2 = 736
	goto l
S:
	bN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[145])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aH == 0 {
		goto T
	}
	bP = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	e = bP
U:
	if e != 0 {
		goto V
	}
	h = S
	i = d
	j = 0
	k = x
	goto a
m:
	aF = 0
	h = aD
	i = aF
	j = aF
	k = aE
	goto a
J:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[146])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[147])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if y == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	q = y
s:
	av = m.Env.PyObject_IsInstance(m, o, q)
	a = m.M
	if av != -1 {
		goto X
	}
	a4 = q
	a5 = 0
	a6 = 736
	goto q
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Y
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	au = Fn11789(m, R)
	a = m.M
	if au == 0 {
		goto r
	}
	q = au
	goto s
X:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if av == 0 {
		goto Z
	}
	ay = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		n = c
		goto c
	}
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	n = c
	goto c
Z:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[148])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto aa
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, o, aB)
	a = m.M
	d = bL
ab:
	x = 741
	S = 0
	if d != 0 {
		goto S
	}
	aD = S
	aE = x
	goto m
aa:
	bM = m.Env.PyObject_GetAttr(m, o, aB)
	a = m.M
	d = bM
	goto ab
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	e = bQ
	goto U
V:
	bR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[148])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aJ == 0 {
		goto ac
	}
	bT = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	r = bT
ad:
	if r != 0 {
		goto ae
	}
	h = e
	i = d
	j = 0
	k = x
	goto a
ac:
	bU = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	r = bU
	goto ad
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	s = Fn11999(m, d, r)
	a = m.M
	if s == 0 {
		h = S
		i = d
		j = r
		k = x
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[149])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto af
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = bX
ag:
	if f != 0 {
		goto ah
	}
	aU = 0
ai:
	h = s
	i = 0
	j = aU
	k = x
	goto a
af:
	bY = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = bY
	goto ag
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = Fn12070(m, s, t)
	a = m.M
	if aX != 0 {
		goto ak
	}
	h = s
	i = t
	j = 0
	k = x
	goto a
ah:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[148])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto al
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	t = b1
am:
	if t != 0 {
		goto aj
	}
	aU = f
	goto ai
al:
	b2 = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	t = b2
	goto am
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	l = aX
	n = c
	goto c
}
func Fn12187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, u, P, z, Q, A, R, aT, aU, B, S, C, T int32
	var v, aV, aW, aX, aY, aZ, U, D, E, V, a0, W, X, F, i, j int32
	var a1, a2, a3, a4, Y, a5, Z, c, k, a6, aa, a7, a8, e, ab, ac int32
	var a9, ba, d, ad, G, ae, af, ag, bb, bc, bd, be, ah, ai, aj, ak int32
	var bf, H, bg, al, bh, bi, bj, bk, l, o, bl, bm, p, am, an, I int32
	var ao, ap, aq, bn, J, ar, bo, bp, h, bq, as, br, bs, bt, bu, n int32
	var bv, bw, q, at, au, K, av, aw, ax, r, ay, az, aA, bx, aB, by int32
	var bz, L, bA, bB, aC, bC, aD, bD, bE, bF, bG, N, aE, aF, aG, f int32
	var aH, g, aI, aJ, aK, aL, s, w, bH, bI, bJ, x, aM, aN, y, aO int32
	var aP, aQ, t int32
	var bK int64
	_, _ = aX, bJ
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+106331, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn11782(m, aQ+12368, 1761, aQ+1278)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+106331, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto b
A:
	s = i + 3
	goto b
g:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[152])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aa == 0 {
		goto B
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, k, Z)
	a = m.M
	e = a7
C:
	ab = 1777
	if e == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		af = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		f = ab
		goto a
	}
	bb = m.G26
	if d == bb {
		goto m
	}
	bc = m.G14
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto F
	}
m:
	be = m.G26
	ai = base.B2i32(d == be)
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto H
	}
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[154])))
	bg = m.G5
	if H == bg {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+84))
	bi = m.G33
	if al == bi {
		goto o
	}
	if bh&268435456 == 0 {
		goto o
	}
I:
	bj = m.Env.PyNumber_Remainder(m, H, c)
	a = m.M
	l = bj
J:
	o = 1778
	if l == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bl = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = Fn11775(m, bm, b+68, -2147483647)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if p == 0 {
		f = o
		goto a
	}
	I = 0
	Fn11816(m, p, I, I, I)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		f = o
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = o
a:
	aH = m.G1
	Fn11782(m, aH+12368, f, aH+1278)
	a = m.M
K:
	g = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		t = g
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		t = g
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		t = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto f
r:
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	V = U
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		s = D
		goto b
	}
	W = D + 1
	X = V + -1
	if X != 0 {
		D = W
		E = E + 4
		V = X
		goto M
	}
	F = W
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = F
	j = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	s = i + 1
	goto b
w:
	aY = m.G1
	aZ = Fn11968(m, l3, P, b+64, b+56, l2, u, aY+12386)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn11968(m, l3, P, b+64, b+56, l2, u, aT+12386)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto N
	}
	goto g
B:
	a8 = m.Env.PyObject_GetAttr(m, k, Z)
	a = m.M
	e = a8
	goto C
T:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = m.G1
	Fn11782(m, aG+12368, 1777, aG+1278)
	a = m.M
	goto K
F:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto G
H:
	aq = m.Env.PyObject_Size(m, c)
	a = m.M
	if aq != -1 {
		goto U
	}
	f = 1781
	goto a
o:
	bk = m.Env.PyUnicode_Format(m, H, c)
	a = m.M
	l = bk
	goto J
U:
	if aq < 5 {
		goto V
	}
	bn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		h = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[155])))
	h = bp
W:
	bq = m.G5
	if h == bq {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)+84))
	bs = m.G33
	if as == bs {
		goto t
	}
	if br&268435456 == 0 {
		goto t
	}
X:
	bt = m.Env.PyNumber_Remainder(m, h, c)
	a = m.M
	n = bt
Y:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bv = m.G34
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = Fn11775(m, bw, b+68, -2147483647)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto h
	}
	K = 0
	Fn11816(m, q, K, K, K)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ax = m.G1
	Fn11782(m, ax+12368, 1783, ax+1278)
	a = m.M
	r = 0
	if h == r {
		g = r
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		g = r
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aB = b + 68
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	bz = m.G27
	L = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if by != L {
		goto Z
	}
	aC = 24
aa:
	bC = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(bC+aC)))
	if aD == 0 {
		goto v
	}
	bD = m.G27
	bE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, aB, -2147483646, 0)
	a = m.M
	N = bE
ab:
	if N != 0 {
		g = N
		goto c
	}
	f = 1785
	goto a
t:
	bu = m.Env.PyUnicode_Format(m, h, c)
	a = m.M
	n = bu
	goto Y
v:
	bF = m.G27
	bG = m.Env.PyObject_VectorcallDict(m, bF, aB, int32(-2147483646), int32(0))
	a = m.M
	N = bG
	goto ab
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bA&8 == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aC = bB
	goto aa
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bj, b, bk, O, P, ac, bl, bm, j, E, bn, bo, bp, F, ad int32
	var c, bq, ae, br, af, bs, G, bt, bu, bv, ag, ah, bw, e, ai, bx int32
	var k, by, bz, f, bA, bB, aj, ak, bC, al, bD, am, bE, bF, d, an int32
	var bG, bH, bI, ao, Q, ap, aq, ar, as, bJ, bK, bL, bM, bN, at, au int32
	var bO, bP, z, R, bQ, S, H, av, h, bR, aw, bS, ax, bT, bU, l int32
	var I, ay, T, n, az, aA, bV, aB, J, bW, bX, bY, aC, i, aD, aE int32
	var bZ, b0, aF, b1, g, aG, b2, b3, aH, b4, b5, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, U, V, o, b6, b7, A, aS, aT, b8, b9, W int32
	var X, aU, aV, aW, aX, aY, Y, B, aZ, C, a0, a1, a2, a3, Z, s int32
	var a4, a5, t, u, a6, a7, a8, a9, v, w, x, p, y, ba, K, L int32
	var bb, bc, q, r, bd, be, N, bf, bg, bh, D int32
	var ca, cb, cc, bi, aa int64
	_, _ = bp, bv
	ab = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bk = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == ab {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 29238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 106951
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+106331, b)
	a = m.M
a:
	bh = m.G1
	Fn11782(m, bh+29216, 1980, bh+1278)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
m:
	ai = 0
	if e != 0 {
		goto D
	}
	t = 0
	u = 1992
b:
	a6 = 0
	a7 = t
	a8 = u
E:
	a9 = 0
	v = a6
	w = a9
	x = a7
	p = a9
	y = a8
c:
	Fn11741(m, w)
	a = m.M
	Fn11741(m, x)
	a = m.M
	Fn11741(m, v)
	a = m.M
	ba = m.G1
	Fn11782(m, ba+29216, y, ba+1278)
	a = m.M
	if e == 0 {
		q = p
		r = ai
		goto f
	}
	K = p
	L = ai
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		q = K
		r = L
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		q = K
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = K
	r = L
f:
	if q == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = r
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		D = r
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = r
	goto d
G:
	bw = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bw
	goto m
H:
	if j == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[159])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto G
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bs
	goto m
k:
	if l2 != 1 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto h
l:
	bl = m.G1
	bm = Fn11968(m, l3, l1+l2<<2, b+64, b+60, l2, O, bl+29238)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto H
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 29238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 106951
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, E+106331, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto l
D:
	bx = m.G5
	if e != bx {
		goto K
	}
	k = 1994
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[162])))
	f = Fn11777(m, bz)
	a = m.M
	if f == 0 {
		Z = k
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G33
	if bA != bB {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	o = c
o:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[163])))
	A = m.Env.PyUnicode_Format(m, b7, o)
	a = m.M
	if A == 0 {
		a6 = o
		a7 = f
		a8 = k
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G32
	if b8 == b9 {
		goto M
	}
	aY = b + 68
	Y = 0
	B = f
	aZ = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	C = Fn11775(m, B, aY, aZ)
	a = m.M
	Fn11741(m, Y)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	Z = k
n:
	t = 0
	u = Z
	goto b
O:
	s = 0
	Fn11816(m, C, s, s, s)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		t = s
		u = k
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		t = s
		u = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	u = k
	goto b
K:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[148])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if am == 0 {
		goto P
	}
	bE = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bE
Q:
	an = 1995
	if d == 0 {
		Z = an
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G27
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[160])))
	if bG != bH {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q&1 == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto S
	}
	h = d
j:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[161])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ax == 0 {
		goto T
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = bT
U:
	I = 1996
	if l != 0 {
		goto V
	}
	ay = 0
	U = ay
	V = ay
s:
	v = U
	w = 0
	x = V
	p = h
	y = I
	goto c
L:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		o = ak
		goto o
	}
	t = f
	u = k
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bF
	goto Q
t:
	if 1073741823 < S {
		h = H
		goto j
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = H
	goto j
e:
	if z != 0 {
		goto W
	}
	R = 0
	v = R
	w = d
	x = R
	p = R
	y = an
	goto c
X:
	bP = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	z = bP
	goto e
i:
	bO = m.Env.PyNumber_Rshift(m, d, ao)
	a = m.M
	z = bO
	goto e
R:
	ar = Q & 2
	as = int32(uint32(Q) >> 3)
	if as == 1 {
		goto Y
	}
	if as != 2 {
		goto Z
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bi = cb<<30 | cc
	if ar != 0 {
		goto aa
	}
	aa = bi
ab:
	if aa < 0 {
		goto i
	}
	bJ = m.Env.PyLong_FromLongLong(m, int64(uint64(aa)>>32))
	a = m.M
	z = bJ
	goto e
S:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	S = aq
	H = d
	goto t
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar != 0 {
		goto ac
	}
	au = at
ad:
	if 0 <= au {
		goto X
	}
	goto i
Z:
	bK = m.G27
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	z = bN
	goto e
aa:
	aa = 0 - bi
	goto ab
ac:
	au = 0 - at
	goto ad
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bQ
	H = z
	goto t
T:
	bU = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bU
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	n = Fn11775(m, l, b+68, -2147483647)
	a = m.M
	if n == T {
		U = T
		V = l
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bV = m.G1
	aB = 0
	J = m.Env.PyObject_Str(m, n)
	a = m.M
	if J == 0 {
		v = 0
		w = n
		x = aB
		p = h
		y = I
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[164])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = m.G33
	if bX == bY {
		i = J
		goto v
	}
	aC = Fn11969(m, J, bW)
	a = m.M
	if aC != 0 {
		i = aC
		goto v
	}
	v = 0
	w = n
	x = aB
	p = h
	y = I
	goto c
v:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G33
	if bZ != b0 {
		goto ae
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		g = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	g = e
x:
	aG = 0
	if g != 0 {
		goto af
	}
	U = aG
	V = i
	goto s
ae:
	b1 = m.Env.PyObject_Str(m, e)
	a = m.M
	g = b1
	goto x
af:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn12012(m, b+64, 3, b4+b5+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		v = aG
		w = g
		x = i
		p = h
		y = I
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	K = h
	L = aN
	goto F
M:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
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
	aY = b + 64
	Y = X
	B = W
	aZ = 2
	goto N
}
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bf, b, c, bg, bh, ad, J, bi, bj, bk, bl, ae, K, bm, af int32
	var bn, bo, e, bp, bq, ag, ah, ai, br, L, y, aj, z, ak, bs, al int32
	var N, bt, am, bu, bv, d, bw, bx, O, an, ao, P, A, Q, ap, j int32
	var aq, by, bz, p, R, ar, as, at, bA, bB, bC, bD, bE, bF, bG, bH int32
	var au, S, bI, T, av, aw, ax, bJ, q, n, k, ay, bK, bL, r, U int32
	var az, aA, aB, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, bU, s, t int32
	var aE, bV, bW, bX, V, bY, bZ, aF, b0, aG, b1, b2, b3, b4, o, aH int32
	var aI, aJ, aK, W, B, u, b5, C, aL, aM, f, w, x, aN, b6, b7 int32
	var b8, aO, b9, ca, aP, cb, cc, X, D, aQ, aR, v, aS, cd, ce, cf int32
	var aT, Y, aU, aV, E, aW, aX, aY, aZ, a0, a1, a2, Z, a3, F, G int32
	var g, h, i, H, a4, a5, a6, a7, a8, a9, l, aa, cg, ba, I, ab int32
	var ch, ci, bb, bc, cj, ck, bd, be int64
	var cl, cm float64
	ac = 0
	bf = m.G0
	b = bf - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bg {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ab = ac
	}
p:
	m.G0 = b + 16
	return ab
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11793(m, l0)
	a = m.M
	ab = I
	goto p
a:
	aa = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == aa {
		I = aa
		goto e
	}
	ba = m.G1
	Fn11990(m)
	a = m.M
	Fn11782(m, ba+15395, l, ba+1278)
	a = m.M
	I = aa
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		l = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		l = g
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = g
	goto a
f:
	g = F
	h = G
	i = 0
	goto b
j:
	a3 = 0
	g = Z
	h = a3
	i = a3
	goto b
g:
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x != 0 {
		goto C
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto q
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn11805(m, aN, b7)
	a = m.M
	if b8 != 0 {
		goto D
	}
	g = 2355
	h = 0
	i = f
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G27
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	if ay != bK {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if U&1 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		t = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	t = r
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aE = b + 4
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[157])))
	bX = m.G41
	V = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bW != V {
		goto G
	}
	aF = 24
H:
	b0 = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(b0+aF)))
	if aG == 0 {
		goto s
	}
	b1 = m.G41
	b2 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b1, aE, -2147483646, 0)
	a = m.M
	o = b2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	W = 2355
	B = 0
	if o == B {
		F = W
		G = B
		goto f
	}
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		F = W
		G = B
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if C == 0 {
		g = W
		h = B
		i = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		f = u
		w = C
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = u
		w = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = u
	w = C
	goto g
c:
	if q != 0 {
		n = q
		goto k
	}
	Z = 2355
	goto j
J:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		goto K
	}
	ax = aw
L:
	bJ = m.Env.PyLong_FromLong(m, ax+1)
	a = m.M
	q = bJ
	goto c
M:
	T = 2354
	if 1073741823 < P {
		l = T
		goto a
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = T
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if l2 == S {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = au
	w = bI
	goto g
A:
	bh = m.G5
	if l2 == bh {
		goto O
	}
	ad = 2346
	J = 0
	if l2 == J {
		F = ad
		G = J
		goto f
	}
	bi = m.G1
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+38697)
	a = m.M
	F = ad
	G = J
	goto f
O:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[149])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto P
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	e = bn
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto R
	}
	l = 2353
	goto a
P:
	bo = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	e = bo
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G27
	if bp != bq {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto T
	}
	z = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == ak {
		goto U
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, N, al)
	a = m.M
	d = bu
V:
	if d != 0 {
		goto W
	}
	Z = 2354
	goto j
v:
	if 1073741823 < L {
		z = y
		goto l
	}
	aj = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		z = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = y
	goto l
S:
	ai = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ai != 0 {
		goto X
	}
	Z = 2353
	goto j
T:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	L = ah
	y = e
	goto v
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	L = br
	y = ai
	goto v
U:
	bv = m.Env.PyObject_GetAttr(m, N, al)
	a = m.M
	d = bv
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G27
	if bw != bx {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 1073741823 {
		goto Z
	}
	A = O
	Q = d
w:
	if 1073741823 < A {
		goto x
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = m.G27
	bz = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[167])))
	if aq != by {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&1 == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		n = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = p
	goto k
Y:
	ao = m.Env.PyNumber_Long(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto M
	}
	A = P
	Q = ao
	goto w
Z:
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	A = an
	Q = d
	goto w
aa:
	bF = m.G25
	if aq != bF {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_add(cl, float64(1)))
	a = m.M
	q = bG
	goto c
ab:
	as = R & 2
	at = int32(uint32(R) >> 3)
	if at == 1 {
		goto J
	}
	if at != 2 {
		goto ad
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bb = ch<<30 | ci
	if as != 0 {
		goto ae
	}
	bc = bb
af:
	bA = m.Env.PyLong_FromLongLong(m, bc+1)
	a = m.M
	q = bA
	goto c
ad:
	bB = m.G27
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	q = bE
	goto c
ae:
	bc = 0 - bb
	goto af
ac:
	bH = m.Env.PyNumber_Add(m, j, p)
	a = m.M
	q = bH
	goto c
N:
	g = 2356
	h = S
	i = au
	goto b
K:
	ax = 0 - aw
	goto L
d:
	if s != 0 {
		t = s
		goto r
	}
	g = 2355
	h = n
	i = 0
	goto b
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aA != 0 {
		goto ah
	}
	aD = aC
ai:
	bU = m.Env.PyLong_FromLong(m, aD+1)
	a = m.M
	s = bU
	goto d
E:
	bR = m.G25
	if ay != bR {
		goto aj
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	bS = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	s = bS
	goto d
F:
	aA = U & 2
	aB = int32(uint32(U) >> 3)
	if aB == 1 {
		goto ag
	}
	if aB != 2 {
		goto ak
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bd = cj<<30 | ck
	if aA != 0 {
		goto al
	}
	be = bd
am:
	bM = m.Env.PyLong_FromLongLong(m, be+1)
	a = m.M
	s = bM
	goto d
ak:
	bN = m.G27
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, k, r)
	a = m.M
	s = bQ
	goto d
al:
	be = 0 - bd
	goto am
aj:
	bT = m.Env.PyNumber_Add(m, k, r)
	a = m.M
	s = bT
	goto d
ah:
	aD = 0 - aC
	goto ai
s:
	b3 = m.G41
	b4 = m.Env.PyObject_VectorcallDict(m, b3, aE, int32(-2147483646), int32(0))
	a = m.M
	o = b4
	goto I
G:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if bY&8 == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aF = bZ
	goto H
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		I = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	I = a2
	goto e
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	aO = m.G5
	if x == aO {
		X = aO
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = m.G27
	if b9 == ca {
		X = x
		goto m
	}
	aP = 0
	cb = Fn12098(m, b+12)
	a = m.M
	if aP <= cb {
		goto an
	}
	g = 2355
	h = aP
	i = f
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aT = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cf, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if Y != 0 {
		goto ap
	}
	g = 2356
	h = aT
	i = f
	goto b
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cc
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = Y
	goto p
}
func Fn12509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, d, aR, A, B, S, aS, aT, n, v, aU, aV, aW, w, T int32
	var c, U, x, V, aX, W, X, i, aY, y, aZ, a0, a1, Y, Z, C int32
	var a2, aa, ab, ac, ad, ae, af, b, a3, ag, a4, ah, a5, a6, D, h int32
	var a7, ai, a8, aj, a9, ba, E, bb, ak, bc, al, bd, be, F, am, bf int32
	var G, bg, q, an, ao, bh, bi, bj, ap, j, bk, aq, bl, ar, bm, bn int32
	var H, as, at, bo, au, bp, av, bq, br, I, bs, aw, bt, ax, bu, bv int32
	var J, bw, ay, bx, az, by, bz, K, bA, aA, bB, aB, bC, bD, L, bE int32
	var aC, bF, aD, bG, bH, N, bI, aE, bJ, aF, bK, bL, O, bM, aG, bN int32
	var aH, bO, bP, P, bQ, aI, bR, aJ, bS, bT, Q, r, bU, bV, bW, bX int32
	var aK, s, bY, bZ, b0, b1, k, t, e, f, g, aL, l, o, aM, aN int32
	var z, aO, aP, u int32
	var b2, p int64
	_, _, _ = aW, aY, a1
	R = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	aR = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = b2
	if l3 == R {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 41906
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 106951
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+106331, d)
	a = m.M
b:
	af = m.G1
	Fn12453(m, af+41893, 15, af+2304)
	a = m.M
	u = 0
d:
	m.G0 = d + 80
	return u
c:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z == 0 {
		u = l
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		u = l
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = l
	goto d
a:
	Fn12443(m, g)
	a = m.M
	aL = m.G1
	Fn12453(m, aL+41893, e, aL+2304)
	a = m.M
	l = 0
	o = f
	goto c
i:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto p
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	D = a5
q:
	h = 0
	if D != 0 {
		goto r
	}
	e = 16
	f = b
	g = h
	goto a
j:
	C = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aa = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, C)
	a = m.M
	if aa != 0 {
		b = aa
		goto i
	}
	ab = 15
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		e = ab
		f = ac
		g = C
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	e = ab
	f = ae
	g = C
	goto a
s:
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
e:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	if V < 1 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aX != 60 {
		goto j
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[171]))) = X
	i = *(*int32)(unsafe.Add(a, uint32(W+1030676+X<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	aY = m.Env.PyObject_Init(m, i, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto i
f:
	if l2 != 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	c = w
	goto e
g:
	aS = m.G1
	aT = Fn12510(m, l3, l1+l2<<2, d+64, d+76, l2, A, aS+41906)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aT < 0 {
		goto s
	}
	if l2 != 0 {
		c = n
		goto e
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v + 41906
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v + 106951
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+106331, d+32)
	a = m.M
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	goto g
p:
	a6 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	D = a6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[173])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto v
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	E = a9
w:
	if E != 0 {
		goto x
	}
	e = 17
	f = b
	g = h
	goto a
v:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	E = ba
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bb = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if al == 0 {
		goto y
	}
	bd = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	F = bd
z:
	if F != 0 {
		goto A
	}
	e = 18
	f = b
	g = h
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	F = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		j = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
	j = q
k:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[177])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto C
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	H = bm
D:
	if H != 0 {
		goto E
	}
	e = 19
	f = b
	g = j
	goto a
B:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bh = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto F
	}
	e = 19
	f = b
	g = h
	goto a
l:
	ap = Fn12463(m, G)
	a = m.M
	if ap != 0 {
		j = ap
		goto k
	}
	e = 19
	f = b
	g = h
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	bn = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	H = bn
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto G
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	I = bq
H:
	if I != 0 {
		goto I
	}
	e = 20
	f = b
	g = h
	goto a
G:
	br = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	I = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[179])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto J
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	J = bu
K:
	if J != 0 {
		goto L
	}
	e = 21
	f = b
	g = h
	goto a
J:
	bv = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	J = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[180])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto M
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	K = by
N:
	if K != 0 {
		goto O
	}
	e = 22
	f = b
	g = h
	goto a
M:
	bz = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	K = bz
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[181])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto P
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	L = bC
Q:
	if L != 0 {
		goto R
	}
	e = 23
	f = b
	g = h
	goto a
P:
	bD = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	L = bD
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	bE = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[182])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aD == 0 {
		goto S
	}
	bG = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	N = bG
T:
	if N != 0 {
		goto U
	}
	e = 24
	f = b
	g = h
	goto a
S:
	bH = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	N = bH
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[183])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto V
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	O = bK
W:
	if O != 0 {
		goto X
	}
	e = 25
	f = b
	g = h
	goto a
V:
	bL = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	O = bL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[184])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto Y
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	P = bO
Z:
	if P != 0 {
		goto aa
	}
	e = 26
	f = b
	g = h
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	P = bP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[185])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aJ == 0 {
		goto ab
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	Q = bS
ac:
	if Q != 0 {
		goto ad
	}
	e = 27
	f = b
	g = h
	goto a
ab:
	bT = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	Q = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	r = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	aK = Fn12459(m, r+904968, bU, b, bV, bW, bX)
	a = m.M
	if aK == 0 {
		e = 29
		f = b
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	k = Fn12459(m, s+904984, bY, b, bZ, b0, b1)
	a = m.M
	if k == 0 {
		e = 66
		f = b
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		l = k
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = b
	goto c
}
