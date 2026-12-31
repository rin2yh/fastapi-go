//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p121"
	"unsafe"
)

func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, aT, F, G, S, H, aU, aV, l, B, aW, aX, aY, C int32
	var T, h, U, aZ, I, a0, v, V, D, a1, a2, a3, W, X, Y, a4 int32
	var a5, a6, Z, e, aa, ab, ac, ad, a7, a8, a9, ba, c, ae, af, ag int32
	var bb, J, bc, w, ah, ai, bd, be, bf, aj, n, x, o, ak, al, am int32
	var an, bg, K, bh, y, ao, ap, bi, bj, bk, aq, d, ar, bl, L, bm int32
	var z, as, at, bn, bo, bp, au, av, f, aw, ax, ay, az, bq, br, bs int32
	var bt, g, aA, aB, aC, aD, aE, aF, bu, bv, bw, bx, u, aG, aH, aI int32
	var aJ, N, O, aK, aL, P, p, i, q, r, s, aM, Q, j, k, aN int32
	var aO, t, E, aP, aQ, aR, A int32
	var by int64
	_, _ = aY, a3
	R = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aT = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == R {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 46320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107829
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, D+107209, b)
	a = m.M
b:
	aR = m.G1
	Fn277(m, aR+46316, 215, aR+2009)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		A = t
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		A = t
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		A = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = t
	goto d
c:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		t = j
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = j
	goto e
a:
	Fn236(m, q)
	a = m.M
	Fn236(m, p)
	a = m.M
	Fn236(m, r)
	a = m.M
	aM = m.G1
	Fn277(m, aM+46316, s, aM+2009)
	a = m.M
	Q = 0
	if i == Q {
		t = Q
		goto e
	}
	j = Q
	k = i
	goto c
k:
	P = 0
	p = P
	i = P
	q = aK
	r = P
	s = aL
	goto a
l:
	aK = 0
	aL = 216
	goto k
f:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if ac == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto m
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = a7
n:
	if c != 0 {
		goto D
	}
	aK = e
	aL = 216
	goto k
E:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto F
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, Y, a5)
	a = m.M
	if a6 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Z = Fn278(m, I)
	a = m.M
	if Z == 0 {
		goto l
	}
	e = Z
	goto f
G:
	if l == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	I = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, I, a0)
	a = m.M
	if v == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
	e = v
	goto f
i:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	h = C
	goto g
j:
	H = 0
	aU = m.G1
	aV = Fn411(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aU+46320, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV < H {
		goto G
	}
	if l2 != 0 {
		h = l
		goto g
	}
	if l != 0 {
		h = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 46320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107829
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, B+107209, b+32)
	a = m.M
	goto b
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
m:
	if ab == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if a8 != 0 {
		a9 = Fn430(m, e, h)
		a = m.M
		c = a9
		goto n
	}
J:
	ba = Fn431(m, e, h)
	a = m.M
	c = ba
	goto n
D:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if w == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	n = w
p:
	x = 0
	o = 217
	ak = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if x <= ak {
		goto L
	}
	p = 0
	i = c
	q = n
	r = x
	s = o
	goto a
h:
	O = 0
	p = O
	i = c
	q = O
	r = O
	s = N
	goto a
q:
	N = 217
	goto h
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	bd = m.G20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ai, be)
	a = m.M
	if bf == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn278(m, J)
	a = m.M
	if aj == 0 {
		goto q
	}
	n = aj
	goto p
L:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ak != 1 {
		goto N
	}
	an = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if y == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
	d = y
s:
	ar = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bl, L, bm)
	a = m.M
	if z == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		f = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
	f = z
t:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if ay == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto u
	}
	bq = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	g = bq
v:
	if g == 0 {
		p = f
		i = c
		q = d
		r = x
		s = o
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto x
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	u = bu
y:
	if u != 0 {
		goto Q
	}
	p = 0
	i = c
	q = d
	r = g
	s = o
	goto a
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		j = h
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
	j = h
	k = c
	goto c
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto R
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ap, bj)
	a = m.M
	if bk == 0 {
		N = o
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aq = Fn278(m, K)
	a = m.M
	if aq == 0 {
		N = o
		goto h
	}
	d = aq
	goto s
P:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, at, bo)
	a = m.M
	if bp != 0 {
		goto S
	}
	p = 0
	i = c
	q = d
	r = x
	s = o
	goto a
z:
	au = Fn278(m, L)
	a = m.M
	if au != 0 {
		f = au
		goto t
	}
	p = 0
	i = c
	q = d
	r = x
	s = o
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
u:
	if ax == 0 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if br != 0 {
		bs = Fn430(m, f, c)
		a = m.M
		g = bs
		goto v
	}
T:
	bt = Fn431(m, f, c)
	a = m.M
	g = bt
	goto v
x:
	if aD == 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bv != 0 {
		bw = Fn430(m, d, g)
		a = m.M
		u = bw
		goto y
	}
U:
	bx = Fn431(m, d, g)
	a = m.M
	u = bx
	goto y
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		j = u
		k = c
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		j = u
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = u
	k = c
	goto c
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ar, c, as, z, A, N, B, at, au, i, v, av, aw, ax, w int32
	var O, j, P, ay, C, az, n, Q, x, aA, aB, aC, R, S, T, aD int32
	var aE, aF, U, e, V, W, X, Y, aG, aH, aI, aJ, b, Z, aa, aK int32
	var o, aL, aM, D, aN, aO, aP, f, aQ, aR, aS, aT, aU, E, ab, ac int32
	var ad, aV, F, aW, p, aX, aY, G, aZ, a0, a1, g, a2, a3, a4, a5 int32
	var a6, H, ae, af, ag, a7, I, a8, q, a9, ba, J, bb, bc, bd, h int32
	var be, bf, bg, bh, bi, K, ah, ai, aj, bj, d, ak, al, bk, bl, r int32
	var am, y, s, t, an, bm, k, l, ao, ap, aq, u int32
	var bn int64
	_, _ = ax, aC
	L = 0
	ar = m.G0
	c = ar - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	as = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bn
	if l3 == L {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 46422
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 107829
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, x+107209, c)
	a = m.M
b:
	aq = m.G1
	Fn277(m, aq+46418, 761, aq+2009)
	a = m.M
	u = 0
d:
	m.G0 = c + 80
	return u
i:
	if k == 0 {
		u = l
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		u = l
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = l
	goto d
c:
	Fn236(m, s)
	a = m.M
	Fn236(m, t)
	a = m.M
	an = m.G1
	Fn277(m, an+46418, 762, an+2009)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	k = bm
	l = 0
	goto i
e:
	s = 0
	t = y
	goto c
n:
	y = 0
	goto e
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	X = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if X == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto o
	}
	aG = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	b = aG
p:
	if b != 0 {
		goto C
	}
	s = e
	t = 0
	goto c
D:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto E
	}
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, T, aE)
	a = m.M
	if aF == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	U = Fn278(m, C)
	a = m.M
	if U == 0 {
		goto n
	}
	e = U
	goto j
F:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	P = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	az = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, ay, C, az)
	a = m.M
	if n == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	e = n
	goto j
l:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w
	j = w
	goto k
m:
	B = 0
	at = m.G1
	au = Fn411(m, l3, l1+l2<<2, c+64, B, c+76, l2, z, at+46422, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au < B {
		goto F
	}
	if l2 != 0 {
		j = i
		goto k
	}
	if i != 0 {
		j = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 46422
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 107829
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, v+107209, c+32)
	a = m.M
	goto b
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	goto m
o:
	if W == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aH != 0 {
		aI = Fn430(m, e, j)
		a = m.M
		b = aI
		goto p
	}
I:
	aJ = Fn431(m, e, j)
	a = m.M
	b = aJ
	goto p
C:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aK = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	aL = m.G5
	if o != aL {
		goto J
	}
	aM = m.G5
	if b != aM {
		goto f
	}
	d = 1
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	bk = m.G14
	bl = m.G26
	if d != 0 {
		goto K
	}
	r = bk
L:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = j
		l = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	k = j
	l = r
	goto i
s:
	if F != 0 {
		d = F
		goto a
	}
	aW = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	aX = m.G5
	if p != aX {
		goto M
	}
	aY = m.G5
	if b != aY {
		goto g
	}
	d = 1
	goto a
N:
	aV = m.Env.PyUnicode_Equal(m, b, o)
	a = m.M
	F = base.B2i32(aV != 0)
	goto s
f:
	f = m.Env.PyObject_RichCompare(m, b, o, int32(2))
	a = m.M
	if f == 0 {
		y = b
		goto e
	}
	aQ = m.G26
	if f == aQ {
		goto t
	}
	aR = m.G14
	if f == aR {
		goto t
	}
	aS = m.G5
	if f != aS {
		goto O
	}
t:
	aT = m.G26
	E = base.B2i32(f == aT)
P:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ad = 0
	if E < ad {
		s = ad
		t = b
		goto c
	}
	F = E
	goto s
J:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G25
	if D == aN {
		goto f
	}
	aO = m.G27
	if D != aO {
		goto Q
	}
	if b != o {
		goto f
	}
	d = 1
	goto a
Q:
	aP = m.G33
	if D != aP {
		goto f
	}
	if b != o {
		goto N
	}
	d = 1
	goto a
O:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	E = aU
	goto P
v:
	if I != 0 {
		d = I
		goto a
	}
	a8 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	a9 = m.G5
	if q != a9 {
		goto R
	}
	ba = m.G5
	if b != ba {
		goto h
	}
	d = 1
	goto a
S:
	a7 = m.Env.PyUnicode_Equal(m, b, p)
	a = m.M
	I = base.B2i32(a7 != 0)
	goto v
g:
	g = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	if g == 0 {
		y = b
		goto e
	}
	a2 = m.G26
	if g == a2 {
		goto w
	}
	a3 = m.G14
	if g == a3 {
		goto w
	}
	a4 = m.G5
	if g != a4 {
		goto T
	}
w:
	a5 = m.G26
	H = base.B2i32(g == a5)
U:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto x
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ag = 0
	if H < ag {
		s = ag
		t = b
		goto c
	}
	I = H
	goto v
M:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G25
	if G == aZ {
		goto g
	}
	a0 = m.G27
	if G != a0 {
		goto V
	}
	if b != p {
		goto g
	}
	d = 1
	goto a
V:
	a1 = m.G33
	if G != a1 {
		goto g
	}
	if b != p {
		goto S
	}
	d = 1
	goto a
T:
	a6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	H = a6
	goto U
W:
	bj = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	d = base.B2i32(bj != 0)
	goto a
h:
	h = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if h == 0 {
		y = b
		goto e
	}
	be = m.G26
	if h == be {
		goto y
	}
	bf = m.G14
	if h == bf {
		goto y
	}
	bg = m.G5
	if h != bg {
		goto X
	}
y:
	bh = m.G26
	K = base.B2i32(h == bh)
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aj = 0
	if K < aj {
		s = aj
		t = b
		goto c
	}
	d = K
	goto a
R:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = m.G25
	if J == bb {
		goto h
	}
	bc = m.G27
	if J != bc {
		goto Z
	}
	if b != q {
		goto h
	}
	d = 1
	goto a
Z:
	bd = m.G33
	if J != bd {
		goto h
	}
	if b != q {
		goto W
	}
	d = 1
	goto a
X:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	K = bi
	goto Y
K:
	r = bl
	goto L
}
func Fn512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G26
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 1 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aK, b, d, aL, y, z, H, aM, aN, f, t, aO, aP, aQ, u int32
	var I, A, J, aR, B, aS, j, K, v, aT, aU, aV, L, N, O, aW int32
	var aX, aY, P, c, Q, aZ, C, a0, k, R, S, a1, a2, a3, T, e int32
	var a4, a5, D, E, U, V, W, X, g, l, Y, Z, a6, a7, aa, h int32
	var ab, ac, ad, ae, n, a8, a9, F, G, af, ag, ah, ai, o, i, aj int32
	var ak, w, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, p int32
	var ay, az, aA, aB, aC, q, x, aD, aE, aF, aG, aH, aI, aJ, r int32
	var ba int64
	_, _ = aQ, aV
	s = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == s {
		r = s
		goto c
	}
	aL = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 29509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107829
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+107209, b)
	a = m.M
b:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aJ = m.G1
	Fn277(m, aJ+29505, 934, aJ+2009)
	a = m.M
	r = s
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = q
	goto c
a:
	aC = m.G1
	Fn277(m, aC+29505, 936, aC+2009)
	a = m.M
	q = 0
	goto d
f:
	Q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, C, a0)
	a = m.M
	if k == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	e = k
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G32
	if a4 == a5 {
		goto A
	}
	g = 0
	l = e
	Y = b + 68
	Z = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	aa = 0
	h = Fn261(m, l, Y, Z, aa)
	a = m.M
	if g == aa {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if h == 0 {
		goto h
	}
	n = m.Env.PyDict_Copy(m, d)
	a = m.M
	if n == 0 {
		p = h
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto C
	}
	o = c
	i = 0
	aj = b + 68
	ak = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	w = m.Env.PyObject_VectorcallDict(m, o, aj, ak, n)
	a = m.M
	if i == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if w == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		q = av
		goto d
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	q = ax
	goto d
E:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, O, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn278(m, B)
	a = m.M
	if P == 0 {
		goto a
	}
	c = P
	goto f
G:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
j:
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	c = j
	goto f
k:
	if l2 != 1 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	A = u
	goto j
l:
	aM = m.G1
	aN = Fn411(m, l3, l1+l2<<2, b+64, d, b+60, l2, y, aM+29509, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto G
	}
	if l2 != 0 {
		A = f
		goto j
	}
	if f != 0 {
		A = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107829
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+107209, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
p:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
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
h:
	p = 0
	goto p
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto J
	}
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, S, a2)
	a = m.M
	if a3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	T = Fn278(m, C)
	a = m.M
	if T == 0 {
		goto h
	}
	e = T
	goto n
A:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto v
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	g = E
	l = D
	Y = b + 64
	Z = 3
	goto B
C:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
M:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	o = F
	i = G
	aj = b + 64
	ak = 2
	goto D
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, r, K, B, L, C, N, aE, aF, D, O, E, P int32
	var s, aG, aH, aI, aJ, aK, Q, F, G, R, aL, S, T, H, i, j int32
	var aM, aN, aO, aP, U, aQ, V, c, d, aR, W, aS, aT, g, X, Y int32
	var Z, aU, aV, aa, aW, aX, aY, t, aZ, k, a0, ab, ac, a1, l, ad int32
	var a2, a3, e, ae, af, ag, a4, a5, ah, a6, a7, a8, a9, ba, ai, aj int32
	var ak, al, am, an, ao, bb, bc, bd, be, u, n, o, ap, aq, f, ar int32
	var I, as, v, w, at, au, h, x, av, aw, p, y, bf, bg, bh, z int32
	var ax, ay, A, az, aA, aB, q int32
	var bi int64
	_, _, _ = aI, a9, bh
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 95884
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 29282
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+107209, b+16)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aB = m.G1
	Fn619(m, aB+95853, 77, aB+2155)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 95884
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 29282
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, y+107209, b+48)
	a = m.M
	goto d
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
g:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto A
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	g = aS
B:
	if g != 0 {
		goto C
	}
	f = 78
a:
	ar = m.G1
	Fn619(m, ar+95853, f, ar+2155)
	a = m.M
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == I {
		h = I
		goto i
	}
	v = as
	w = I
D:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = w
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		q = h
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		q = h
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto f
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 88 + l2<<2
	R = Q
F:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == 0 {
		p = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto F
	}
	H = S
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 88 + H<<2
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if aM == 0 {
		p = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aN != 0 {
		goto H
	}
	p = i + 1
	goto b
v:
	aJ = m.G1
	aK = Fn705(m, l3, K, b+72, b+88, l2, r, aJ+95884)
	a = m.M
	if aK < 0 {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto g
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	aE = m.G1
	aF = Fn705(m, l3, K, b+72, b+88, l2, r, aE+95884)
	a = m.M
	if aF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto k
H:
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aP == 0 {
		goto z
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto G
	}
	goto g
A:
	aT = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	g = aT
	goto B
C:
	X = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if 0 <= X {
		goto M
	}
	n = 78
	o = g
m:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		f = n
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
	goto a
M:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if X != 1 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&1 == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW * (1 - aa&3)
o:
	if t != -1 {
		goto p
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto p
	}
	f = 79
	goto a
q:
	n = 81
	o = e
	goto m
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	an = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if an == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto r
	}
	bb = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	u = bb
s:
	if u != 0 {
		v = d
		w = u
		goto D
	}
	f = 82
	goto a
t:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto c
N:
	a1 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[16])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	e = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if e != 0 {
		goto R
	}
	f = 81
	goto a
O:
	aY = Fn712(m, c)
	a = m.M
	t = aY
	goto o
P:
	aX = m.Env.PyLong_AsLong(m, c)
	a = m.M
	t = aX
	goto o
p:
	k = m.Env.PyUnicode_FromOrdinal(m, t)
	a = m.M
	if k == 0 {
		f = 79
		goto a
	}
	a0 = m.Env.PyObject_SetItem(m, d, c, k)
	a = m.M
	if !(0 <= a0) {
		n = 79
		o = k
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		ak = k
		goto t
	}
	goto c
R:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G33
	if ag == a4 {
		goto S
	}
	a5 = m.G5
	if e != a5 {
		ah = m.G1
		a6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ah + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
		a7 = m.G16
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, ah+29047, b)
		a = m.M
		goto q
	}
S:
	ba = m.Env.PyObject_SetItem(m, d, c, e)
	a = m.M
	if ba < 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto c
	}
	ak = e
	goto t
r:
	if am == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bc != 0 {
		bd = Fn713(m, d, c)
		a = m.M
		u = bd
		goto s
	}
T:
	be = Fn714(m, d, c)
	a = m.M
	u = be
	goto s
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aJ, b, aK, x, y, F, z, aL, aM, g, t, aN, aO, aP, u int32
	var G, f, aQ, d, H, aR, I, aS, J, aT, v, aU, aV, aW, K, L int32
	var aX, e, N, O, aY, P, aZ, Q, a0, a1, h, R, S, i, a2, a3 int32
	var a4, T, U, V, w, A, a5, a6, a7, W, X, a8, a9, c, Y, Z int32
	var aa, ab, ac, B, ba, bb, p, ad, C, ae, af, ag, bc, bd, j, ah int32
	var ai, aj, ak, al, am, an, ao, be, ap, aq, bf, bg, bh, bi, ar, as int32
	var at, au, av, l, n, o, aw, ax, ay, az, aA, aB, aC, aD, k, aE int32
	var D, aF, q, r, aG, aH, aI, s int32
	var bj int64
	_, _, _ = aP, aW, bi
	E = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aK = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == E {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 91164
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107829
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+107209, b+16)
	a = m.M
a:
	aI = m.G1
	Fn780(m, aI+90412, 145, aI+2244)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
i:
	N = 146
	O = 0
	if e != 0 {
		goto u
	}
	l = O
	n = 0
	o = N
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if n == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	if l == 0 {
		k = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		k = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		k = o
		goto b
	}
	aC = l
	aD = o
v:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	k = aD
b:
	aE = m.G1
	Fn780(m, aE+90412, k, aE+2244)
	a = m.M
	D = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == D {
		s = D
		goto c
	}
	q = aF
	r = D
l:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		s = r
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
w:
	aX = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	e = aX
	goto i
x:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aQ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
y:
	aR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[20])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if J == 0 {
		goto w
	}
	aT = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	e = aT
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	f = u
	goto e
h:
	z = 0
	aL = m.G1
	aM = Fn927(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aL+91164, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM < z {
		goto x
	}
	if l2 != 0 {
		f = g
		goto e
	}
	if g != 0 {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 91164
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+107209, b+48)
	a = m.M
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
u:
	aY = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[21])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Q == 0 {
		goto B
	}
	a0 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	h = a0
C:
	if h == 0 {
		l = O
		n = e
		o = N
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto D
	}
	a2 = m.G1
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+53309)
	a = m.M
	ab = 147
E:
	au = 0
	av = ab
F:
	l = h
	n = au
	o = av
	goto j
B:
	a1 = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	h = a1
	goto C
G:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, bb, b+80, int32(-2147483647), B)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	C = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		af = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
I:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if p == 0 {
		au = B
		av = aa
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bd, b+80, int32(-2147483645), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	an = 146
	if j == 0 {
		k = an
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = m.G33
	if ao != be {
		goto J
	}
	q = f
	r = j
	goto l
D:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	U = b + 84
	V = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	if A != a5 {
		goto L
	}
	W = 24
M:
	X = *(*int32)(unsafe.Add(a, uint32(w+W)))
	if X == 0 {
		goto q
	}
	a8 = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, U, -2147483646, 0)
	a = m.M
	c = a8
N:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aa = 147
	if c != 0 {
		goto G
	}
	ab = aa
	goto E
q:
	a9 = m.Env.PyObject_VectorcallDict(m, w, U, int32(-2147483646), int32(0))
	a = m.M
	c = a9
	goto N
L:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if a6&8 == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	W = a7
	goto M
J:
	ap = m.G5
	if j == ap {
		q = f
		r = ap
		goto l
	}
	aq = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aq+29047, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		k = an
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	at = 146
	if as != 0 {
		k = at
		goto b
	}
	aC = j
	aD = at
	goto v
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aJ, b, aK, A, B, J, C, aL, aM, e, u, aN, aO, aP, v int32
	var K, k, L, aQ, D, aR, l, N, w, aS, aT, aU, O, P, Q, aV int32
	var aW, aX, R, c, S, x, T, aY, U, V, n, aZ, a0, W, X, Y int32
	var Z, f, aa, a1, o, a2, a3, a4, a5, a6, d, ab, ac, a7, a8, E int32
	var a9, ba, bb, p, ad, F, ae, af, bc, bd, ag, g, ah, ai, be, bf int32
	var q, aj, ak, bg, bh, G, H, al, am, an, ao, ap, r, h, aq, ar int32
	var as, at, au, av, aw, ax, y, i, j, ay, az, aA, aB, aC, aD, aE int32
	var s, z, aF, aG, aH, t int32
	var bi, aI int64
	_, _, _, _ = aP, aU, aZ, bd
	I = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == I {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107829
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, w+107209, b)
	a = m.M
b:
	aH = m.G1
	Fn780(m, aH+90237, 277, aH+2244)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = s
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		t = s
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = s
	goto c
a:
	aE = m.G1
	Fn780(m, aE+90237, 278, aE+2244)
	a = m.M
	s = 0
	goto l
e:
	S = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	if T < 1 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aY != 16 {
		goto m
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29]))) = V
	n = *(*int32)(unsafe.Add(a, uint32(U+914564+V<<2)+uint32(_consts[35])))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	aZ = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	f = n
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
y:
	a1 = m.G2
	o = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	d = Fn939(m, a2, a1+315, a3, f, a4, a5, a6)
	a = m.M
	if d == 0 {
		p = f
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a8)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	if a7 == E {
		goto z
	}
	a9 = m.G1
	ba = m.G34
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+58629)
	a = m.M
	i = d
	j = E
o:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if i == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
A:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto B
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Q, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	R = Fn783(m, D)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto e
C:
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
h:
	L = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, D, aR)
	a = m.M
	if l == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	c = l
	goto e
j:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	k = v
	goto h
k:
	C = 0
	aL = m.G1
	aM = Fn927(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aL+90375, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < C {
		goto C
	}
	if l2 != 0 {
		k = e
		goto h
	}
	if e != 0 {
		k = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+107209, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
d:
	i = y
	j = 0
	goto o
z:
	bc = m.G5
	bd = Fn796(m, d, bc, b+56)
	a = m.M
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ag)
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if g == ag {
		y = d
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36])))
	q = m.Env.PyUnicode_Join(m, bf, g)
	a = m.M
	if q != 0 {
		goto F
	}
	i = 0
	j = g
	goto o
f:
	ad = m.G1
	Fn780(m, ad+37188, 278, ad+2244)
	a = m.M
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		y = F
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		y = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = F
	goto d
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	W = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if W != 0 {
		f = W
		goto x
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		p = X
		goto f
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	p = Z
	goto f
F:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G32
	if bg == bh {
		goto G
	}
	ap = b + 60
	r = c
	h = 0
	aq = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ar = Fn772(m, r, ap, aq)
	a = m.M
	if h == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if ar != 0 {
		s = ar
		goto l
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
J:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ap = b + 56
	r = G
	h = H
	aq = 2
	goto H
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, Q, aI, t, R, B, S, C, T, D, aJ, aK, E, U, F int32
	var V, u, aL, aM, aN, G, aO, aP, W, H, I, X, aQ, Y, Z, J int32
	var h, i, aR, aS, aT, aU, aa, aV, ab, c, aW, ac, aX, aY, d, K int32
	var L, aZ, p, a0, a1, N, a2, a3, a4, f, a5, a6, a7, a8, a9, O int32
	var ad, ae, af, ba, q, ag, ah, ai, bb, aj, ak, bc, al, am, P, g int32
	var an, ao, bd, be, j, ap, aq, ar, bf, bg, k, as, at, au, bh, bi int32
	var v, av, aw, l, n, o, ax, e, w, ay, az, x, aA, aB, r, y int32
	var bj, bk, bl, z, aC, aD, A, aE, aF, aG, s int32
	var bm int64
	_, _ = aN, bl
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+107209, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aG = m.G1
	Fn780(m, aG+63375, 296, aG+2244)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+107209, b+32)
	a = m.M
	goto d
y:
	r = h + 2
	goto c
z:
	r = h + 3
	goto c
g:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ac == 0 {
		goto A
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = aX
B:
	K = 0
	L = 297
	if d == K {
		P = L
		goto k
	}
	aZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	a0 = m.G5
	if p != a0 {
		goto C
	}
	a1 = m.G5
	if d != a1 {
		goto h
	}
	q = 1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto D
	}
	bb = m.G33
	if ai != bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	e = c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = e
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		s = e
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		s = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto F
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 0 {
		r = H
		goto c
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto G
	}
	J = Y
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
H:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		r = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto I
	}
	r = h + 1
	goto c
v:
	G = 0
	aO = m.G1
	aP = Fn927(m, l3, R, b+56, G, b+72, l2, t, aO+63433, G)
	a = m.M
	if aP < G {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aJ = m.G1
	aK = Fn927(m, l3, R, b+56, D, b+72, l2, t, aJ+63433, D)
	a = m.M
	if aK < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto o
I:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto H
	}
	goto g
A:
	aY = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = aY
	goto B
b:
	Fn746(m, o)
	a = m.M
	Fn746(m, l)
	a = m.M
	ax = m.G1
	Fn780(m, ax+63375, n, ax+2244)
	a = m.M
	e = 0
	goto a
m:
	an = 299
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	j = m.Env.PyUnicode_Replace(m, g, bd, be, int32(-1))
	a = m.M
	if j != 0 {
		goto N
	}
	l = 0
	n = an
	o = g
	goto b
k:
	l = 0
	n = P
	o = K
	goto b
O:
	ba = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(ba != 0)
	goto i
h:
	f = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	l = 0
	n = L
	o = d
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G25
	if N == a2 {
		goto h
	}
	a3 = m.G27
	if N != a3 {
		goto Q
	}
	if d != p {
		goto h
	}
	q = 1
	goto i
Q:
	a4 = m.G33
	if N != a4 {
		goto h
	}
	if d != p {
		goto O
	}
	q = 1
	goto i
P:
	a5 = m.G26
	if f == a5 {
		goto r
	}
	a6 = m.G14
	if f == a6 {
		goto r
	}
	a7 = m.G5
	if f != a7 {
		goto R
	}
r:
	a8 = m.G26
	O = base.B2i32(f == a8)
S:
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
	if af <= O {
		q = O
		goto i
	}
	l = af
	n = L
	o = d
	goto b
R:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	O = a9
	goto S
D:
	bc = m.G33
	if ai != bc {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	g = c
	goto m
E:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		e = ak
		goto a
	}
	P = 298
	goto k
T:
	am = m.Env.PyObject_Str(m, c)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	P = 299
	goto k
N:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ar = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	k = m.Env.PyUnicode_Replace(m, j, bf, bg, int32(-1))
	a = m.M
	if k == 0 {
		l = j
		n = an
		o = K
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	au = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[46])))
	v = m.Env.PyUnicode_Replace(m, k, bh, bi, int32(-1))
	a = m.M
	if v == 0 {
		l = 0
		n = 300
		o = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = v
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = v
	goto a
}
func Fn983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, ay, b, az, C, D, Q, E, aA, aB, o, y, aC, aD, aE, z int32
	var R, l, F, G, n, A, aF, aG, aH, S, T, aI, U, aJ, V, aK int32
	var aL, c, W, X, aM, t, aN, aO, H, aP, aQ, aR, j, aS, aT, aU int32
	var aV, aW, I, Y, Z, aa, aX, u, ab, ac, p, h, ad, J, aY, B int32
	var aZ, ae, a0, af, a1, a2, d, ag, ah, a3, v, a4, a5, K, a6, a7 int32
	var a8, k, a9, ba, bb, bc, bd, L, ai, aj, ak, be, w, al, am, s int32
	var i, an, N, bf, ao, bg, ap, bh, aq, bi, bj, O, ar, as, at, au int32
	var e, f, g, av, bk, q, r, aw, ax, x int32
	var bl int64
	_, _ = aE, aH
	P = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	az = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107829
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, A+107209, b)
	a = m.M
b:
	at = m.G1
	Fn780(m, at+23731, 347, at+2244)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
d:
	if q == 0 {
		x = r
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		x = r
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		x = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	x = r
	goto c
a:
	Fn746(m, e)
	a = m.M
	Fn746(m, f)
	a = m.M
	av = m.G1
	Fn780(m, av+23731, g, av+2244)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = bk
	r = F
	goto d
l:
	e = 0
	f = au
	g = G
	goto a
x:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto y
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, n, U)
	a = m.M
	c = aK
z:
	if c != 0 {
		goto A
	}
	e = n
	f = 0
	g = G
	goto a
B:
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
i:
	F = 0
	G = 349
	n = Fn948(m, l, F, F)
	a = m.M
	if n != 0 {
		goto x
	}
	au = 0
	goto l
j:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	l = z
	goto i
k:
	E = 0
	aA = m.G1
	aB = Fn927(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aA+23813, E)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < E {
		goto B
	}
	if l2 != 0 {
		l = o
		goto i
	}
	if o != 0 {
		l = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107829
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, y+107209, b+32)
	a = m.M
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
y:
	aL = m.Env.PyObject_GetAttr(m, n, U)
	a = m.M
	c = aL
	goto z
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	aN = m.G5
	if t != aN {
		goto E
	}
	aO = m.G5
	if c != aO {
		goto e
	}
	u = 1
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	p = 0
	h = Fn948(m, l, p, p)
	a = m.M
	if u == p {
		goto F
	}
	ad = 350
	if h != 0 {
		goto G
	}
	e = p
	f = 0
	g = ad
	goto a
H:
	aX = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	u = base.B2i32(aX != 0)
	goto f
