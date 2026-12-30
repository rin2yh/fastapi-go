//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p125"
	"unsafe"
)

func Fn801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+80550)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn778(m, P, d+12, -2147483647)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+10303)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, p, J, x, K, y, L, aD, aE, z, N, A, O int32
	var q, aF, aG, aH, aI, aJ, P, B, C, Q, aK, R, S, D, e, f int32
	var aL, aM, aN, aO, T, i, aP, aQ, U, V, aR, E, aS, j, W, X int32
	var aT, aU, aV, Y, c, aW, Z, aX, aa, aY, aZ, d, r, ab, a0, a1 int32
	var F, G, ac, ad, ae, af, k, ag, ah, g, H, l, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, h, s, as, at, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+104287, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aA = m.G1
	Fn1222(m, aA+52554, 188, aA+1806)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104287, b+32)
	a = m.M
	goto c
v:
	n = e + 2
	goto b
w:
	n = e + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G47
	if aP != aQ {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		h = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	h = i
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto y
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
z:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto z
	}
	D = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL == 0 {
		n = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 0 {
		goto B
	}
	n = e + 1
	goto b
s:
	aI = m.G1
	aJ = Fn1434(m, l3, J, b+56, b+72, l2, p, aI+52982)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aD = m.G1
	aE = Fn1434(m, l3, J, b+56, b+72, l2, p, aD+52982)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
B:
	aN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aO == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto A
	}
	goto f
x:
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
n:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto H
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aY
I:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < r {
		goto o
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G21
	if a0 == a1 {
		goto K
	}
	k = d
	ag = -2147483648
	ah = b + 60
	g = 0
L:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn1211(m, k, ah, ag, H)
	a = m.M
	if g == H {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto a
	}
	am = 0
	Fn1263(m, l, am, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao == 0 {
		aq = l
		goto q
	}
a:
	ar = m.G1
	Fn1222(m, ar+52554, 196, ar+1806)
	a = m.M
	h = 0
	goto l
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, X, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn1225(m, E)
	a = m.M
	if Y == 0 {
		goto a
	}
	c = Y
	goto n
H:
	aZ = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aZ
	goto I
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
J:
	if 1073741823 < r {
		goto a
	}
	ap = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	aq = c
	goto q
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = F
	ag = 1
	ah = b + 56
	g = G
	goto L
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, N, v, aK, aL, aM, aN, O, w, aO, P, aP, aQ, d int32
	var e, f, aR, aS, aT, aU, Q, x, R, aV, y, aW, g, S, T, aX int32
	var aY, aZ, U, z, V, a0, A, a1, h, W, X, a2, a3, a4, Y, B int32
	var Z, a5, C, a6, i, aa, ab, a7, a8, a9, ac, D, ad, ba, E, bb int32
	var j, ae, af, bc, bd, be, ag, ah, ai, aj, F, l, ak, al, G, n int32
	var am, an, H, o, ao, ap, I, p, aq, ar, as, at, au, bf, av, bg int32
	var J, bh, q, aw, ax, bi, bj, bk, ay, bl, K, bm, r, az, aA, bn int32
	var bo, bp, aB, L, aC, k, s, aD, aE, b, c, t, bq, aF, u, aG int32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aH {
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
		goto y
	default:
		aG = 0
	}
z:
	return aG
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	aG = u
	goto z
a:
	t = 0
	Fn1174(m, t)
	a = m.M
	Fn1174(m, c)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bq == t {
		u = t
		goto b
	}
	aF = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, aF+84134, b, aF+1806)
	a = m.M
	u = t
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	if as == 0 {
		goto A
	}
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, av, J, bh)
	a = m.M
	if q == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= aw {
		k = q
		goto c
	}
	L = q
	aC = aw
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	k = L
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return I
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return H
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return G
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return F
y:
	if l2 != 0 {
		goto D
	}
	b = 370
	c = 0
	goto a
x:
	D = 0
	if l2 != 0 {
		goto E
	}
	b = 369
	c = D
	goto a
w:
	B = 0
	if l2 != 0 {
		goto F
	}
	b = 368
	c = B
	goto a
v:
	z = 0
	if l2 != 0 {
		goto G
	}
	b = 367
	c = z
	goto a
u:
	x = 0
	if l2 != 0 {
		goto H
	}
	b = 366
	c = x
	goto a
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = m.G5
	if l2 == aJ {
		goto I
	}
	N = 364
	v = 0
	if l2 == v {
		b = N
		c = v
		goto a
	}
	aK = m.G1
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+27013)
	a = m.M
	b = N
	c = v
	goto a
I:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	w = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if P == 0 {
		goto J
	}
	aP = m.T0[P].(func(*base.Module, int32, int32) int32)(m, w, O)
	a = m.M
	d = aP
K:
	e = 366
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aR = m.G9
	if d == aR {
		goto o
	}
	aS = m.G10
	if d == aS {
		goto o
	}
	aT = m.G5
	if d != aT {
		goto L
	}
o:
	aU = m.G9
	as = base.B2i32(d == aU)
	goto m
J:
	aQ = m.Env.PyObject_GetAttr(m, w, O)
	a = m.M
	d = aQ
	goto K
L:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Q {
		as = Q
		goto m
	}
	b = e
	c = d
	goto a
H:
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aV, y, aW)
	a = m.M
	if g == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		I = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	I = g
	goto e
M:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto p
	}
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, T, aY)
	a = m.M
	if aZ != 0 {
		goto N
	}
	b = 367
	c = x
	goto a
p:
	U = Fn1225(m, y)
	a = m.M
	if U != 0 {
		I = U
		goto e
	}
	b = 367
	c = x
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a0, A, a1)
	a = m.M
	if h == 0 {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		H = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	H = h
	goto g
O:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, X, a3)
	a = m.M
	if a4 != 0 {
		goto P
	}
	b = 368
	c = z
	goto a
q:
	Y = Fn1225(m, A)
	a = m.M
	if Y != 0 {
		H = Y
		goto g
	}
	b = 368
	c = z
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
F:
	Z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if i == 0 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		G = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	G = i
	goto i
Q:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ab, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	b = 369
	c = B
	goto a
r:
	ac = Fn1225(m, C)
	a = m.M
	if ac != 0 {
		G = ac
		goto i
	}
	b = 369
	c = B
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, E, bb)
	a = m.M
	if j == 0 {
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		F = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	F = j
	goto k
S:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, af, bd)
	a = m.M
	if be != 0 {
		goto T
	}
	b = 370
	c = D
	goto a
s:
	ag = Fn1225(m, E)
	a = m.M
	if ag != 0 {
		F = ag
		goto k
	}
	b = 370
	c = D
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
D:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		u = ah
		goto b
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	u = aj
	goto b
A:
	bl = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, av, K, bm)
	a = m.M
	if r == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az < 1073741824 {
		L = r
		aC = az
		goto C
	}
	k = r
	goto c
B:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto V
	}
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ax, bj)
	a = m.M
	if bk == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ay = Fn1225(m, J)
	a = m.M
	if ay == 0 {
		b = e
		c = f
		goto a
	}
	k = ay
	goto c
U:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto W
	}
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, aA, bo)
	a = m.M
	if bp == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aB = Fn1225(m, K)
	a = m.M
	if aB == 0 {
		b = e
		c = f
		goto a
	}
	k = aB
	goto c
}
func Fn1612(m *base.Module) int32 {
	a := m.M
	var ae, b, q, af, r, g, ag, ah, s, d, ai, aj, ak, al, t, u int32
	var am, v, w, an, x, y, h, ao, ap, z, A, aq, B, C, ar, D int32
	var E, as, at, F, i, au, av, G, j, aw, H, e, ax, ay, az, I int32
	var k, aA, aB, J, K, aC, L, l, aD, aE, N, O, aF, P, n, aG int32
	var aH, Q, o, aI, aJ, R, f, aK, aL, aM, S, p, aN, aO, T, U int32
	var V, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, W, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, X, Y, bk, Z, aa, ab, bl, ac, ad int32
	var bm, bn, bo, bp, bq int64
	ae = m.G0
	b = ae - 160
	m.G0 = b
	q = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	t = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, an, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	D = m.G5
	E = m.Env.PySlice_New(m, ar, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31]))) = E
	if E == 0 {
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = m.G1
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bm, int64(32))
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55]))) = V
	if V == 0 {
		goto a
	}
	c = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	bo = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	bp = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	X = m.Env.PyTuple_FromArray(m, b, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, bk, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94]))) = ac
	if ac != 0 {
		ad = 0
		goto b
	}
a:
	ad = -1
b:
	m.G0 = b + 160
	return ad
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, y, aw, ax, i, q, ay, az, aA, r int32
	var E, g, F, G, aB, aC, c, H, I, aD, aE, aF, aG, s, aH, aI int32
	var aJ, J, K, L, N, j, O, P, aK, z, aL, l, Q, R, aM, aN int32
	var aO, S, d, aP, T, aQ, U, aR, aS, h, t, V, aT, aU, A, B int32
	var W, X, Y, Z, n, aa, k, ab, ac, e, ad, ae, af, ag, aV, aW int32
	var aX, aY, ah, ai, aj, ak, aZ, a0, o, al, u, am, an, ao, ap, aq int32
	var f, v, ar, as, at, p int32
	var a1 int64
	_, _ = aA, aJ
	C = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	av = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 32983
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+104287, b)
	a = m.M
c:
	at = m.G1
	Fn1817(m, at+32965, 202, at+1609)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		p = f
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
a:
	aq = m.G1
	Fn1817(m, aq+32965, 208, aq+1609)
	a = m.M
	f = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
w:
	if 1073741823 < t {
		goto a
	}
	ao = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto a
	}
	ap = d
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an == 0 {
		ap = u
		goto i
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto x
	}
	if 1073741823 < j {
		goto l
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if l == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	d = l
m:
	aP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	h = aR
A:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	V = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = m.G21
	if aT == aU {
		goto B
	}
	n = h
	aa = b + 60
	k = 0
	ab = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ac = 0
	e = Fn1810(m, n, aa, ab, ac)
	a = m.M
	if k == ac {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		goto a
	}
	aV = m.G9
	if e == aV {
		goto p
	}
	aW = m.G10
	if e == aW {
		goto p
	}
	aX = m.G5
	if e != aX {
		goto D
	}
p:
	aY = m.G9
	ai = base.B2i32(e == aY)
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aZ = m.G9
	a0 = m.G10
	if ai != 0 {
		goto F
	}
	o = aZ
G:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
	goto b
H:
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < 0 {
		u = c
		goto j
	}
	N = L
	goto k
I:
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
J:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto r
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	aD = m.G9
	if c == aD {
		goto s
	}
	aE = m.G10
	if c == aE {
		goto s
	}
	aF = m.G5
	if c != aF {
		goto H
	}
s:
	aG = m.G9
	N = base.B2i32(c == aG)
	goto k
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto f
h:
	y = 0
	aw = m.G1
	ax = Fn1956(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aw+32983, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < y {
		goto I
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 32983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+104287, b+32)
	a = m.M
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	if 1073741823 < j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto M
	}
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, R, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	S = Fn1820(m, z)
	a = m.M
	if S != 0 {
		d = S
		goto m
	}
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	h = aS
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	n = A
	aa = b + 56
	k = B
	ab = 2
	goto C
D:
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ah < 0 {
		u = e
		goto j
	}
	ai = ah
	goto E
F:
	o = a0
	goto G
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, ay, A, B, K, C, az, aA, h, u, aB, aC, aD, v int32
	var L, e, N, aE, aF, f, aG, aH, c, q, O, P, n, aI, D, i int32
	var aJ, Q, E, w, aK, aL, aM, R, S, T, F, U, aN, j, k, l int32
	var aO, V, aP, W, aQ, aR, G, aS, aT, aU, x, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, d, aV, H, aW, aX, y, aY, aZ, r, I, ah int32
	var ai, s, aj, ak, al, am, an, ao, ap, o, p, aq, ar, as, at, g int32
	var z, au, av, aw, t int32
	var a0 int64
	_, _ = aD, aM
	J = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	ay = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == J {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, w+104287, b)
	a = m.M
a:
	aw = m.G1
	Fn1817(m, aw+43874, 301, aw+1609)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		t = g
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = g
	goto d
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		g = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = p
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto b
p:
	o = ap
	p = 0
	goto f
u:
	Fn1962(m, n, k, j, l)
	a = m.M
	ao = m.G1
	Fn1817(m, ao+43874, 305, ao+1609)
	a = m.M
	ap = 0
	goto p
e:
	an = m.G1
	Fn1817(m, an+43874, 302, an+1609)
	a = m.M
	g = 0
	goto b
v:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
q:
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	G = aQ
x:
	if G != 0 {
		goto y
	}
	aS = m.G4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn1958(m, n, aT)
	a = m.M
	if aU == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+88))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = X
	if x == X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
z:
	Fn1962(m, n, k, j, l)
	a = m.M
	d = e
