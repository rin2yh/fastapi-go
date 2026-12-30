//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p87"
	"unsafe"
)

func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, aw, ax, g, o, ay, az, aA, p, C int32
	var l, aB, D, aC, E, aD, q, aE, aF, aG, F, G, aH, c, H, I int32
	var aI, J, aJ, K, aK, aL, L, N, w, O, P, Q, aM, R, S, e int32
	var T, U, aN, V, aO, W, aP, aQ, d, x, X, aR, Y, aS, Z, aT int32
	var aU, y, aa, ab, aV, z, ac, ad, ae, af, ag, ah, ai, aj, aW, aX int32
	var aY, ak, al, am, an, h, i, f, j, ao, r, s, ap, aq, k, t int32
	var ar, as, at, n int32
	var aZ int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+94797, b)
	a = m.M
a:
	at = m.G1
	Fn481(m, at+51133, 60, at+2093)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	H = 65
	I = 0
	if c != 0 {
		goto q
	}
	L = 0
r:
	N = 0
	h = N
	i = L
	f = N
	j = H
b:
	Fn465(m, i)
	a = m.M
	Fn465(m, h)
	a = m.M
	ao = m.G1
	Fn481(m, ao+51133, j, ao+2093)
	a = m.M
	if f == 0 {
		k = I
		goto d
	}
	r = I
	s = f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		k = r
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = r
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = k
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		n = k
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto c
t:
	aH = m.Env.PyObject_GetAttr(m, l, D)
	a = m.M
	c = aH
	goto h
u:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto t
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l, D)
	a = m.M
	c = aD
	goto h
f:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	l = p
	goto e
g:
	aw = m.G1
	ax = Fn569(m, l3, l1+l2<<2, b+64, b+76, l2, u, aw+51145)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto u
	}
	if l2 != 0 {
		l = g
		goto e
	}
	if g != 0 {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 51145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+94797, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
i:
	h = al
	i = am
	f = ak
	j = an
	goto b
j:
	aW = m.G1
	aX = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+45831)
	a = m.M
	ak = ag
	al = ah
	am = ai
	an = aj
	goto i
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto x
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = aP
y:
	x = 66
	if d != 0 {
		goto z
	}
	X = 0
	h = X
	i = X
	f = e
	j = x
	goto b
A:
	R = 0
	S = m.Env.PyObject_Call(m, c, J, R)
	a = m.M
	if S != 0 {
		e = S
		goto k
	}
	h = R
	i = c
	f = 0
	j = H
	goto b
B:
	w = 0
	O = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, w)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if O != 0 {
		e = O
		goto k
	}
	P = 65
	Q = 0
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		h = w
		i = c
		f = Q
		j = P
		goto b
	}
	ag = Q
	ah = w
	ai = c
	aj = P
	goto j
q:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if K == 0 {
		goto A
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12646)
	a = m.M
	if aL == 0 {
		goto B
	}
	L = c
	goto r
x:
	aQ = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = aQ
	goto y
z:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if Z == 0 {
		goto C
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+12646)
	a = m.M
	if aU == 0 {
		goto D
	}
	h = d
	i = 0
	f = e
	j = x
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	r = ad
	s = e
	goto s
C:
	z = 0
	ac = m.Env.PyObject_Call(m, d, Y, z)
	a = m.M
	if ac == z {
		ak = e
		al = d
		am = z
		an = x
		goto i
	}
	ad = ac
	goto m
D:
	y = 0
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aa != 0 {
		ad = aa
		goto m
	}
	ab = 66
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		ag = e
		ah = d
		ai = y
		aj = ab
		goto j
	}
	h = d
	i = y
	f = e
	j = ab
	goto b
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, V, a9, v, W, E, X, F, Y, ba, bb, G, Z, H, aa int32
	var w, bc, bd, be, bf, bg, ab, I, J, ac, bh, ad, ae, K, g, h int32
	var bi, bj, bk, bl, af, c, L, ag, ah, bm, bn, ai, aj, bo, N, bp int32
	var n, ak, al, bq, br, bs, am, d, bt, bu, O, P, an, ao, ap, aq int32
	var o, ar, i, as, at, j, au, av, aw, ax, ay, az, aA, bv, Q, bw int32
	var p, aB, aC, bx, by, bz, aD, e, bA, bB, R, S, aE, aF, aG, aH int32
	var q, aI, k, aJ, aK, l, aL, aM, aN, aO, aP, aQ, bC, bD, bE, T int32
	var r, aR, aS, aT, aU, bF, aV, U, aW, aX, bG, s, x, y, aY, f int32
	var z, aZ, a0, A, a1, a2, t, B, bH, bI, bJ, C, a3, a4, D, a5 int32
	var a6, a7, u int32
	var bK int64
	_, _ = be, bJ
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 42633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+94797, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a7 = m.G1
	Fn1806(m, a7+42606, 298, a7+2056)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 42633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, B+94797, b+32)
	a = m.M
	goto b
C:
	t = g + 2
	goto a
D:
	t = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		ah = L
		goto E
	}
	ag = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = ag
E:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if bn&16 == 0 {
		T = ah
		r = c
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		d = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	d = n
p:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G21
	if bt == bu {
		goto H
	}
	o = d
	ar = b + 68
	i = 0
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	at = 0
	j = Fn1802(m, o, ar, as, at)
	a = m.M
	if i == at {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bv, Q, bw)
	a = m.M
	if p == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		e = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	e = p
s:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = m.G21
	if bA == bB {
		goto K
	}
	q = e
	aI = b + 64 | 4
	k = 0
	aJ = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aK = 0
	l = Fn1802(m, q, aI, aJ, aK)
	a = m.M
	if k == aK {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if l == bD {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	T = bE
	r = l
F:
	if T <= 1073741823 {
		goto N
	}
	f = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = f
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = f
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = f
	goto d
v:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	ac = ab
P:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		t = I
		goto a
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto P
	}
	K = ad
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 56 + K<<2
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == 0 {
		t = g
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 0 {
		goto R
	}
	t = g + 1
	goto a
z:
	bf = m.G1
	bg = Fn2072(m, l3, W, b+64, b+56, l2, v, bf+42633)
	a = m.M
	if bg < 0 {
		goto b
	}
	goto v
n:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ba = m.G1
	bb = Fn2072(m, l3, W, b+64, b+56, l2, v, ba+42633)
	a = m.M
	if bb < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bl == 0 {
		goto D
	}
	af = g + 4
	if af != 2 {
		g = af
		h = h + 16
		goto Q
	}
	goto e
m:
	if 1073741823 < y {
		f = s
		goto k
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		f = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = s
	goto k
w:
	aX = m.G1
	Fn1806(m, aX+42606, aW, aX+2056)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	s = 0
	x = U
	y = bG
	goto m
h:
	U = c
	aW = 300
	goto w
j:
	U = j
	aW = 301
	goto w
N:
	aV = T + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	s = r
	x = r
	y = aV
	goto m
M:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto W
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
W:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	s = aU
	x = l
	y = bF
	goto m
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn1813(m, N)
	a = m.M
	if am == 0 {
		goto h
	}
	d = am
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
Z:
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
	o = O
	ar = b + 64
	i = P
	as = 2
	goto I
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aa
	}
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aC, by)
	a = m.M
	if bz == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aD = Fn1813(m, Q)
	a = m.M
	if aD == 0 {
		goto j
	}
	e = aD
	goto s
K:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	q = R
	aI = b + 64
	k = S
	aJ = 4
	goto L
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aF, c, aG, D, E, R, aH, aI, i, v, aJ, aK, aL, w, S int32
	var b, T, U, aM, aN, f, V, W, X, x, aO, aP, aQ, Y, Z, aR int32
	var aa, aS, ab, aT, aU, d, y, ac, F, aV, aW, g, aX, aY, G, aZ int32
	var ad, h, a0, a1, a2, a3, a4, z, ae, af, a5, o, H, ag, I, ah int32
	var ai, aj, ak, p, al, J, K, L, a6, a7, N, am, a8, a9, q, an int32
	var ao, ap, ba, bb, r, aq, A, ar, bc, bd, as, at, s, be, au, bf int32
	var av, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, t, bt int32
	var bu, bv, u, aw, ax, ay, O, az, e, aA, aB, j, k, aC, aD, aE int32
	var B, C int32
	var bw int64
	var l, bx, by, bz, bA, bB, n, P float64
	_, _ = aL, aQ
	Q = 0
	aF = m.G0
	c = aF - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	aG = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bw
	if l3 == Q {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 37875
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+94797, c)
	a = m.M
c:
	aE = m.G1
	Fn2217(m, aE+37858, 59, aE+1688)
	a = m.M
	B = 0
	C = c
j:
	m.G0 = C + 80
	return B
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		B = j
		C = k
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		B = j
		C = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	B = j
	C = k
	goto j
A:
	aR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[11])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ab == 0 {
		goto B
	}
	aT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	d = aT
C:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto D
	}
	if 1073741823 < y {
		goto q
	}
	ac = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if aV&1 == 0 {
		goto e
	}
	aW = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	aX = m.G5
	if g == aX {
		goto r
	}
	if d == g {
		goto a
	}
	aY = m.G33
	if F != aY {
		goto E
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(l, base.F64_convert_i32_s(aZ*(1-G&3))) != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G33
	if s != be {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	e = b
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		j = e
		k = c
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		j = e
		k = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = c
	goto d
H:
	if i == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aN, c+64, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if f != 0 {
		goto A
	}
	X = m.G1
	Fn2217(m, X+37858, 77, X+1688)
	a = m.M
	j = 0
	k = c
	goto d
o:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		b = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	b = w
	goto g
p:
	aH = m.G1
	aI = Fn2269(m, l3, l1+l2<<2, c+64, c+60, l2, D, aH+37875)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI < 0 {
		goto H
	}
	if l2 != 0 {
		b = i
		goto g
	}
	if i != 0 {
		b = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 37875
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, v+94797, c+32)
	a = m.M
	goto c
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto p
B:
	aU = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	d = aU
	goto C
k:
	e = 0
	goto b
l:
	az = m.G1
	Fn2217(m, az+37858, O, az+1688)
	a = m.M
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = m.G34
	if bc != bd {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	e = b
	goto b
t:
	if ar == 0 {
		goto e
	}
	goto a
h:
	ar = int32(uint32(A^-1) >> 31)
	goto t
m:
	if r == 0 {
		goto a
	}
	if o&2 != 0 {
		goto L
	}
	aq = r
M:
	A = aq
	goto h
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = ba - bb
	goto m
u:
	ap = m.G1
	Fn2217(m, ap+37858, 78, ap+1688)
	a = m.M
	goto k
D:
	if 1073741823 < y {
		goto v
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ao = m.G1
	Fn2217(m, ao+37858, 77, ao+1688)
	a = m.M
	j = 0
	k = c
	goto d
i:
	if q < 0 {
		goto u
	}
	ar = q
	goto t
r:
	a8 = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	a9 = Fn2275(m, a8)
	a = m.M
	q = a9
	goto i
E:
	a5 = m.G34
	if F != a5 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto O
	}
	p = int32(uint32(o) >> 3)
P:
	if p == 0 {
		goto a
	}
	if p == 1 {
		goto N
	}
	al = p<<2 + 8
	J = p
	K = d + al
	L = g + al
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a6 - a7
	if uint32(J) < 2 {
		r = N
		goto m
	}
	am = -4
	if N == 0 {
		J = J + -1
		K = K + am
		L = L + am
		goto Q
	}
	r = N
	goto m
F:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto R
	}
	if base.F64_ge(l, float64(0)) == 0 {
		goto e
	}
	goto a
R:
	ad = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(ad) {
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto e
	}
T:
	h = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	if h == 0 {
		goto u
	}
	a0 = m.G12
	if h == a0 {
		goto w
	}
	a1 = m.G11
	if h == a1 {
		goto w
	}
	a2 = m.G5
	if h != a2 {
		goto U
	}
w:
	a3 = m.G12
	z = base.B2i32(h == a3)
V:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		q = z
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		q = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = z
	goto i
S:
	if ad == 0 {
		goto e
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto T
U:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	z = a4
	goto V
O:
	ag = 3
	I = o & ag
	ah = H & ag
	if !(uint32(I) <= uint32(ah)) {
		A = -1
		goto h
	}
	if !(uint32(ah) <= uint32(I)) {
		A = 1
		goto h
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = (aj - int32(uint32(H)>>(uint(ai)%32))) * (1 - I)
	if ak != 0 {
		A = ak
		goto h
	}
	p = aj
	goto P
L:
	aq = 0 - r
	goto M
K:
	at = m.Env.PyNumber_Long(m, b)
	a = m.M
	if at != 0 {
		e = at
		goto b
	}
	O = 79
	goto l
G:
	bf = m.G34
	if s != bf {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(av) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = base.F64_convert_i32_s(bg * (1 - av&3))
x:
	bs = m.Env.PyFloat_FromDouble(m, P)
	a = m.M
	t = bs
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	if t != 0 {
		goto Z
	}
	O = 81
	goto l
f:
	if base.F64_ne(n, float64(-1)) != 0 {
		P = n
		goto x
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		P = float64(-1)
		goto x
	}
	O = 81
	goto l
X:
	bB = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	n = bB
	goto f
W:
	bh = m.G20
	if s != bh {
		goto aa
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bi&64 == 0 {
		goto ab
	}
	bj = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = Fn2276(m, b, bj, bk)
	a = m.M
	n = bx
	goto f
aa:
	bl = m.G35
	if s != bl {
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = Fn2276(m, b, b+16, bm)
	a = m.M
	n = bz
	goto f
ab:
	by = Fn2277(m, b)
	a = m.M
	n = by
	goto f
ac:
	bn = m.G36
	if s == bn {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bA = Fn2276(m, b, bo, bp)
		a = m.M
		n = bA
		goto f
	}
	bq = m.Env.PyNumber_Float(m, b)
	a = m.M
	t = bq
	goto Y
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = m.G33
	if bt == bu {
		e = t
		goto b
	}
	bv = Fn2278(m, c+76)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bv {
		e = u
		goto b
	}
	if u == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	ay = m.G1
	Fn2217(m, ay+37858, 81, ay+1688)
	a = m.M
	goto k
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, z, a4, A, B, R, C, S, D, T, E, U, a5, a6, V int32
	var a7, W, a8, X, n, Y, a9, Z, ba, aa, o, bb, F, bc, G, p int32
	var ab, ac, q, ad, H, I, J, ae, K, af, bd, ag, be, ah, L, bf int32
	var ai, bg, aj, h, bh, ak, al, bi, bj, bk, d, i, j, k, e, bl int32
	var bm, bn, am, an, ao, r, N, bo, bp, bq, ap, aq, br, bs, c, ar int32
	var as, O, at, P, bt, f, au, bu, bv, s, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO int32
	var aP, t, aQ, aR, aS, u, bw, bx, by, v, aT, aU, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, l int32
	var a2, bz, bA int64
	_, _, _ = bh, bk, by
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	z = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	a1 = m.G1
	Fn2452(m, a1+72397, 45, a1+1773)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+94797, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+45664)
	a = m.M
a:
	aJ = m.G1
	Fn2452(m, aJ+72397, 83, aJ+1773)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto d
k:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto s
	case 1:
		ac = G
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn2492(m, l3, l1+l2<<2, b+64, b+96, l2, A, a5+74495)
	a = m.M
	if a6 < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V != 0 {
		n = V
		goto I
	}
	a7 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < W {
		goto J
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	n = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		o = Y
		goto K
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto L
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	o = aa
K:
	if 1 < uint32(l2) {
		d = n
		i = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb == 0 {
		aS = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		d = n
		i = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if bc == 0 {
		aS = F
		goto p
	}
	d = n
	i = o
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto n
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto S
	}
	bd = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ag {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	L = ah
S:
	if I != 0 {
		d = L
		i = I
		goto b
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto U
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	d = L
	i = aj
	goto b
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = ac
	goto s
H:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ac = p
	goto t
C:
	ak = h + 7675
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	if N != bo {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(r+ap)))
	if aq == 0 {
		goto u
	}
	br = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, an, -2147483646, 0)
	a = m.M
	c = br
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto ab
	}
	at = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	P = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bt = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[19])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	s = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if s == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bs = m.Env.PyObject_VectorcallDict(m, r, an, int32(-2147483646), int32(0))
	a = m.M
	c = bs
	goto aa
Y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ap = bq
	goto Z
ac:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aH = Q
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+94797, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn2536(m, a1+82149, 15, a1+2912)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+94797, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[25])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[25]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+833652+ap<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 1328
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn2623(m, l3, W, b+64, b+96, l2, o, bb+82336)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn2623(m, l3, W, b+64, b+96, l2, o, a6+82336)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn2536(m, aF+82149, 15, aF+2912)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, C, D, O, a2, a3, o, w, a4, a5, a6, x, P int32
	var E, Q, a7, F, a8, r, R, y, a9, ba, bb, S, T, U, bc, bd int32
	var be, V, W, h, bf, X, bg, Y, bh, bi, j, z, Z, bj, bk, G int32
	var H, aa, ab, ac, ad, s, q, ae, af, k, ag, ah, ai, aj, bl, ak int32
	var bm, al, bn, bo, c, am, an, bp, ao, bq, ap, br, bs, aq, ar, bt int32
	var as, l, at, au, bu, av, bv, aw, bw, bx, d, ax, ay, by, az, bz int32
	var aA, bA, bB, aB, aC, bC, aD, n, aE, aF, bD, aG, bE, aH, bF, bG int32
	var e, aI, aJ, bH, aK, bI, aL, bJ, bK, aM, aN, bL, aO, A, aP, aQ int32
	var aR, aS, I, J, bM, bN, bO, f, g, aT, aU, t, u, aV, aW, K int32
	var L, i, aX, p, B, aY, aZ, v int32
	var bP int64
	_, _ = a6, bb
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == N {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 41201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+94797, b)
	a = m.M
c:
	W = m.G1
	Fn2668(m, W+41180, 9, W+2466)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		v = p
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
a:
	aX = m.G1
	Fn2668(m, aX+41180, i, aX+2466)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Y == 0 {
		goto B
	}
	bh = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	j = bh
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto D
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = m.G21
	if bj == bk {
		goto E
	}
	s = j
	q = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn2688(m, s, ae, af)
	a = m.M
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if k != 0 {
		goto G
	}
	i = 15
	goto a
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, U, bd)
	a = m.M
	if be != 0 {
		goto I
	}
	i = 15
	goto a
J:
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if r == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
	goto f
l:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	E = x
	goto h
m:
	a2 = m.G1
	a3 = Fn2708(m, l3, l1+l2<<2, b+56, b+52, l2, C, a2+41201)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		E = o
		goto h
	}
	if o != 0 {
		E = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 41201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+94797, b+32)
	a = m.M
	goto c
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
p:
	V = Fn2709(m, F)
	a = m.M
	if V != 0 {
		h = V
		goto f
	}
	i = 15
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	bi = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	j = bi
	goto C
i:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = L
	goto a
j:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		i = u
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		i = u
		goto a
	}
	K = t
	L = u
	goto i
b:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		i = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		K = f
		L = g
		goto i
	}
	i = g
	goto a
k:
	bM = m.G1
	bN = m.G14
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+45831)
	a = m.M
	f = I
	g = J
	goto b
D:
	if z <= 1073741823 {
		goto M
	}
	i = 15
	goto a
E:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	s = G
	q = H
	ae = b + 56
	af = 2
	goto F
G:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto P
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, k, ak)
	a = m.M
	c = bn
Q:
	if c != 0 {
		goto R
	}
	t = k
	u = 16
	goto j
P:
	bo = m.Env.PyObject_GetAttr(m, k, ak)
	a = m.M
	c = bo
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[36])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ap == 0 {
		goto S
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+12646)
	a = m.M
	if bs == 0 {
		goto T
	}
	f = c
	g = 16
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bu = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[35])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aw == 0 {
		goto U
	}
	bw = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bw
V:
	if d != 0 {
		goto W
	}
	t = l
	u = 17
	goto j
S:
	as = m.Env.PyObject_Call(m, c, ao, int32(0))
	a = m.M
	if as != 0 {
		l = as
		goto s
	}
	f = c
	g = 16
	goto b
T:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto s
	}
	ar = 16
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		f = c
		g = ar
		goto b
	}
	I = c
	J = ar
	goto k
U:
	bx = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bx
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aA == 0 {
		goto X
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+12646)
	a = m.M
	if bB == 0 {
		goto Y
	}
	f = d
	g = 17
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[35])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto Z
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, n, aG)
	a = m.M
	e = bF
aa:
	if e != 0 {
		goto ab
	}
	t = n
	u = 18
	goto j
X:
	aD = m.Env.PyObject_Call(m, d, az, int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto v
	}
	f = d
	g = 17
	goto b