e:
	j = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if j == 0 {
		au = c
		goto l
	}
	aS = m.G26
	if j == aS {
		goto o
	}
	aT = m.G14
	if j == aT {
		goto o
	}
	aU = m.G5
	if j != aU {
		goto I
	}
o:
	aV = m.G26
	I = base.B2i32(j == aV)
J:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aa = 0
	if I < aa {
		e = aa
		f = c
		g = G
		goto a
	}
	u = I
	goto f
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G25
	if H == aP {
		goto e
	}
	aQ = m.G27
	if H != aQ {
		goto K
	}
	if c != t {
		goto e
	}
	u = 1
	goto f
K:
	aR = m.G33
	if H != aR {
		goto e
	}
	if c != t {
		goto H
	}
	u = 1
	goto f
I:
	aW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	I = aW
	goto J
F:
	B = 351
	if h != 0 {
		goto L
	}
	e = p
	f = 0
	g = B
	goto a
G:
	J = m.Env.PyList_New(m, int32(1))
	a = m.M
	if J == 0 {
		e = p
		f = h
		g = ad
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	q = l
	r = J
	goto d
L:
	aZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if af == 0 {
		goto M
	}
	a1 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = a1
N:
	if d != 0 {
		goto O
	}
	e = h
	f = 0
	g = B
	goto a
M:
	a2 = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = a2
	goto N
O:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a3 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	a4 = m.G5
	if v != a4 {
		goto P
	}
	a5 = m.G5
	if d != a5 {
		goto g
	}
	w = 1
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = 0
	i = Fn948(m, l, s, s)
	a = m.M
	if w == s {
		goto Q
	}
	an = 352
	if i != 0 {
		goto R
	}
	e = s
	f = 0
	g = an
	goto a
S:
	be = m.Env.PyUnicode_Equal(m, d, v)
	a = m.M
	w = base.B2i32(be != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, d, v, int32(2))
	a = m.M
	if k == 0 {
		e = p
		f = d
		g = B
		goto a
	}
	a9 = m.G26
	if k == a9 {
		goto s
	}
	ba = m.G14
	if k == ba {
		goto s
	}
	bb = m.G5
	if k != bb {
		goto T
	}
s:
	bc = m.G26
	L = base.B2i32(k == bc)
U:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ak = 0
	if L < ak {
		e = ak
		f = d
		g = B
		goto a
	}
	w = L
	goto h
P:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G25
	if K == a6 {
		goto g
	}
	a7 = m.G27
	if K != a7 {
		goto V
	}
	if d != v {
		goto g
	}
	w = 1
	goto h
V:
	a8 = m.G33
	if K != a8 {
		goto g
	}
	if d != v {
		goto S
	}
	w = 1
	goto h
T:
	bd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	L = bd
	goto U
Q:
	ao = 353
	if i != 0 {
		goto W
	}
	e = s
	f = 0
	g = ao
	goto a
R:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N == 0 {
		e = s
		f = i
		g = an
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(bf))) = i
	q = l
	r = N
	goto d
W:
	bg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[49])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aq == 0 {
		goto X
	}
	bi = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	O = bi
Y:
	if O != 0 {
		goto Z
	}
	e = i
	f = 0
	g = ao
	goto a
X:
	bj = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	O = bj
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	q = l
	r = O
	goto d
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, aU, b, aV, K, L, aa, N, aW, aX, i, z, aY, aZ, a0, A int32
	var ab, O, ac, a1, a2, f, B, a3, a4, a5, ad, ae, af, a6, a7, ag int32
	var ah, ai, aj, ak, C, a8, al, a9, D, P, E, F, am, G, c, s int32
	var j, h, ba, bb, an, bc, Q, ao, R, ap, S, aq, T, ar, as, bd int32
	var be, bf, at, au, av, aw, d, ax, ay, bg, az, bh, aA, bi, bj, e int32
	var bk, t, bl, bm, U, bn, bo, bp, aB, g, bq, br, bs, bt, bu, V int32
	var aC, aD, bv, u, aE, aF, bw, aG, bx, aH, by, bz, W, aI, aJ, l int32
	var v, w, x, aK, aL, n, o, p, aM, aN, q, r, aO, X, Y, H int32
	var I, aP, aQ, k, J, aR, aS, aT, y int32
	var bA int64
	_, _ = a0, a5
	Z = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aV = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == Z {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 21821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107829
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+107209, b)
	a = m.M
a:
	aT = m.G1
	Fn780(m, aT+21769, 846, aT+2244)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = k
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		y = k
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = k
	goto c
o:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		k = I
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		k = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	goto d
p:
	if X == 0 {
		k = Y
		goto d
	}
	H = X
	I = Y
	goto o
b:
	aO = m.G1
	Fn780(m, aO+21769, r, aO+2244)
	a = m.M
	X = q
	Y = ac
	goto p
B:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G11
	if af == a6 {
		goto C
	}
	a7 = m.G13
	if af != a7 {
		goto D
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag <= 1073741823 {
		goto E
	}
	G = 0
	c = f
	s = 0
i:
	j = G
	h = 0
F:
	if s != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto H
	}
	if an <= j {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bc+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ao < 1073741824 {
		S = Q
		aq = ao
		goto q
	}
	T = Q
r:
	aw = j + 1
	d = T
I:
	if h == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aA == 0 {
		goto J
	}
	bi = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	e = bi
K:
	if e != 0 {
		goto L
	}
	n = d
	o = c
	p = 849
k:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		q = n
		r = p
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		q = n
		r = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = n
	r = p
	goto b
M:
	if i == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[50])))
	f = Fn772(m, a2, b+60, -2147483647)
	a = m.M
	if f != 0 {
		goto B
	}
	q = 0
	r = 848
	goto b
m:
	if l2 != 1 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	O = A
	goto l
n:
	N = 0
	aW = m.G1
	aX = Fn927(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, aW+21821, N)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < N {
		goto M
	}
	if l2 != 0 {
		O = i
		goto l
	}
	if i != 0 {
		O = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 21821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107829
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, z+107209, b+32)
	a = m.M
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if w == 0 {
		q = v
		r = x
		goto b
	}
	n = v
	o = w
	p = x
	goto k
t:
	if 1073741823 < P {
		G = D
		c = E
		s = F
		goto i
	}
	am = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		G = D
		c = E
		s = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	G = D
	c = E
	s = F
	goto i
D:
	aj = 0
	ak = 848
	C = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if C != 0 {
		goto P
	}
	l = f
	v = aj
	w = 0
	x = ak
	goto f
E:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = 0
	D = ai
	P = ah
	E = f
	F = ai
	goto t
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if al == 0 {
		l = f
		v = aj
		w = C
		x = ak
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	D = -1
	P = a9
	E = C
	F = al
	goto t
Q:
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aH == 0 {
		goto R
	}
	by = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	W = by
S:
	if W != 0 {
		goto T
	}
	n = d
	o = c
	p = 850
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		goto U
	}
	X = h
	Y = av
	goto p
G:
	ar = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ar != 0 {
		aw = j
		d = ar
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto e
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn804(m, as, be)
	a = m.M
	if bf != 0 {
		goto V
	}
	n = h
	o = c
	p = 848
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	T = S
	goto r
H:
	if an <= j {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		T = R
		goto r
	}
	S = R
	aq = ap
	goto q
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
U:
	q = h
	r = 851
	goto b
J:
	bj = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	e = bj
	goto K
L:
	bk = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[52])))
	bl = m.G5
	if t != bl {
		goto W
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	u = 1
h:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if u == 0 {
		j = aw
		h = d
		goto F
	}
	goto Q
X:
	bv = m.Env.PyUnicode_Equal(m, e, t)
	a = m.M
	u = base.B2i32(bv != 0)
	goto h
g:
	aB = 849
	g = m.Env.PyObject_RichCompare(m, e, t, int32(2))
	a = m.M
	if g != 0 {
		goto Y
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G25
	if U == bn {
		goto g
	}
	bo = m.G27
	if U != bo {
		goto Z
	}
	if e != t {
		goto g
	}
	u = 1
	goto h
Z:
	bp = m.G33
	if U != bp {
		goto g
	}
	if e != t {
		goto X
	}
	u = 1
	goto h
Y:
	bq = m.G26
	if g == bq {
		goto w
	}
	br = m.G14
	if g == br {
		goto w
	}
	bs = m.G5
	if g != bs {
		goto aa
	}
w:
	bt = m.G26
	V = base.B2i32(g == bt)
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= V {
		u = V
		goto h
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
aa:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bu
	goto ab
R:
	bz = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	W = bz
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	H = d
	I = W
	goto o
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, D, E, I, aG, aH, k, u, aI, aJ, aK, v, J int32
	var f, K, L, c, d, aL, N, aM, O, aN, aO, g, r, aP, P, aQ int32
	var Q, aR, aS, l, F, R, S, T, q, U, V, W, X, Y, Z, aa int32
	var aT, aU, e, ab, ac, ad, ae, aV, aW, aX, aY, af, ag, ah, ai, w int32
	var aj, ak, aZ, a0, a1, s, al, x, am, a2, a3, a4, a5, an, y, ao int32
	var ap, aq, n, ar, as, at, au, h, i, av, a6, G, z, A, aw, o int32
	var p, ax, ay, j, B, az, aA, aB, aC, C, a7, a8, a9, aD, t int32
	var ba int64
	_, _ = aK, a9
	H = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aF = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == H {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 7985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107829
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, C+107209, b)
	a = m.M
c:
	aD = m.G1
	Fn1193(m, aD+7954, 260, aD+2429)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
w:
	if k == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
f:
	K = 0
	L = m.Env.PyList_New(m, K)
	a = m.M
	if L == K {
		goto x
	}
	c = L
	d = 0
b:
	aL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if O == 0 {
		goto y
	}
	aN = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	g = aN
z:
	r = 266
	if g == 0 {
		h = d
		i = r
		goto a
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[55])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto A
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	l = aR
B:
	F = 0
	if l == F {
		n = F
		goto g
	}
	R = m.Env.PyObject_Size(m, l)
	a = m.M
	if R != -1 {
		goto C
	}
	n = l
g:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if n == 0 {
		h = d
		i = r
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		h = d
		i = r
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		h = d
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = d
	i = r
a:
	av = m.G1
	Fn1193(m, av+7954, i, av+2429)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a6
	z = 0
	A = h
D:
	if 1073741823 < G {
		o = z
		p = A
		goto h
	}
	aw = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = z
		p = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = z
	p = A
h:
	if p == 0 {
		j = o
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		j = o
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		j = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = o
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = j
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		t = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = j
	goto d
k:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	f = v
	goto f
l:
	aG = m.G1
	aH = Fn1234(m, l3, l1+l2<<2, b+56, b+52, l2, D, aG+7985)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto w
	}
	if l2 != 0 {
		f = k
		goto f
	}
	if k != 0 {
		f = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107829
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+107209, b+32)
	a = m.M
	goto c
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
x:
	aq = m.G1
	Fn1193(m, aq+7954, 265, aq+2429)
	a = m.M
	j = 0
	goto e
y:
	aO = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	g = aO
	goto z
A:
	aS = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	l = aS
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	q = m.Env.PyLong_FromSsize_t(m, R)
	a = m.M
	if q == 0 {
		n = F
		goto g
	}
	U = Fn1263(m, g, q)
	a = m.M
	if !(0 <= U) {
		n = q
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
H:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e != 0 {
		goto I
	}
	h = d
	i = 267
	goto a
r:
	if ai == 0 {
		goto J
	}
	w = Fn1251(m, c, e, 1)
	a = m.M
	if w != 0 {
		goto K
	}
	h = e
	i = 269
	goto a
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto L
	}
	o = c
	p = d
	goto h
I:
	if d == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G26
	if e == aV {
		goto s
	}
	aW = m.G14
	if e == aW {
		goto s
	}
	aX = m.G5
	if e != aX {
		goto M
	}
s:
	aY = m.G26
	ai = base.B2i32(e == aY)
	goto r
M:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ai = af
		goto r
	}
	h = e
	i = 268
	goto a
L:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	G = ah
	z = c
	A = d
	goto D
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	a1 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	if aZ != a0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al <= x {
		goto t
	}
	if x <= al>>1 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a2+x<<2))) = s
P:
	d = e
	goto b
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		c = w
		d = e
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		c = w
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = w
	d = e
	goto b
j:
	h = e
	i = 271
	goto a
N:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = 0
	y = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), an)
	a = m.M
	if y == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = e
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto P
t:
	a3 = m.Env.PyList_Append(m, c, s)
	a = m.M
	if 0 <= a3 {
		d = e
		goto b
	}
	goto j
	goto j
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, Q, l, R, y, S, z, T, A, U, B, aK, aL, C int32
	var V, D, W, E, X, n, aM, aN, aO, F, aP, aQ, Y, Z, G, H int32
	var aR, I, J, d, e, aS, aT, aU, aV, aa, ab, K, o, aW, L, aX int32
	var g, ac, ad, aY, aZ, a0, ae, c, a1, a2, N, O, af, ag, ah, ai int32
	var h, f, aj, ak, al, p, am, an, ao, ap, aq, ar, q, as, at, au int32
	var av, i, r, aw, ax, s, ay, az, t, aA, aB, j, u, a3, a4, a5 int32
	var v, aC, aD, w, aE, aF, x, aG, aH, aI, k int32
	var a6, a7 int64
	_, _ = aO, a5
	P = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64739
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+107209, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aI = m.G1
	Fn1332(m, aI+64712, 322, aI+2799)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64739
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+107209, b+32)
	a = m.M
	goto b
w:
	j = e + 2
	goto a
x:
	j = e + 3
	goto a
y:
	j = l2 + H
	goto a
e:
	ab = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[61])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aW, L, aX)
	a = m.M
	if g == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		c = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	c = g
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G32
	if a1 == a2 {
		goto A
	}
	h = c
	f = 0
	aj = b + 68
	ak = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	al = 0
	p = Fn1326(m, h, aj, ak, al)
	a = m.M
	if f == al {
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
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto C
	}
	au = 327
D:
	av = m.G1
	Fn1332(m, av+64712, au, av+2799)
	a = m.M
	i = 0
E:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		k = i
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
r:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto F
	}
	G = b + 80 + l2<<2
	H = 0
G:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR == 0 {
		goto y
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto G
	}
	J = l2 + I
F:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + J<<2
	e = J
H:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == 0 {
		j = e
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT != 0 {
		goto I
	}
	j = e + 1
	goto a
t:
	F = 0
	aP = m.G1
	aQ = Fn1408(m, l3, R, b+64, F, b+80, l2, l, aP+64739, F)
	a = m.M
	if aQ < F {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aK = m.G1
	aL = Fn1408(m, l3, R, b+64, B, b+80, l2, l, aK+64739, B)
	a = m.M
	if aL < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aV == 0 {
		goto x
	}
	aa = e + 4
	if aa != 3 {
		d = d + 16
		e = aa
		goto H
	}
	goto e
i:
	au = 326
	goto D
z:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto P
	}
	aY = m.G20
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ad, aZ)
	a = m.M
	if a0 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ae = Fn1334(m, L)
	a = m.M
	if ae == 0 {
		goto i
	}
	c = ae
	goto o
A:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	h = N
	f = O
	aj = b + 64
	ak = 2
	goto B
C:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
S:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = K
	i = q
	goto E
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, d, A, B, f, C, D, aK, x, y, E, F, G, aL int32
	var aM, g, H, I, J, K, L, N, O, P, Q, R, s, S, t, aN int32
	var aO, aP, i, l, aQ, aR, aS, T, U, V, u, z, aT, aU, aV, W int32
	var X, aW, aX, h, Y, Z, q, aY, aa, aZ, ab, a0, a1, c, ac, ad int32
	var e, a2, ae, a3, a4, af, a5, a6, a7, a8, ag, v, ah, ai, aj, ak int32
	var al, am, a9, ba, an, ao, bb, bc, bd, ap, aq, ar, n, as, at, au int32
	var av, j, aw, be, p, r, ax, ay, az, aA, aB, aC, aD, w, bf, bg int32
	var bh, aE, aF, aG, aH, aI, o int32
	var bi int64
	_, _ = aP, bh
	k = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		o = k
		goto c
	}
	A = 1
	if A < l2 {
		goto v
	}
	B = A
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, B+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		o = k
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D == 0 {
		aD = k
		goto g
	}
	o = k
c:
	m.G0 = b + 80
	return o
a:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aI = m.G1
	Fn2591(m, aI+10013, 1214, aI+2886)
	a = m.M
	o = k
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107829
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+107209, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aD
	goto c
x:
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
y:
	F = 1
	if l2 < F {
		goto A
	}
	G = F
B:
	aL = m.G1
	aM = Fn2694(m, l3, l1+l2<<2, b+64, d, b+60, G, x, aL+10040, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM < 0 {
		goto C
	}
	if 0 < l2 {
		i = g
		goto e
	}
	H = (1 - l2) & 7
	if H == 0 {
		N = l2
		goto D
	}
	I = l2
	J = H
E:
	if g == 0 {
		goto j
	}
	K = I + 1
	L = J + -1
	if L != 0 {
		I = K
		J = L
		goto E
	}
	N = K
D:
	if uint32(l2+6) < 7 {
		i = g
		goto e
	}
	O = N + -1
F:
	if g == 0 {
		goto j
	}
	P = O + 8
	if P != 0 {
		O = P
		goto F
	}
	i = g
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto G
	}
	aQ = m.G1
	aR = m.G6
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+53309)
	a = m.M
	j = 1215
b:
	aw = m.G1
	Fn2591(m, aw+10013, j, aw+2886)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = be
	r = 0
l:
	if p == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		o = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		o = r
		goto c
	}
	aD = r
	goto g
v:
	B = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	i = s
	goto e
A:
	G = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+107209, b)
	a = m.M
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[65])))
	if z != aT {
		goto K
	}
	W = 24
L:
	X = *(*int32)(unsafe.Add(a, uint32(u+W)))
	if X == 0 {
		goto n
	}
	aW = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, U, -2147483646, 0)
	a = m.M
	h = aW
M:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	q = 1215
	if h == 0 {
		j = q
		goto b
	}
	aY = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ab == 0 {
		goto N
	}
	a0 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, aa)
	a = m.M
	c = a0
O:
	if c == 0 {
		n = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ae == 0 {
		goto Q
	}
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+14230)
	a = m.M
	if a4 != 0 {
		n = e
		goto d
	}
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if af != 0 {
		v = af
		goto q
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		n = e
		goto d
	}
	a6 = m.G1
	a7 = m.G24
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+53462)
	a = m.M
	n = e
d:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if c == 0 {
		j = q
		goto b
	}
P:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		j = q
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = q
	goto b
n:
	aX = m.Env.PyObject_VectorcallDict(m, u, U, int32(-2147483646), int32(0))
	a = m.M
	h = aX
	goto M
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aU&8 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)+28))
	W = aV
	goto L
N:
	a1 = m.Env.PyObject_GetAttr(m, h, aa)
	a = m.M
	c = a1
	goto O
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	an = m.Env.PySequence_Contains(m, i, ba)
	a = m.M
	if 0 <= an {
		goto R
	}
	j = 1216
	goto b
Q:
	ag = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ag == 0 {
		n = e
		goto d
	}
	v = ag
	goto q
R:
	if an != 0 {
		goto S
	}
	ao = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[68])))
	bd = m.Env.PyObject_SetItem(m, i, bb, bc)
	a = m.M
	if !(0 <= bd) {
		j = 1217
		goto b
	}
S:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		p = i
		r = ap
		goto l
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	p = i
	r = ar
	goto l
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aM, b, P, z, A, Q, B, R, C, S, D, aN, aO, T, aP int32
	var U, aQ, V, l, aR, E, aS, n, W, F, G, X, H, Y, aT, Z int32
	var aU, aa, f, aV, ab, ac, aW, aX, aY, g, c, h, ad, o, I, J int32
	var aZ, a0, e, ae, a1, a2, i, af, ag, ah, ai, aj, ak, a3, al, a4 int32
	var am, a5, a6, d, an, ao, a7, a8, ap, aq, K, ar, as, at, L, au int32
	var p, N, O, av, j, q, aw, ax, r, ay, az, s, aA, aB, t, aC int32
	var aD, aE, u, a9, ba, bb, v, aF, aG, w, aH, aI, x, aJ, aK, aL int32
	var k int32
	var bc, bd int64
	_, _, _ = aV, aY, bb
	y = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 24268
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29282
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ab = f + 7868
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto A
	}
	ac = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, f+107209, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aL = m.G1
	Fn2841(m, aL+24201, 110, aL+2281)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+107209, b+32)
	a = m.M
	goto d
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 1073741823 {
		goto C
	}
	o = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	e = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	if e == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
E:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[74])))
	i = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	p = 118
g:
	N = c
	O = p
s:
	av = m.G1
	Fn2841(m, av+24201, O, av+2281)
	a = m.M
	j = 0
	q = N
G:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		k = j
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
	goto c
k:
	switch l2 + -2 {
	case 0:
		F = y
		goto u
	case 1:
		goto H
	default:
		goto x
	}
l:
	D = 0
	aN = m.G1
	aO = Fn2888(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aN+24268, D)
	a = m.M
	if aO < D {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		l = T
		goto I
	}
	aP = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto J
	}
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
J:
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	l = V
I:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	E = l2 + 1
	if E == 2 {
		g = l
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aS == 0 {
		aE = E
		goto o
	}
	g = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		g = F
		goto a
	}
	aT = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto P
	}
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
P:
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto a
H:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	F = n
	goto u
y:
	ab = f + 8549
	goto z
A:
	ac = 2
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		o = 1073741824
		goto p
	}
	ad = h + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	o = ad
	goto p
D:
	L = 118
	if 1073741823 < o {
		p = L
		goto g
	}
	au = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		p = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = L
	goto g
F:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if am == 0 {
		goto R
	}
	a5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, I, al)
	a = m.M
	d = a5
S:
	an = 119
	if d == 0 {
		N = i
		O = an
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ap = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto j
	}
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		as = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto j
	}
	as = ar
U:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ap == 0 {
		N = i
		O = an
		goto s
	}
	j = ap
	q = i
	goto G
R:
	a6 = m.Env.PyObject_GetAttr(m, I, al)
	a = m.M
	d = a6
	goto S
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aH, b, aI, z, A, J, aJ, aK, i, p, aL, aM, aN, q, K int32
	var f, g, aO, B, j, aP, L, C, r, aQ, aR, aS, N, O, P, D int32
	var Q, aT, s, c, d, R, S, aU, aV, l, T, U, aW, V, W, aX int32
	var X, aY, Y, t, Z, aa, ab, ac, aZ, ad, a0, ae, a1, a2, n, a3 int32
	var k, h, a4, af, a5, a6, a7, a8, a9, E, ag, ah, F, ba, ai, G int32
	var aj, bb, bc, H, bd, u, ak, v, al, am, be, an, bf, ao, w, ap int32
	var aq, ar, as, bg, at, bh, au, bi, bj, av, x, aw, ax, ay, az, aA int32
	var aB, aC, aD, bk, e, y, aE, aF, aG, o int32
	var bl int64
	_, _ = aN, aS
	I = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aI = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == I {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 24914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107829
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+107209, b)
	a = m.M
b:
	aG = m.G1
	Fn3061(m, aG+24902, 47, aG+1860)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
q:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aW = m.G1
	if l == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aX = m.G14
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < X {
		goto z
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = X + 1
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+92))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aZ = m.G14
	if d == 0 {
		e = aZ
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = m.G14
	if 1073741823 < ad {
		e = a0
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	a1 = m.G14
	if ae != 0 {
		e = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = m.G14
	e = a2
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		o = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		o = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = e
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
B:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
C:
	aT = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	s = j
	c = D
	d = aT
	goto q
D:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = aO
E:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto F
	}
	aP = m.G5
	if j != aP {
		goto A
	}
F:
	L = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if L != 0 {
		B = L
		goto E
	}
	C = 0
	s = C
	c = C
	d = C
	goto q
o:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto h
p:
	aJ = m.G1
	aK = Fn3150(m, l3, l1+l2<<2, b+56, b+52, l2, z, aJ+24914)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto D
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 24914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107829
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+107209, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto p
y:
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a3 = m.G51
	if n == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	if k != h {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	v = n
J:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	be = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto K
	}
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	if w == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bg = m.G26
	if d == 0 {
		e = bg
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = m.G26
	if 1073741823 < at {
		e = bh
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	bi = m.G26
	if au != 0 {
		e = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bj = m.G26
	e = bj
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = s
	if x == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aA = 53
M:
	if l != 0 {
		goto N
	}
	aB = aW + 1860
O:
	if d == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bk = m.G1
	Fn3061(m, bk+24902, aA, aB)
	a = m.M
	e = 0
	goto a
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if af&67108864 == 0 {
		goto P
	}
	a5 = Fn3151(m, k, h)
	a = m.M
	H = a5
t:
	if H == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+88))
	u = bd
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ak
	if u == ak {
		goto i
	}
	v = u
	goto J
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	if -1 < a7 {
		goto e
	}
	if -1 < af {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a8&1073741824 == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if a9&64 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if E == 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ag < 1 {
		goto d
	}
	ah = ag
	F = E + 16
R:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if ba == h {
		u = n
		goto u
	}
	ai = ah + -1
	if ai == 0 {
		goto d
	}
	ah = ai
	F = F + 4
	goto R
e:
	bc = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	H = bc
	goto t
Q:
	G = k
S:
	if G == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if aj != h {
		G = aj
		goto S
	}
	u = n
	goto u
T:
	bb = m.G23
	H = base.B2i32(h == bb)
	goto t
L:
	aA = 0
	goto M
N:
	aB = 0
	goto O
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aI, b, N, n, O, x, P, y, Q, z, R, aJ, aK, A, S int32
	var B, T, C, U, o, aL, aM, aN, aO, aP, V, W, D, E, aQ, F int32
	var G, e, f, aR, aS, aT, aU, X, Y, aV, aW, H, aX, I, aY, i int32
	var Z, aa, aZ, a0, a1, ab, c, a2, a3, J, K, ac, ad, ae, af, j int32
	var g, ag, ah, d, ai, aj, ak, al, a4, am, a5, an, a6, a7, ao, p int32
	var ap, aq, ar, as, at, au, h, q, av, aw, r, ax, ay, s, az, aA int32
	var k, t, a8, a9, ba, u, aB, aC, v, aD, aE, w, aF, aG, aH, l int32
	var bb, bc int64
	_, _ = aN, ba
	L = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+107209, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn3230(m, aH+86811, 75, aH+1058)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+107209, b+32)
	a = m.M
	goto c
x:
	k = f + 2
	goto b
y:
	k = f + 3
	goto b
z:
	k = l2 + E
	goto b
f:
	Y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, I, aY)
	a = m.M
	if i == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto B
	}
	j = c
	g = 0
	ag = b + 68
	ah = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = Fn3260(m, j, ag, ah)
	a = m.M
	if g == 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[83])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if an == 0 {
		goto D
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, H, am, d)
	a = m.M
	ao = a6
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao < 0 {
		goto F
	}
	if 1073741823 < p {
		goto q
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto r
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		l = h
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = h
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
s:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 0 {
		goto z
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		k = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto J
	}
	k = f + 1
	goto b
u:
	aO = m.G1
	aP = Fn3343(m, l3, O, b+64, b+80, l2, n, aO+87686)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aJ = m.G1
	aK = Fn3343(m, l3, O, b+64, b+80, l2, n, aJ+87686)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto y
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto I
	}
	goto f
a:
	au = m.G1
	Fn3230(m, au+86811, 76, au+1058)
	a = m.M
	h = 0
	goto r
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn3233(m, I)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	g = K
	ag = b + 64
	ah = 3
	goto C
D:
	a7 = m.Env.PyObject_SetAttr(m, H, am, d)
	a = m.M
	ao = a7
	goto E
F:
	if 1073741823 < p {
		goto a
	}
	at = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aM, b, P, D, E, Q, F, R, G, S, H, aN, aO, T, aP int32
	var U, aQ, V, r, aR, I, aS, s, W, J, K, X, L, Y, aT, Z int32
	var aU, aa, l, aV, ab, ac, aW, aX, aY, g, ad, t, N, O, ae, aZ int32
	var af, ag, i, a0, a1, ah, ai, aj, ak, al, c, am, an, ao, u, d int32
	var ap, a2, a3, a4, aq, a5, a6, a7, n, ar, a8, a9, ba, bb, e, o int32
	var p, as, at, j, k, au, f, h, av, aw, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, y, bc, bd, be, z, aE, aF, A, aG, aH, B, aI int32
	var aJ, aK, q int32
	var bf, bg, aL int64
	_, _, _, _ = aV, aY, a0, be
	C = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62367
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ab = l + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto y
	}
	ac = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+107209, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aK = m.G1
	Fn3811(m, aK+62338, 5031, aK+1634)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62367
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+107209, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[86])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+941508+ag<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(i))) = aL
	a0 = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
D:
	u = 5034
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = c
		k = u
		goto a
	}
	ap = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	e = Fn3795(m, n+765856, ar, a8, c, a9, ba, bb)
	a = m.M
	if e == ar {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
e:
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		q = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = f
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto E
	default:
		goto v
	}
n:
	H = 0
	aN = m.G1
	aO = Fn3972(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62367, H)
	a = m.M
	if aO < H {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		r = T
		goto F
	}
	aP = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
G:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	r = V
F:
	if 1 < uint32(l2) {
		g = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aD = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		g = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if aS == 0 {
		aD = I
		goto q
	}
	g = r
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	aT = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
M:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto b
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	J = s
	goto t
w:
	ab = l + 8549
	goto x
y:
	ac = 2
	goto z
a:
	au = m.G1
	Fn3811(m, au+62338, k, au+1634)
	a = m.M
	f = 0
	h = j
	goto e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ah = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto A
	}
	ai = 5031
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		k = ai
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	k = ai
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		j = c
		k = u
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		j = c
		k = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	k = u
	goto a
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, d, aL, B, aM, G, aN, aO, H, h, I, i, J, aP, K int32
	var aQ, L, j, N, aR, O, aS, P, k, Q, aT, R, aU, S, l, T int32
	var aV, U, aW, V, n, W, aX, X, aY, Y, o, p, q, r, s, Z int32
	var t, aa, aZ, ab, ac, u, a0, C, a1, a2, a3, a4, ad, v, a5, a6 int32
	var a7, a8, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, a9, w, ba, bb, as, bc, x, at, au, e, av, aw, ax, ay, az int32
	var aA, f, D, y, aB, aC, aD, z, aE, bd, be, bf, bg, bh, E, F int32
	var A, aF, aG, aH, aI, aJ int32
	var g, bi, bj, bk, bl, bm int64
	_, _, _, _ = a0, a4, a7, bh
	aK = m.G0
	b = aK - 160
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = 0
	aN = m.G1
	aO = Fn4926(m, l3, l1+l2<<2, b+64, b+112, G, B, aN+27144)
	a = m.M
	if aO < G {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H != 0 {
		i = H
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	i = h
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		j = J
		goto o
	}
	aP = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < K {
		goto p
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K + 1
p:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	j = L
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N != 0 {
		k = N
		goto q
	}
	aR = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < O {
		goto r
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = O + 1
r:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	k = P
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		l = Q
		goto s
	}
	aT = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto t
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
t:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	l = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if T != 0 {
		n = T
		goto u
	}
	aV = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < U {
		goto v
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = U + 1
v:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	n = V
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if W != 0 {
		o = W
		goto w
	}
	aX = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < X {
		goto x
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = X + 1
x:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	o = Y
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p != 0 {
		goto y
	}
	z = b + 64
c:
	aE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 27144
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, aE+97321, b+48)
	a = m.M
	E = 0
i:
	F = E
z:
	A = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if A == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	aH = F + 4
	if aH != 40 {
		F = aH
		goto z
	}
	aI = m.G1
	Fn4659(m, aI+27117, 742, aI+1823)
	a = m.M
	aJ = 0
A:
	m.G0 = b + 160
	return aJ
a:
	D = 0
B:
	y = *(*int32)(unsafe.Add(a, uint32(b+112+D)))
	if y == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aD = D + 4
	if aD != 40 {
		D = aD
		goto B
	}
	aJ = f
	goto A
j:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = az
	goto a
f:
	av = m.G1
	Fn4659(m, av+27117, 742, av+1823)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		f = 0
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 0
	if ax != 0 {
		f = ay
		goto a
	}
	az = ay
	aA = e
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
L:
	a9 = m.G2
	w = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	x = Fn4943(m, ba, a9+2554, bb, c, as, as, bc)
	a = m.M
	if x == 0 {
		e = c
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		f = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = x
		aA = c
		goto j
	}
	f = x
	goto a
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ae = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto k
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto f
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 27144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 29282
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+107209, b+16)
	a = m.M
	E = ad
	goto i
b:
	E = 0
	goto i
g:
	if l2 != 0 {
		goto h
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 27144
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, C+97321, b)
	a = m.M
	goto b
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		z = b + 64 | 4
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		z = b + 64 | 8
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		z = b + 64 | 12
		goto c
	}
	Z = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	if aa < 1 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 196 {
		goto l
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+948100+ac<<2)+3644))
	base.MemoryFill(m, u, int32(0), int32(196))
	a0 = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto k
}
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, L, n, N, w, O, x, P, y, Q, aI, aJ, z, R int32
	var A, S, B, T, o, aK, aL, aM, aN, aO, U, V, C, D, aP, E int32
	var F, d, e, aQ, aR, aS, aT, W, X, G, aU, H, aV, h, Y, Z int32
	var aW, aX, aY, aa, c, aZ, ab, a0, ac, a1, a2, f, a3, a4, I, J int32
	var ad, ae, af, ag, i, g, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, j, p, au, av, q, aw, ax, r, ay, az, k, s, a5 int32
	var a6, a7, t, aA, aB, u, aC, aD, v, aE, aF, aG, l int32
	var a8, a9 int64
	_, _ = aM, a7
	K = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == K {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 97265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+107209, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aG = m.G1
	Fn5594(m, aG+97170, 48, aG+1976)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 97265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+107209, b+32)
	a = m.M
	goto c
w:
	k = e + 2
	goto b
x:
	k = e + 3
	goto b
y:
	k = l2 + D
	goto b
f:
	X = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[110])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[111])))
	aV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aU, H, aV)
	a = m.M
	if h == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		c = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	c = h
o:
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto A
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, G, ab)
	a = m.M
	f = a1
B:
	if f == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto D
	}
	i = c
	g = 0
	ah = b + 68
	ai = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aj = 0
	ak = Fn5607(m, i, ah, ai, aj)
	a = m.M
	if g == aj {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ak == 0 {
		goto a
	}
	j = ak
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		l = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		l = j
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
r:
	U = 3
	V = l2 & U
	if V == U {
		F = l2
		goto G
	}
	C = b + 80 + l2<<2
	D = 0
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == 0 {
		goto y
	}
	E = D + 1
	if V^E != 3 {
		C = C + 4
		D = E
		goto H
	}
	F = l2 + E
G:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + F<<2
	e = F
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == 0 {
		k = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto J
	}
	k = e + 1
	goto b
t:
	aN = m.G1
	aO = Fn5685(m, l3, N, b+64, b+80, l2, n, aN+97265)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aI = m.G1
	aJ = Fn5685(m, l3, N, b+64, b+80, l2, n, aI+97265)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
J:
	aS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aS == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aT == 0 {
		goto x
	}
	W = e + 4
	if W != 3 {
		d = d + 16
		e = W
		goto I
	}
	goto f
a:
	at = m.G1
	Fn5594(m, at+97170, 52, at+1976)
	a = m.M
	j = 0
	goto F
z:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Z, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn5615(m, H)
	a = m.M
	if aa == 0 {
		goto a
	}
	c = aa
	goto o
A:
	a2 = m.Env.PyObject_GetAttr(m, G, ab)
	a = m.M
	f = a2
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	i = I
	g = J
	ah = b + 64
	ai = 2
	goto E
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aT, b, N, y, z, O, aU, aV, h, aW, P, aX, Q, A, R int32
	var aY, S, aZ, T, B, U, a0, V, a1, W, C, X, a2, a3, a4, Y int32
	var Z, aa, ab, D, p, a5, E, a6, a7, ac, a8, ad, a9, i, ba, ae int32
	var af, bb, bc, bd, ag, ah, q, ai, aj, r, ak, al, am, F, G, H int32
	var an, be, I, bf, j, ao, ap, bg, bh, bi, aq, d, bj, ar, bk, as int32
	var bl, bm, f, s, at, bn, bo, k, l, au, av, J, K, aw, ax, c int32
	var e, t, u, bp, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, n, v, aN, aO, w, aP, aQ, x, aR, aS, o int32
	var bq, br int64
	_ = bd
	L = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	if l3 == L {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 134
	ba = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	if -1 < l2 {
		goto w
	}
	ae = i + 8549
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if -1 < l2 {
		goto y
	}
	af = i + 29282
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, i+107209, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	am = m.G1
	Fn5882(m, am+110, 2522, am+1538)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
f:
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[116])))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, I, bf)
	a = m.M
	if j == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	d = j
o:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[117])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto B
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	f = bl
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	at = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G32
	if bn == bo {
		goto E
	}
	c = 0
	e = f
	t = b + 48 | 4
	u = -2147483648
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bp = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	if g == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
G:
	az = m.Env.PyObject_Vectorcall(m, e, t, u, g)
	a = m.M
	if c == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if az == 0 {
		goto a
	}
	n = az
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		o = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		o = n
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = n
	goto c
I:
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto v
	}
n:
	aU = m.G1
	aV = Fn5937(m, l3, l1+l2<<2, b+48, b+32, l2, y, aU+134)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aV < 0 {
		goto I
	}
	if h != 0 {
		A = h
		goto L
	}
	aW = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < P {
		goto M
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = P + 1
M:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	A = Q
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		B = R
		goto N
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto O
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
O:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	B = T
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		F = A
		G = B
		H = U
		goto f
	}
	a0 = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto P
	}
	a1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
P:
	W = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	F = A
	G = B
	H = W
	goto f
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	goto n
k:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	a7 = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ac {
		goto R
	}
	a8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a8))) = ac + 1
R:
	ad = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	a9 = m.G5
	F = E
	G = a9
	H = ad
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if 1073741823 < D {
		E = p
		goto k
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = D + 1
	E = p
	goto k
J:
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if Y < 1073741824 {
		goto S
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	E = Z
	goto k
K:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
T:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	p = C
	goto s
S:
	aa = m.G5
	ab = Y + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	D = ab
	p = aa
	goto s
w:
	ae = i + 7868
	goto x
y:
	af = i + 107829
	goto z
a:
	aM = m.G1
	Fn5882(m, aM+110, 2610, aM+1538)
	a = m.M
	n = 0
	goto H
A:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn5889(m, I)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto o
B:
	bm = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	f = bm
	goto C
t:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
D:
	if 1073741823 < s {
		goto a
	}
	aK = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto a
	}
	aL = d
	goto t
E:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
W:
	J = 1
	K = b + 48
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l
	e = k
	t = K
	u = J
	goto g
F:
	if c == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		aL = e
		goto t
	}
	goto a
	goto a
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, e, aM, aN, H, aO, aP, aQ, I, aR, u, aS, k, J int32
	var K, aT, aU, aV, L, f, aW, aX, v, w, N, O, P, Q, i, l int32
	var R, S, aY, aZ, a0, T, U, V, W, X, Y, t, d, Z, a1, a2 int32
	var a3, aa, a4, a5, a6, ab, a7, a8, a9, ac, ba, bb, bc, n, bd, be int32
	var bf, bg, x, o, ad, bh, y, bi, p, ae, af, bj, bk, bl, ag, ah int32
	var ai, g, bm, bn, z, A, aj, ak, al, am, an, q, j, ao, bo, bp int32
	var ap, h, aq, ar, as, at, B, bq, br, C, D, au, av, aw, ax, r int32
	var ay, E, az, bs, bt, bu, s, aA, aB, aC, aD, aE, F, aF, aG, aH int32
	var aI, bv, c, bw, aJ, bx, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aK = G
	}
v:
	m.G0 = b + 32
	return aK
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bx
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aJ = m.G1
	Fn6255(m, aJ+46179, c, aJ+2714)
	a = m.M
	goto c
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI + 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	i = 0
	l = f
	R = b | 4
	S = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	T = 0
	U = Fn6235(m, l, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if U != 0 {
		goto z
	}
	c = 175
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 201
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 174
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+68759)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, u, aS)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		f = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	f = k
	goto e
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 175
	goto a
k:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 175
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	i = w
	l = v
	R = b
	S = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	t = 177
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[125])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[126])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[127])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	x = Fn6233(m, n+819016, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[119])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[132])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, y, bi)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	g = p
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto G
	}
	an = b + 4
	q = g
	j = 0
	ao = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	ap = 0
	h = Fn6235(m, q, an, ao, ap)
	a = m.M
	if j == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	B = 201
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto I
	}
	r = h
	ay = b | 4
	E = 0
	az = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	s = Fn6235(m, r, ay, az, 0)
	a = m.M
	Fn6160(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = B
		goto a
	}
	aC = Fn6701(m, l0, s, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aC == 1 {
		goto w
	}
	if aC != 0 {
		c = B
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = t
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 201
	goto a
q:
	ag = Fn6258(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 201
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
L:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	an = b
	q = z
	j = A
	ao = 3
	goto H
I:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
O:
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
	r = C
	ay = b
	E = D
	az = 4
	goto J
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, c, aF, w, x, H, y, aG, aH, h, p, aI, aJ, aK, q int32
	var I, b, J, aL, aM, aN, aO, r, aP, aQ, aR, K, L, N, O, P int32
	var z, aS, aT, s, aU, aV, j, A, Q, R, S, T, aW, aX, d, U int32
	var V, W, aY, aZ, a0, a1, X, Y, Z, aa, B, a2, a3, ab, a4, a5 int32
	var k, C, ac, ad, ae, a6, af, a7, a8, a9, ba, l, D, ag, ah, bb int32
	var ai, bc, bd, be, bf, bg, aj, bh, ak, bi, n, bj, al, am, an, bk int32
	var bl, t, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, f, az int32
	var i, aA, bm, E, u, F, aB, g, v, aC, aD, o int32
	var bn int64
	_, _ = aK, aR
	G = 0
	aE = m.G0
	c = aE - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	aF = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bn
	if l3 == G {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 57422
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 107829
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+107209, c)
	a = m.M
b:
	O = m.G1
	Fn6255(m, O+57406, 2226, O+2714)
	a = m.M
	o = 0
f:
	m.G0 = c + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		o = g
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		o = g
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto f
l:
	if 1073741823 < E {
		g = u
		goto d
	}
	aB = E + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	if aB != 0 {
		g = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = u
	goto d
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	E = bm
	u = 0
	F = b
	goto l
c:
	aA = m.G1
	Fn6255(m, aA+57406, i, aA+2714)
	a = m.M
	if b != 0 {
		goto m
	}
	g = 0
	goto d
n:
	if P != 0 {
		goto w
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aT
	s = 2228
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = Fn6235(m, aV, c+60, -2147483647, z)
	a = m.M
	if j == z {
		i = s
		goto c
	}
	A = 0
	Fn6291(m, j, A, A, A)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		i = s
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = s
	goto c
x:
	N = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= N {
		P = N
		goto n
	}
	i = 2227
	goto c
y:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
z:
	aL = m.G26
	if b == aL {
		goto o
	}
	aM = m.G14
	if b == aM {
		goto o
	}
	aN = m.G5
	if b != aN {
		goto x
	}
o:
	aO = m.G26
	P = base.B2i32(b == aO)
	goto n
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	b = q
	goto h
k:
	y = 0
	aG = m.G1
	aH = Fn6687(m, l3, l1+l2<<2, c+56, y, c+52, l2, w, aG+57422, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aH < y {
		goto y
	}
	if l2 != 0 {
		b = h
		goto h
	}
	if h != 0 {
		b = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 57422
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 107829
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+107209, c+32)
	a = m.M
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	goto k
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
C:
	T = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aX, c+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	W = 2229
	if d == 0 {
		f = W
		goto a
	}
	aY = m.G26
	if d == aY {
		goto q
	}
	aZ = m.G14
	if d == aZ {
		goto q
	}
	a0 = m.G5
	if d != a0 {
		goto D
	}
q:
	a1 = m.G26
	Y = base.B2i32(d == a1)
E:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if Y != 0 {
		goto F
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a3
	ab = 2230
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = Fn6235(m, a5, c+60, -2147483647, B)
	a = m.M
	if k == B {
		f = ab
		goto a
	}
	C = 0
	Fn6291(m, k, C, C, C)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		f = ab
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	ae = 2230
	if ad == 0 {
		ax = ae
		ay = k
		goto s
	}
	f = ae
a:
	az = m.G1
	Fn6255(m, az+57406, f, az+2714)
	a = m.M
	goto m
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = ax
	goto a
G:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		f = W
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 2229
	if av != 0 {
		f = aw
		goto a
	}
	ax = aw
	ay = d
	goto s
D:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto G
	}
	Y = X
	goto E
F:
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
	if b != af {
		goto H
	}
	e = b
e:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		g = e
		goto d
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	E = at
	u = e
	F = e
	goto l
H:
	a7 = m.G5
	if b == a7 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = m.G33
	if a8 != a9 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = l & 32
	ag = int32(uint32(l)>>2) & 7
	if ag == 1 {
		goto J
	}
	if ag != 2 {
		goto K
	}
	if D == 0 {
		goto L
	}
	if l&64 != 0 {
		goto M
	}
	ah = 28
N:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+ah))))
	n = bb
g:
	if n == 47 {
		e = b
		goto e
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
O:
	an = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, bl, c+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if t != 0 {
		goto P
	}
	f = 2232
	goto a
I:
	bj = m.Env.PyObject_RichCompare(m, b, af, int32(3))
	a = m.M
	al = Fn6765(m, bj)
	a = m.M
	if 0 <= al {
		goto Q
	}
	i = 2231
	goto c
K:
	if D == 0 {
		goto R
	}
	if l&64 != 0 {
		goto S
	}
	aj = 28
T:
	ak = b + aj
U:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = bi
	goto g
L:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	n = bg
	goto g
J:
	if D == 0 {
		goto V
	}
	if l&64 != 0 {
		goto W
	}
	ai = 28
X:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	n = bc
	goto g
M:
	ah = 20
	goto N
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	n = be
	goto g
W:
	ai = 20
	goto X
R:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = bh
	goto U
S:
	aj = 20
	goto T
Q:
	if al != 0 {
		goto i
	}
	e = b
	goto e
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		e = t
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		e = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto e
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, aH, b, d, aI, aJ, C, aK, aL, aM, D, aN, t, aO, k, E int32
	var F, aP, aQ, aR, G, e, aS, aT, u, v, H, I, J, K, g, l int32
	var L, N, aU, O, P, Q, R, S, T, U, aV, w, aW, n, V, W int32
	var aX, aY, aZ, X, f, a0, Y, q, Z, a1, aa, x, a2, ab, a3, a4 int32
	var h, a5, ac, ad, i, ae, a6, a7, a8, o, af, ag, ah, ai, aj, ak int32
	var y, al, am, an, ao, a9, r, ap, aq, j, ar, ba, bb, bc, p, as int32
	var at, au, av, aw, ax, z, ay, az, aA, aB, bd, s, aC, aD, A, aE int32
	var c, be, aF, bf, aG int32
	var bg, bh int64
	B = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aG = B
	}
y:
	m.G0 = b + 32
	return aG
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bf
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto e
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	aF = m.G1
	Fn6255(m, aF+71696, c, aF+2714)
	a = m.M
	goto b
z:
	A = 3298
	if 1073741823 < q {
		c = A
		goto a
	}
	aE = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = A
	goto a
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
c:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aB + 1
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
B:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bh, int64(32))
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = m.Env.PyObject_VectorcallMethod(m, bc, b, int32(-2147483644), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	au = 3303
	if p == 0 {
		c = au
		goto a
	}
	av = Fn6701(m, l0, p, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if av == 1 {
		goto A
	}
	if av != 0 {
		c = au
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
d:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao + 1
	goto b
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G32
	if aS == aT {
		goto D
	}
	g = 0
	l = e
	L = -2147483647
	N = b + 4
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	O = 0
	P = Fn6235(m, l, N, L, O)
	a = m.M
	if g == O {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if P != 0 {
		goto F
	}
	c = 3296
	goto a
x:
	if l2 != 0 {
		goto c
	}
	c = 3303
	goto a
w:
	if l2 != 0 {
		goto d
	}
	c = 3301
	goto a
v:
	aJ = m.G5
	if l2 == aJ {
		goto G
	}
	C = 3295
	if l2 == 0 {
		c = C
		goto a
	}
	aK = m.G1
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+68759)
	a = m.M
	c = C
	goto a
G:
	D = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, t, aO)
	a = m.M
	if k == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		e = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	e = k
	goto h
H:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto n
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, F, aQ)
	a = m.M
	if aR != 0 {
		goto I
	}
	c = 3296
	goto a
n:
	G = Fn6258(m, t)
	a = m.M
	if G != 0 {
		e = G
		goto h
	}
	c = 3296
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
D:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	g = v
	l = u
	L = 2
	N = b
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	U = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, w, aW)
	a = m.M
	if n == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		f = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	f = n
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = m.Env.PyObject_IsInstance(m, a0, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == -1 {
		goto z
	}
	if 1073741823 < q {
		goto q
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if Y == 0 {
		goto j
	}
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[142])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto M
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, x, aa)
	a = m.M
	h = a3
N:
	if h != 0 {
		goto O
	}
	c = 3299
	goto a
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto r
	}
	aX = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, W, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	c = 3298
	goto a