A:
	aV = m.Env.PyObject_IsSubclass(m, d, c)
	a = m.M
	switch aV + 1 {
	case 0:
		s = 309
		goto c
	case 1:
		goto B
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto C
	}
	o = d
	p = d
	goto f
D:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
E:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
F:
	aN = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = F
	l = aN
	goto q
G:
	if h == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	N = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	f = Fn1805(m, aF, b+56, 1)
	a = m.M
	if f == 0 {
		goto e
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[102])))
	c = Fn1806(m, f, aH)
	a = m.M
	if c == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(n)+92))
	D = aI
H:
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	if i == 0 {
		goto I
	}
	aJ = m.G5
	if i != aJ {
		goto D
	}
I:
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Q != 0 {
		D = Q
		goto H
	}
	E = 0
	j = E
	k = E
	l = E
	goto q
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto h
n:
	C = 0
	az = m.G1
	aA = Fn1956(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, az+43892, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < C {
		goto G
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 43892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, u+104287, b+32)
	a = m.M
	goto a
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto n
w:
	aR = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	G = aR
	goto x
y:
	if k == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	d = G
	goto A
c:
	aj = m.G1
	Fn1817(m, aj+43874, s, aj+1609)
	a = m.M
	ap = d
	goto p
B:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	y = 310
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	r = Fn1810(m, aZ, b+60, -2147483647, H)
	a = m.M
	if r == H {
		s = y
		goto c
	}
	I = 0
	Fn1853(m, r, I, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		s = y
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		s = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = y
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	o = d
	p = d
	goto f
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, y, z, F, aF, aG, h, r, aH, aI, aJ, s, G int32
	var c, H, I, aK, aL, d, J, K, L, aM, aN, aO, aP, t, aQ, aR int32
	var aS, N, O, P, Q, R, S, o, aT, aU, g, aV, T, aW, U, aX int32
	var aY, f, u, V, aZ, a0, k, i, W, X, Y, Z, a1, aa, A, a2 int32
	var ab, ac, j, p, ad, ae, af, q, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, l, ax, ay, az, v, w, e int32
	var aA, B, a3, C, D, x, aB, aC, n int32
	var a4 int64
	_, _ = aJ, aS
	E = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aE = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == E {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 27783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b)
	a = m.M
b:
	aC = m.G1
	Fn2089(m, aC+27760, 448, aC+1200)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if 1073741823 < D {
		n = x
		goto c
	}
	aB = D + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		n = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = x
	goto c
a:
	aA = m.G1
	Fn2089(m, aA+27760, e, aA+1200)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B != 0 {
		goto t
	}
	n = 0
	goto c
d:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = v
	goto a
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		e = o
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	az = 450
	if ay != 0 {
		e = az
		goto a
	}
	v = az
	w = l
	goto d
u:
	l = f
	goto e
v:
	if 1073741823 < u {
		e = o
		goto a
	}
	av = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = 450
	if av == 0 {
		v = aw
		w = g
		goto d
	}
	e = aw
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at <= 1073741823 {
		goto x
	}
	l = k
	goto e
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = L
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 449
	if ar == 0 {
		v = as
		w = d
		goto d
	}
	e = as
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if Q != 0 {
		goto z
	}
	o = 450
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	g = Fn2082(m, aU)
	a = m.M
	if g == 0 {
		e = o
		goto a
	}
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto A
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	f = aX
B:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto v
	}
	if 1073741823 < u {
		goto l
	}
	V = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G21
	if aZ != a0 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
D:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
E:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
	if aa == 0 {
		goto w
	}
	ac = b + 56
	j = aa
	p = k
	ad = i
	ae = 1
F:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
G:
	q = m.Env.PyObject_Vectorcall(m, p, ac, ae, j)
	a = m.M
	Fn2065(m, ad)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q == 0 {
		e = o
		goto a
	}
	ak = 0
	Fn2126(m, q, ak, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		e = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 450
	if am == 0 {
		v = an
		w = q
		goto d
	}
	e = an
	goto a
H:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		goto y
	}
	Q = P
	goto j
I:
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
J:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	L = 449
	if d == 0 {
		e = L
		goto a
	}
	aM = m.G9
	if d == aM {
		goto q
	}
	aN = m.G10
	if d == aN {
		goto q
	}
	aO = m.G5
	if d != aO {
		goto H
	}
q:
	aP = m.G9
	Q = base.B2i32(d == aP)
	goto j
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
h:
	aF = m.G1
	aG = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, y, aF+27783)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 27783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+104287, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		n = c
		goto c
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	C = c
	D = ap
	x = c
	goto i
A:
	aY = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	f = aY
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	a2 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	if ab == A {
		goto u
	}
	ac = b + 60
	j = ab
	p = f
	ad = A
	ae = -2147483648
	goto F
x:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = B
	D = a3
	x = 0
	goto i
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, u, I, v, J, w, aB, aC, x, K, y int32
	var L, o, aD, aE, aF, z, aG, aH, N, A, B, O, aI, P, Q, C int32
	var g, h, aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U int32
	var aR, aS, aT, V, d, aU, aV, E, F, W, X, Y, Z, e, c, aa int32
	var ab, ac, aW, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, j, p, aq, ar, q, as, at, k, r, aX, aY, aZ, s, au, av int32
	var t, aw, ax, ay, l int32
	var a0 int64
	_, _ = aF, aZ
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104287, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ay = m.G1
	Fn2648(m, ay+71195, 475, ay+2613)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 71221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+104287, b+32)
	a = m.M
	goto c
u:
	k = g + 2
	goto b
v:
	k = g + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = i
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G21
	if aU == aV {
		goto x
	}
	e = d
	c = 0
	aa = b + 64 | 4
	ab = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ac = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	f = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	if f == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	ae = m.Env.PyObject_Vectorcall(m, e, aa, ab, f)
	a = m.M
	if c == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		l = j
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 56 + C<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		k = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto F
	}
	k = g + 1
	goto b
r:
	z = 0
	aG = m.G1
	aH = Fn2754(m, l3, H, b+64, z, b+56, l2, n, aG+71221, z)
	a = m.M
	if aH < z {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aB = m.G1
	aC = Fn2754(m, l3, H, b+64, w, b+56, l2, n, aB+71221, w)
	a = m.M
	if aC < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
F:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto v
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn2648(m, ap+71195, 486, ap+2613)
	a = m.M
	j = 0
	goto B
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn2664(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	d = V
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = E
	c = F
	aa = b + 64
	ab = 1
	goto y
z:
	if c == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, u, I, v, J, w, aB, aC, x, K, y int32
	var L, o, aD, aE, aF, z, aG, aH, N, A, B, O, aI, P, Q, C int32
	var g, h, aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U int32
	var aR, aS, aT, V, d, aU, aV, E, F, W, X, Y, Z, e, c, aa int32
	var ab, ac, aW, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, j, p, aq, ar, q, as, at, k, r, aX, aY, aZ, s, au, av int32
	var t, aw, ax, ay, l int32
	var a0 int64
	_, _ = aF, aZ
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104287, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ay = m.G1
	Fn2648(m, ay+70531, 4693, ay+2613)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 70557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+104287, b+32)
	a = m.M
	goto c
u:
	k = g + 2
	goto b
v:
	k = g + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[118])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = i
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G21
	if aU == aV {
		goto x
	}
	e = d
	c = 0
	aa = b + 64 | 4
	ab = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ac = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	f = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	if f == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	ae = m.Env.PyObject_Vectorcall(m, e, aa, ab, f)
	a = m.M
	if c == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		l = j
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 56 + C<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		k = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto F
	}
	k = g + 1
	goto b
r:
	z = 0
	aG = m.G1
	aH = Fn2754(m, l3, H, b+64, z, b+56, l2, n, aG+70557, z)
	a = m.M
	if aH < z {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aB = m.G1
	aC = Fn2754(m, l3, H, b+64, w, b+56, l2, n, aB+70557, w)
	a = m.M
	if aC < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
F:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto v
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn2648(m, ap+70531, 4713, ap+2613)
	a = m.M
	j = 0
	goto B
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn2664(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	d = V
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = E
	c = F
	aa = b + 64
	ab = 1
	goto y
z:
	if c == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3053(m *base.Module) int32 {
	a := m.M
	var am, b, g, an, ao, ap, q, h, aq, ar, r, i, as, at, s, j int32
	var au, av, aw, t, u, ax, v, w, x, ay, y, z, az, A, aA, B int32
	var aB, C, aC, D, aD, E, aE, F, d, aF, aG, aH, G, H, aI, I int32
	var J, aJ, K, aK, aL, L, N, aM, O, P, k, aN, aO, Q, R, aP int32
	var S, T, aQ, U, aR, V, e, aS, aT, aU, W, aV, X, aW, Y, Z int32
	var aX, aa, ab, aY, ac, l, aZ, a0, ad, n, a1, a2, ae, f, a3, a4 int32
	var af, o, a5, a6, ag, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, ah, p, bi, ai, aj, bj, ak, al int32
	var bk, bl, bm, bn int64
	am = m.G0
	b = am - 64
	m.G0 = b
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	ap = m.G5
	q = m.Env.PySlice_New(m, an, ao, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	aw = m.G5
	t = m.Env.PySlice_New(m, au, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	v = m.G5
	w = m.Env.PySlice_New(m, v, ax, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ay, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135]))) = z
	if z == 0 {
		goto a
	}
	az = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	A = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137]))) = B
	if B == 0 {
		goto a
	}
	aB = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139]))) = D
	if D == 0 {
		goto a
	}
	aD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148]))) = K
	if K == 0 {
		goto a
	}
	aK = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = m.G1
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[149]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
	O = m.G5
	P = m.Env.PySlice_New(m, aM, O, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aP, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154]))) = T
	if T == 0 {
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = W
	if W == 0 {
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[163]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165]))) = ac
	if ac == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))) = ad
	if ad == 0 {
		goto a
	}
	n = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	bk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))) = ag
	if ag == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bm
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ah = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[191]))) = ak
	if ak != 0 {
		al = 0
		goto b
	}
a:
	al = -1
b:
	m.G0 = b + 64
	return al
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, au, b, av, x, y, E, aw, ax, f, o, ay, az, aA, p, F int32
	var c, aB, G, aC, H, aD, q, aE, aF, aG, I, J, aH, g, K, aI int32
	var z, aJ, l, L, N, aK, aL, aM, O, i, P, Q, R, S, aN, T int32
	var aO, U, aP, aQ, e, r, aR, aS, h, s, V, aT, W, aU, X, aV int32
	var aW, Y, Z, aa, aX, aY, aZ, ab, a0, ac, a1, a2, j, A, a3, a4 int32
	var ad, ae, a5, af, a6, ag, a7, a8, k, ah, ai, a9, ba, bb, aj, bc int32
	var ak, bd, al, be, bf, B, am, t, u, an, ao, d, ap, C, aq, v int32
	var w, ar, as, at, n int32
	var bg int64
	_, _ = aA, aG
	D = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50157
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+104287, b)
	a = m.M
b:
	at = m.G1
	Fn3081(m, at+50075, 364, at+843)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
i:
	if g != 0 {
		goto r
	}
	d = 367
a:
	ap = m.G1
	Fn3081(m, ap+50075, d, ap+843)
	a = m.M
	C = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == C {
		n = C
		goto c
	}
	v = C
	w = aq
s:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		n = v
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		n = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = v
	goto c
t:
	aH = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	g = aH
	goto i
u:
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	aB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[193])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if H == 0 {
		goto t
	}
	aD = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = aD
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
h:
	aw = m.G1
	ax = Fn3189(m, l3, l1+l2<<2, b+64, b+76, l2, x, aw+50157)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50157
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b+32)
	a = m.M
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
r:
	K = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if l == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		i = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	i = l
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if g != i {
		goto d
	}
	aN = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[197])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if U == 0 {
		goto y
	}
	aP = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aP
z:
	r = 368
	if e == 0 {
		d = r
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[198])))
	h = m.Env.PyBytes_Join(m, aS, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto A
	}
	if 1073741823 < s {
		goto m
	}
	V = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[193])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if X == 0 {
		goto B
	}
	aV = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, h)
	a = m.M
	Y = aV
C:
	if 0 <= Y {
		goto D
	}
	t = h
	u = 368
E:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		d = u
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = u
	goto a
x:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto F
	}
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, N, aL)
	a = m.M
	if aM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn3084(m, z)
	a = m.M
	if O != 0 {
		i = O
		goto j
	}
G:
	t = g
	u = 367
	goto E
A:
	if 1073741823 < s {
		d = r
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = r
	goto a
d:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
	if aY == 0 {
		goto f
	}
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[193])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto H
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	j = a1
I:
	A = 370
	if j == 0 {
		d = A
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if a4&134217728 != 0 {
		goto f
	}
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[193])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto J
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	k = a7
K:
	if k == 0 {
		d = A
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = m.G5
	if k == a9 {
		goto f
	}
	ba = m.G40
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aj = 0
	Fn3118(m, bb, aj, aj)
	a = m.M
	d = A
	goto a
y:
	aQ = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = aQ
	goto z
B:
	aW = m.Env.PyObject_SetAttr(m, c, W, h)
	a = m.M
	Y = aW
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
f:
	bc = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[193])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if al == 0 {
		goto L
	}
	be = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = be