Y:
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		n = aB
		goto v
	}
	aC = 17
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		I = d
		J = aC
		goto k
	}
	f = d
	g = aC
	goto b
Z:
	bG = m.Env.PyObject_GetAttr(m, n, aG)
	a = m.M
	e = bG
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[38])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aL == 0 {
		goto ac
	}
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+12646)
	a = m.M
	if bK == 0 {
		goto ad
	}
	f = e
	g = 18
	goto b
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		p = A
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto e
ac:
	aO = m.Env.PyObject_Call(m, e, aK, int32(0))
	a = m.M
	if aO != 0 {
		A = aO
		goto y
	}
	f = e
	g = 18
	goto b
ad:
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		A = aM
		goto y
	}
	aN = 18
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		I = e
		J = aN
		goto k
	}
	f = e
	g = aN
	goto b
M:
	aR = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 15
	if aR != 0 {
		i = aS
		goto a
	}
	K = h
	L = aS
	goto i
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 38015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+94797, b)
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
	Fn3246(m, aW+37943, 64, aW+2279)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 38015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24961
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+94797, b+32)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	if bc == 0 {
		goto m
	}
	ab = 65
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	k = Fn3237(m, be)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[43])))
	bi = m.G51
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn3298(m, bj, bh)
	a = m.M
	c = ab
a:
	aN = m.G1
	Fn3246(m, aN+37943, c, aN+2279)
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
	a5 = Fn3290(m, l3, Q, b+64, b+56, l2, s, a4+38015)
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
	a0 = Fn3290(m, l3, Q, b+64, b+56, l2, s, aZ+38015)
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
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[45])))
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
	bu = m.G21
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
	bv = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48])))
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
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ag, bn)
	a = m.M
	if bo != 0 {
		goto X
	}
	c = 66
	goto a
u:
	ah = Fn3250(m, J)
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
	bx = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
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
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, aa, a5, t, ab, G, ac, H, ad, a6, a7, I, ae, J, af int32
	var u, a8, a9, ba, bb, bc, ag, K, L, ah, bd, ai, aj, N, j, k int32
	var be, bf, bg, bh, ak, bi, g, h, al, am, bj, bk, an, bl, bm, ao int32
	var ap, aq, O, bn, ar, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var v, c, as, P, l, n, bz, at, au, av, Q, bA, d, i, aw, ax int32
	var bB, w, x, R, e, S, ay, bC, az, aA, T, bD, o, U, aB, bE int32
	var aC, aD, bF, aE, y, z, V, aF, bG, aG, aH, bH, aI, bI, bJ, bK int32
	var aJ, aK, aL, aM, aN, aO, aP, bL, bM, p, aQ, aR, W, aS, aT, aU int32
	var f, aV, X, bN, A, Y, Z, aW, B, q, C, aX, aY, r, D, bO int32
	var bP, bQ, E, aZ, a0, F, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 56554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+94797, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a3 = m.G1
	Fn3940(m, a3+56542, 36, a3+3124)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 56554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+94797, b+32)
	a = m.M
	goto c
A:
	r = j + 2
	goto b
B:
	r = j + 3
	goto b
f:
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == g {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = 0
	am = 37
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	an = m.Env.PySequence_Contains(m, g, bk)
	a = m.M
	if an < al {
		f = am
		goto a
	}
	if an == 1 {
		goto q
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	ao = m.Env.PySequence_Contains(m, g, bm)
	a = m.M
	if ao < 0 {
		f = am
		goto a
	}
	if ao == 1 {
		goto q
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		B = g
		goto j
	}
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	A = g
	Y = g
	Z = aq
D:
	if 1073741823 < Z {
		B = A
		goto j
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		B = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = A
j:
	q = B
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = q
	goto e
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 72 + l2<<2
	ah = ag
G:
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd == 0 {
		r = K
		goto b
	}
	ai = K + 1
	aj = ah + -1
	if aj != 0 {
		K = ai
		L = L + 4
		ah = aj
		goto G
	}
	N = ai
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto I
	}
	r = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn3980(m, l3, ab, b+56, b+72, l2, t, bb+56554)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a6 = m.G1
	a7 = Fn3980(m, l3, ab, b+56, b+72, l2, t, a6+56554)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
I:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto H
	}
	goto f
a:
	aV = m.G1
	Fn3940(m, aV+56542, f, aV+3124)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		q = al
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	A = 0
	Y = X
	Z = bN
	goto D
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = m.G20
	if O != bn {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		c = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	c = h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bz + 28
	au = as<<25>>31 + int32(uint32(as)>>2)&7
	av = 4
	if au < av {
		goto O
	}
	Q = av
P:
	bA = *(*int32)(unsafe.Add(a, uint32(P+213360+Q<<2)))
	d = m.Env.PyUnicode_New(m, at, bA)
	a = m.M
	if d == 0 {
		goto k
	}
	i = Q >> 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw&32 == 0 {
		goto Q
	}
	if aw&64 != 0 {
		goto R
	}
	ax = 28
S:
	w = d + ax
T:
	x = int32(base.Ui32(int32(2147483647)) >> (uint(i) % 32))
	if x < at {
		goto g
	}
	R = int32(1) << (uint(i) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e == 0 {
		goto l
	}
	if x < e {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if S&32 == 0 {
		goto U
	}
	if S&64 != 0 {
		goto V
	}
	ay = 28
W:
	az = n + ay
X:
	if int32(uint32(S)>>2)&7 != R {
		goto Y
	}
	aA = e << (uint(i) % 32)
	if aA == 0 {
		goto l
	}
	base.MemoryCopy(m, w, az, aA)
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		y = e
		goto t
	}
	if x-o < e {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U&32 == 0 {
		goto Z
	}
	if U&64 != 0 {
		goto aa
	}
	aB = 28
ab:
	aC = c + aB
ac:
	if int32(uint32(U)>>2)&7 == R {
		goto ad
	}
	aD = 0
	bF = m.Env.PyUnicode_CopyCharacters(m, d, e, c, aD, o)
	a = m.M
	if aD <= bF {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aL = 38
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		f = aL
		goto a
	}
	aU = c
ae:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	f = 38
	goto a
N:
	bo = m.G34
	if O != bo {
		goto af
	}
	bp = m.G34
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = br
u:
	if v == 0 {
		f = 38
		goto a
	}
	c = v
	goto s
af:
	bs = m.G33
	if O == bs {
		bt = m.G33
		bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
		bv = m.T0[bu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		v = bv
		goto u
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[55])))
	by = m.Env.PyObject_Format(m, h, bx)
	a = m.M
	v = by
	goto u
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bL = m.G24
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = Fn3939(m, bM, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	W = 38
	if p == 0 {
		f = W
		goto a
	}
	Fn3981(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		f = W
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		f = W
		goto a
	}
	aU = p
	goto ae
O:
	Q = au
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = bB
	goto T
R:
	ax = 20
	goto S
g:
	bI = m.G1
	bJ = m.G28
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+50295)
	a = m.M
	goto n
U:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = bC
	goto X
V:
	ay = 20
	goto W
Y:
	T = 0
	bD = m.Env.PyUnicode_CopyCharacters(m, d, T, n, T, e)
	a = m.M
	if bD < T {
		goto n
	}
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto h
	}
	if x-z < y {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V&32 == 0 {
		goto ag
	}
	if V&64 != 0 {
		goto ah
	}
	aF = 28
ai:
	aG = l + aF
aj:
	if int32(uint32(V)>>2)&7 == R {
		goto ak
	}
	aH = 0
	bH = m.Env.PyUnicode_CopyCharacters(m, d, y, l, aH, z)
	a = m.M
	if bH < aH {
		goto n
	}
	goto h
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = bE
	goto ac
aa:
	aB = 20
	goto ab
m:
	y = o + e
	goto t
ad:
	aE = o << (uint(i) % 32)
	if aE == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(w)+int64(e<<(uint(i)%32))), aC, aE)
	goto m
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aG = bG
	goto aj
ah:
	aF = 20
	goto ai
ak:
	aI = z << (uint(i) % 32)
	if aI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(w)+int64(y<<(uint(i)%32))), aG, aI)
	goto h
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, S, s, T, B, U, C, V, D, W, aP, aQ, E, X int32
	var F, Y, G, Z, t, aR, aS, aT, aU, aV, aa, ab, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ac, e, f, ad, a1, a2, c, ae, af int32
	var a3, a4, a5, a6, ag, ah, ai, aj, ak, al, am, an, a7, a8, d, ao int32
	var ap, a9, l, ba, bb, L, bc, bd, be, aq, g, bf, bg, bh, bi, bj int32
	var N, ar, as, bk, n, at, au, bl, bm, O, P, o, p, av, aw, k int32
	var ax, ay, az, bn, u, bo, v, Q, aA, h, w, aB, aC, aD, aE, aF int32
	var aG, q, x, bp, bq, br, y, aH, aI, z, aJ, aK, A, aL, aM, aN int32
	var r int32
	var bs, bt int64
	_, _ = aT, br
	R = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == R {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto o
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+94797, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aN = m.G1
	Fn4144(m, aN+11680, 69, aN+2989)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+94797, b+32)
	a = m.M
	goto c
C:
	q = j + 2
	goto b
D:
	q = j + 3
	goto b
E:
	q = l2 + I
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto G
	}
	a3 = m.G12
	if c == a3 {
		goto s
	}
	a4 = m.G11
	if c == a4 {
		goto s
	}
	a5 = m.G5
	if c != a5 {
		goto H
	}
s:
	a6 = m.G12
	ai = base.B2i32(c == a6)
I:
	if ai != 0 {
		goto J
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		u = aj
		goto l
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	u = al
l:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	Q = bo
K:
	if 1073741823 < Q {
		h = v
		goto g
	}
	aA = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if e == 0 {
		r = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		r = h
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = h
	goto e
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto L
	}
	H = b + 80 + l2<<2
	I = 0
M:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto E
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto M
	}
	K = l2 + J
L:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + K<<2
	j = K
N:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		q = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto O
	}
	q = j + 1
	goto b
z:
	aU = m.G1
	aV = Fn4275(m, l3, T, b+64, b+80, l2, s, aU+11809)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn4275(m, l3, T, b+64, b+80, l2, s, aP+11809)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto D
	}
	ac = j + 4
	if ac != 3 {
		i = i + 16
		j = ac
		goto N
	}
	goto f
V:
	bn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = O
	u = P
	goto l
W:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto X
	}
	h = c
	goto g
a:
	ax = m.G1
	Fn4144(m, ax+11680, k, ax+2989)
	a = m.M
	u = 0
	goto l