r:
	X = Fn6258(m, w)
	a = m.M
	if X != 0 {
		f = X
		goto p
	}
	c = 3298
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	a4 = m.Env.PyObject_GetAttr(m, x, aa)
	a = m.M
	h = a4
	goto N
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if h != a5 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
Q:
	bg = *(*int64)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bg, int64(32))
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	o = m.Env.PyObject_VectorcallMethod(m, a8, b, int32(-2147483644), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ah = 3301
	if o == 0 {
		c = ah
		goto a
	}
	ai = Fn6701(m, l0, o, b+28)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ai == 1 {
		goto C
	}
	if ai != 0 {
		c = ah
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aM, b, P, D, E, Q, F, R, G, S, H, aN, aO, T, aP int32
	var U, aQ, V, r, aR, I, aS, s, W, J, K, X, L, Y, aT, Z int32
	var aU, aa, l, aV, ab, ac, aW, aX, aY, g, ad, t, N, O, ae, aZ int32
	var af, ag, i, a0, a1, ah, ai, aj, ak, al, c, am, an, ao, u, d int32
	var ap, a2, a3, a4, aq, a5, a6, a7, n, ar, a8, a9, ba, bb, e, o int32
	var p, as, at, j, k, au, f, h, av, aw, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, y, bc, bd, be, z, aE, aF, A, aG, aH, B, aI int32
	var aJ, aK, q int32
	var bf, bg, aL int64
	_, _, _, _ = aV, aY, a0, be
	C = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62367
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ab = l + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto y
	}
	ac = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+107209, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aK = m.G1
	Fn6255(m, aK+62296, 3692, aK+2714)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62367
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+107209, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[147]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+963572+ag<<2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(i))) = aL
	a0 = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
D:
	u = 3695
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = c
		k = u
		goto a
	}
	ap = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[149])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[127])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	e = Fn6233(m, n+821216, ar, a8, c, a9, ba, bb)
	a = m.M
	if e == ar {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
e:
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		q = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = f
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto E
	default:
		goto v
	}
n:
	H = 0
	aN = m.G1
	aO = Fn6687(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62367, H)
	a = m.M
	if aO < H {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		r = T
		goto F
	}
	aP = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
G:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	r = V
F:
	if 1 < uint32(l2) {
		g = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aD = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		g = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if aS == 0 {
		aD = I
		goto q
	}
	g = r
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	aT = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
M:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto b
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	J = s
	goto t
w:
	ab = l + 8549
	goto x
y:
	ac = 2
	goto z
a:
	au = m.G1
	Fn6255(m, au+62296, k, au+2714)
	a = m.M
	f = 0
	h = j
	goto e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ah = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto A
	}
	ai = 3692
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		k = ai
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	k = ai
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		j = c
		k = u
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		j = c
		k = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	k = u
	goto a
}
func Fn7779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aV, b, aW, z, A, Q, aX, aY, h, B, R, C, S, i, aZ int32
	var T, U, a0, a1, a2, V, W, D, X, t, E, l, Y, Z, a3, F int32
	var a4, n, aa, ab, a5, a6, a7, ac, d, a8, ad, a9, ae, ba, bb, e int32
	var u, af, ag, bc, G, bd, o, ah, ai, be, bf, bg, aj, j, bh, bi int32
	var H, I, ak, al, am, an, p, k, ao, ap, aq, c, ar, as, at, au int32
	var av, aw, ax, bj, J, bk, q, ay, az, bl, bm, bn, aA, g, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, K, v, aN, aO, aP, aQ int32
	var L, r, w, bo, N, x, O, aR, f, y, aS, aT, aU, s int32
	var bp int64
	_ = a2
	P = 0
	aV = m.G0
	b = aV - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	aW = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	if l3 == P {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 325
	aZ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if -1 < l2 {
		goto z
	}
	T = i + 8549
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if -1 < l2 {
		goto B
	}
	U = i + 29282
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+107209, b)
	a = m.M
b:
	aU = m.G1
	Fn7703(m, aU+302, 141, aU+2629)
	a = m.M
	s = 0
c:
	m.G0 = b + 48
	return s
k:
	Z = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[154])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[155])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a3, F, a4)
	a = m.M
	if n == 0 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		d = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	d = n
l:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[156])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto E
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	e = ba
F:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto G
	}
	if 1073741823 < u {
		goto m
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ag = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[154])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if o == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		j = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	j = o
n:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G32
	if bh == bi {
		goto I
	}
	p = e
	k = 0
	ao = b + 36
	ap = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aq = 0
	c = Fn7697(m, p, ao, ap, aq)
	a = m.M
	if k == aq {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if c == 0 {
		goto f
	}
	ax = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[154])))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[158])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if q == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		g = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
	g = q
q:
	aB = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if aB != -1 {
		goto L
	}
	K = c
	v = g
	aN = 143
M:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aQ = m.G1
	Fn7703(m, aQ+302, aN, aQ+2629)
	a = m.M
	L = 0
	if K == L {
		f = L
		goto a
	}
	r = K
	w = L
g:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	N = r
	x = w
	O = bo
N:
	if 1073741823 < O {
		f = x
		goto a
	}
	aR = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if aR != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = x
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		s = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		s = f
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Y = l
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	l = t
	goto d
O:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= X {
		l = D
		goto d
	}
	t = D
	E = X
	goto h
P:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto O
	default:
		goto y
	}
j:
	aX = m.G1
	aY = Fn7780(m, l3, l1+l2<<2, b+32, b+28, l2, z, aX+325)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY < 0 {
		goto P
	}
	if h != 0 {
		Y = h
		goto k
	}
	B = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R < 1073741824 {
		t = B
		E = R
		goto h
	}
	l = B
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	goto j
Q:
	C = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if S < 1073741824 {
		t = C
		E = S
		goto h
	}
	l = C
	goto d
z:
	T = i + 7868
	goto A
B:
	U = i + 107829
	goto C
s:
	K = 0
	v = e
	aN = 142
	goto M
t:
	aM = m.G1
	Fn7703(m, aM+302, 143, aM+2629)
	a = m.M
	r = c
	w = 0
	goto g
f:
	aL = m.G1
	Fn7703(m, aL+302, 142, aL+2629)
	a = m.M
	f = 0
	goto a
D:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ab, a6)
	a = m.M
	if a7 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn7705(m, F)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto l
E:
	bb = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	e = bb
	goto F
G:
	if 1073741823 < u {
		goto u
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aK = m.G1
	Fn7703(m, aK+302, 142, aK+2629)
	a = m.M
	f = 0
	goto a
H:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ai, bf)
	a = m.M
	if bg == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn7705(m, G)
	a = m.M
	if aj == 0 {
		goto s
	}
	j = aj
	goto n
I:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	p = H
	k = I
	ao = b + 32
	ap = 3
	goto J
K:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto W
	}
	bl = m.G20
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, az, bm)
	a = m.M
	if bn == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aA = Fn7705(m, J)
	a = m.M
	if aA == 0 {
		goto t
	}
	g = aA
	goto q
L:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if aB == 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto Y
	}
	f = c
	goto a
X:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		r = c
		w = aG
		goto g
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	r = c
	w = aI
	goto g
Y:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	N = c
	x = c
	O = aF
	goto N
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, c, bf, bg, bh, bi, bj, i, W, bk, bl, bm, y, bn, bo int32
	var X, Y, z, bp, Z, J, A, aa, ab, ac, ad, bq, j, K, f, br int32
	var ae, bs, L, af, N, ag, ah, O, P, ai, o, Q, aj, ak, bt, bu int32
	var bv, p, al, am, an, ao, ap, aq, g, ar, as, B, at, au, av, bw int32
	var R, bx, r, aw, ax, by, bz, bA, ay, e, bB, az, bC, aA, bD, bE int32
	var d, aB, aC, bF, aD, h, aE, bG, aF, bH, aG, bI, bJ, bK, aH, s int32
	var aI, aJ, bL, bM, S, T, aK, aL, aM, aN, aO, q, t, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, C, aY, aZ, a0, a1, bN, bO, bP, bQ, D int32
	var a2, a3, a4, u, v, w, x, E, F, G, H, a5, a6, k, l, n int32
	var a7, a8, a9, ba, bb, bc, U, bR, bd, I, V int32
	_, _ = bm, bQ
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto A
	case 1:
		goto B
	default:
		V = 0
	}
m:
	m.G0 = b + 32
	return V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	V = I
	goto m
a:
	U = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == U {
		I = U
		goto b
	}
	bd = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, bd+37302, 454, bd+1010)
	a = m.M
	I = U
	goto b
c:
	if k == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = E
		l = G
		n = H
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		k = E
		l = G
		n = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = E
	l = G
	n = H
	goto c
d:
	if v == 0 {
		k = u
		l = w
		n = x
		goto c
	}
	E = u
	F = v
	G = w
	H = x
	goto n
o:
	a4 = 0
	u = a2
	v = a3
	w = a4
	x = a4
	goto d
e:
	a2 = 0
	a3 = D
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	if B == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[159])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[160])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if r == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	e = r
q:
	bB = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[161])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aA == 0 {
		goto D
	}
	bD = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	d = bD
E:
	if d == 0 {
		a2 = e
		a3 = g
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bF = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if h != 0 {
		goto F
	}
	a0 = bF + 59867
	a1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	bN = m.G1
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+68169, b+16)
	a = m.M
	u = 0
	v = g
	w = a1
	x = d
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		I = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	I = ap
	goto b