M:
	if B != 0 {
		v = B
		w = c
		goto s
	}
	d = 371
	goto a
H:
	a2 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	j = a2
	goto I
J:
	a8 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	k = a8
	goto K
L:
	bf = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = bf
	goto M
}
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, n, H, v, I, w, J, aD, aE, x, K, y, L int32
	var o, aF, aG, aH, aI, aJ, N, z, A, O, aK, P, Q, B, d, e int32
	var aL, aM, aN, aO, R, S, aP, C, aQ, D, aR, i, T, U, aS, aT int32
	var aU, V, c, aV, W, aW, X, aX, aY, f, aZ, a0, E, F, Y, Z int32
	var aa, ab, j, g, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, h, q, as, at, r, au, av, k, s, a1, a2 int32
	var a3, t, aw, ax, u, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+104287, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aA = m.G1
	Fn3370(m, aA+5001, 292, aA+2398)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+104287, b+32)
	a = m.M
	goto c
v:
	k = d + 2
	goto b
w:
	k = d + 3
	goto b
f:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[202])))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, D, aR)
	a = m.M
	if i == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[203])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if X == 0 {
		goto y
	}
	aX = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	f = aX
z:
	if f == 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G21
	if aZ == a0 {
		goto B
	}
	j = c
	g = 0
	ac = b + 68
	ad = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	p = Fn3384(m, j, ac, ad)
	a = m.M
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		h = am
		goto p
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	h = ao
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto D
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
E:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		k = z
		goto b
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto E
	}
	B = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = B
	e = b + 56 + B<<2
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL == 0 {
		k = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aM != 0 {
		goto G
	}
	k = d + 1
	goto b
s:
	aI = m.G1
	aJ = Fn3425(m, l3, H, b+64, b+56, l2, n, aI+5059)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aD = m.G1
	aE = Fn3425(m, l3, H, b+64, b+56, l2, n, aD+5059)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
G:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aO == 0 {
		goto w
	}
	R = d + 4
	if R != 2 {
		d = R
		e = e + 16
		goto F
	}
	goto f
a:
	ar = m.G1
	Fn3370(m, ar+5001, 293, ar+2398)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn3389(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aY = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	f = aY
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = E
	g = F
	ac = b + 64
	ad = 3
	goto C
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, p, H, y, I, z, J, aB, K, aC, A, L, B int32
	var N, q, aD, aE, aF, aG, O, aH, P, C, D, Q, aI, R, S, E int32
	var g, h, aJ, aK, aL, aM, T, e, U, c, F, aN, aO, f, V, W int32
	var X, aP, aQ, Y, r, Z, aa, ab, ac, d, ad, ae, aR, aS, s, af int32
	var ag, ah, ai, aj, ak, i, j, al, k, l, am, an, ao, ap, t, aq int32
	var ar, u, as, at, n, v, aT, aU, aV, w, au, av, x, aw, ax, ay int32
	var o int32
	var aW int64
	_, _ = aF, aV
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 14040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+104287, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn3622(m, ay+14026, 245, ay+2194)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21920
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+104287, b+32)
	a = m.M
	goto b
v:
	n = g + 2
	goto a
w:
	n = g + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), F)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f != 0 {
		goto y
	}
	i = F
	j = 248
f:
	al = m.G1
	Fn3622(m, al+14026, j, al+2194)
	a = m.M
	k = 0
	l = i
z:
	if f == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		o = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto d
n:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		n = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		n = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto D
	}
	n = g + 1
	goto a
s:
	aG = m.G1
	O = 0
	aH = Fn3708(m, l3, H, b+56, b+72, l2, p, aG+14040, O)
	a = m.M
	if aH < O {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aB = m.G1
	K = 0
	aC = Fn3708(m, l3, H, b+56, b+72, l2, p, aB+14040, K)
	a = m.M
	if aC < K {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
D:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto w
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto C
	}
	goto e
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = 0
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if r == 0 {
		i = Y
		j = 249
		goto f
	}
	ab = 250
	ac = Fn3742(m, r, e)
	a = m.M
	if !(0 <= ac) {
		i = r
		j = ab
		goto f
	}
	d = r
	ad = ac
J:
	if ad == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if s != 0 {
		goto M
	}
	i = d
	j = 251
	goto f
K:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
N:
	k = d
	l = d
	goto z
q:
	i = s
	j = ab
	goto f
M:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aj = Fn3742(m, s, e)
	a = m.M
	if 0 <= aj {
		d = s
		ad = aj
		goto J
	}
	goto q
	goto q
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, u, F, v, G, aw, H, ax, w, I, x int32
	var J, o, ay, az, aA, aB, K, aC, L, y, z, N, aD, O, P, A int32
	var f, g, aE, aF, aG, aH, Q, c, e, R, S, aI, aJ, T, B, U int32
	var V, W, aK, aL, aM, aN, aO, aP, aQ, aR, i, h, aS, aT, d, X int32
	var Y, Z, aa, ab, ac, aU, aV, ad, ae, C, af, ag, ah, ai, aj, ak int32
	var j, p, al, am, q, an, ao, k, r, aW, aX, aY, s, ap, aq, t int32
	var ar, as, at, l int32
	var aZ int64
	var a0 float64
	_, _ = aA, aY
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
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
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	at = m.G1
	Fn3622(m, at+18960, 287, at+2194)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 18974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+104287, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto a
u:
	k = f + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G28
	aJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[208])))
	if S != aI {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&1 == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		h = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	h = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aT, b+64, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if d == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ac = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ad = m.Env.PyObject_VectorcallMethod(m, aV, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto i
	}
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ag = C
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af
z:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if ad == 0 {
		goto b
	}
	j = ad
A:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto B
	}
	y = l2
	z = b + 56 + l2<<2
	N = L
C:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		k = y
		goto a
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto C
	}
	A = O
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 56 + A<<2
D:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		k = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto E
	}
	k = f + 1
	goto a
q:
	aB = m.G1
	K = 0
	aC = Fn3708(m, l3, E, b+64, b+56, l2, n, aB+18974, K)
	a = m.M
	if aC < K {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aw = m.G1
	H = 0
	ax = Fn3708(m, l3, E, b+64, b+56, l2, n, aw+18974, H)
	a = m.M
	if ax < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
E:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto u
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto D
	}
	goto f
b:
	ak = m.G1
	Fn3622(m, ak+18960, 289, ak+2194)
	a = m.M
	j = 0
	goto A
J:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	if i == 0 {
		goto J
	}
	h = i
	goto m
w:
	aP = m.G29
	if S != aP {
		goto K
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aQ = m.Env.PyFloat_FromDouble(m, base.F64_mul(a0, float64(8)))
	a = m.M
	i = aQ
	goto g
x:
	if B&-8 != 8 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&2 != 0 {
		goto M
	}
	W = V
N:
	aK = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(W)<<3)
	a = m.M
	i = aK
	goto g
L:
	aL = m.G28
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	i = aO
	goto g
M:
	W = 0 - V
	goto N
K:
	aR = m.Env.PyNumber_Multiply(m, c, T)
	a = m.M
	i = aR
	goto g
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, w, x, E, aA, F, aB, h, p, aC, aD, aE, q int32
	var G, c, H, aF, y, aG, k, I, r, aH, aI, aJ, J, K, L, aK int32
	var aL, aM, N, d, aN, O, aO, P, aP, aQ, g, s, Q, R, t, S int32
	var T, U, aR, aS, V, W, X, Y, aT, z, aU, l, Z, aa, aV, aW int32
	var aX, ab, e, aY, ac, aZ, ad, a0, a1, f, u, ae, a2, a3, A, B int32
	var af, ag, ah, ai, n, aj, i, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, C, au, j, v, av, aw, ax, o int32
	var a4 int64
	_, _ = aE, aJ
	D = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	az = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == D {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+104287, b)
	a = m.M
b:
	ax = m.G1
	Fn4346(m, ax+11376, 277, ax+2225)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		o = j
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto c
a:
	au = m.G1
	Fn4346(m, au+11376, 278, au+2225)
	a = m.M
	j = 0
	goto d
e:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[214])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if P == 0 {
		goto t
	}
	aP = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	g = aP
u:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto v
	}
	if 1073741823 < s {
		goto k
	}
	Q = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	R = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto w
	}
	if 1073741823 < t {
		goto l
	}
	S = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if R == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
y:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if V == 0 {
		goto a
	}
	j = V
	goto d
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto A
	}
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, L, aL)
	a = m.M
	if aM == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	N = Fn4370(m, y)
	a = m.M
	if N == 0 {
		goto a
	}
	d = N
	goto e
B:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, y, aG)
	a = m.M
	if k == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	d = k
	goto e
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
j:
	aA = m.G1
	F = 0
	aB = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, w, aA+11383, F)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < F {
		goto B
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b+32)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
t:
	aQ = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	g = aQ
	goto u
g:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto a
E:
	if 1073741823 < u {
		goto a
	}
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto a
	}
	C = e
	goto g
w:
	if 1073741823 < t {
		goto a
	}
	as = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		C = g
		goto g
	}
	goto a
v:
	if 1073741823 < s {
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		C = d
		goto g
	}
	goto a
x:
	Y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[212])))
	z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if l == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		e = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	e = l
n:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[215])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ad == 0 {
		goto G
	}
	a0 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	f = a0
H:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto E
	}
	if 1073741823 < u {
		goto o
	}
	ae = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = m.G21
	if a2 == a3 {
		goto I
	}
	n = f
	aj = b + 60
	i = 0
	ak = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	al = 0
	am = Fn4371(m, n, aj, ak, al)
	a = m.M
	if i == al {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if am == 0 {
		goto a
	}
	j = am
	goto d
F:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto K
	}
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, aa, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ab = Fn4370(m, z)
	a = m.M
	if ab == 0 {
		goto a
	}
	e = ab
	goto n
G:
	a1 = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	f = a1
	goto H
I:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
M:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = A
	aj = b + 56
	i = B
	ak = 2
	goto J
}
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, aX, b, c, X, Y, Z, aY, H, aZ, r, aa, ab, a0, a1, a2 int32
	var ac, I, d, a3, ad, a4, a5, a6, ae, a7, a8, af, a9, ag, ah, ai int32
	var aj, k, ak, al, ba, bb, J, K, am, an, bc, v, w, s, L, N int32
	var g, ao, ap, aq, ar, O, e, f, bd, p, as, at, au, x, av, aw int32
	var ax, P, h, ay, be, Q, bf, R, az, aA, y, aB, aC, aD, aE, aF int32
	var aG, bg, aH, aI, S, T, U, z, A, B, aJ, aK, l, n, aL, aM int32
	var C, i, j, aN, aO, t, aP, aQ, o, u, D, aR, aS, E, aT, aU int32
	var aV, bh, F, V, W, aW, q int32
	_ = a6
	G = 0
	aX = m.G0
	b = aX - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	c = m.Env.PyList_New(m, G)
	a = m.M
	if c != 0 {
		goto x
	}
	X = m.G1
	Fn4346(m, X+14241, 1166, X+2225)
	a = m.M
	q = G
a:
	m.G0 = b + 32
	return q
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[212])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[216])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if r == Y {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	d = r
A:
	a3 = m.G5
	if d != a3 {
		goto B
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 16426
	a4 = m.G4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, ad+104538, b)
	a = m.M
	C = 0
e:
	i = C
	j = 1167
b:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	t = 0
	if i == t {
		o = t
		u = j
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		o = t
		u = j
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		o = t
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = t
	u = j
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aV = m.G1
	Fn4346(m, aV+14241, u, aV+2225)
	a = m.M
	if o != 0 {
		goto C
	}
	q = 0
	goto a
o:
	if 1073741823 < W {
		q = F
		goto a
	}
	aW = W + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aW
	if aW != 0 {
		q = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = F
	goto a
p:
	C = 0
	goto e
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto q
	}
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 != 0 {
		goto D
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	C = ac
	goto e
q:
	I = Fn4370(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if I == 0 {
		goto p
	}
	d = I
	goto A
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = m.G11
	a8 = m.G1
	if ae == a7 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[217])))
	a9 = m.G33
	if ae != a9 {
		goto F
	}
E:
	ag = m.Env.PyDict_Size(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto G
	}
	s = d
	L = ag
	N = 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		goto p
	}
	g = s
	ao = L
	ap = N
H:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	e = O
	f = O
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bd = Fn4592(m, g, ao, b+24, b+16, b+20, ap)
	a = m.M
	switch bd + 1 {
	case 0:
		S = f
		T = e
		U = 1167
		goto t
	case 1:
		goto J
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == au {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ax = 0
	P = Fn4550(m, x, 2, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P == ax {
		goto u
	}
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
K:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be <= Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+Q<<2))) = h
	y = 0