G:
	ah = m.G1
	Fn4144(m, ah+11680, 70, ah+2989)
	a = m.M
	h = 0
	goto g
H:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ag {
		ai = ag
		goto I
	}
	k = 71
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		k = 73
		goto a
	}
	a9 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[60])))
	ba = m.G5
	if l != ba {
		goto Z
	}
	bb = m.G5
	if d != bb {
		goto h
	}
	n = 1
i:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if n == 0 {
		goto W
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	O = m.Env.PyUnicode_Join(m, bm, c)
	a = m.M
	if O != 0 {
		goto aa
	}
	k = 75
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		k = p
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto a
ab:
	bk = m.Env.PyUnicode_Equal(m, d, l)
	a = m.M
	n = base.B2i32(bk != 0)
	goto i
h:
	aq = 73
	g = m.Env.PyObject_RichCompare(m, d, l, int32(2))
	a = m.M
	if g == 0 {
		o = d
		p = aq
		goto n
	}
	bf = m.G12
	if g == bf {
		goto x
	}
	bg = m.G11
	if g == bg {
		goto x
	}
	bh = m.G5
	if g != bh {
		goto ac
	}
x:
	bi = m.G12
	N = base.B2i32(g == bi)
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if 0 <= N {
		n = N
		goto i
	}
	o = d
	p = aq
	goto n
Z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G33
	if L == bc {
		goto h
	}
	bd = m.G34
	if L != bd {
		goto ae
	}
	if d != l {
		goto h
	}
	n = 1
	goto i
ae:
	be = m.G20
	if L != be {
		goto h
	}
	if d != l {
		goto ab
	}
	n = 1
	goto i
ac:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	N = bj
	goto ad
aa:
	P = m.Env.PyList_New(m, int32(1))
	a = m.M
	if P != 0 {
		goto V
	}
	o = O
	p = 75
	goto n
X:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	v = c
	Q = az
	goto K
}
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, bb, c, B, bc, bd, O, be, bf, bg, P, bh, C, bi, r, Q int32
	var R, bj, bk, bl, S, g, bm, T, bn, U, bo, bp, h, V, W, bq int32
	var br, D, E, X, Y, Z, aa, s, p, ab, ac, bs, bt, ad, t, ae int32
	var af, ag, ah, ai, aj, ak, al, F, am, an, ao, bu, G, bv, u, ap int32
	var x, aq, ar, as, bw, bx, by, at, e, bz, au, bA, av, bB, bC, i int32
	var y, aw, bD, bE, H, I, ax, ay, az, aA, aB, q, aC, v, J, l int32
	var aD, aE, aF, aG, bF, aH, bG, aI, bH, bI, d, aJ, aK, w, o, K int32
	var aL, bJ, aM, bK, f, aN, aO, bL, aP, bM, bN, aQ, bO, bP, bQ, bR int32
	var aR, aS, aT, aU, aV, aW, aX, z, aY, aZ, A, a0, a1, a2, a3, L int32
	var a4, n, j, k, a5, a6, a7, a8, b, bS, a9, bT, ba int32
	N = 0
	bb = m.G0
	c = bb - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ba = N
	}
F:
	m.G0 = c + 16
	return ba
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = bT
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	goto i
a:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bS == 0 {
		goto b
	}
	a9 = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, a9+66591, b, a9+1187)
	a = m.M
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		b = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		b = j
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = j
	goto a
d:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[66])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto G
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	i = bB
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto I
	}
	if 1073741823 < y {
		goto k
	}
	aw = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G21
	if bD == bE {
		goto J
	}
	aB = c + 8
	q = 0
	aC = -2147483648
	v = i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	l = Fn4463(m, v, aB, aC, J)
	a = m.M
	if q == J {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if l != 0 {
		goto L
	}
	b = 92
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto m
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by != 0 {
		goto N
	}
	b = 92
	goto a
O:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
n:
	ao = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[62])))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, G, bv)
	a = m.M
	if u == 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	e = u
	goto d
g:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[64])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if U == 0 {
		goto P
	}
	bo = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	h = bo
Q:
	if h != 0 {
		goto R
	}
	n = g
	j = 91
	k = 0
	goto c
E:
	if l2 != 0 {
		goto n
	}
	b = 91
	goto a
D:
	bd = m.G5
	if l2 == bd {
		goto S
	}
	O = 90
	if l2 == 0 {
		b = O
		goto a
	}
	be = m.G1
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+56311)
	a = m.M
	b = O
	goto a
S:
	P = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[62])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[63])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if r == 0 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	g = r
	goto g
T:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, R, bk)
	a = m.M
	if bl != 0 {
		goto U
	}
	b = 91
	goto a
o:
	S = Fn4473(m, C)
	a = m.M
	if S != 0 {
		g = S
		goto g
	}
	b = 91
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
P:
	bp = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	h = bp
	goto Q
R:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G21
	if bq == br {
		goto V
	}
	s = h
	p = 0
	ab = -2147483647
	ac = c + 8
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	ad = 0
	t = Fn4463(m, s, ac, ab, ad)
	a = m.M
	if p == ad {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ai = 91
	if t == 0 {
		b = ai
		goto a
	}
	aj = Fn4647(m, l0, t, c+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aj == 1 {
		goto O
	}
	if aj != 0 {
		b = ai
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
V:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
X:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	s = D
	p = E
	ab = 2
	ac = c + 4
	goto W
m:
	at = Fn4473(m, G)
	a = m.M
	if at != 0 {
		e = at
		goto d
	}
	b = 92
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
G:
	bC = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	i = bC
	goto H
I:
	L = 92
	if 1073741823 < y {
		b = L
		goto a
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = L
	goto a
J:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
aa:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = c + 4
	q = I
	aC = 1
	v = H
	goto K
L:
	bF = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[68])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aI == 0 {
		goto ab
	}
	bH = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, aH)
	a = m.M
	d = bH
ac:
	if d == 0 {
		A = l
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	w = 92
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a3 = w
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		aM = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aL + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aM = bJ
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.PyNumber_Add(m, o, bK)
	a = m.M
	if f == 0 {
		A = o
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aP == 0 {
		goto ae
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+12646)
	a = m.M
	if bN != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ != 0 {
		aT = aQ
		goto z
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	bP = m.G1
	bQ = m.G14
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+45831)
	a = m.M
	n = d
	j = w
	k = f
	goto c
ab:
	bI = m.Env.PyObject_GetAttr(m, l, aH)
	a = m.M
	d = bI
	goto ac
x:
	n = d
	j = a3
	k = 0
	goto c
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	a2 = 92
	if d == 0 {
		b = a2
		goto a
	}
	a3 = a2
	goto x
z:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	if z == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
ae:
	aR = 0
	aS = m.Env.PyObject_Call(m, d, f, aR)
	a = m.M
	if aS == aR {
		n = d
		j = w
		k = f
		goto c
	}
	aT = aS
	goto z
}
func Fn5655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, a6, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, g, bb, J, bc, K, bd, L, be, k, af int32
	var N, O, ag, P, ah, Q, ai, R, aj, bf, ak, bg, al, h, bh, am int32
	var an, bi, bj, bk, d, ao, l, S, T, U, V, ap, bl, aq, ar, f int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, n, bp, bq int32
	var aB, br, o, aC, aD, i, aE, aF, aG, aH, aI, aJ, e, p, aK, aL int32
	var q, aM, aN, r, aO, aP, s, aQ, aR, t, aS, aT, u, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, j int32
	var a5, bv, bw, bx, W int64
	_, _, _, _ = bh, bk, bm, bu
	B = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == B {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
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
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 85255
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = h + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+94797, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn5477(m, a4+85250, 155, a4+3391)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 85255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+94797, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bl != 28 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73]))) = ar
	f = *(*int32)(unsafe.Add(a, uint32(aq+858884+ar<<2)+1592))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	bm = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
J:
	bo = m.G2
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	o = Fn5639(m, bp, bo+2980, bq, c, aB, aB, br)
	a = m.M
	if o == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		e = o
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = o
		goto w
	}
	e = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		j = e
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
p:
	switch l2 + -4 {
	case 0:
		N = B
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, D, a7+85255)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		g = ac
		goto L
	}
	a9 = m.G11
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G11
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	g = ae
L:
	if 3 < uint32(l2) {
		d = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	u = l2
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto t
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
N:
	J = l2 + 1
	if J == 4 {
		d = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		u = J
		goto d
	}
	K = l2 + 2
	if K == 4 {
		d = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bd == 0 {
		u = K
		goto d
	}
	L = l2 + 3
	if L == 4 {
		d = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if be == 0 {
		u = L
		goto d
	}
	d = g
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if N != 0 {
		d = N
		goto a
	}
	bf = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G11
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	goto a
K:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	N = k
	goto x
A:
	am = h + 7675
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aJ
	goto e
k:
	aE = m.G1
	Fn5477(m, aE+85250, 155, aE+3391)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		e = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		e = aH
		goto e
	}
	aI = i
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	goto k
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aX, b, W, t, X, F, Y, G, Z, H, aa, aY, aZ, I, ab int32
	var J, ac, K, ad, u, a0, a1, a2, a3, a4, ae, af, L, N, a5, O int32
	var P, j, k, a6, a7, a8, a9, ag, ah, v, l, Q, R, ai, ba, aj int32
	var ak, n, bb, bc, al, am, an, ao, ap, c, aq, ar, bd, be, bf, bg int32
	var as, at, bh, au, S, bi, av, bj, bk, g, w, bl, aw, x, ax, T int32
	var ay, az, o, aA, bm, bn, aB, aC, aD, p, bo, bp, bq, br, d, bs int32
	var U, aE, q, aF, e, f, aG, i, h, aH, aI, y, aJ, aK, z, aL int32
	var aM, A, aN, aO, r, B, bt, bu, bv, C, aP, aQ, D, aR, aS, E int32
	var aT, aU, aV, s int32
	var bw, bx, aW int64
	_, _, _ = a2, bb, bv
	V = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == V {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 32389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+94797, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aV = m.G1
	Fn5477(m, aV+32371, 402, aV+3391)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 32389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+94797, b+32)
	a = m.M
	goto c
y:
	r = k + 2
	goto b
z:
	r = k + 3
	goto b
A:
	r = l2 + N
	goto b
f:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[80])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[81])))
	if ai < 1 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ba != 20 {
		goto p
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81]))) = ak
	n = *(*int32)(unsafe.Add(a, uint32(aj+858884+ak<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(n))) = aW
	bb = m.Env.PyObject_Init(m, n, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
D:
	bd = m.G12
	if l == bd {
		goto q
	}
	be = m.G11
	if l == be {
		goto q
	}
	bf = m.G5
	if l != bf {
		goto E
	}
q:
	bg = m.G12
	at = base.B2i32(l == bg)
F:
	if at == 0 {
		goto j
	}
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto G
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, S, au)
	a = m.M
	g = bj
H:
	w = 406
	if g == 0 {
		e = c
		f = w
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = Fn5673(m, bl, g, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto I
	}
	if 1073741823 < x {
		goto r
	}
	ax = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aB = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if aB != 0 {
		goto K
	}
	e = c
	f = 407
a:
	aG = m.G1
	Fn5477(m, aG+32371, f, aG+3391)
	a = m.M
	i = e
	h = 0
g:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
u:
	ae = 3
	af = l2 & ae
	if af == ae {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		goto A
	}
	O = N + 1
	if af^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + P<<2
	k = P
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		r = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto O
	}
	r = k + 1
	goto b
v:
	a3 = m.G1
	a4 = Fn5627(m, l3, X, b+64, b+80, l2, t, a3+32389)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto u
m:
	if l2 != 3 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aY = m.G1
	aZ = Fn5627(m, l3, X, b+64, b+80, l2, t, aY+32389)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto z
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto N
	}
	goto f
p:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+152))
	al = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if al != 0 {
		c = al
		goto B
	}
	am = 402
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		e = an
		f = am
		goto a
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	e = ap
	f = am
	goto a
E:
	as = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= as {
		at = as
		goto F
	}
	e = c
	f = 405
	goto a
I:
	if 1073741823 < x {
		e = c
		f = w
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = c
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = c
	f = w
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, S, au)
	a = m.M
	g = bk
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	d = Fn5468(m, p+721996, 0, bo, c, bp, bq, br)
	a = m.M
	if d == 0 {
		e = c
		f = 409
		goto a
	}
	bs = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = U
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
V:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= q {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		i = c
		h = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	h = d
	goto g
}
func Fn6490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, B, C, P, D, Q, E, aU, aV, R, aW, u, S int32
	var F, aX, v, aY, aZ, a0, w, T, U, x, V, G, H, W, a1, y int32
	var X, o, a2, Y, c, a3, Z, a4, l, a5, aa, ab, ac, a6, a7, a8 int32
	var z, ad, ae, af, a9, n, ag, ah, ai, ba, bb, aj, bc, ak, bd, be int32
	var d, bf, p, bg, bh, I, bi, bj, bk, al, g, bl, bm, bn, bo, bp int32
	var J, am, an, bq, q, ao, ap, br, K, aq, bs, bt, bu, ar, bv, as int32
	var bw, bx, e, by, bz, bA, bB, at, r, s, au, av, aw, ax, ay, az int32
	var bC, bD, aA, aB, aC, bE, aD, bF, aE, bG, bH, f, aF, aG, bI, bJ int32
	var aH, aI, L, aJ, aK, aL, h, aM, N, aN, i, j, aO, aP, k, A int32
	var aQ, aR, t int32
	var bK int64
	_, _, _ = a0, a5, a8
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 48008
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aa = l + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 1 {
		goto D
	}
	ab = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if l2 < 1 {
		goto F
	}
	ac = l + 24961
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+94797, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	af = m.G1
	Fn6298(m, af+47983, 724, af+1266)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	ag = 727
	if n == 0 {
		h = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ba = m.G5
	if n == ba {
		goto H
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto I
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bd
J:
	if d == 0 {
		h = ag
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	bg = m.G5
	if p != bg {
		goto K
	}
	bh = m.G5
	if d != bh {
		goto d
	}
	q = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		goto L
	}
H:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[92])))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		i = c
		j = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	i = c
	j = bt
f:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		k = j
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = k
	goto c
M:
	a9 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	n = a9
	goto p
g:
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[91])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Z == 0 {
		goto M
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	n = a4
	goto p
m:
	switch l2 + -1 {
	case 0:
		G = 0
		goto s
	case 1:
		goto N
	default:
		goto A
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	E = 0
	aU = m.G1
	aV = Fn6398(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, aU+48008, E)
	a = m.M
	if aV < E {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		F = R
		goto O
	}
	aW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	F = u
O:
	if l2 != 0 {
		o = F
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX != 0 {
		o = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+94797, b+32)
	a = m.M
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto n
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		o = G
		goto g
	}
	a1 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[90])))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	o = y
	goto g
N:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	G = x
	goto s
B:
	aa = l + 7675
	goto C
D:
	ab = 1
	goto E
F:
	ac = l + 95378
	goto G
a:
	aM = m.G1
	Fn6298(m, aM+47983, h, aM+1266)
	a = m.M
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == N {
		k = N
		goto j
	}
	i = aN
	j = N
	goto f
t:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aw == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, bD, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if aA != 0 {
		i = c
		j = aA
		goto f
	}
	h = 730
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = s
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
L:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[96])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto X
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	e = bw
Y:
	if e != 0 {
		goto Z
	}
	h = 729
	goto a
I:
	be = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = be
	goto J
aa:
	bq = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bq != 0)
	goto e
d:
	al = 727
	g = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if g == 0 {
		r = d
		s = al
		goto k
	}
	bl = m.G12
	if g == bl {
		goto w
	}
	bm = m.G11
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G12
	J = base.B2i32(g == bo)
ac:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= J {
		q = J
		goto e
	}
	r = d
	s = al
	goto k
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G33
	if I == bi {
		goto d
	}
	bj = m.G34
	if I != bj {
		goto ad
	}
	if d != p {
		goto d
	}
	q = 1
	goto e
ad:
	bk = m.G20
	if I != bk {
		goto d
	}
	if d != p {
		goto aa
	}
	q = 1
	goto e
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	J = bp
	goto ac
X:
	bx = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	e = bx
	goto Y
Z:
	by = m.G12
	if e == by {
		goto y
	}
	bz = m.G11
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto ae
	}
y:
	bB = m.G12
	aw = base.B2i32(e == bB)
	goto t
ae:
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= at {
		aw = at
		goto t
	}
	r = e
	s = 729
	goto k
V:
	bE = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aE == 0 {
		goto af
	}
	bG = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = bG
ag:
	aF = 731
	if f == 0 {
		h = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aH = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	L = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aK = L
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
ai:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aH != 0 {
		i = c
		j = aH
		goto f
	}
	h = aF
	goto a
af:
	bH = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = bH
	goto ag
}
func Fn6538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, p, a8, W, E, F, X, G, Y, H, Z, I, aa, J, ab int32
	var K, a9, ba, ac, bb, ad, bc, ae, f, af, q, ag, g, ah, bd, ai int32
	var be, aj, h, bf, L, bg, N, bh, O, r, ak, al, s, am, P, Q int32
	var R, an, S, ao, T, ap, bi, aq, bj, ar, as, t, at, au, bk, av int32
	var bl, aw, i, bm, ax, ay, bn, bo, bp, j, d, k, l, n, c, az int32
	var bq, br, u, aA, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, v, aQ, aR, w, aS, aT, U, x, bs, bt, bu, y int32
	var aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3, D, a4 int32
	var a5, a6, o int32
	var V, bv, bw, bx int64
	_, _, _ = bm, bp, bu
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	p = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	bv = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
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
		goto r
	case 4:
		goto s
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 7533
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bm = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	ax = i + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 3 {
		goto E
	}
	ay = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, i+94797, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a6 = m.G1
	Fn6298(m, a6+7506, 1395, a6+1266)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 7533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+94797, b+32)
	a = m.M
	goto d
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483642), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if u == 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		e = aE
		goto v
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	e = aG
v:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		o = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		o = e
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto c
n:
	O = 0
	switch l2 + -3 {
	case 0:
		P = O
		Q = O
		goto y
	case 1:
		al = O
		goto z
	case 2:
		goto I
	default:
		goto B
	}
o:
	K = 0
	a9 = m.G1
	ba = Fn6398(m, l3, l1+l2<<2, b+64, K, b+96, l2, E, a9+7533, K)
	a = m.M
	if ba < K {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		f = ac
		goto J
	}
	bb = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ad {
		goto K
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
K:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	f = ae
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		g = af
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	g = q
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		h = ah
		goto N
	}
	bd = m.G11
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto O
	}
	be = m.G11
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
O:
	aj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	h = aj