t:
	aj = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aj != 0 {
		aq = ai
		g = o
		ar = aj
		as = Q
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		p = o
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn8200(m, ak, bu)
	a = m.M
	if bv == 0 {
		D = o
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto f
j:
	br = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != br {
		goto H
	}
	if ae <= j {
		p = f
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if af < 1073741824 {
		ah = af
		O = L
		goto u
	}
	P = L
v:
	aq = j + 1
	g = f
	ar = P
	as = 0
	goto p
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	if l2 != 0 {
		goto I
	}
	ab = 0
	u = ab
	v = A
	w = ab
	x = aa
	goto d
A:
	bg = m.G5
	if l2 == bg {
		goto J
	}
	if l2 == 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+38944)
	a = m.M
	goto a
J:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		W = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = W + 99019
		bk = m.G43
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		bm = m.Env.PyErr_Format(m, bl, W+10711, b)
		a = m.M
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bn = m.G11
	if y == bn {
		goto K
	}
	bo = m.G13
	if y != bo {
		goto L
	}
K:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		j = X
		K = y
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	j = X
	K = y
	f = i
	goto j
L:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if Z != 0 {
		ai = -1
		o = z
		Q = Z
		goto t
	}
	J = 0
	E = J
	F = z
	G = J
	H = J
	goto n
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad != 0 {
		ai = ac
		o = A
		Q = ad
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = ac
	K = bq
	f = A
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
	P = O
	goto v
H:
	if ae <= j {
		p = f
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+j<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		P = N
		goto v
	}
	ah = ag
	O = N
	goto u
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA == 0 {
		D = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn8169(m, R)
	a = m.M
	if ay == 0 {
		D = g
		goto e
	}
	e = ay
	goto q
D:
	bE = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	d = bE
	goto E
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		aF = aD
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bG
N:
	bH = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		a0 = bH + 14832
		a1 = h
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aH = 0
	s = m.Env.PyObject_VectorcallMethod(m, bK, b+20, int32(-2147483645), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if s == 0 {
		u = aH
		v = g
		w = 0
		x = d
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G32
	if bL == bM {
		goto O
	}
	aO = b + 24
	q = 0
	t = d
	aP = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aQ = 0
	aR = Fn8159(m, t, aO, aP, aQ)
	a = m.M
	if q == aQ {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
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
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if aR == 0 {
		D = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	V = aR
	goto m
O:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
R:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aO = b + 20
	q = T
	t = S
	aP = 2
	goto P
}
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, N, aL, o, O, z, P, A, Q, aM, aN, B, R, C, S int32
	var p, aO, aP, aQ, aR, aS, T, D, E, U, aT, V, W, F, g, h int32
	var aU, aV, aW, aX, X, Y, c, aY, G, aZ, k, Z, aa, a0, a1, a2 int32
	var ab, e, a3, ac, q, ad, r, ae, a4, af, a5, ag, a6, a7, d, a8 int32
	var ah, a9, ai, ba, bb, i, bc, bd, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, j, ay, az, aA, be, s, H, aB, I int32
	var t, J, bf, K, L, u, aC, f, v, aD, aE, l, w, bg, bh, bi int32
	var x, aF, aG, y, aH, aI, aJ, n int32
	var bj int64
	_, _ = aQ, bi
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29282
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+107209, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn8638(m, aJ+81961, 1075, aJ+1614)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+107209, b+32)
	a = m.M
	goto c
A:
	l = g + 2
	goto b
B:
	l = g + 3
	goto b
f:
	Y = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[165])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[166])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn8865(m, a3, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac < 0 {
		goto D
	}
	if 1073741823 < q {
		goto n
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto E
	}
	if r <= 1073741823 {
		goto F
	}
	f = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto G
	}
	D = l2
	E = b + 56 + l2<<2
	U = T
H:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 0 {
		l = D
		goto b
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto H
	}
	F = V
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 56 + F<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aV != 0 {
		goto J
	}
	l = g + 1
	goto b
x:
	aR = m.G1
	aS = Fn8739(m, l3, O, b+64, b+56, l2, o, aR+81980)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aM = m.G1
	aN = Fn8739(m, l3, O, b+64, b+56, l2, o, aM+81980)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aX == 0 {
		goto B
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto I
	}
	goto f
p:
	if 1073741823 < K {
		f = u
		goto g
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	if aC != 0 {
		f = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = u
	goto g
i:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	K = bf
	L = t
	u = J
	goto p
j:
	aB = m.G1
	Fn8638(m, aB+81961, H, aB+1614)
	a = m.M
	I = 0
	if s == I {
		f = I
		goto g
	}
	t = s
	J = I
	goto i
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto q
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, aa, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	s = c
	H = 1076
	goto j
q:
	ab = Fn8634(m, G)
	a = m.M
	if ab != 0 {
		e = ab
		goto m
	}
	s = c
	H = 1076
	goto j
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
r:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = be
	H = aA
	goto j
a:
	ay = m.G1
	Fn8638(m, ay+81961, j, ay+1614)
	a = m.M
	t = c
	J = 0
	goto i
P:
	aw = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = 1076
	if aw == 0 {
		az = e
		aA = ax
		goto r
	}
	j = ax
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	as = 1078
	if d == 0 {
		j = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		j = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 1078
	if au != 0 {
		j = av
		goto a
	}
	az = d
	aA = av
	goto r
D:
	if q <= 1073741823 {
		goto P
	}
	j = 1076
	goto a
E:
	if 1073741823 < r {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
Q:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[167])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto R
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
S:
	if d == 0 {
		goto s
	}
	a8 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[168])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ai == 0 {
		goto T
	}
	ba = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	i = ba
U:
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aj != 0 {
		t = c
		J = aj
		goto i
	}
	j = 1078
	goto a
F:
	ae = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	K = ae
	L = c
	u = c
	goto p
R:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto S
T:
	bb = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	i = bb
	goto U
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, w, J, x, K, aC, aD, y, L, z, N int32
	var q, aE, aF, aG, aH, aI, O, A, B, P, aJ, Q, R, C, i, j int32
	var aK, aL, aM, aN, S, aO, c, aP, aQ, d, T, aR, U, V, aS, aT int32
	var aU, aV, W, X, aW, Y, Z, aX, D, aY, k, aa, ab, aZ, a0, a1 int32
	var ac, f, a2, ad, a3, ae, a4, a5, e, r, af, ag, a6, a7, ah, ai int32
	var E, aj, ak, al, F, am, g, an, ao, ap, aq, ar, l, a8, G, s int32
	var as, h, at, au, n, t, a9, ba, bb, u, av, aw, v, ax, ay, az int32
	var o int32
	var bc int64
	_, _ = aG, bb
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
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
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+107209, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn9258(m, az+50175, 236, az+3054)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 50180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+107209, b+32)
	a = m.M
	goto c
v:
	n = i + 2
	goto b
w:
	n = i + 3
	goto b
f:
	aO = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = m.G14
	aQ = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = base.B2i32(c == aQ) | (base.B2i32(c == aP) | base.B2i32(c == aO))
	if T != 1 {
		goto x
	}
	aR = m.G26
	V = base.B2i32(c == aR)
y:
	if V == 0 {
		goto z
	}
	aS = m.G26
	if d == aS {
		goto m
	}
	aT = m.G14
	if d == aT {
		goto m
	}
	aU = m.G5
	if d != aU {
		goto A
	}
m:
	aV = m.G26
	X = base.B2i32(d == aV)
B:
	if X != 0 {
		goto C
	}
z:
	if T == 0 {
		goto D
	}
	aW = m.G26
	ao = base.B2i32(c == aW)
E:
	if ao == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto G
	}
	h = c
g:
	if d == 0 {
		o = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		o = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 56 + l2<<2
	P = O
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		n = A
		goto b
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto I
	}
	C = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = C
	j = b + 56 + C<<2
J:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		n = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aL != 0 {
		goto K
	}
	n = i + 1
	goto b
s:
	aH = m.G1
	aI = Fn9409(m, l3, I, b+64, b+56, l2, p, aH+50180)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aC = m.G1
	aD = Fn9409(m, l3, I, b+64, b+56, l2, p, aC+50180)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
K:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aN == 0 {
		goto w
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto J
	}
	goto f
o:
	if 1073741823 < G {
		h = s
		goto g
	}
	as = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		h = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	goto g
h:
	if c == 0 {
		h = l
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a8
	s = l
	goto o
a:
	an = m.G1
	Fn9258(m, an+50175, g, an+3054)
	a = m.M
	l = 0
	goto h
x:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= U {
		V = U
		goto y
	}
	g = 238
	goto a
C:
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aX, D, aY)
	a = m.M
	if k == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		f = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	f = k
p:
	a2 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[174])))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ae == 0 {
		goto Q
	}
	a4 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	e = a4
R:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto S
	}
	if 1073741823 < r {
		goto q
	}
	af = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto j
	}
	E = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ak = E
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj
U:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if ah != 0 {
		l = ah
		goto h
	}
	g = 240
	goto a
A:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto B
	}
	g = 238
	goto a
D:
	Y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Y {
		ao = Y
		goto E
	}
	g = 239
	goto a
P:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 != 0 {
		goto V
	}
	g = 240
	goto a
r:
	ac = Fn9265(m, D)
	a = m.M
	if ac != 0 {
		f = ac
		goto p
	}
	g = 240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
Q:
	a5 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	e = a5
	goto R
S:
	F = 240
	if 1073741823 < r {
		g = F
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		g = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = F
	goto a
F:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		l = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	l = d
	goto h
G:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	G = aq
	s = c
	goto o
}
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, ay, az, i, k, aA, aB, aC, l, B int32
	var c, aD, C, aE, D, aF, n, aG, aH, aI, E, F, aJ, e, aK, aL int32
	var aM, aN, G, H, I, J, aO, o, aP, K, aQ, aR, v, aS, L, aT int32
	var aU, f, N, O, P, aV, aW, d, Q, w, R, S, T, U, aX, V int32
	var aY, W, aZ, a0, g, X, Y, a1, a2, j, Z, x, aa, ab, ac, a3 int32
	var a4, p, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var a5, q, y, ar, r, as, h, at, au, av, s int32
	var a6 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == z {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107829
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+107209, b)
	a = m.M
a:
	av = m.G1
	Fn9754(m, av+10500, 191, av+3039)
	a = m.M
	s = 0
e:
	m.G0 = b + 64
	return s
k:
	if e != 0 {
		goto v
	}
	r = 196
f:
	as = m.G1
	Fn9754(m, as+10500, r, as+3039)
	a = m.M
	h = 0
b:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		s = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = h
	goto e
w:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aJ
	goto k
x:
	if i == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
c:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[177])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto w
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = aF
	goto k
i:
	if l2 != 1 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	c = l
	goto c
j:
	ay = m.G1
	az = Fn9856(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+10510)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto x
	}
	if l2 != 0 {
		c = i
		goto c
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+107209, b+32)
	a = m.M
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto j
v:
	aK = m.G26
	if e == aK {
		goto l
	}
	aL = m.G14
	if e == aL {
		goto l
	}
	aM = m.G5
	if e != aM {
		goto z
	}
l:
	aN = m.G26
	H = base.B2i32(e == aN)
A:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if H == 0 {
		goto B
	}
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[177])))
	if o == 0 {
		goto C
	}
	aQ = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	v = aQ
D:
	if v != 0 {
		h = v
		goto b
	}
	r = 197
	goto f
n:
	if 1073741823 < y {
		h = q
		goto b
	}
	ar = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
	goto b
d:
	aq = m.G1
	Fn9754(m, aq+10500, 200, aq+3039)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	y = a5
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	an = m.G1
	Fn9754(m, an+10500, 196, an+3039)
	a = m.M
	h = 0
	goto b
z:
	G = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if G < 0 {
		goto E
	}
	H = G
	goto A
B:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[178])))
	if o == 0 {
		goto F
	}
	aT = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = aT
G:
	N = 199
	if f == 0 {
		r = N
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
H:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		S = w
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R
I:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if d == 0 {
		r = N
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
J:
	aX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[180])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if W == 0 {
		goto K
	}
	aZ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	g = aZ
L:
	if g == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
M:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto h
	}
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		ab = x
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
N:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if p == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto O
	}
	h = d
	goto b
C:
	aR = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	v = aR
	goto D
F:
	aU = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aU
	goto G
K:
	a0 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	g = a0
	goto L
O:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	q = d
	y = ak
	goto n
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aD, b, aE, z, A, I, aF, aG, h, r, aH, aI, aJ, s, J int32
	var c, aK, t, aL, aM, aN, K, L, N, aO, B, aP, n, O, P, aQ int32
	var aR, aS, Q, f, aT, aU, C, D, R, S, T, U, V, o, j, W int32
	var e, X, Y, Z, aa, aV, aW, aX, aY, ab, ac, ad, ae, af, ag, aZ int32
	var E, a0, p, ah, ai, a1, a2, a3, aj, k, a4, a5, l, ak, al, am int32
	var an, a6, a7, i, ao, ap, a8, a9, u, v, aq, ar, as, at, au, av int32
	var w, x, aw, ax, F, G, d, ay, az, aA, g, y, aB, aC, q int32
	var ba int64
	_, _ = aJ, aN
	H = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aE = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == H {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107829
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+107209, b)
	a = m.M
b:
	az = m.G1
	Fn10363(m, az+63355, 184, az+2132)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		q = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = g
	goto d
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	g = c
	goto c
y:
	N = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[184])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, B, aP)
	a = m.M
	if n == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		f = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	f = n
k:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = m.G32
	if aT == aU {
		goto A
	}
	V = b + 60
	o = f
	j = 0
	W = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	e = Fn10355(m, o, V, W)
	a = m.M
	if j == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if e != 0 {
		goto C
	}
	d = 191
a:
	ay = m.G1
	Fn10363(m, ay+63355, d, ay+2132)
	a = m.M
	g = 0
	goto c
D:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aK = m.G5
	if c != aK {
		goto y
	}
	goto j
h:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aF = m.G1
	aG = Fn10455(m, l3, l1+l2<<2, b+56, b+52, l2, z, aF+63368)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto D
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107829
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+107209, b+32)
	a = m.M
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto m
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS != 0 {
		goto G
	}
	d = 191
	goto a
m:
	Q = Fn10356(m, B)
	a = m.M
	if Q != 0 {
		f = Q
		goto k
	}
	d = 191
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
I:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	V = b + 56
	o = C
	j = D
	W = 2
	goto B
C:
	aV = m.G26
	if e == aV {
		goto o
	}
	aW = m.G14
	if e == aW {
		goto o
	}
	aX = m.G5
	if e != aX {
		goto J
	}
o:
	aY = m.G26
	ac = base.B2i32(e == aY)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ac != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
L:
	ag = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[184])))
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		k = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	k = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l != 0 {
		goto N
	}
	d = 194
	goto a
g:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = F
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		d = w
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		d = w
		goto a
	}
	F = w
	G = x
	goto g
J:
	ab = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto K
	}
	w = 191
	x = e
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at <= 1073741823 {
		goto O
	}
	d = 194
	goto a
M:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto P
	}
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ai, a2)
	a = m.M
	if a3 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aj = Fn10356(m, E)
	a = m.M
	if aj == 0 {
		goto u
	}
	k = aj
	goto q
N:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[188])))
	i = m.Env.PyNumber_Add(m, a7, l)
	a = m.M
	if i == 0 {
		w = 194
		x = l
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188])))
	u = m.Env.PyNumber_Add(m, i, a9)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto Q
	}
	if v <= 1073741823 {
		goto R
	}
	g = u
	goto c
Q:
	if v <= 1073741823 {
		goto S
	}
	d = 194
	goto a
R:
	aq = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		g = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = u
	goto c
S:
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 194
	if ar == 0 {
		F = as
		G = i
		goto g
	}
	d = as
	goto a
O:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	av = 194
	if au != 0 {
		d = av
		goto a
	}
	F = av
	G = c
	goto g
}
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, x, y, F, aG, aH, g, q, aI, aJ, aK, r, G int32
	var i, H, aL, z, aM, n, I, s, aN, aO, aP, J, K, L, aQ, aR int32
	var aS, N, e, aT, aU, A, B, O, P, Q, R, S, o, j, T, U int32
	var d, V, W, X, Y, aV, Z, aW, aX, aY, aa, t, ab, aZ, ac, a0 int32
	var ad, ae, a1, af, a2, ag, a3, a4, c, k, ah, a5, ai, a6, aj, a7 int32
	var a8, l, a9, ba, u, ak, al, am, an, ao, ap, aq, ar, as, at, C int32
	var au, av, aw, h, ax, bb, ay, az, D, v, aA, f, w, aB, aC, aD int32
	var p int32
	var bc int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107829
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+107209, b)
	a = m.M
a:
	aD = m.G1
	Fn10363(m, aD+737, 329, aD+2132)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		p = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto d
k:
	if 1073741823 < D {
		f = v
		goto c
	}
	aA = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = v
	goto c
v:
	az = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	D = az
	v = d
	goto k
e:
	ay = m.G1
	Fn10363(m, ay+737, 330, ay+2132)
	a = m.M
	f = 0
	goto c
f:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G32
	if aT == aU {
		goto w
	}
	S = b + 68
	o = e
	j = 0
	T = -2147483648
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d = Fn10355(m, o, S, T)
	a = m.M
	if j == U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if d == 0 {
		goto e
	}
	aV = m.G9
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Z {
		goto y
	}
	aW = m.G9
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	aa = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	t = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483645), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		goto m
	}
	aZ = m.G9
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac
	if ac != 0 {
		goto m
	}
	a0 = m.G9
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if t != 0 {
		goto z
	}
	h = 331
b:
	ax = m.G1
	Fn10363(m, ax+737, h, ax+2132)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bb
	v = 0
	goto k
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn10356(m, z)
	a = m.M
	if N == 0 {
		goto e
	}
	e = N
	goto f
C:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if n == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		e = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	e = n
	goto f
i:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	i = r
	goto h
j:
	aG = m.G1
	aH = Fn10455(m, l3, l1+l2<<2, b+64, b+60, l2, x, aG+772)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < 0 {
		goto C
	}
	if l2 != 0 {
		i = g
		goto h
	}
	if g != 0 {
		i = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107829
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+107209, b+32)
	a = m.M
	goto a
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
w:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
G:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	S = b + 64
	o = A
	j = B
	T = 1
	goto x
z:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	a1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[192])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ag == 0 {
		goto H
	}
	a3 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	c = a3
I:
	k = 332
	if c == 0 {
		h = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
J:
	a5 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aj == 0 {
		goto K
	}
	a7 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	l = a7
L:
	if l == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if u == 0 {
		h = k
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto v
	}
	f = d
	goto c
H:
	a4 = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	c = a4
	goto I
K:
	a8 = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	l = a8
	goto L
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		h = k
		goto b
	}
	C = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		av = C
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		h = k
		goto b
	}
	av = au
N:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		h = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = k
	goto b
}
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, x, y, F, z, aF, aG, h, s, aH, aI, aJ, t int32
	var G, n, H, aK, A, aL, o, I, u, aM, aN, aO, J, K, L, aP int32
	var aQ, aR, N, e, aS, O, aT, P, aU, aV, d, v, Q, aW, R, aX int32
	var S, aY, aZ, f, T, a0, U, a1, V, a2, a3, c, W, X, a4, a5 int32
	var a6, a7, Y, Z, aa, ab, i, ac, a8, B, ad, a9, ba, g, bb, bc int32
	var C, D, ae, af, ag, ah, ai, j, p, aj, bd, be, ak, al, am, an int32
	var ao, ap, aq, ar, k, l, as, at, au, av, aw, ax, ay, az, q, w int32
	var aA, aB, aC, r int32
	var bf int64
	_, _ = aJ, aO
	E = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aE = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 28684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107829
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+107209, b)
	a = m.M
b:
	aC = m.G1
	Fn10794(m, aC+28654, 235, aC+3421)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = q
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	az = m.G1
	Fn10794(m, az+28654, 237, az+3421)
	a = m.M
	q = 0
	goto k
e:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[196])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if P == 0 {
		goto x
	}
	aU = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	d = aU
y:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto z
	}
	if 1073741823 < v {
		goto l
	}
	Q = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[197])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if S == 0 {
		goto A
	}
	aY = m.T0[S].(func(*base.Module, int32, int32) int32)(m, n, R)
	a = m.M
	f = aY
B:
	T = 0
	if f != 0 {
		goto C
	}
	k = 0
	l = T
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto a
	}
	ay = l
D:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
E:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto F
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, L, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	N = Fn10801(m, A)
	a = m.M
	if N == 0 {
		goto a
	}
	e = N
	goto e
G:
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
g:
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aK, A, aL)
	a = m.M
	if o == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	n = t
	goto g
j:
	z = 0
	aF = m.G1
	aG = Fn10983(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, aF+28684, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < z {
		goto G
	}
	if l2 != 0 {
		n = h
		goto g
	}
	if h != 0 {
		n = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107829
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+107209, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	aV = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	d = aV
	goto y
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto J
	}
	if 1073741823 < i {
		goto p
	}
	ac = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a8 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[198])))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		g = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[198])))
	g = ba
c:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G32
	if bb == bc {
		goto K
	}
	ai = b + 68
	j = 0
	p = d
	aj = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ak = 0
	al = Fn10786(m, p, ai, aj, ak)
	a = m.M
	if j == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if al == 0 {
		goto a
	}
	q = al
	goto k
z:
	if 1073741823 < v {
		goto a
	}
	aa = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto a
	}
	ay = e
	goto D
A:
	aZ = m.Env.PyObject_GetAttr(m, n, R)
	a = m.M
	f = aZ
	goto B
C:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto M
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	c = a2
N:
	if c == 0 {
		k = f
		l = T
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	a4 = m.G26
	if c == a4 {
		goto t
	}
	a5 = m.G14
	if c == a5 {
		goto t
	}
	a6 = m.G5
	if c != a6 {
		goto O
	}
t:
	a7 = m.G26
	ab = base.B2i32(c == a7)
	goto o
M:
	a3 = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	c = a3
	goto N
O:
	Y = 0
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Y <= Z {
		ab = Z
		goto o
	}
	k = Y
	l = c
	goto m
J:
	if 1073741823 < i {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = c
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ai = b + 64
	j = D
	p = C
	aj = 3
	goto L
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, q, K, x, L, y, N, z, aK, aL, A, O, B int32
	var P, r, aM, aN, aO, C, aP, aQ, Q, D, E, R, aR, S, T, F int32
	var f, g, aS, aT, aU, aV, U, c, V, aW, W, aX, G, aY, i, X int32
	var Y, aZ, a0, a1, Z, d, a2, aa, a3, ab, a4, a5, e, ac, ad, a6 int32
	var a7, H, I, ae, af, ag, ah, j, h, ai, aj, ak, k, al, am, an int32
	var ao, a8, a9, ap, aq, ar, as, at, l, au, av, aw, ax, ay, n, s int32
	var az, aA, t, aB, aC, o, u, ba, bb, bc, v, aD, aE, w, aF, aG int32
	var aH, p int32
	var bd int64
	_, _ = aO, bc
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 6801
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+107209, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = m.G1
	Fn10794(m, aH+6769, 689, aH+3421)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 6801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+107209, b+32)
	a = m.M
	goto b
y:
	o = f + 2
	goto a
z:
	o = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[194])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[203])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if i == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	d = i
m:
	a2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[204])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ab == 0 {
		goto C
	}
	a4 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a4
D:
	if e == 0 {
		l = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G32
	if a6 == a7 {
		goto E
	}
	j = e
	h = 0
	ai = b + 60
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ak = 0
	k = Fn10786(m, j, ai, aj, ak)
	a = m.M
	if h == ak {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if ap != 0 {
		n = ap
		goto G
	}
f:
	ay = m.G1
	Fn10794(m, ay+6769, 691, ay+3421)
	a = m.M
	n = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		p = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = n
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		o = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = F
	g = b + 72 + F<<2
J:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS == 0 {
		o = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aT != 0 {
		goto K
	}
	o = f + 1
	goto a
v:
	C = 0
	aP = m.G1
	aQ = Fn10983(m, l3, K, b+56, C, b+72, l2, q, aP+6801, C)
	a = m.M
	if aQ < C {
		goto b
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aK = m.G1
	aL = Fn10983(m, l3, K, b+56, z, b+72, l2, q, aK+6801, z)
	a = m.M
	if aL < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
K:
	aU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aV == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto J
	}
	goto e
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if l == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
i:
	l = 0
	goto n
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto P
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, Y, a0)
	a = m.M
	if a1 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Z = Fn10801(m, G)
	a = m.M
	if Z == 0 {
		goto i
	}
	d = Z
	goto m
C:
	a5 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a5
	goto D
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	j = H
	h = I
	ai = b + 56
	aj = 2
	goto F
}
func Fn11082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bd, be, Z, I, bf, bg, bh, J, v, bi, bj, bk, bl, aa, ab int32
	var w, bm, bn, bo, bp, ac, x, y, bq, br, bs, bt, ad, p, A, bu int32
	var bv, ae, af, ag, B, K, bw, ah, C, ai, aj, ak, bx, L, i, k int32
	var by, al, bz, N, am, O, an, P, ao, Q, q, ap, R, aq, ar, bA int32
	var bB, bC, as, c, at, au, D, av, aw, bD, ax, S, bE, ay, bF, bG int32
	var l, az, aA, aB, aC, aD, aE, aF, aG, bH, bI, aH, aI, bJ, T, bK int32
	var aJ, aK, bL, bM, U, aL, aM, aN, E, aO, aP, bN, aQ, V, bO, aR int32
	var bP, bQ, n, z, F, aS, bR, j, aT, aU, bS, aV, W, bT, aW, bU int32
	var bV, o, bW, r, aX, aY, aZ, a0, a1, a2, a3, G, a4, a5, s, a6 int32
	var a7, a8, a9, ba, t, u, X, d, e, f, g, h, Y, bX, bb, H int32
	var bc int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bd {
	case 0:
		goto v
	case 1:
		goto w
	default:
		bc = 0
	}
x:
	return bc
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10805(m, l0)
	a = m.M
	bc = H
	goto x
a:
	Fn10751(m, g)
	a = m.M
	Fn10751(m, d)
	a = m.M
	Fn10751(m, e)
	a = m.M
	Fn10751(m, h)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		H = Y
		goto c
	}
	bb = m.G1
	Fn10995(m)
	a = m.M
	Fn10794(m, bb+20332, f, bb+3421)
	a = m.M
	H = Y
	goto c
b:
	X = 0
	d = X
	e = t
	f = u
	g = X
	h = X
	goto a
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		H = a8
		goto c
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	H = ba
	goto c
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	s = q
	goto d
z:
	aG = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[214])))
	aH = m.Env.PySequence_Contains(m, l, bI)
	a = m.M
	if aH < aG {
		goto A
	}
	aI = base.B2i32(aH == 1)
	bJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[215])))
	bK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK == 0 {
		goto j
	}
	bL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, T, aI)
	a = m.M
	U = bL
B:
	if U != 0 {
		goto C
	}
A:
	aL = m.G1
	Fn10794(m, aL+74856, 722, aL+3421)
	a = m.M
	d = l
	e = aG
	f = az
	g = c
	h = 0
	goto a
k:
	aF = 0
	d = aF
	e = aC
	f = aD
	g = aE
	h = aF
	goto a
l:
	aC = 0
	aD = aA
	aE = aB
	goto k
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	if D == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	bD = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[213])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ay == 0 {
		goto D
	}
	bF = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, S, ax)
	a = m.M
	l = bF
E:
	az = 725
	if l != 0 {
		goto z
	}
	aA = az
	aB = c
	goto l
n:
	aq = m.T0[R].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aq != 0 {
		as = aq
		c = q
		at = ap
		au = R
		goto m
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		s = q
		goto d
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn10817(m, ar, bB)
	a = m.M
	if bC != 0 {
		goto y
	}
	aA = 724
	aB = q
	goto l
f:
	by = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if L != by {
		goto F
	}
	if al <= k {
		s = i
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if am < 1073741824 {
		P = N
		ao = am
		goto o
	}
	Q = N
p:
	as = Q
	c = i
	at = k + 1
	au = 0
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	if l2 != 0 {
		goto G
	}
	aC = ai
	aD = 726
	aE = C
	goto k
v:
	be = m.G5
	if l2 == be {
		goto H
	}
	Z = 693
	I = 0
	if l2 == I {
		t = I
		u = Z
		goto b
	}
	bf = m.G1
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+38944)
	a = m.M
	t = I
	u = Z
	goto b
H:
	J = 0
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	aa = Fn10785(m, v+887472, J, bi, J, bj, bk, bl)
	a = m.M
	if aa == 0 {
		t = J
		u = 705
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = 0
	w = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[209])))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[194])))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	ac = Fn10785(m, w+887488, ab, bm, b, bn, bo, bp)
	a = m.M
	if ac == 0 {
		t = ab
		u = 708
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	x = 0
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	ad = Fn10785(m, y+887504, x, bq, x, br, bs, bt)
	a = m.M
	if ad == 0 {
		t = x
		u = 716
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bu = m.G11
	if A == bu {
		goto I
	}
	bv = m.G13
	if A != bv {
		goto J
	}
I:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		L = A
		i = p
		k = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	L = A
	i = p
	k = ae
	goto f
J:
	ag = 724
	B = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if B == 0 {
		t = x
		u = ag
		goto b
	}
	K = 0
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if ah == K {
		d = K
		e = x
		f = ag
		g = B
		h = K
		goto a
	}
	q = B
	ap = -1
	R = ah
	goto n
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		q = C
		ap = aj
		R = ak
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	L = bx
	i = C
	k = aj
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	Q = P
	goto p
F:
	if al <= k {
		s = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+k<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		Q = O
		goto p
	}
	P = O
	ao = an
	goto o
D:
	bG = m.Env.PyObject_GetAttr(m, S, ax)
	a = m.M
	l = bG
	goto E
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	bN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[213])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aR == 0 {
		goto K
	}
	bP = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, V, aQ)
	a = m.M
	n = bP
L:
	z = 726
	F = 0
	if n != 0 {
		goto M
	}
	aS = 0
	d = aS
	e = aS
	f = z
	g = c
	h = F
	goto a
j:
	bM = Fn11083(m, T, aI)
	a = m.M
	U = bM
	goto B
K:
	bQ = m.Env.PyObject_GetAttr(m, V, aQ)
	a = m.M
	n = bQ
	goto L
M:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = Fn11084(m, n, bR)
	a = m.M
	if j == 0 {
		d = 0
		e = n
		f = z
		g = c
		h = F
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bS = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[216])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aW == 0 {
		goto N
	}
	bU = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	o = bU
O:
	if o != 0 {
		goto P
	}
	d = j
	e = 0
	f = z
	g = c
	h = F
	goto a
N:
	bV = m.Env.PyObject_GetAttr(m, W, aV)
	a = m.M
	o = bV
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Fn11085(m, bW, o)
	a = m.M
	if r == 0 {
		d = j
		e = o
		f = z
		g = c
		h = F
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aZ = Fn11084(m, j, r)
	a = m.M
	if aZ == 0 {
		d = j
		e = 0
		f = z
		g = c
		h = r
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return aZ
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, I, x, y, J, z, K, A, aJ, aK, L, n, N int32
	var B, aL, o, aM, aN, aO, p, O, P, q, Q, C, D, R, r, S int32
	var d, e, T, aP, U, aQ, V, aR, g, aS, W, X, Y, aT, aU, aV int32
	var s, Z, aa, ab, aW, c, aX, ac, aY, ad, aZ, a0, h, a1, a2, j int32
	var ae, af, ag, ah, ai, aj, ak, a3, E, a4, k, al, am, a5, a6, a7 int32
	var an, i, ao, ap, t, F, a8, a9, ba, aq, ar, bb, bc, G, as, at int32
	var au, u, av, aw, ax, ay, az, aA, aB, aC, f, v, aD, aE, w, aF int32
	var aG, l int32
	var bd int64
	_, _, _ = aO, aS, aV
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 20725
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	W = g + 7868
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto B
	}
	X = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto D
	}
	Y = g + 29282
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+107209, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ab = m.G1
	Fn10794(m, ab+20687, 984, ab+3421)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
l:
	if c == 0 {
		goto m
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[219])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ad == 0 {
		goto F
	}
	aZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	h = aZ
G:
	if h == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if j == 0 {
		goto H
	}
	ak = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[221])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if k == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		i = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	i = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[223])))
	if F != a8 {
		goto J
	}
	aq = 24
K:
	ar = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ar == 0 {
		goto r
	}
	bb = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ao, -2147483646, 0)
	a = m.M
	G = bb
L:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if G != 0 {
		u = G
		goto M
	}
t:
	au = m.G1
	Fn10794(m, au+20687, 997, au+3421)
	a = m.M
	u = 0
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = u
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		l = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = f
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = f
	goto b
N:
	aW = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aW
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
O:
	aP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[216])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if V == 0 {
		goto N
	}
	aR = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aR
	goto l
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto P
	default:
		goto y
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	A = 0
	aJ = m.G1
	aK = Fn10983(m, l3, l1+l2<<2, b+64, A, b+56, l2, x, aJ+20725, A)
	a = m.M
	if aK < A {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	B = n
Q:
	if l2 != 0 {
		d = B
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL != 0 {
		d = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 20725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107829
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, o+107209, b+32)
	a = m.M
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	goto j
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		d = C
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	d = r
	goto c
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	C = q
	goto u
z:
	W = g + 8549
	goto A
B:
	X = 1
	goto C
D:
	Y = g + 107829
	goto E
v:
	f = 0
	goto f
H:
	aC = m.G1
	Fn10794(m, aC+20687, 996, aC+3421)
	a = m.M
	goto v
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aB = m.G1
	Fn10794(m, aB+20687, 996, aB+3421)
	a = m.M
	goto v
F:
	a0 = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	h = a0
	goto G
I:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto X
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, am, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	an = Fn10801(m, E)
	a = m.M
	if an == 0 {
		goto t
	}
	i = an
	goto q
r:
	bc = m.Env.PyObject_VectorcallDict(m, t, ao, int32(-2147483646), int32(0))
	a = m.M
	G = bc
	goto L
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a9&8 == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aq = ba
	goto K
}