j:
	if y == 0 {
		e = p
		f = x
		goto I
	}
	z = x
	A = p
	B = 1166
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		l = z
		n = B
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		l = z
		n = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = z
	n = B
k:
	if l == 0 {
		i = g
		j = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		i = g
		j = n
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		i = g
		j = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	j = n
	goto b
v:
	g = k
	ao = 0
	ap = aj
	goto H
F:
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aj = 0
	k = m.Env.PyObject_VectorcallMethod(m, af, b+28, int32(-2147483647), aj)
	a = m.M
	if k != 0 {
		goto O
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	C = ak
	goto e
G:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + ai
	s = d
	L = ag
	N = ai
	goto r
d:
	s = v
	L = w
	N = 0
	goto r
N:
	bc = m.Env.PyObject_GetIter(m, d)
	a = m.M
	v = bc
	w = 0
	goto d
O:
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = m.G31
	if al == ba {
		goto v
	}
	bb = m.G32
	if al == bb {
		goto v
	}
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	K = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		v = J
		w = K
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		v = J
		w = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = J
	w = K
	goto d
t:
	if T == 0 {
		l = S
		n = U
		goto k
	}
	z = S
	A = T
	B = U
	goto M
u:
	S = x
	T = p
	U = 1166
	goto t
J:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if e == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bg = m.Env.PyList_Sort(m, c)
	a = m.M
	if bg != -1 {
		goto P
	}
	o = c
	u = 1168
	goto c
L:
	R = m.Env.PyList_Append(m, c, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		y = R
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		y = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = R
	goto j
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		q = c
		goto a
	}
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	F = c
	V = c
	W = aI
	goto o
C:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	F = 0
	V = o
	W = bh
	goto o
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, aR, H, I, d, h, o, J, K, p, aS, aT, L, N, q int32
	var i, O, r, s, c, t, u, P, v, aU, Q, R, aV, aW, S, T int32
	var aX, w, x, y, U, z, V, e, aY, W, aZ, A, X, Y, Z, B int32
	var aa, a0, ab, ac, a1, ad, a2, ae, af, C, ag, ah, D, a3, f, a4 int32
	var ai, a5, E, aj, ak, al, F, am, a6, an, ao, a7, ap, a8, aq, ar int32
	var as, a9, ba, bb, G, at, j, bc, bd, be, bf, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bg, bh, bi, bj, g, aE, aF, aG, k, aH, aI int32
	var aJ, aK, l, bk, bl, bm, n, aL, aM, aN, aO, aP int32
	var bn int64
	_, _, _ = bb, be, bm
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aR = m.G1
	H = 1
	if H < l2 {
		goto n
	}
	I = H
o:
	d = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	if l3 == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	if l2 == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
p:
	K = 1
	if l2 < K {
		goto r
	}
	p = K
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if aT&4 == 0 {
		goto t
	}
	L = 2
	N = l1 + l2<<(uint(L)%32)
	q = p << (uint(L) % 32)
	i = b + 88 + q
	O = i + 4
	r = 0
u:
	s = r << 2
	c = *(*int32)(unsafe.Add(a, uint32(l3+16+s)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto v
	}
	u = O
	P = t
	v = b + 80 + q
w:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if aU == c {
		goto x
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R != 0 {
		u = u + Q
		P = R
		v = v + Q
		goto w
	}
v:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G27
	if aV != aW {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != -1 {
		w = t
		x = S
		goto z
	}
	T = m.Env.PyObject_Hash(m, c)
	a = m.M
	if T == -1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	w = aX
	x = T
z:
	if w != 0 {
		goto A
	}
B:
	if l2 == 0 {
		goto c
	}
	ah = q
	D = b + 88
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x != a4 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != a5 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = 2
	ak = 7
	al = int32(uint32(E)>>(uint(aj)%32)) & ak
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al != int32(uint32(F)>>(uint(aj)%32))&ak {
		goto d
	}
	if E&32 == 0 {
		goto D
	}
	if E&64 != 0 {
		goto E
	}
	am = 28
F:
	an = f + am
G:
	if F&32 == 0 {
		goto H
	}
	if F&64 != 0 {
		goto I
	}
	ao = 28
J:
	ap = c + ao
K:
	a8 = m.Env.Memcmp(m, an, ap, al*ai)
	a = m.M
	if a8 == 0 {
		goto L
	}
d:
	aq = ah + -4
	if aq != 0 {
		ah = aq
		D = D + 4
		goto C
	}
c:
	ar = r + 1
	if ar != h {
		r = ar
		goto u
	}
M:
	if 0 < l2 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto N
	}
	aw = av
	ax = l2
O:
	if au == 0 {
		goto k
	}
	ay = ax + 1
	az = aw + -1
	if az != 0 {
		aw = az
		ax = ay
		goto O
	}
	aA = ay
N:
	if uint32(l2+6) < 7 {
		goto e
	}
	aB = aA + -1
P:
	if au == 0 {
		goto k
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto P
	}
e:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = m.G60
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	g = Fn4959(m, bj, b+92, -2147483647)
	a = m.M
	if g == aD {
		goto f
	}
	Fn5000(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aG = m.G1
	Fn4957(m, aG+79455, 37, aG+2211)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	m.G0 = b + 96
	return 0
n:
	I = l2
	goto o
b:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aP = m.G1
	Fn4957(m, aP+79455, 36, aP+2211)
	a = m.M
	goto h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+104287, b+32)
	a = m.M
	goto a
t:
	bf = Fn4999(m, l3, b+88, b+80, p, h)
	a = m.M
	if bf < 0 {
		goto a
	}
	goto M
j:
	if l2 < 1 {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto e
r:
	p = l2
	goto s
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as + 80351
	a9 = m.G12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, as+104738, b+64)
	a = m.M
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(N+s)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto c
y:
	af = Fn4998(m, c, b+88, i, b+84)
	a = m.M
	if af == 1 {
		goto m
	}
	if af != -1 {
		goto c
	}
	goto a
A:
	z = O
	V = w
T:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != aY {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W != aZ {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = 2
	Y = 7
	Z = int32(uint32(A)>>(uint(X)%32)) & Y
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != int32(uint32(B)>>(uint(X)%32))&Y {
		goto i
	}
	if A&32 == 0 {
		goto U
	}
	if A&64 != 0 {
		goto V
	}
	aa = 28
W:
	ab = e + aa
X:
	if B&32 == 0 {
		goto Y
	}
	if B&64 != 0 {
		goto Z
	}
	ac = 28
aa:
	ad = c + ac
ab:
	a2 = m.Env.Memcmp(m, ab, ad, Z*W)
	a = m.M
	if a2 == 0 {
		goto m
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae == 0 {
		goto B
	}
	z = z + 4
	V = ae
	goto T
x:
	y = *(*int32)(unsafe.Add(a, uint32(N+s)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	goto c
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ab = a0
	goto X
V:
	aa = 20
	goto W
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = a1
	goto ab
Z:
	ac = 20
	goto aa
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = a6
	goto G
E:
	am = 20
	goto F
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = a7
	goto K
I:
	ao = 20
	goto J
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+104287, b)
	a = m.M
	goto b
}
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[220])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 46668
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5521(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5510(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 46696
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G25
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+57406)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[220])))
	if al != bf {
		goto I
	}
	am = Fn5515(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5511(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[221])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5515(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[222])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5485(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5522(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5510(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5513(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+50114)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+37950)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96148, b)
	a = m.M
	y = n
	goto af
H:
	Fn5513(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, aF, g, k, aG, aH, C, aI, aJ, aK, D, aL, w, aM, o, E int32
	var F, aN, aO, aP, G, H, h, aQ, I, aR, J, aS, aT, c, K, L int32
	var l, x, N, aU, O, aV, d, P, Q, aW, f, aX, R, aY, aZ, S int32
	var a0, a1, a2, a3, T, U, V, W, X, Y, Z, aa, y, ab, ac, ad int32
	var a4, z, a5, p, ae, af, a6, a7, a8, ag, i, a9, ah, ba, ai, bb int32
	var bc, e, aj, ak, al, bd, be, bf, q, am, A, an, ao, ap, aq, ar int32
	var as, at, t, au, av, n, j, aw, ax, r, ay, az, s, aA, u, v int32
	var aB, aC, b, bg, aD, bh, aE int32
	B = 0
	aF = m.G0
	g = aF - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aE = B
	}
y:
	m.G0 = g + 16
	return aE
h:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = bh
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5634(m, l0)
	a = m.M
	goto h
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == 0 {
		goto c
	}
	Fn5763(m, 0)
	a = m.M
	aD = m.G1
	Fn5623(m, aD+42932, b, aD+752)
	a = m.M
	goto c
d:
	aQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[225])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if J == 0 {
		goto z
	}
	aS = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = aS
A:
	if c != 0 {
		goto B
	}
	n = 0
	j = h
b:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if c == 0 {
		s = n
		goto e
	}
	r = n
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		s = r
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		s = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = r
e:
	aA = 33
	if s == 0 {
		b = aA
		goto a
	}
	u = s
	v = aA
C:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		b = v
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		b = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = v
	goto a
x:
	if l2 != 0 {
		goto D
	}
	b = 34
	goto a
w:
	aH = m.G5
	if l2 == aH {
		goto E
	}
	C = 32
	if l2 == 0 {
		b = C
		goto a
	}
	aI = m.G1
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+57674)
	a = m.M
	b = C
	goto a
E:
	D = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aL, w, aM)
	a = m.M
	if o == 0 {
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		h = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	h = o
	goto d
F:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto k
	}
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, F, aO)
	a = m.M
	if aP != 0 {
		goto G
	}
	b = 33
	goto a
k:
	G = Fn5626(m, w)
	a = m.M
	if G != 0 {
		h = G
		goto d
	}
	b = 33
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
D:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	goto c
z:
	aT = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = aT
	goto A
B:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		r = 0
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		O = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = aU
I:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = m.Env.PyNumber_Add(m, l, aV)
	a = m.M
	if d == 0 {
		n = 0
		j = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = m.Env.PyDict_Copy(m, aW)
	a = m.M
	if f == 0 {
		r = d
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	if R == 0 {
		goto J
	}
	aY = m.G1
	aZ = m.Env.Py_EnterRecursiveCall(m, aY+11065)
	a = m.M
	if aZ != 0 {
		n = d
		j = f
		goto b
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, d, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		U = S
		goto n
	}
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 != 0 {
		n = d
		j = f
		goto b
	}
	a1 = m.G1
	a2 = m.G19
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+43629)
	a = m.M
	n = d
	j = f
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	ad = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[223])))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[226])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, z, a5)
	a = m.M
	if p == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		i = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	i = p
s:
	a9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[227])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ai == 0 {
		goto L
	}
	bb = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	e = bb
M:
	if e != 0 {
		goto N
	}
	u = i
	v = 34
	goto C
J:
	T = m.Env.PyObject_Call(m, c, d, f)
	a = m.M
	if T == 0 {
		n = d
		j = f
		goto b
	}
	U = T
	goto n
K:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto t
	}
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, af, a7)
	a = m.M
	if a8 != 0 {
		goto O
	}
	b = 34
	goto a
t:
	ag = Fn5626(m, z)
	a = m.M
	if ag != 0 {
		i = ag
		goto s
	}
	b = 34
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
L:
	bc = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	e = bc
	goto M
N:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
P:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	q = m.Env.PyObject_VectorcallMethod(m, bf, g+4, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto f
	}
	A = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		ao = A
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto f
	}
	ao = an
Q:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aq = 34
	if q == 0 {
		b = aq
		goto a
	}
	ar = Fn5759(m, l0, q, g+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if ar == 1 {
		goto R
	}
	if ar != 0 {
		b = aq
		goto a
	}
	goto c
R:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn6100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, aG, D, E, O, F, aH, aI, j, u, aJ, aK, aL, v int32
	var P, d, aM, Q, aN, R, aO, w, aP, aQ, aR, S, T, aS, f, U int32
	var aT, V, aU, W, aV, aW, c, X, Y, Z, aa, ab, aX, aY, g, ac int32
	var ad, G, aZ, ae, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, x int32
	var e, bb, af, y, bc, bd, be, ag, h, ah, bf, bg, ai, bh, bi, H int32
	var aj, ak, al, am, z, an, ao, ap, aq, ar, as, I, A, J, K, at int32
	var au, p, q, r, av, aw, s, B, ax, L, k, l, ay, az, n, o int32
	var aA, aB, i, C, aC, aD, aE, t int32
	var bj int64
	_, _ = aL, aR
	N = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aG = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, w+104287, b)
	a = m.M
a:
	aE = m.G1
	Fn5898(m, aE+86193, 340, aE+1745)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
j:
	if f != 0 {
		goto t
	}
	U = m.G1
	Fn5898(m, U+86193, 341, U+1745)
	a = m.M
	i = 0
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = i
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		t = i
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		t = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = i
	goto b
u:
	aS = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aS
	goto j
v:
	if j == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aM = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[230])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if R == 0 {
		goto u
	}
	aO = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aO
	goto j