N:
	if 2 < uint32(l2) {
		j = g
		d = f
		k = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bf != 0 {
		goto P
	}
	U = l2
	goto j
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto r
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto s
P:
	L = l2 + 1
	if L == 3 {
		j = g
		d = f
		k = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bg == 0 {
		U = L
		goto j
	}
	N = l2 + 2
	if N == 3 {
		j = g
		d = f
		k = h
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bh == 0 {
		U = N
		goto j
	}
	j = g
	d = f
	k = h
	goto a
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		as = Q
		goto Y
	}
	bi = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aq {
		goto Z
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = ar
Y:
	if P != 0 {
		au = P
		goto aa
	}
	t = *(*int32)(unsafe.Add(a, uint32(W)+8))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
aa:
	bk = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < av {
		goto ac
	}
	bl = m.G11
	*(*int32)(unsafe.Add(a, uint32(bl))) = av + 1
ac:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	j = au
	d = as
	k = aw
	goto a
z:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	P = al
	Q = s
	goto y
I:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	al = r
	goto z
C:
	ax = i + 7675
	goto D
E:
	ay = 3
	goto F
H:
	aH = m.G1
	Fn6298(m, aH+7506, 1398, aH+1266)
	a = m.M
	e = 0
	goto v
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, d, c, bB, bC, at, bD, bE, bF, s, au, bG, bH, bI, av, bJ int32
	var bK, aw, ax, F, bL, ay, G, az, aa, bM, bN, ab, b, w, j, bO int32
	var bP, aA, bQ, ac, aB, ad, aC, aD, ae, af, aE, aF, bR, bS, bT, aG int32
	var aH, aI, aJ, aK, ag, aL, H, aM, aN, bU, aO, ah, bV, aP, bW, bX int32
	var t, I, aQ, aR, bY, e, aS, aT, bZ, ai, b0, x, aU, aV, b1, b2 int32
	var b3, aW, g, b4, aX, b5, aY, b6, b7, f, y, aZ, a0, b8, a1, aj int32
	var b9, a2, ca, cb, u, cc, cd, z, A, a3, a4, ak, al, a5, a6, J int32
	var K, h, k, a7, v, a8, a9, ba, bb, bc, bd, am, ce, l, be, cf int32
	var cg, bf, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, B, C, D, E int32
	var an, ao, ap, aq, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var bp, bq, n, o, p, q, r, br, bs, bt, bu, bv, bw, bx, by, i int32
	var ar, ch, bz, Z, as int32
	_ = bI
	bA = m.G0
	d = bA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto D
	case 1:
		goto E
	default:
		as = 0
	}
p:
	m.G0 = d + 16
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	as = Z
	goto p
a:
	ar = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == ar {
		Z = ar
		goto c
	}
	bz = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, bz+31976, i, bz+4278)
	a = m.M
	Z = ar
	goto c
d:
	if p == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if n == 0 {
		i = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		i = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
q:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bp {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bq
	if bq != 0 {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	n = T
	o = U
	p = W
	q = X
	r = Y
	goto d
i:
	if P == 0 {
		n = N
		o = O
		p = Q
		q = R
		r = S
		goto d
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
	goto q
j:
	aq = 0
	N = aq
	O = an
	P = ao
	Q = aq
	R = aq
	S = ap
	goto i
k:
	j = ab
F:
	if w != 0 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = m.G30
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO != bP {
		goto H
	}
	if aA <= j {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bQ+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aB < 1073741824 {
		aD = aB
		ae = ac
		goto r
	}
	af = ac
s:
	ag = j + 1
	aL = af
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	if H == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aP == 0 {
		goto J
	}
	bW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ah, aO)
	a = m.M
	t = bW
K:
	I = 0
	if t != 0 {
		goto L
	}
	an = 121
	ao = b
	ap = I
	goto j
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if l2 == aa {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = bN
	b = az
	w = bM
	goto k
D:
	bC = m.G5
	if l2 == bC {
		goto N
	}
	at = 119
	if l2 == 0 {
		i = at
		goto a
	}
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+32934)
	a = m.M
	i = at
	goto a
N:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = au + 85806
		bG = m.G37
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+9457, d)
		a = m.M
		i = 120
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = m.G30
	if av == bJ {
		goto O
	}
	bK = m.G31
	if av != bK {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	ax = 0
Q:
	ab = 0
	b = s
	w = ax
	goto k
P:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		i = 120
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	if ay != 0 {
		ab = -1
		b = F
		w = ay
		goto k
	}
	G = 0
	T = G
	U = 120
	V = F
	W = G
	X = G
	Y = G
	goto q
M:
	an = 119
	ao = az
	ap = aa
	goto j
R:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
S:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[104])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[105])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ai, b0)
	a = m.M
	if x == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		g = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	g = x
t:
	b4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[106])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aY == 0 {
		goto U
	}
	b6 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	f = b6
V:
	y = 119
	if f == 0 {
		B = y
		C = e
		D = g
		E = I
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[107])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a2 == 0 {
		goto W
	}
	ca = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, aj, a1)
	a = m.M
	u = ca
X:
	if u != 0 {
		goto Y
	}
	N = f
	O = y
	P = b
	Q = e
	R = 0
	S = I
	goto i
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Z = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Z = aK
	goto c
G:
	aE = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aE != 0 {
		ag = j
		aL = aE
		goto I
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bR = m.G25
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn7031(m, aF, bS)
	a = m.M
	if bT != 0 {
		goto Z
	}
	an = 120
	ao = b
	ap = 0
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
	af = ae
	goto s
H:
	if aA <= j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		af = ad
		goto s
	}
	aD = aC
	ae = ad
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
J:
	bX = m.Env.PyObject_GetAttr(m, ah, aO)
	a = m.M
	t = bX
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bY = m.G5
	if t == bY {
		j = ag
		goto F
	}
	goto R
b:
	N = 0
	O = B
	P = b
	Q = C
	R = D
	S = E
	goto i
x:
	B = 119
	C = e
	D = 0
	E = I
	goto b
T:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aa
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aW = Fn7015(m, ai)
	a = m.M
	if aW == 0 {
		goto x
	}
	g = aW
	goto t
U:
	b7 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	f = b7
	goto V
W:
	cb = m.Env.PyObject_GetAttr(m, aj, a1)
	a = m.M
	u = cb
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G21
	if cc == cd {
		goto ab
	}
	J = -2147483647
	K = d + 12
	h = 0
	k = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	a7 = 0
	v = Fn7000(m, k, K, J, a7)
	a = m.M
	if h == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	am = 0
	if v != 0 {
		goto ac
	}
	B = y
	C = e
	D = am
	E = 0
	goto b
ab:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
ae:
	ak = 2
	al = d + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ak
	K = al
	h = A
	k = z
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[108])))
	if l == 0 {
		B = y
		C = e
		D = am
		E = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
af:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[109])))
	bf = m.Env.PyObject_VectorcallMethod(m, cg, d+8, int32(-2147483647), l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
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
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bf == 0 {
		bm = 0
		B = y
		C = bm
		D = am
		E = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = bf
	goto p
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, L, aV, s, N, A, O, B, P, aW, aX, C, Q, D, R int32
	var t, aY, aZ, a0, a1, a2, S, E, F, T, a3, U, V, G, n, o int32
	var a4, a5, a6, a7, W, a8, c, d, X, Y, a9, ba, bb, bc, Z, H int32
	var aa, k, l, ab, bd, be, ac, I, bf, ad, ae, bg, bh, bi, bj, bk int32
	var bl, bm, bn, af, ag, bo, e, h, ah, ai, aj, ak, al, am, bp, bq int32
	var f, an, J, ao, ap, aq, ar, as, at, br, au, av, u, K, aw, g int32
	var ax, ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, i, v int32
	var aJ, aK, w, aL, aM, q, x, bs, bt, bu, y, aN, aO, z, aP, aQ int32
	var aR, r int32
	var bv, bw, bx, aS, aT int64
	var by, bz float64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+94797, b)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn8063(m, aR+15619, 181, aR+1558)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 15629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+94797, b+32)
	a = m.M
	goto e
A:
	q = n + 2
	goto c
B:
	q = n + 3
	goto c
h:
	a8 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[112])))
	if d == X {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G34
	if Y != a9 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = ba & 1
o:
	if H == 0 {
		goto E
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		i = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	i = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = i
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = i
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = i
	goto g
p:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 72 + l2<<2
	T = S
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		q = E
		goto c
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto G
	}
	G = U
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = G
	o = b + 72 + G<<2
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a4 == 0 {
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a5 != 0 {
		goto I
	}
	q = n + 1
	goto c
x:
	a1 = m.G1
	a2 = Fn8248(m, l3, N, b+56, b+72, l2, s, a1+15629)
	a = m.M
	if a2 < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn8248(m, l3, N, b+56, b+72, l2, s, aW+15629)
	a = m.M
	if aX < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a7 == 0 {
		goto B
	}
	W = n + 4
	if W != 2 {
		n = W
		o = o + 16
		goto H
	}
	goto h
a:
	aI = m.G1
	Fn8063(m, aI+15619, j, aI+1558)
	a = m.M
	i = 0
	goto b
E:
	k = 194
	l = m.Env.PyNumber_Invert(m, d)
	a = m.M
	if l == 0 {
		j = k
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G34
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[113])))
	if ab != bd {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&1 == 0 {
		goto O
	}
	bf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bf
d:
	if e == 0 {
		goto q
	}
	h = Fn8279(m, l, e)
	a = m.M
	if h == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto k
	}
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		ap = J
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		j = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
R:
	as = Fn8280(m, f, c)
	a = m.M
	if as < 0 {
		goto S
	}
	if as == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
U:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	u = f
	K = br
V:
	if 1073741823 < K {
		g = u
		goto l
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		g = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= 1073741823 {
		goto W
	}
	i = g
	goto b
D:
	bb = m.G33
	if Y == bb {
		by = *(*float64)(unsafe.Add(a, uint32(d)+8))
		H = base.F64_eq(by, float64(0))
		goto o
	}
	bc = m.Env.PyObject_RichCompare(m, d, X, int32(2))
	a = m.M
	Z = Fn8277(m, bc)
	a = m.M
	if Z < 0 {
		j = 192
		goto a
	}
	H = Z
	goto o
X:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		goto Y
	}
	ag = af
Z:
	bo = m.Env.PyLong_FromLong(m, ag+-1)
	a = m.M
	e = bo
	goto d
N:
	bl = m.G33
	if ab != bl {
		goto aa
	}
	bz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, float64(-1)))
	a = m.M
	e = bm
	goto d