h:
	if l2 != 1 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto e
i:
	F = 0
	aH = m.G1
	aI = Fn6017(m, l3, l1+l2<<2, b+64, F, b+60, l2, D, aH+87816, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < F {
		goto v
	}
	if l2 != 0 {
		d = j
		goto e
	}
	if j != 0 {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+104287, b+32)
	a = m.M
	goto a
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto i
t:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[231])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto y
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aV
z:
	if c != 0 {
		goto A
	}
	X = 0
	I = X
	A = f
	J = X
	K = 341
B:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if I == 0 {
		s = J
		B = K
		goto f
	}
	p = I
	q = J
	r = K
l:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		s = q
		B = r
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		s = q
		B = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = q
	B = r
f:
	ax = m.G1
	Fn5898(m, ax+86193, B, ax+1745)
	a = m.M
	L = 0
	if c == L {
		n = s
		o = L
		goto g
	}
	k = s
	l = L
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = k
		o = l
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = k
		o = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	o = l
g:
	if n == 0 {
		i = o
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		i = o
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto c
y:
	aW = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aW
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
C:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if g != 0 {
		goto D
	}
	ar = 342
E:
	as = m.G1
	Fn5898(m, as+86193, ar, as+1745)
	a = m.M
	k = g
	l = 0
	goto d
D:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G27
	if G != aZ {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	e = c
o:
	bb = m.G1
	af = 343
	y = m.Env.PyObject_Repr(m, g)
	a = m.M
	if y == 0 {
		p = e
		q = g
		r = af
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[233])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	be = m.G27
	if bd == be {
		h = y
		goto G
	}
	ag = Fn6077(m, y, bc)
	a = m.M
	if ag == 0 {
		p = e
		q = g
		r = af
		goto l
	}
	h = ag
G:
	ah = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = 2
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = 25
	al = 31
	am = 7
	z = Fn6024(m, b+64, 4, bh+bi+H, aj<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(aj)>>(uint(H)%32))&am|(ai<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(ai)>>(uint(H)%32))&am))
	a = m.M
	if z != 0 {
		goto H
	}
	I = e
	A = h
	J = g
	K = 343
	goto B
F:
	a0 = m.G28
	if G != a0 {
		goto I
	}
	a1 = m.G28
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = a3
p:
	if x != 0 {
		e = x
		goto o
	}
	ar = 343
	goto E
I:
	a4 = m.G29
	if G == a4 {
		a5 = m.G29
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
		a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		x = a7
		goto p
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[233])))
	ba = m.Env.PyObject_Format(m, c, a9)
	a = m.M
	x = ba
	goto p
H:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		k = g
		l = z
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		k = g
		l = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	l = z
	goto d
}
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, H, az, l, I, w, J, x, K, y, aA, aB, z, L, A int32
	var N, n, aC, aD, aE, B, aF, aG, O, C, D, P, aH, Q, R, E int32
	var f, g, aI, aJ, aK, aL, S, e, T, o, U, aM, aN, d, V, W int32
	var aO, aP, aQ, X, Y, Z, aR, p, F, aa, c, aS, G, ab, aT, aU int32
	var aV, aW, h, ac, ad, aX, aY, aZ, ae, af, ag, ah, ai, aj, ak, q int32
	var al, am, an, ao, i, r, ap, aq, s, ar, as, j, t, a0, a1, a2 int32
	var u, at, au, v, av, aw, ax, k int32
	var a3 int64
	_, _ = aE, a2
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+104287, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ax = m.G1
	Fn5898(m, ax+33305, 681, ax+1745)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+104287, b+32)
	a = m.M
	goto c
w:
	j = f + 2
	goto a
x:
	j = f + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if d == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G32
	if aO != aP {
		goto m
	}
	aQ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if aQ == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto z
	}
	c = d
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS <= G {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+G<<2))) = o
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[240])))
	h = m.Env.PyUnicode_Join(m, aW, c)
	a = m.M
	if h == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[238])))
	aZ = m.Env.PyObject_SetItem(m, e, aY, h)
	a = m.M
	if 0 <= aZ {
		goto D
	}
	q = h
E:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto b
	}
	an = q
F:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ao = m.G1
	Fn5898(m, ao+33305, 682, ao+1745)
	a = m.M
	i = 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = i
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		k = i
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
H:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto H
	}
	E = Q
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
I:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		j = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto J
	}
	j = f + 1
	goto a
t:
	B = 0
	aF = m.G1
	aG = Fn6017(m, l3, I, b+56, B, b+72, l2, l, aF+33345, B)
	a = m.M
	if aG < B {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aA = m.G1
	aB = Fn6017(m, l3, I, b+56, y, b+72, l2, l, aA+33345, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
J:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto x
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto I
	}
	goto f
r:
	if 1073741823 < F {
		c = p
		goto h
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		c = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = p
	goto h
m:
	Z = m.Env.PySequence_List(m, d)
	a = m.M
	if Z != 0 {
		goto O
	}
	q = d
	goto E
z:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	p = d
	F = Y
	goto r
O:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	p = Z
	F = aR
	goto r
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto b
	}
	an = c
	goto F
A:
	aU = m.Env.PyList_Append(m, c, o)
	a = m.M
	if aU < 0 {
		goto n
	}
	goto C
D:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto p
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, u, v, F, w, G, x, aF, aG, H, aH, I, aI int32
	var J, y, aJ, j, aK, aL, aM, k, K, L, l, N, z, A, O, aN int32
	var P, aO, Q, d, aP, R, aQ, aR, n, f, aS, S, T, U, aT, aU int32
	var aV, o, V, W, X, aW, Y, aX, Z, aY, g, e, aZ, a0, a1, aa int32
	var ab, ac, p, B, a2, a3, a4, ad, ae, a5, a6, c, af, ag, ah, ai int32
	var aj, a7, a8, q, ak, C, al, am, an, ao, ap, aq, ar, as, at, D int32
	var au, av, aw, r, h, ax, ay, s, az, aA, t, aB, aC, i int32
	var a9 int64
	_, _, _ = aM, aS, aV
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 80351
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = f + 5130
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto z
	}
	U = f + 21920
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, f+104287, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn5898(m, X+78153, 694, X+1745)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
l:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		i = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		i = h
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto b
n:
	aw = m.G1
	Fn5898(m, aw+78153, av, aw+1745)
	a = m.M
	r = au
	h = 0
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	aZ = m.G1
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.Env.PyErr_SetString(m, a1, aZ+43478)
	a = m.M
	D = 697
o:
	au = g
	av = D
	goto n
C:
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		g = n
		goto c
	}
	aX = m.G5
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	if Z != 0 {
		g = n
		goto c
	}
	aY = m.G5
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	g = n
	goto c
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
D:
	aQ = m.G5
	if d != aQ {
		g = d
		goto c
	}
	aR = m.G5
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto C
	}
	au = aR
	av = 696
	goto n
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto p
	case 1:
		goto E
	default:
		goto u
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	x = 0
	aF = m.G1
	aG = Fn6017(m, l3, l1+l2<<2, b+64, x, b+56, l2, u, aF+80351, x)
	a = m.M
	if aG < x {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		y = H
		goto F
	}
	aH = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = I + 1
G:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	y = J
F:
	if l2 != 0 {
		d = y
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ != 0 {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, j+104287, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	goto j
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if z != 0 {
		d = z
		goto d
	}
	aN = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < P {
		goto K
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = P + 1
K:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto d
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	z = l
	goto p
v:
	S = f + 5883
	goto w
x:
	T = 1
	goto y
z:
	U = f + 104833
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[243])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[244])))
	if B != a2 {
		goto N
	}
	ad = 24
O:
	ae = *(*int32)(unsafe.Add(a, uint32(p+ad)))
	if ae == 0 {
		goto q
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, ab, -2147483646, 0)
	a = m.M
	c = a5
P:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = 697
	if c == 0 {
		D = ah
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto h
	}
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		am = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto h
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		D = ah
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		at = aq
		goto S
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	at = as
S:
	r = g
	h = at
	goto l
q:
	a6 = m.Env.PyObject_VectorcallDict(m, p, ab, int32(-2147483646), int32(0))
	a = m.M
	c = a6
	goto P
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a3&8 == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ad = a4
	goto O
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aB, b, E, v, w, F, x, G, y, H, aC, aD, I, aE, J int32
	var aF, K, j, aG, z, aH, k, L, A, B, N, C, O, aI, P, aJ int32
	var Q, h, aK, R, S, aL, aM, aN, c, aO, T, U, e, aP, V, aQ int32
	var aR, W, X, aS, aT, aU, aV, Y, Z, aa, aW, D, ab, aX, aY, d int32
	var aZ, ac, a0, ad, a1, a2, ae, af, ag, ah, ai, aj, l, ak, al, f int32
	var am, g, n, an, ao, o, ap, aq, p, ar, as, at, q, a3, a4, a5 int32
	var r, au, av, s, aw, ax, t, ay, az, aA, i int32
	var a6, a7 int64
	_, _, _ = aK, aN, a5
	u = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	R = h + 5130
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto x
	}
	S = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, h+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aA = m.G1
	Fn6191(m, aA+77154, 24, aA+1413)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, q+104287, b+32)
	a = m.M
	goto e
a:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[249])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if V == 0 {
		goto z
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, e, T, U)
	a = m.M
	W = aQ
A:
	X = 0
	if X <= W {
		goto B
	}
	f = 25
b:
	am = m.G1
	Fn6191(m, am+77154, f, am+1413)
	a = m.M
	g = X
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		i = g
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		i = g
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
k:
	switch l2 + -2 {
	case 0:
		A = u
		goto q
	case 1:
		goto C
	default:
		goto u
	}
l:
	aC = m.G1
	aD = Fn6231(m, l3, l1+l2<<2, b+64, b+80, l2, v, aC+80351)
	a = m.M
	if aD < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		j = I
		goto D
	}
	aE = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < J {
		goto E
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = J + 1
E:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	j = K
D:
	if 1 < uint32(l2) {
		c = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aG == 0 {
		at = l2
		goto o
	}
	z = l2 + 1
	if z == 2 {
		c = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+z<<2)))
	if aH == 0 {
		at = z
		goto o
	}
	c = j
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		c = A
		goto a
	}
	aI = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < P {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P + 1
K:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	c = Q
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	A = k
	goto q
v:
	R = h + 5883
	goto w
x:
	S = 2
	goto y
z:
	aR = m.Env.PyObject_SetAttr(m, e, T, U)
	a = m.M
	W = aR
	goto A
B:
	aS = m.G9
	if c == aS {
		goto r
	}
	aT = m.G10
	if c == aT {
		goto r
	}
	aU = m.G5
	if c != aU {
		goto M
	}
r:
	aV = m.G9
	Z = base.B2i32(c == aV)
N:
	if Z == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	d = c
j:
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[251])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ad == 0 {
		goto P
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, d)
	a = m.M
	ae = a1
Q:
	if ae < 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto p
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	g = aj
	goto p
M:
	Y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto N
	}
	f = 26
	goto b
O:
	aW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[250])))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[250])))
	d = aY
	goto j
P:
	a2 = m.Env.PyObject_SetAttr(m, e, ac, d)
	a = m.M
	ae = a2
	goto Q
R:
	l = 26
	if d == 0 {
		f = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		f = l
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto b
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 46668
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn6950(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn6938(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 46696
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G25
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+57406)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[252])))
	if al != bf {
		goto I
	}
	am = Fn6944(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn6939(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[253])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn6944(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[254])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn6918(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn6951(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn6938(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn6942(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+50114)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+37950)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96148, b)
	a = m.M
	y = n
	goto af
H:
	Fn6942(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, J, n, K, x, L, y, N, z, O, aA, aB, A, P int32
	var B, Q, C, R, o, aC, aD, aE, aF, aG, S, T, D, E, aH, F int32
	var G, e, f, aI, aJ, aK, aL, U, V, g, p, aM, aN, aO, W, aP int32
	var X, aQ, aR, c, Y, aS, Z, aa, aT, aU, ab, aV, aW, aX, aY, ac int32
	var aZ, ad, a0, a1, d, ae, a2, af, ag, ah, ai, aj, ak, H, a3, a4 int32
	var h, i, al, j, q, am, an, r, ao, ap, s, aq, ar, k, t, a5 int32
	var a6, a7, u, as, at, v, au, av, w, aw, ax, ay, l int32
	var a8, a9 int64
	_, _ = aE, a7
	I = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == I {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 32909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104287, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ay = m.G1
	Fn7221(m, ay+32857, 36, ay+1444)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 32909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+104287, b+32)
	a = m.M
	goto d
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
w:
	k = l2 + E
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if aN&1 == 0 {
		goto x
	}
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[257])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if X == 0 {
		goto y
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aQ
z:
	Y = 42
	if c != 0 {
		goto A
	}
	h = 0
	i = Y
b:
	Fn7207(m, h)
	a = m.M
	al = m.G1
	Fn7221(m, al+32857, i, al+1444)
	a = m.M
	j = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		l = j
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		l = j
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto f
p:
	S = 3
	T = l2 & S
	if T == S {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto w
	}
	F = E + 1
	if T^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto g
	}
	e = b + 80 + G<<2
	f = G
D:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto E
	}
	k = f + 1
	goto a
r:
	aF = m.G1
	aG = Fn7323(m, l3, K, b+64, b+80, l2, n, aF+32909)
	a = m.M
	if aG < 0 {
		goto d
	}
	goto p
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aA = m.G1
	aB = Fn7323(m, l3, K, b+64, b+80, l2, n, aA+32909)
	a = m.M
	if aB < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto p
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto v
	}
	U = f + 4
	if U != 3 {
		e = e + 16
		f = U
		goto D
	}
	goto g
L:
	H = 0
	a3 = m.G40
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn7253(m, a4, H, H)
	a = m.M
	h = H
	i = ab
	goto b
c:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = ak
	goto o
q:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
x:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[258])))
	if aU == 0 {
		goto M
	}
	ab = 44
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyObject_IsSubclass(m, p, aW)
	a = m.M
	switch aX + 1 {
	case 0:
		h = 0
		i = ab
		goto b
	case 1:
		goto L
	default:
	}
M:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[259])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ad == 0 {
		goto N
	}
	a0 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	d = a0
O:
	ae = 45
	if d != 0 {
		goto P
	}
	h = 0
	i = ae
	goto b
y:
	aR = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aR
	goto z
A:
	aS = m.Env.PyObject_SetItem(m, c, p, V)
	a = m.M
	if aS < 0 {
		h = c
		i = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		ah = c
		goto q
	}
	goto c
N:
	a1 = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	d = a1
	goto O
P:
	a2 = m.Env.PyObject_SetItem(m, d, p, V)
	a = m.M
	if a2 < 0 {
		h = d
		i = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto c
	}
	ah = d
	goto q
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 37887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+104287, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn7221(m, aC+37835, 65, aC+1444)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 37887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+104287, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[262])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[263])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[263]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+936084+aa<<2)+600))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	p = Fn7335(m, aV, aU+3965, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn7323(m, l3, N, b+64, b+80, l2, l, aK+37887)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn7323(m, l3, N, b+64, b+80, l2, l, aF+37887)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn7221(m, ak+37835, 65, ak+1444)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, H, l, I, y, J, z, K, aA, aB, A, aC, aD, aE int32
	var aF, n, aG, aH, aI, aJ, aK, L, B, C, N, aL, O, P, D, e int32
	var f, aM, aN, aO, aP, Q, o, R, aQ, aR, aS, aT, aU, S, p, E int32
	var F, T, aV, U, V, g, aW, aX, W, X, Y, Z, c, aa, ab, ac int32
	var aY, h, aZ, a0, a1, a2, a3, q, ad, ae, i, af, ag, ah, ai, aj int32
	var ak, d, r, al, am, s, an, ao, t, ap, aq, j, u, a4, a5, a6 int32
	var v, ar, as, w, at, au, x, av, aw, ax, k int32
	var a7, a8, ay int64
	_, _, _, _, _ = aF, aI, aU, aW, a6
	G = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	H = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == G {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+104287, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ax = m.G1
	Fn7376(m, ax+40003, 179, ax+1905)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+104287, b+64)
	a = m.M
	goto a
t:
	j = e + 2
	goto b
u:
	j = e + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o != 0 {
		goto v
	}
	R = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, R+96090, b+48)
	a = m.M
	goto a
n:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 112 + l2<<2
	N = L
x:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		j = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto x
	}
	D = O
w:
	if uint32(l2+1) < 3 {
		goto h
	}
	e = D
	f = b + 112 + D<<2
y:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		j = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto z
	}
	j = e + 1
	goto b
q:
	aJ = m.G1
	aK = Fn7509(m, l3, I, b+96, b+112, l2, l, aJ+40105)
	a = m.M
	if aK < 0 {
		goto a
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 40105
	aC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, A+96090, b)
	a = m.M
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	aA = m.G1
	aB = Fn7509(m, l3, I, b+96, b+112, l2, l, aA+40105)
	a = m.M
	if aB < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto h
v:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[272])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[273])))
	if T < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aV != 20 {
		goto o
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936804+V<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	aW = m.Env.PyObject_Init(m, g, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
F:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	q = Fn7516(m, aZ, aY+4061, a0, c, a1, a2, a3)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = q
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = q
		ak = c
		goto p
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		k = d
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		k = d
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
p:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto e
i:
	af = m.G1
	Fn7376(m, af+40003, 179, af+1905)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto e
	}
	aj = ai
	ak = i
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+152))
	W = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if W != 0 {
		c = W
		goto C
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto i
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto i
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, I, l, J, y, K, z, L, aA, aB, A, aC, aD, aE int32
	var aF, n, aG, aH, aI, aJ, aK, N, B, C, O, aL, P, Q, D, e int32
	var f, aM, aN, aO, aP, R, o, S, aQ, aR, aS, aT, aU, T, p, E int32
	var F, U, aV, V, W, g, aW, aX, X, Y, Z, aa, c, ab, ac, ad int32
	var aY, h, aZ, a0, a1, a2, a3, q, ae, af, i, ag, ah, ai, aj, ak int32
	var al, d, r, am, an, s, ao, ap, t, aq, ar, j, u, a4, a5, a6 int32
	var v, as, at, w, au, av, x, aw, ax, ay, k int32
	var a7, a8, G int64
	_, _, _, _, _ = aF, aI, aU, aW, a6
	H = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == H {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+104287, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn7376(m, ay+40065, 212, ay+1905)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+104287, b+64)
	a = m.M
	goto a
t:
	j = e + 2
	goto b
u:
	j = e + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o != 0 {
		goto v
	}
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 40105
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, S+96090, b+48)
	a = m.M
	goto a
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 112 + l2<<2
	O = N
x:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		j = B
		goto b
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto h
	}
	e = D
	f = b + 112 + D<<2
y:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		j = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto z
	}
	j = e + 1
	goto b
q:
	aJ = m.G1
	aK = Fn7509(m, l3, J, b+96, b+112, l2, l, aJ+40105)
	a = m.M
	if aK < 0 {
		goto a
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 40105
	aC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, A+96090, b)
	a = m.M
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	aA = m.G1
	aB = Fn7509(m, l3, J, b+96, b+112, l2, l, aA+40105)
	a = m.M
	if aB < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto u
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto h
v:
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[279])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[280])))
	if U < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aV != 24 {
		goto o
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[280]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+936804+W<<2)+1180))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aW = m.Env.PyObject_Init(m, g, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
F:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	q = Fn7516(m, aZ, aY+4062, a0, c, a1, a2, a3)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = q
		al = c
		goto p
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		k = d
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = d
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
p:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = ak
	goto e
i:
	ag = m.G1
	Fn7376(m, ag+40065, 212, ag+1905)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto e
	}
	ak = aj
	al = i
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+152))
	X = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if X != 0 {
		c = X
		goto C
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto i
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto i
}
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[283])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 46668
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn7599(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn7586(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 46696
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G25
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+57406)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[283])))
	if al != bf {
		goto I
	}
	am = Fn7592(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn7587(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[284])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn7592(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[285])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn7595(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn7600(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn7586(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn7590(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+50114)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+37950)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96148, b)
	a = m.M
	y = n
	goto af
H:
	Fn7590(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aA, b, E, v, w, F, x, G, y, H, z, aB, aC, I, aD int32
	var J, aE, K, i, aF, A, aG, j, L, B, C, N, k, O, aH, P int32
	var aI, Q, g, aJ, R, S, aK, aL, aM, l, aN, e, n, aO, d, aP int32
	var T, aQ, aR, U, aS, aT, aU, c, aV, aW, V, aX, aY, W, X, Y int32
	var aZ, a0, Z, aa, ab, a1, ac, a2, ad, a3, a4, ae, af, ag, ah, ai int32
	var aj, ak, al, D, h, am, an, o, ao, ap, f, aq, ar, as, p, a5 int32
	var a6, a7, q, at, au, r, av, aw, s, ax, ay, az, t int32
	var a8, a9 int64
	_, _, _ = aJ, aM, a7
	u = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = g + 5130
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, g+104287, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	az = m.G1
	Fn7816(m, az+77276, 87, az+1028)
	a = m.M
	t = 0
h:
	m.G0 = b + 96
	return t
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+104287, b+32)
	a = m.M
	goto e
p:
	aO = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288])))
	if aP == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = m.G11
	aR = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[290])))
	if T == aQ {
		goto A
	}
	aS = m.G33
	if T != aS {
		goto B
	}
A:
	aT = Fn8014(m, d, U)
	a = m.M
	c = aT
C:
	if c == 0 {
		goto c
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[291])))
	V = Fn8015(m, c, aW)
	a = m.M
	if V < 0 {
		goto q
	}
	if V != 0 {
		goto D
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[292])))
	W = Fn8015(m, c, aY)
	a = m.M
	if W < 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if W != 0 {
		goto a
	}
	aZ = m.G40
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = 0
	Fn7866(m, a0, Z, Z)
	a = m.M
c:
	al = m.G1
	Fn7816(m, al+77276, 88, al+1028)
	a = m.M
	D = 0
	if e == D {
		o = D
		goto E
	}
	h = D
i:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if d == 0 {
		f = h
		goto j
	}
	o = h
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		f = o
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		f = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = o
j:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		t = f
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		t = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = f
	goto h
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = aN
	n = l
	goto p
k:
	switch l2 + -2 {
	case 0:
		B = u
		goto t
	case 1:
		goto F
	default:
		goto v
	}
l:
	z = 0
	aB = m.G1
	aC = Fn8002(m, l3, l1+l2<<2, b+64, z, b+80, l2, v, aB+80351, z)
	a = m.M
	if aC < z {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		i = I
		goto G
	}
	aD = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < J {
		goto H
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + 1
H:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	i = K
G:
	if 1 < uint32(l2) {
		l = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aF == 0 {
		as = l2
		goto o
	}
	A = l2 + 1
	if A == 2 {
		l = i
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aG == 0 {
		as = A
		goto o
	}
	l = i
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if B != 0 {
		e = k
		n = B
		goto p
	}
	aH = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < P {
		goto N
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = P + 1
N:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	l = Q
	goto d
F:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	B = j
	goto t
w:
	R = g + 5883
	goto x
y:
	S = 2
	goto z
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
a:
	a1 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[289])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ad == 0 {
		goto P
	}
	a3 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, d)
	a = m.M
	ae = a3
Q:
	if -1 < ae {
		goto R
	}
	af = m.G1
	Fn7816(m, af+77276, 89, af+1028)
	a = m.M
	h = 0
	goto i
B:
	aU = m.Env.PyObject_GetItem(m, d, U)
	a = m.M
	c = aU
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
P:
	a4 = m.Env.PyObject_SetAttr(m, e, ac, d)
	a = m.M
	ae = a4
	goto Q
R:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
	goto i
}
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, x, y, G, z, aC, aD, h, r, aE, aF, aG, s int32
	var H, c, aH, aI, aJ, t, aK, aL, aM, I, J, K, aN, A, aO, k int32
	var L, N, aP, aQ, aR, O, d, aS, P, aT, Q, aU, aV, e, aW, aX int32
	var u, i, R, S, T, U, aY, V, B, aZ, W, j, l, n, X, Y int32
	var Z, g, aa, ab, ac, ad, ae, af, ag, ah, C, a0, ai, a1, aj, a2 int32
	var a3, ak, v, al, a4, am, a5, an, a6, a7, D, ao, ap, aq, o, ar int32
	var as, E, at, au, av, f, aw, p, w, ax, ay, az, q int32
	var a8 int64
	_, _ = aG, aM
	F = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aB = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == F {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 42818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+104287, b)
	a = m.M
b:
	az = m.G1
	Fn7816(m, az+42784, 110, az+1028)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	aw = m.G1
	Fn7816(m, aw+42784, f, aw+1028)
	a = m.M
	p = 0
	goto k
e:
	f = 113
	goto a
l:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
f:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	E = 113
	if e == 0 {
		f = E
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		f = E
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		f = E
		goto a
	}
	av = e
	goto l
v:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	o = u
	goto f
w:
	if 1073741823 < v {
		f = C
		goto a
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao == 0 {
		av = g
		goto l
	}
	f = C
	goto a
d:
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[294])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if an == 0 {
		goto x
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	D = a6
y:
	if D != 0 {
		p = D
		goto k
	}
	f = 114
	goto a
z:
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if k == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
o:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[289])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto B
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aU
C:
	if e == 0 {
		o = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW != aX {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[297])))
	if V == 0 {
		goto v
	}
	j = V
	l = u
	n = i
	X = b + 56
	Y = 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
H:
	g = m.Env.PyObject_Vectorcall(m, l, X, Y, j)
	a = m.M
	if n == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	C = 113
	if g == 0 {
		f = C
		goto a
	}
	a0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[294])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if aj == 0 {
		goto I
	}
	a2 = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, g)
	a = m.M
	ak = a2
J:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak < 0 {
		goto w
	}
	if 1073741823 < v {
		goto d
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[294])))
	aJ = m.Env.PyObject_HasAttrWithError(m, c, aI)
	a = m.M
	switch aJ + 1 {
	case 0:
		f = 112
		goto a
	case 1:
		goto z
	default:
		goto d
	}
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto h
j:
	z = 0
	aC = m.G1
	aD = Fn8002(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aC+42818, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < z {
		goto K
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 42818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+104287, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
A:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto N
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	O = Fn7832(m, A)
	a = m.M
	if O == 0 {
		goto e
	}
	d = O
	goto o
B:
	aV = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aV
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[297])))
	if W == B {
		o = d
		goto f
	}
	j = W
	l = d
	n = B
	X = b + 60
	Y = -2147483648
	goto G
I:
	a3 = m.Env.PyObject_SetAttr(m, c, ai, g)
	a = m.M
	ak = a3
	goto J
x:
	a7 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	D = a7
	goto y
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, x, y, G, z, aC, aD, h, r, aE, aF, aG, s int32
	var H, c, aH, aI, aJ, t, aK, aL, aM, I, J, K, aN, A, aO, k int32
	var L, N, aP, aQ, aR, O, d, aS, P, aT, Q, aU, aV, e, aW, aX int32
	var u, i, R, S, T, U, aY, V, B, aZ, W, j, l, n, X, Y int32
	var Z, g, aa, ab, ac, ad, ae, af, ag, ah, C, a0, ai, a1, aj, a2 int32
	var a3, ak, v, al, a4, am, a5, an, a6, a7, D, ao, ap, aq, o, ar int32
	var as, E, at, au, av, f, aw, p, w, ax, ay, az, q int32
	var a8 int64
	_, _ = aG, aM
	F = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aB = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == F {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+104287, b)
	a = m.M
b:
	az = m.G1
	Fn7816(m, az+15116, 133, az+1028)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	aw = m.G1
	Fn7816(m, aw+15116, f, aw+1028)
	a = m.M
	p = 0
	goto k
e:
	f = 136
	goto a
l:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
f:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	E = 136
	if e == 0 {
		f = E
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		f = E
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		f = E
		goto a
	}
	av = e
	goto l
v:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	o = u
	goto f
w:
	if 1073741823 < v {
		f = C
		goto a
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao == 0 {
		av = g
		goto l
	}
	f = C
	goto a
d:
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[298])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if an == 0 {
		goto x
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	D = a6
y:
	if D != 0 {
		p = D
		goto k
	}
	f = 137
	goto a
z:
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[299])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if k == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
o:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[289])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto B
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aU
C:
	if e == 0 {
		o = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW != aX {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[297])))
	if V == 0 {
		goto v
	}
	j = V
	l = u
	n = i
	X = b + 56
	Y = 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
H:
	g = m.Env.PyObject_Vectorcall(m, l, X, Y, j)
	a = m.M
	if n == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	C = 136
	if g == 0 {
		f = C
		goto a
	}
	a0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[298])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if aj == 0 {
		goto I
	}
	a2 = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, g)
	a = m.M
	ak = a2
J:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak < 0 {
		goto w
	}
	if 1073741823 < v {
		goto d
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[298])))
	aJ = m.Env.PyObject_HasAttrWithError(m, c, aI)
	a = m.M
	switch aJ + 1 {
	case 0:
		f = 135
		goto a
	case 1:
		goto z
	default:
		goto d
	}
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto h
j:
	z = 0
	aC = m.G1
	aD = Fn8002(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aC+15187, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < z {
		goto K
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 15187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+104287, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
A:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto N
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	O = Fn7832(m, A)
	a = m.M
	if O == 0 {
		goto e
	}
	d = O
	goto o
B:
	aV = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aV
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[297])))
	if W == B {
		o = d
		goto f
	}
	j = W
	l = d
	n = B
	X = b + 60
	Y = -2147483648
	goto G
I:
	a3 = m.Env.PyObject_SetAttr(m, c, ai, g)
	a = m.M
	ak = a3
	goto J
x:
	a7 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	D = a7
	goto y
}
func Fn8336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, az, b, aA, x, y, F, aB, aC, h, r, aD, aE, aF, s, G int32
	var c, aG, aH, aI, t, aJ, aK, aL, H, I, J, aM, z, aN, k, K int32
	var L, aO, aP, aQ, N, d, aR, O, aS, P, aT, aU, e, aV, aW, u int32
	var i, Q, R, S, T, aX, U, A, aY, V, j, l, n, W, X, Y int32
	var g, Z, aa, ab, ac, ad, ae, af, ag, B, aZ, ah, a0, ai, a1, a2 int32
	var aj, v, ak, a3, al, a4, am, a5, a6, C, an, ao, ap, o, aq, ar int32
	var D, as, at, au, f, av, p, w, aw, ax, ay, q int32
	var a7 int64
	_, _ = aF, aL
	E = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aA = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+104287, b)
	a = m.M
b:
	ay = m.G1
	Fn8105(m, ay+15158, 86, ay+1715)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	av = m.G1
	Fn8105(m, av+15158, f, av+1715)
	a = m.M
	p = 0
	goto k
e:
	f = 89
	goto a
l:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	D = 89
	if e == 0 {
		f = D
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		f = D
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = D
		goto a
	}
	au = e
	goto l
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	o = u
	goto f
w:
	if 1073741823 < v {
		f = B
		goto a
	}
	an = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an == 0 {
		au = g
		goto l
	}
	f = B
	goto a
d:
	a3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[301])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if am == 0 {
		goto x
	}
	a5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	C = a5
y:
	if C != 0 {
		p = C
		goto k
	}
	f = 90
	goto a
z:
	J = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[302])))
	z = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[303])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, z, aN)
	a = m.M
	if k == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	d = k
o:
	aR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[304])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if P == 0 {
		goto B
	}
	aT = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aT
C:
	if e == 0 {
		o = d
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G21
	if aV != aW {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[305])))
	if U == 0 {
		goto v
	}
	j = U
	l = u
	n = i
	W = b + 56
	X = 1
G:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
H:
	g = m.Env.PyObject_Vectorcall(m, l, W, X, j)
	a = m.M
	if n == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	B = 89
	if g == 0 {
		f = B
		goto a
	}
	aZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[301])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ai == 0 {
		goto I
	}
	a1 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, g)
	a = m.M
	aj = a1
J:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj < 0 {
		goto w
	}
	if 1073741823 < v {
		goto d
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[301])))
	aI = m.Env.PyObject_HasAttrWithError(m, c, aH)
	a = m.M
	switch aI + 1 {
	case 0:
		f = 88
		goto a
	case 1:
		goto z
	default:
		goto d
	}
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto h
j:
	aB = m.G1
	aC = Fn8316(m, l3, l1+l2<<2, b+56, b+52, l2, x, aB+15187)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto K
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 15187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104287, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto N
	}
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, L, aP)
	a = m.M
	if aQ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	N = Fn8112(m, z)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto o
B:
	aU = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aU
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[305])))
	if V == A {
		o = d
		goto f
	}
	j = V
	l = d
	n = A
	W = b + 60
	X = -2147483648
	goto G
I:
	a2 = m.Env.PyObject_SetAttr(m, c, ah, g)
	a = m.M
	aj = a2
	goto J
x:
	a6 = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	C = a6
	goto y
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, q, K, y, L, z, N, A, aG, aH, B, O, C int32
	var P, r, aI, aJ, aK, D, aL, aM, Q, E, F, R, aN, S, T, G int32
	var h, i, aO, aP, aQ, aR, U, aS, V, j, c, aT, W, aU, aV, X int32
	var H, aW, Y, aX, Z, aY, aZ, e, a0, aa, a1, ab, a2, a3, ac, ad int32
	var ae, af, a4, I, a5, k, ag, ah, a6, a7, a8, ai, d, a9, aj, ba int32
	var ak, bb, bc, al, am, an, ao, ap, aq, s, t, ar, as, f, at, au int32
	var l, n, av, aw, g, u, ax, ay, o, v, bd, be, bf, w, az, aA int32
	var x, aB, aC, aD, p int32
	var bg int64
	_, _ = aK, bf
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104287, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn10080(m, aD+77536, 1551, aD+2360)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+104287, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aS = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[308])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if W == 0 {
		goto v
	}
	aU = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, j)
	a = m.M
	X = aU
w:
	H = 0
	if H <= X {
		goto x
	}
	f = 1552
a:
	at = m.G1
	Fn10080(m, at+77536, f, at+2360)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		g = H
		goto h
	}
	l = au
	n = H
k:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		g = n
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		g = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		p = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		p = g
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
z:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN == 0 {
		o = E
		goto b
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto z
	}
	G = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
A:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		o = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	D = 0
	aL = m.G1
	aM = Fn10172(m, l3, K, b+56, D, b+72, l2, q, aL+80351, D)
	a = m.M
	if aM < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aG = m.G1
	aH = Fn10172(m, l3, K, b+56, A, b+72, l2, q, aG+80351, A)
	a = m.M
	if aH < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto u
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto A
	}
	goto f
v:
	aV = m.Env.PyObject_SetAttr(m, c, V, j)
	a = m.M
	X = aV
	goto w
x:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[309])))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto G
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	e = aY
H:
	if e != 0 {
		goto I
	}
	f = 1553
	goto a
G:
	aZ = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	e = aZ
	goto H
I:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[310])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if ab == 0 {
		goto J
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, e)
	a = m.M
	ac = a2
K:
	if 0 <= ac {
		goto L
	}
	s = e
	t = 1553
M:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		f = t
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
	goto a
J:
	a3 = m.Env.PyObject_SetAttr(m, c, aa, e)
	a = m.M
	ac = a3
	goto K
L:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	af = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[311])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[312])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	d = k
n:
	a9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[313])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if ak == 0 {
		goto O
	}
	bb = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, d, aj, c)
	a = m.M
	al = bb
P:
	if 0 <= al {
		goto Q
	}
	s = d
	t = 1560
	goto M
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto o
	}
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ah, a7)
	a = m.M
	if a8 != 0 {
		goto R
	}
	f = 1560
	goto a
o:
	ai = Fn10099(m, I)
	a = m.M
	if ai != 0 {
		d = ai
		goto n
	}
	f = 1560
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
O:
	bc = m.Env.PyObject_SetAttr(m, d, aj, c)
	a = m.M
	al = bc
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = c
		n = ao
		goto k
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = c
	n = aq
	goto k
}
func Fn10339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, e, L, aW, D, aX, o, N, O, aY, aZ, a0, P, f, a1, Q int32
	var a2, R, a3, a4, g, S, T, a5, a6, E, F, U, V, W, X, Y int32
	var p, k, Z, aa, c, ab, ac, ad, ae, a7, a8, a9, af, ag, ah, ba int32
	var G, t, ai, b, aj, bb, H, bc, q, ak, al, bd, be, bf, am, h int32
	var bg, an, bh, ao, bi, bj, i, ap, aq, bk, bl, I, J, ar, as, at int32
	var au, av, r, l, aw, ax, d, ay, az, aA, aB, bm, bn, bo, aC, aD int32
	var aE, bp, u, K, aF, j, v, aG, aH, aI, aJ, w, x, aK, aL, y int32
	var z, aM, aN, aO, aP, n, A, s, B, aQ, aR, aS, aT, aU, C int32
	aV = m.G0
	e = aV - 16
	m.G0 = e
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aW, D, aX)
	a = m.M
	if o == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		f = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	f = o
i:
	a1 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[315])))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if R == 0 {
		goto y
	}
	a3 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	g = a3
z:
	if g != 0 {
		goto A
	}
	y = f
	z = 0
B:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		n = z
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		n = z
		goto b
	}
	aO = y
	aP = z
C:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	n = aP
b:
	if n == 0 {
		goto a
	}
	A = n
c:
	s = 0
	B = A
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if s == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	aU = m.G1
	Fn10080(m, aU+51705, 1655, aU+2360)
	a = m.M
	C = 0
d:
	m.G0 = e + 16
	return C
x:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto E
	}
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, O, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	P = Fn10099(m, D)
	a = m.M
	if P == 0 {
		goto a
	}
	f = P
	goto i
y:
	a4 = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	g = a4
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = m.G21
	if a5 == a6 {
		goto F
	}
	Y = e + 12
	p = g
	k = 0
	Z = -2147483648
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	c = Fn10092(m, p, Y, Z)
	a = m.M
	if k == aa {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G32
	if a7 != a8 {
		goto m
	}
	a9 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if a9 == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	b = c
f:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[311])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[316])))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, H, bc)
	a = m.M
	if q == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	h = q
n:
	bg = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[315])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ao == 0 {
		goto J
	}
	bi = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	i = bi