O:
	ad = I & 2
	ae = int32(uint32(I) >> 3)
	if ae == 1 {
		goto X
	}
	if ae != 2 {
		goto ab
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aS = bw<<30 | bx
	if ad != 0 {
		goto ac
	}
	aT = aS
ad:
	bg = m.Env.PyLong_FromLongLong(m, aT+-1)
	a = m.M
	e = bg
	goto d
ab:
	bh = m.G34
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	e = bk
	goto d
ac:
	aT = 0 - aS
	goto ad
aa:
	bn = m.Env.PyNumber_Subtract(m, d, ac)
	a = m.M
	e = bn
	goto d
Y:
	ag = 0 - af
	goto Z
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = k
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if e == 0 {
		j = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		j = k
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		j = k
		goto a
	}
	aH = e
	goto u
S:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = k
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		goto u
	}
	j = k
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(au <= 1073741823) {
		g = c
		goto l
	}
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	K = av
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = g
	goto b
}
func Fn9337(m *base.Module) int32 {
	a := m.M
	var ab, b, A, c, q, ac, ad, ae, af, ag, B, r, ah, ai, aj, ak int32
	var al, C, l, am, an, ao, ap, aq, ar, D, n, as, at, au, av, aw int32
	var ax, E, d, ay, az, aA, aB, aC, F, aD, aE, aF, aG, G, g, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, H, e, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, I, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var J, s, ba, bb, bc, bd, be, K, o, bf, bg, bh, bi, bj, bk, L int32
	var t, bl, bm, bn, bo, bp, N, i, bq, br, bs, bt, bu, bv, bw, bx int32
	var O, h, by, bz, bA, bB, bC, bD, bE, bF, bG, P, j, bH, bI, bJ int32
	var bK, bL, bM, bN, Q, p, bO, bP, bQ, bR, bS, bT, R, u, bU, bV int32
	var bW, bX, bY, S, v, bZ, b0, b1, b2, b3, T, k, b4, b5, b6, b7 int32
	var b8, b9, ca, U, w, cb, cc, cd, ce, cf, V, W, X, y, Y, z int32
	var Z, aa, x int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	B = Fn9352(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))) = B
	if B == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	C = Fn9352(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	D = Fn9352(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	E = Fn9352(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	G = Fn9352(m, b+60, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	H = Fn9352(m, b+56, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	I = Fn9352(m, b+52, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = I
	if I == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	J = Fn9352(m, b+48, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	K = Fn9352(m, b+44, b+80, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158]))) = K
	if K == 0 {
		goto a
	}
	o = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	L = Fn9352(m, b+40, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165])))
	N = Fn9352(m, b+36, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	O = Fn9352(m, b+32, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = O
	if O == 0 {
		goto a
	}
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	P = Fn9352(m, b+28, b+80, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	Q = Fn9352(m, b+24, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	R = Fn9352(m, b+20, b+80, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	S = Fn9352(m, b+16, b+80, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	T = Fn9352(m, b+12, b+80, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	U = Fn9352(m, b+8, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	V = Fn9352(m, b+4, b+80, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		x = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	y = 0
	if X == y {
		aa = y
		goto c
	}
	x = y
b:
	m.G0 = b + 112
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		x = A
		goto b
	}
	z = -1
	Z = Y + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		x = z
		goto b
	}
	aa = z
	goto c
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a6, b, D, E, F, X, G, Y, H, Z, I, aa, J, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, h, bb, K, bc, L, bd, N, be, l, af int32
	var O, P, ag, Q, ah, R, ai, S, aj, bf, ak, bg, al, i, bh, am int32
	var an, bi, bj, bk, e, ao, n, T, U, V, W, ap, bl, aq, ar, d int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, o, bp, bq int32
	var aB, br, p, aC, aD, j, aE, aF, aG, aH, aI, aJ, f, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, v, w, bs, bt int32
	var bu, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, B, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, g int64
	_, _, _, _ = bh, bk, bm, bu
	C = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	D = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == C {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 15592
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = i + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+94797, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a4 = m.G1
	Fn9582(m, a4+15558, 79, a4+3834)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 15592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+94797, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[206])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[207])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bl != 56 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[207]))) = ar
	d = *(*int32)(unsafe.Add(a, uint32(aq+919188+ar<<2)+908))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bm = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
J:
	bo = m.G2
	o = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	p = Fn9691(m, bp, bo+5265, bq, c, aB, aB, br)
	a = m.M
	if p == 0 {
		j = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		f = p
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto w
	}
	f = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = f
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto c
p:
	switch l2 + -4 {
	case 0:
		O = C
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn9680(m, l3, l1+l2<<2, b+64, b+96, l2, E, a7+15592)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		h = ac
		goto L
	}
	a9 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	h = ae
L:
	if 3 < uint32(l2) {
		e = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	v = l2
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto s
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto t
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto u
N:
	K = l2 + 1
	if K == 4 {
		e = h
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bc == 0 {
		v = K
		goto d
	}
	L = l2 + 2
	if L == 4 {
		e = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bd == 0 {
		v = L
		goto d
	}
	N = l2 + 3
	if N == 4 {
		e = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if be == 0 {
		v = N
		goto d
	}
	e = h
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if O != 0 {
		e = O
		goto a
	}
	bf = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	e = al
	goto a
K:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	O = l
	goto x
A:
	am = i + 7675
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	f = aJ
	goto e
k:
	aE = m.G1
	Fn9582(m, aE+15558, 79, aE+3834)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		f = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 0
	if aG != 0 {
		f = aH
		goto e
	}
	aI = j
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto k
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, C, a3, n, D, U, a4, a5, E, V, F, G, H, W, X int32
	var I, Y, J, a6, Z, aa, a7, a8, K, ab, L, ac, a9, ad, ba, bb int32
	var ae, bc, af, bd, ag, o, ah, be, ai, bf, aj, p, ak, bg, al, bh int32
	var am, q, an, ao, N, O, bi, ap, aq, P, f, g, bj, bk, bl, bm int32
	var ar, Q, as, bn, h, bo, at, bp, au, bq, r, d, s, t, br, av int32
	var i, bs, aw, bt, u, bu, bv, bw, bx, c, R, ax, S, by, e, ay int32
	var bz, bA, az, aA, aB, aC, aD, aE, aF, T, aG, aH, aI, aJ, j, aK int32
	var aL, aM, aN, v, aO, aP, w, aQ, aR, k, x, bB, bC, bD, y, aS int32
	var aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, l int32
	var a1, bE, bF int64
	_, _ = bw, bD
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	C = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+94797, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a0 = m.G1
	Fn9972(m, a0+64595, 359, a0+3962)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+94797, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
m:
	if c == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		S = R
		goto y
	}
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	S = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[215])))
	if e == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
A:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[216])))
	az = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if az == 0 {
		goto a
	}
	j = az
B:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		l = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		l = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto e
C:
	bx = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	c = bx
	goto m
f:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[217])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto C
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	c = bt
	goto m
k:
	if l2 != 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h < 1073741824 {
		goto E
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
F:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
s:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	d = r
	s = r
	t = r
	goto f
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&4 == 0 {
		goto G
	}
	E = l2 << 2
	V = l1 + E
	F = b + 64 + E
	G = 0
H:
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto I
	}
	I = b + 96 + E
	Y = X
	J = F + 4
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 == W {
		goto K
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa != 0 {
		I = I + Z
		Y = aa
		J = J + Z
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a7 = m.G1
	a8 = Fn10019(m, W, b+64, F, b+124, a7+64728)
	a = m.M
	switch a8 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto L
	}
t:
	ad = G + 1
	if ad != n {
		G = ad
		goto H
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		o = ae
		goto N
	}
	bc = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < af {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	o = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		p = ah
		goto P
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	p = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		q = ak
		goto R
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto S
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	q = am
R:
	if 0 < l2 {
		d = o
		s = q
		t = p
		goto f
	}
	an = (1 - l2) & 3
	if an == 0 {
		P = l2
		goto T
	}
	ao = an
	N = b + 96 + l2<<2
	O = l2
U:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if bi == 0 {
		k = O
		goto b
	}
	ap = O + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		N = N + 4
		O = ap
		goto U
	}
	P = ap
T:
	if uint32(l2+2) < 3 {
		d = o
		s = q
		t = p
		goto f
	}
	f = b + 96 + P<<2
	g = P
V:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		k = g
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bk != 0 {
		goto W
	}
	k = g + 1
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
G:
	ba = m.G1
	bb = Fn10020(m, l3, b+64, b+96, l2, n, ba+64728, 1)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto M
L:
	L = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a9<<2))) = L
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	goto t
W:
	bl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bm == 0 {
		goto x
	}
	ar = g + 4
	if ar != 1 {
		f = f + 16
		g = ar
		goto V
	}
	d = o
	s = q
	t = p
	goto f
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if 1073741821 < h {
		goto s
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = h + 3
	goto s
E:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if h != 1073741823 {
		goto aa
	}
	goto F
a:
	aJ = m.G1
	Fn9972(m, aJ+64595, 367, aJ+3962)
	a = m.M
	j = 0
	goto B
z:
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aH = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ab:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 7248
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn10076(m, a0+35049, 293, a0+4010)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+94797, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn10123(m, ab, b+64, F, b+124, a6+35087)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[221])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn10124(m, l3, b+64, b+96, l2, i, a9+35087, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[221])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[221])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 7675
	goto y
z:
	aP = 2
	goto A
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 7248
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn10076(m, a0+34646, 312, a0+4010)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+94797, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn10123(m, ab, b+64, F, b+124, a6+34684)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[221])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn10124(m, l3, b+64, b+96, l2, i, a9+34684, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[221])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[221])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 7675
	goto y
z:
	aP = 2
	goto A
}
func Fn10310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+94797, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn10200(m, a1+71102, 248, a1+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+94797, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+45664)
	a = m.M
a:
	aJ = m.G1
	Fn10200(m, aJ+71102, 254, aJ+1213)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+74495)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[225])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[225])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[225])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7675
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[226])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[227])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[228])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[229])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+94797, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn10200(m, a1+71166, 311, a1+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+94797, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+45664)
	a = m.M
a:
	aJ = m.G1
	Fn10200(m, aJ+71166, 317, aJ+1213)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+74495)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[225])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[225])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[225])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7675
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[226])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[227])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[228])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[229])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+94797, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn10200(m, a1+73886, 586, a1+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+94797, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+45664)
	a = m.M
a:
	aJ = m.G1
	Fn10200(m, aJ+73886, 592, aJ+1213)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+74495)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[225])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[225])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[225])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7675
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[226])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[227])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[228])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[229])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, bI, b, bJ, am, an, aF, bK, bL, p, O, bM, bN, bO, P, aG int32
	var z, aH, j, aI, Q, bP, bQ, bR, aJ, aK, bS, aL, bT, aM, bU, bV int32
	var f, aN, aO, bW, bX, aP, aQ, aR, R, bY, aS, aT, aU, bZ, ao, S int32
	var T, U, aV, V, c, A, aW, h, i, k, b0, b1, aX, b2, ap, aY int32
	var aq, aZ, a0, ar, as, a1, a2, b3, b4, b5, a3, a4, a5, a6, W, g int32
	var a7, a8, b6, a9, b7, ba, b8, b9, d, bb, ca, cb, bc, bd, be, bf int32
	var X, cc, bg, cd, Y, Z, at, aa, bh, e, ab, B, l, q, ce, cf int32
	var bi, cg, au, bj, av, bk, aw, bl, ax, bm, bn, ch, ci, cj, bo, bp int32
	var ac, bq, br, bs, ck, ay, C, az, aA, aB, aC, bt, bu, ad, ae, af int32
	var ag, ah, D, E, F, G, H, bv, bw, r, s, t, u, bx, by, I int32
	var J, K, bz, cl, aD, ai, aj, ak, bA, v, w, x, y, bB, bC, bD int32
	var bE, n, o, al, bF, bG, bH, L, N int32
	var cm int64
	_, _ = bO, bR
	aE = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	bJ = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == aE {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 24184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 95378
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, Q+94797, b)
	a = m.M
a:
	bH = m.G1
	Fn10504(m, bH+24066, 58, bH+3078)
	a = m.M
	L = b
	N = 0
c:
	m.G0 = L + 80
	return N
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if al == 0 {
		L = n
		N = o
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		L = n
		N = o
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		L = n
		N = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	L = n
	N = o
	goto c
E:
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[231])))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto F
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, z, aL)
	a = m.M
	f = bU
G:
	if f != 0 {
		goto H
	}
	aN = 0
	I = aN
	J = aN
	K = 67
d:
	bz = m.G1
	Fn10504(m, bz+24066, K, bz+3078)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = cl
	ai = I
	aj = J
	ak = 0
I:
	if 1073741823 < aD {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	bA = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = ai
	w = b
	x = aj
	y = ak
g:
	if v == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if x == 0 {
		n = w
		o = y
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		n = w
		o = y
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		n = w
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	goto b
J:
	if p == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	aH = 0
	j = m.Env.PySet_New(m, aH)
	a = m.M
	if j != 0 {
		goto E
	}
	aI = m.G1
	Fn10504(m, aI+24066, 65, aI+3078)
	a = m.M
	n = b
	o = aH
	goto b
r:
	if l2 != 1 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	z = P
	goto i
s:
	bK = m.G1
	bL = Fn10550(m, l3, l1+l2<<2, b+64, b+76, l2, am, bK+24184)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto J
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 24184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 95378
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, O+94797, b+32)
	a = m.M
	goto a
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto s
F:
	bV = m.Env.PyObject_GetAttr(m, z, aL)
	a = m.M
	f = bV
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G30
	if aO == bW {
		goto M
	}
	bX = m.G31
	if aO != bX {
		goto N
	}
M:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto O
	}
	V = 0
	c = f
	A = 0
j:
	aW = 0
	h = aW
	i = aW
	k = V
k:
	if A != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G30
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 != b1 {
		goto Q
	}
	if aX <= k {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b2+k<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aY < 1073741824 {
		a0 = aY
		ar = ap
		goto t
	}
	as = ap
u:
	W = k + 1
	g = as
R:
	if h == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	b6 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[232])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ba == 0 {
		goto S
	}
	b8 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, g, a9)
	a = m.M
	d = b8
T:
	if d != 0 {
		goto U
	}
	D = 0
	E = g
	F = i
	G = 68
	H = c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = D
	s = E
	t = F
	u = G
m:
	if r == 0 {
		I = s
		J = t
		K = u
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		I = s
		J = t
		K = u
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		I = s
		J = t
		K = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	goto d
n:
	if ah == 0 {
		r = ad
		s = ae
		t = af
		u = ag
		goto m
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto v
o:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ad = ay
	ae = aC
	af = az
	ag = aA
	ah = aB
	goto n
x:
	if 1073741823 < ao {
		V = S
		c = T
		A = U
		goto j
	}
	aV = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		V = S
		c = T
		A = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	c = T
	A = U
	goto j
N:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto V
	}
	aT = 0
W:
	aU = 0
	ay = 0
	C = f
	az = aU
	aA = 67
	aB = aT
	aC = aU
	goto o
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 0
	ao = aQ
	S = aR
	T = f
	U = aR
	goto x
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = bZ
	S = -1
	T = R
	U = aS
	goto x
V:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aS != 0 {
		goto X
	}
	aT = R
	goto W
Y:
	ad = e
	ae = g
	af = ac
	ag = 69
	ah = c
	goto n
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 <= 1073741823 {
		goto Z
	}
	v = h
	w = b
	x = i
	y = j
	goto g
P:
	a1 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a1 != 0 {
		W = k
		g = a1
		goto R
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn10556(m, a2, b4)
	a = m.M
	if b5 != 0 {
		goto aa
	}
	D = 0
	E = h
	F = i
	G = 67
	H = c
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	as = ar
	goto u
Q:
	if aX <= k {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		as = aq
		goto u
	}
	a0 = aZ
	ar = aq
	goto t
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
Z:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	aD = a6
	ai = h
	aj = i
	ak = j
	goto I
S:
	b9 = m.Env.PyObject_GetAttr(m, g, a9)
	a = m.M
	d = b9
	goto T
U:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G30
	if bb == ca {
		goto ab
	}
	cb = m.G31
	if bb != cb {
		goto ac
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto ad
	}
	e = d
	ab = 0
	B = 0
p:
	l = i
	q = ab
ae:
	if B != 0 {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G30
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ce != cf {
		goto ag
	}
	if bi <= q {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cg+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	if bj < 1073741824 {
		aw = au
		bl = bj
		goto z
	}
	ax = au
A:
	ac = ax
	bq = q + 1
ah:
	if l == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ck = m.Env.PySet_Add(m, j, ac)
	a = m.M
	if ck != -1 {
		l = ac
		q = bq
		goto ae
	}
	goto Y
B:
	if 1073741823 < at {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	bh = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = Y
	ab = Z
	B = aa
	goto p
ac:
	bf = 68
	X = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if X != 0 {
		goto ai
	}
	ay = 0
	C = d
	az = i
	aA = bf
	aB = c
	aC = g
	goto o
ad:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = 0
	Y = d
	Z = be
	at = bd
	aa = be
	goto B
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if bg == 0 {
		ay = X
		C = d
		az = i
		aA = bf
		aB = c
		aC = g
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = X
	Z = -1
	at = cd
	aa = bg
	goto B
f:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		h = g
		i = l
		k = W
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		h = g
		i = l
		k = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	i = l
	k = W
	goto k
af:
	bm = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bm != 0 {
		ac = bm
		bq = q
		goto ah
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto f
	}
	ch = m.G25
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn10556(m, bn, ci)
	a = m.M
	if cj != 0 {
		goto aj
	}
	ad = e
	ae = g
	af = l
	ag = 68
	ah = c
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	ax = aw
	goto A
ag:
	if bi <= q {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		ax = av
		goto A
	}
	aw = av
	bl = bk
	goto z
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
}
func Fn11901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, a9, ah, K, ai int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 58725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+94797, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn11778(m, aI+58716, 31, aI+2537)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 58725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+94797, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G33
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G33
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G12
	if base.F64_le(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn11892(m, l3, U, b+56, E, b+72, l2, r, aQ+58725, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn11892(m, l3, U, b+56, B, b+72, l2, r, aL+58725, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G11
	f = bL
	goto e
q:
	bK = m.G12
	if ay < 1 {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G12
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn11778(m, aw+58716, 33, aw+2537)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(1))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G36
	if k != bB {
		goto c
	}
	bC = m.G12
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G36
	if au != bD {
		goto M
	}
	bE = Fn11903(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G36
	if ar != bz {
		goto c
	}
	bA = Fn11902(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G11
	d = by
	goto a
y:
	a6 = m.G34
	if k != a6 {
		goto O
	}
	a7 = m.G12
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G34
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G12
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G34
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G12
	if base.F64_le(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G12
	if base.F64_le(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G12
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	d = a4
	goto a
V:
	a5 = m.G12
	if af == 0 {
		d = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bj = m.G20
	if k != bj {
		goto W
	}
	bk = m.G12
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G20
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G11
	bp = m.G12
	if ap < 1 {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G33
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G12
	if base.F64_ge(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	a9 = m.G12
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		f = a9
		goto e
	}
	if uint32(K) < uint32(ai) {
		goto p
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G12
	if base.F64_ge(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	bh = m.G12
	if 1 < uint32(ao) {
		d = bh
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ac:
	if ao == 0 {
		goto b
	}
	bi = m.G12
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = bi
	goto a
W:
	bq = m.G35
	if k != bq {
		goto L
	}
	br = m.G12
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G35
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G12
	if t != 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G12
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 1 {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G35
	if au != bF {
		goto c
	}
	bG = Fn11904(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn11913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, ah, K, ai, a9 int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+94797, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn11778(m, aI+59874, 43, aI+2537)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 59883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+94797, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G33
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G33
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G12
	if base.F64_ge(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn11892(m, l3, U, b+56, E, b+72, l2, r, aQ+59883, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn11892(m, l3, U, b+56, B, b+72, l2, r, aL+59883, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G11
	f = bL
	goto e
q:
	bK = m.G12
	if -1 < ay {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G12
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn11778(m, aw+59874, 45, aw+2537)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G36
	if k != bB {
		goto c
	}
	bC = m.G12
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G36
	if au != bD {
		goto M
	}
	bE = Fn11915(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G36
	if ar != bz {
		goto c
	}
	bA = Fn11914(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G11
	d = by
	goto a
y:
	a6 = m.G34
	if k != a6 {
		goto O
	}
	a7 = m.G12
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G34
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G12
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G34
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G12
	if base.F64_ge(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G12
	if base.F64_ge(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	a4 = m.G12
	if 1 < uint32(af) {
		d = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
V:
	if af == 0 {
		goto b
	}
	a5 = m.G12
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = a5
	goto a
O:
	bj = m.G20
	if k != bj {
		goto W
	}
	bk = m.G12
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G20
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G11
	bp = m.G12
	if -1 < ap {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G33
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G12
	if base.F64_le(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto p
	}
	a9 = m.G12
	if uint32(K) < uint32(ai) {
		f = a9
		goto e
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G12
	if base.F64_le(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ao) {
		goto b
	}
	bh = m.G12
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		d = bh
		goto a
	}
	goto c
ac:
	bi = m.G12
	if ao == 0 {
		d = bi
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bq = m.G35
	if k != bq {
		goto L
	}
	br = m.G12
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G35
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G12
	if t == 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G12
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if -1 < at {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G35
	if au != bF {
		goto c
	}
	bG = Fn11916(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn11981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+94797, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn11778(m, a7+77392, 271, a7+2537)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 272
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn11753(m, j)
	a = m.M
	Fn11753(m, k)
	a = m.M
	Fn11753(m, l)
	a = m.M
	Fn11753(m, n)
	a = m.M
	Fn11753(m, i)
	a = m.M
	a3 = m.G1
	Fn11778(m, a3+77392, o, a3+2537)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[236])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn11892(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+77959, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+94797, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[237])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[238])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G20
	if bs == bt {
		c = z
		goto H
	}
	an = Fn11982(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[236])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 273
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[239])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[238])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G20
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn11982(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[240])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[241])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 274
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+64208, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[242])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 274
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[243])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12646)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[244])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+45831)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn11983(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 272
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn11990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+94797, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn11778(m, a7+77421, 302, a7+2537)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 303
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn11753(m, j)
	a = m.M
	Fn11753(m, k)
	a = m.M
	Fn11753(m, l)
	a = m.M
	Fn11753(m, n)
	a = m.M
	Fn11753(m, i)
	a = m.M
	a3 = m.G1
	Fn11778(m, a3+77421, o, a3+2537)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[236])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn11892(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+77959, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+94797, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[237])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[238])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G20
	if bs == bt {
		c = z
		goto H
	}
	an = Fn11982(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[236])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 304
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[248])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[238])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G20
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn11982(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[240])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[241])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 305
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+64208, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[249])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 305
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[243])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12646)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[244])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+45831)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn11983(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 303
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