K:
	if i == 0 {
		y = h
		z = b
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G21
	if bk == bl {
		goto L
	}
	av = e + 12
	r = i
	l = 0
	aw = -2147483648
M:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	d = Fn10092(m, r, av, aw)
	a = m.M
	if l == ax {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		A = b
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm != bn {
		goto q
	}
	bo = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if bo == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto N
	}
	j = d
h:
	v = m.Env.PyNumber_Add(m, b, j)
	a = m.M
	if v == 0 {
		s = j
		B = b
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		C = v
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		C = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = v
	goto d
F:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
P:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	Y = e + 8
	p = E
	k = F
	Z = 1
	goto G
t:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = x
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = x
		goto b
	}
	aO = w
	aP = x
	goto C
u:
	if 1073741823 < G {
		b = t
		goto f
	}
	ai = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		b = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = t
	goto f
m:
	ah = m.Env.PySequence_List(m, c)
	a = m.M
	if ah != 0 {
		goto Q
	}
	w = c
	x = 0
	goto t
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	G = ag
	t = c
	goto u
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ba
	t = ah
	goto u
I:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto R
	}
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		A = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	am = Fn10099(m, H)
	a = m.M
	if am == 0 {
		A = b
		goto c
	}
	h = am
	goto n
J:
	bj = m.Env.PyObject_GetAttr(m, h, an)
	a = m.M
	i = bj
	goto K
L:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
T:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	av = e + 8
	r = I
	l = J
	aw = 1
	goto M
w:
	if 1073741823 < K {
		j = u
		goto h
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		j = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = u
	goto h
q:
	aE = m.Env.PySequence_List(m, d)
	a = m.M
	if aE == 0 {
		w = d
		x = b
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
	K = bp
	goto w
N:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	u = d
	K = aD
	goto w
}
func Fn11243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, c, aH, D, aI, E, aJ, v, aK, k, F, G, aL, aM, aN, H int32
	var d, aO, I, aP, J, aQ, aR, e, K, L, aS, aT, w, x, N, O int32
	var P, Q, h, l, R, S, aU, aV, n, T, U, V, W, aW, aX, X int32
	var b, Y, aY, Z, aZ, aa, ab, a0, a1, a2, ac, y, ad, ae, af, a3 int32
	var a4, a5, a6, a7, ag, ah, a8, ai, a9, o, aj, f, ba, bb, ak, g int32
	var t, al, bc, bd, i, u, am, an, ao, ap, aq, z, A, B, ar, as int32
	var at, p, q, r, au, av, aw, ax, ay, az, s, be, aA, bf, aB, bg int32
	var aC, aD, aE, j int32
	var bh, bi, aF, C int64
	aG = m.G0
	c = aG - 16
	m.G0 = c
	aH = m.G28
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < D {
		goto u
	}
	aI = m.G28
	*(*int32)(unsafe.Add(a, uint32(aI))) = D + 1
u:
	E = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[317])))
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[318])))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, v, aK)
	a = m.M
	if k == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
h:
	aO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[319])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if J == 0 {
		goto w
	}
	aQ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	e = aQ
x:
	if e == 0 {
		s = d
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G21
	if aS == aT {
		goto y
	}
	h = 0
	l = e
	R = c + 12
	S = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	n = Fn11007(m, l, R, S)
	a = m.M
	if h == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[321])))
	X = m.G28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	b = m.Env.PyObject_VectorcallMethod(m, aX, c+8, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto l
	}
	aY = m.G28
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Z
	if Z != 0 {
		goto l
	}
	aZ = m.G28
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if b == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = m.G28
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[322])))
	if a0 != a1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y&1 == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		f = b
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 1
	f = b
n:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[323])))
	ak = 0
	g = Fn11204(m, f, bb, ak)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == ak {
		goto C
	}
	if 1073741823 < t {
		goto o
	}
	al = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[324])))
	i = Fn11204(m, b, bd, 0)
	a = m.M
	if i != 0 {
		goto D
	}
	z = 841
	A = g
	B = 0
p:
	ar = m.G1
	Fn11017(m, ar+43714, z, ar+2551)
	a = m.M
	as = A
	at = B
E:
	p = 0
	q = as
	r = at
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if q == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	if r == 0 {
		j = p
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		j = p
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		j = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = p
a:
	m.G0 = c + 16
	return j
i:
	be = m.G28
	aA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aA {
		goto r
	}
	bf = m.G28
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = aB
	if aB != 0 {
		goto r
	}
	bg = m.G28
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	if s == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aE = m.G1
	Fn11017(m, aE+43714, 837, aE+2551)
	a = m.M
	j = 0
	goto a
d:
	s = 0
	goto i
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto G
	}
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, G, aM)
	a = m.M
	if aN == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	H = Fn11023(m, v)
	a = m.M
	if H == 0 {
		goto d
	}
	d = H
	goto h
w:
	aR = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	e = aR
	goto x
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto s
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	h = x
	l = w
	R = c + 8
	S = 2
	goto z
b:
	if o != 0 {
		f = o
		goto n
	}
	aj = 0
	z = 839
	A = aj
	B = aj
	goto p
J:
	a9 = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	o = a9
	goto b
A:
	ai = m.G1
	Fn11017(m, ai+43714, 837, ai+2551)
	a = m.M
	j = 0
	goto a
e:
	a8 = m.Env.PyNumber_Rshift(m, b, ac)
	a = m.M
	o = a8
	goto b
B:
	ae = y & 2
	af = int32(uint32(y) >> 3)
	if af == 1 {
		goto K
	}
	if af != 2 {
		goto L
	}
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aF = bh<<30 | bi
	if ae != 0 {
		goto M
	}
	C = aF
N:
	if C < 0 {
		goto e
	}
	a3 = m.Env.PyLong_FromLongLong(m, int64(uint64(C)>>32))
	a = m.M
	o = a3
	goto b
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != 0 {
		goto O
	}
	ah = ag
P:
	if 0 <= ah {
		goto J
	}
	goto e
L:
	a4 = m.G28
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	o = a7
	goto b
M:
	C = 0 - aF
	goto N
O:
	ah = 0 - ag
	goto P
C:
	if 1073741823 < t {
		goto t
	}
	ao = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ap = m.G1
	Fn11017(m, ap+43714, 839, ap+2551)
	a = m.M
	aq = 0
	as = aq
	at = aq
	goto E
D:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		z = 842
		A = g
		B = i
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
R:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	p = u
	q = g
	r = i
	goto F
}
func Fn11964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, J, ax, p, K, y, L, z, N, ay, az, A, O, B, P int32
	var q, aA, aB, aC, aD, aE, Q, C, D, R, aF, S, T, E, f, g int32
	var aG, aH, aI, aJ, U, aK, V, r, F, aL, W, aM, aN, c, X, Y int32
	var aO, aP, Z, h, aa, G, ab, ac, ad, aQ, aR, H, aS, ae, aT, aU int32
	var aV, aW, i, aX, aY, aZ, j, af, ag, a0, s, I, ah, a1, ai, a2 int32
	var a3, d, e, aj, ak, k, l, al, am, t, an, ao, u, ap, aq, n int32
	var v, a4, a5, a6, w, ar, as, x, at, au, av, o int32
	var a7 int64
	_, _ = aC, a6
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 36450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+104287, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	av = m.G1
	Fn11626(m, av+36434, 1676, av+2932)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 36450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+104287, b+32)
	a = m.M
	goto c
s:
	n = f + 2
	goto b
t:
	n = f + 3
	goto b
f:
	aK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[327])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if W == 0 {
		goto u
	}
	aM = m.T0[W].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	c = aM
v:
	X = 1678
	if c != 0 {
		goto w
	}
	d = 0
	e = X
a:
	aj = m.G1
	Fn11626(m, aj+36434, e, aj+2932)
	a = m.M
	k = 0
	l = d
x:
	if l == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		o = k
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto y
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
z:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto z
	}
	E = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		n = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto B
	}
	n = f + 1
	goto b
p:
	aD = m.G1
	aE = Fn11780(m, l3, K, b+56, b+72, l2, p, aD+36450)
	a = m.M
	if aE < 0 {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ay = m.G1
	az = Fn11780(m, l3, K, b+56, b+72, l2, p, ay+36450)
	a = m.M
	if az < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
B:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto t
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto A
	}
	goto f
u:
	aN = m.Env.PyObject_GetAttr(m, F, V)
	a = m.M
	c = aN
	goto v
G:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
H:
	k = h
	l = h
	goto x
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, aP, b+56, int32(-2147483646), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	G = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ac = G
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		d = Z
		e = X
		goto a
	}
	aQ = m.G5
	if h != aQ {
		goto G
	}
	aR = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[329])))
	aS = m.G5
	if H == aS {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	aU = m.G27
	if ae == aU {
		goto n
	}
	if aT&268435456 == 0 {
		goto n
	}
K:
	aV = m.Env.PyNumber_Remainder(m, H, r)
	a = m.M
	i = aV
L:
	aX = m.G5
	if i != 0 {
		goto M
	}
	d = aX
	e = 1681
	goto a
n:
	aW = m.Env.PyUnicode_Format(m, H, r)
	a = m.M
	i = aW
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aY = m.G34
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = Fn11635(m, aZ, b+60, -2147483647)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = m.G5
	s = 1680
	if j == 0 {
		d = a0
		e = s
		goto a
	}
	I = 0
	Fn11676(m, j, I, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = m.G5
	if 1073741823 < ah {
		d = a1
		e = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	a2 = m.G5
	if ai != 0 {
		d = a2
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a3 = m.G5
	d = a3
	e = s
	goto a
}
func Fn12361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, K, au, p, L, z, N, A, O, av, aw, B, P, C, Q int32
	var q, ax, ay, az, aA, aB, R, D, E, S, aC, T, U, F, g, h int32
	var aD, aE, aF, aG, V, f, G, aH, W, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, k, X, c, aT, d, r, Y, s, Z, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, H, a2, a3, aa, ab, ac, a4, ad, ae, a5, t int32
	var af, ag, a6, I, J, i, j, ah, ai, l, aj, e, u, ak, al, v int32
	var am, an, n, w, a7, a8, a9, x, ao, ap, y, aq, ar, as, o int32
	var ba int64
	_, _ = az, a9
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	ba = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 14779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+104287, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	as = m.G1
	Fn12266(m, as+14749, 43, as+2566)
	a = m.M
	o = 0
g:
	m.G0 = b + 80
	return o
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 14779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21920
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+104287, b+32)
	a = m.M
	goto e
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G27
	if G != aH {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = f
x:
	aT = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[332])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto z
	}
	i = d
	j = c
j:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		e = i
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = i
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = e
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		o = e
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		o = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = e
	goto g
n:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
B:
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if aC == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto B
	}
	F = T
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	g = F
	h = b + 72 + F<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		n = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto D
	}
	n = g + 1
	goto b
q:
	aA = m.G1
	aB = Fn12352(m, l3, L, b+56, b+72, l2, p, aA+14779)
	a = m.M
	if aB < 0 {
		goto e
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto h
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	av = m.G1
	aw = Fn12352(m, l3, L, b+56, b+72, l2, p, av+14779)
	a = m.M
	if aw < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto u
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto C
	}
	goto h
d:
	Fn12251(m, l)
	a = m.M
	aj = m.G1
	Fn12266(m, aj+14749, 49, aj+2566)
	a = m.M
	e = 0
	goto c
v:
	aI = m.G28
	if G != aI {
		goto I
	}
	aJ = m.G28
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	k = aL
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	X = 0
	if k == X {
		l = X
		goto d
	}
	c = k
	goto x
I:
	aM = m.G29
	if G == aM {
		aN = m.G29
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
		aP = m.T0[aO].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		k = aP
		goto o
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[333])))
	aS = m.Env.PyObject_Format(m, f, aR)
	a = m.M
	k = aS
	goto o
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto K
	}
	e = c
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
	i = d
	j = c
	goto j
J:
	if r <= s^2147483647 {
		goto L
	}
	aV = m.G1
	aW = m.G30
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+11644)
	a = m.M
	l = c
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = c
	j = aU
	goto j
L:
	if c == d {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY != 1 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aZ != -1 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G27
	if a0 != a1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H&3 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G27
	if a2 != a3 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = 2
	ac = 7
	if uint32(int32(uint32(H)>>(uint(ab)%32))&ac) < uint32(int32(uint32(aa)>>(uint(ab)%32))&ac) {
		goto a
	}
	if H&64 == 0 {
		goto M
	}
	if aa&64 == 0 {
		goto a
	}
M:
	a4 = m.Env.PyUnicode_Resize(m, b+56, s+r)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 != 0 {
		l = ad
		goto d
	}
	ae = 0
	a5 = m.Env.PyUnicode_CopyCharacters(m, ad, r, d, ae, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 < ae {
		l = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if af <= 1073741823 {
		goto N
	}
	e = t
	goto c
p:
	if I == 0 {
		l = J
		goto d
	}
	i = I
	j = J
	goto j
a:
	a6 = m.Env.PyUnicode_Concat(m, c, d)
	a = m.M
	I = a6
	J = c
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = ag
	J = ag
	goto p
}
