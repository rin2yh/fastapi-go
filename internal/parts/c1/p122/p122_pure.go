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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 46117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107542
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, D+106922, b)
	a = m.M
b:
	aR = m.G1
	Fn277(m, aR+46113, 215, aR+2009)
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
	Fn277(m, aM+46113, s, aM+2009)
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
	aV = Fn411(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aU+46117, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 46117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107542
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, B+106922, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 46219
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 107542
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, x+106922, c)
	a = m.M
b:
	aq = m.G1
	Fn277(m, aq+46215, 761, aq+2009)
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
	Fn277(m, an+46215, 762, an+2009)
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
	au = Fn411(m, l3, l1+l2<<2, c+64, B, c+76, l2, z, at+46219, B)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 46219
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 107542
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, v+106922, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107542
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+106922, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107542
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106922, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 95597
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 29282
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+106922, b+16)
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
	Fn619(m, aB+95566, 77, aB+2155)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 95597
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 29282
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, y+106922, b+48)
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
	Fn619(m, ar+95566, f, ar+2155)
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
	aK = Fn705(m, l3, K, b+72, b+88, l2, r, aJ+95597)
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
	aF = Fn705(m, l3, K, b+72, b+88, l2, r, aE+95597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 90877
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107542
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+106922, b+16)
	a = m.M
a:
	aI = m.G1
	Fn780(m, aI+90125, 145, aI+2244)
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
	Fn780(m, aE+90125, k, aE+2244)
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
	aM = Fn927(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aL+90877, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 90877
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107542
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106922, b+48)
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
	m.Env.PyErr_SetString(m, a4, a2+53058)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107542
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, w+106922, b)
	a = m.M
b:
	aH = m.G1
	Fn780(m, aH+89950, 277, aH+2244)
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
	Fn780(m, aE+89950, 278, aE+2244)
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
	n = *(*int32)(unsafe.Add(a, uint32(U+913076+V<<2)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, bb, a9+58378)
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
	aM = Fn927(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aL+90088, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107542
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+106922, b+32)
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
func Fn976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aF, b, aG, B, C, Q, D, aH, aI, o, u, aJ, aK, aL, v int32
	var R, l, E, e, S, aM, aN, T, w, aO, aP, aQ, U, V, W, X int32
	var x, aR, Y, F, d, y, h, f, aS, aT, Z, aU, G, aa, H, ab int32
	var I, ac, J, ad, ae, aV, aW, aX, af, ag, ah, ai, aj, z, c, ak int32
	var al, aY, am, aZ, an, a0, a1, g, K, a2, r, a3, a4, L, a5, a6 int32
	var a7, i, a8, a9, ba, bb, bc, N, ao, ap, bd, s, aq, ar, be, O int32
	var as, bf, bg, p, q, at, au, j, k, av, aw, ax, ay, az, aA, aB int32
	var n, A, aC, aD, aE, t int32
	var bh int64
	_, _ = aL, aQ
	P = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == P {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107542
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106922, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+25199, 315, aE+2244)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = n
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		t = n
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = n
	goto f
d:
	aB = m.G1
	Fn780(m, aB+25199, 317, aB+2244)
	a = m.M
	n = E
	goto c
b:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if j == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	h = F
	f = 0
l:
	if y != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != aT {
		goto B
	}
	if Z <= h {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	z = h + 1
	c = J
C:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if an == 0 {
		goto D
	}
	a0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a0
E:
	K = 0
	if g == K {
		p = c
		q = K
		goto e
	}
	a2 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	a3 = m.G5
	if r != a3 {
		goto F
	}
	a4 = m.G5
	if g != a4 {
		goto h
	}
	s = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		h = z
		f = c
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be <= O {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = c
	h = z
	f = c
	goto l
I:
	X = 0
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto J
	}
	j = 0
	k = X
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	W = 0
	F = W
	d = l
	y = W
	goto k
L:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	E = 0
	e = m.Env.PyList_New(m, E)
	a = m.M
	if e == E {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = m.G11
	if S == aM {
		goto M
	}
	aN = m.G13
	if S != aN {
		goto I
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T <= 1073741823 {
		goto K
	}
	F = 0
	d = l
	y = 0
	goto k
o:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto n
p:
	D = 0
	aH = m.G1
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+25320, D)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < D {
		goto L
	}
	if l2 != 0 {
		l = o
		goto n
	}
	if o != 0 {
		l = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107542
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106922, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto p
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Y == 0 {
		j = x
		k = X
		goto b
	}
	F = -1
	d = x
	y = Y
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		j = d
		k = q
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		j = d
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	k = q
	goto b
u:
	p = c
	q = K
	goto e
P:
	aj = 0
	if f != 0 {
		p = f
		q = aj
		goto e
	}
	j = d
	k = aj
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if f != 0 {
		goto Q
	}
	n = e
	goto c
A:
	ad = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		z = h
		c = ad
		goto C
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto g
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn804(m, ae, aW)
	a = m.M
	if aX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
B:
	if Z <= h {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ah <= 1073741823) {
		n = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
D:
	a1 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a1
	goto E
R:
	bd = m.Env.PyUnicode_Equal(m, g, r)
	a = m.M
	s = base.B2i32(bd != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, r, int32(2))
	a = m.M
	if i != 0 {
		goto S
	}
	p = c
	q = g
	goto e
F:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G25
	if L == a5 {
		goto h
	}
	a6 = m.G27
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G33
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G26
	if i == a8 {
		goto w
	}
	a9 = m.G14
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G26
	N = base.B2i32(i == bb)
V:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= N {
		s = N
		goto i
	}
	p = c
	q = g
	goto e
U:
	bc = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	N = bc
	goto V
G:
	bg = m.Env.PyList_Append(m, e, c)
	a = m.M
	if bg == 0 {
		h = z
		f = c
		goto l
	}
	goto u
	goto u
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, ax, b, ay, F, G, P, H, az, aA, q, y, aB, aC, aD, z int32
	var Q, i, A, B, o, C, aE, aF, aG, R, S, aH, T, aI, U, aJ int32
	var aK, c, V, W, aL, s, aM, aN, I, aO, aP, aQ, j, aR, aS, aT int32
	var aU, aV, J, X, Y, Z, aW, t, aa, ab, r, h, ac, K, aX, D int32
	var aY, ad, aZ, ae, a0, a1, d, af, ag, a2, u, a3, a4, L, a5, a6 int32
	var a7, k, a8, a9, ba, bb, bc, N, ah, ai, aj, bd, v, ak, al, am int32
	var an, E, ao, p, be, ap, bf, aq, bg, bh, w, ar, as, e, f, g int32
	var at, bi, l, n, au, av, aw, x int32
	var bj int64
	_, _ = aD, aG
	O = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	ay = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == O {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107542
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+106922, b)
	a = m.M
b:
	aw = m.G1
	Fn780(m, aw+23972, 339, aw+2244)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
c:
	if l == 0 {
		x = n
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		x = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		x = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = n
	goto d
a:
	Fn746(m, f)
	a = m.M
	Fn746(m, e)
	a = m.M
	at = m.G1
	Fn780(m, at+23972, g, at+2244)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = bi
	n = 0
	goto c
v:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[37])))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if U == 0 {
		goto w
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, o, T)
	a = m.M
	c = aJ
x:
	if c != 0 {
		goto y
	}
	e = 0
	f = o
	g = B
	goto a
z:
	if q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	A = 0
	B = 341
	o = Fn948(m, i, A, A)
	a = m.M
	if o != 0 {
		goto v
	}
	e = 0
	f = A
	g = B
	goto a
j:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	i = z
	goto i
k:
	H = 0
	az = m.G1
	aA = Fn927(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, az+24050, H)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < H {
		goto z
	}
	if l2 != 0 {
		i = q
		goto i
	}
	if q != 0 {
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107542
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+106922, b+32)
	a = m.M
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
w:
	aK = m.Env.PyObject_GetAttr(m, o, T)
	a = m.M
	c = aK
	goto x
y:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[39])))
	aM = m.G5
	if s != aM {
		goto C
	}
	aN = m.G5
	if c != aN {
		goto e
	}
	t = 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	r = 0
	h = Fn948(m, i, r, r)
	a = m.M
	if t == r {
		goto D
	}
	ac = 342
	if h != 0 {
		goto E
	}
	e = 0
	f = r
	g = ac
	goto a
F:
	aW = m.Env.PyUnicode_Equal(m, c, s)
	a = m.M
	t = base.B2i32(aW != 0)
	goto f
e:
	j = m.Env.PyObject_RichCompare(m, c, s, int32(2))
	a = m.M
	if j == 0 {
		e = c
		f = A
		g = B
		goto a
	}
	aR = m.G26
	if j == aR {
		goto n
	}
	aS = m.G14
	if j == aS {
		goto n
	}
	aT = m.G5
	if j != aT {
		goto G
	}
n:
	aU = m.G26
	J = base.B2i32(j == aU)
H:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	Z = 0
	if Z <= J {
		t = J
		goto f
	}
	e = c
	f = Z
	g = B
	goto a
C:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G25
	if I == aO {
		goto e
	}
	aP = m.G27
	if I != aP {
		goto I
	}
	if c != s {
		goto e
	}
	t = 1
	goto f
I:
	aQ = m.G33
	if I != aQ {
		goto e
	}
	if c != s {
		goto F
	}
	t = 1
	goto f
G:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	J = aV
	goto H
D:
	D = 343
	if h != 0 {
		goto J
	}
	e = 0
	f = r
	g = D
	goto a
E:
	K = m.Env.PyList_New(m, int32(1))
	a = m.M
	if K == 0 {
		e = h
		f = r
		g = ac
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(aX))) = h
	l = i
	n = K
	goto c
J:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ae == 0 {
		goto K
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	d = a0
L:
	if d != 0 {
		goto M
	}
	e = 0
	f = h
	g = D
	goto a
K:
	a1 = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	d = a1
	goto L
M:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	a2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	a3 = m.G5
	if u != a3 {
		goto N
	}
	a4 = m.G5
	if d != a4 {
		goto g
	}
	v = 1
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if v == 0 {
		goto O
	}
	am = 0
	an = m.Env.PyList_New(m, am)
	a = m.M
	if an != 0 {
		l = i
		n = an
		goto c
	}
	e = am
	f = 0
	g = 344
	goto a
P:
	bd = m.Env.PyUnicode_Equal(m, d, u)
	a = m.M
	v = base.B2i32(bd != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, d, u, int32(2))
	a = m.M
	if k == 0 {
		e = d
		f = r
		g = D
		goto a
	}
	a8 = m.G26
	if k == a8 {
		goto r
	}
	a9 = m.G14
	if k == a9 {
		goto r
	}
	ba = m.G5
	if k != ba {
		goto Q
	}
r:
	bb = m.G26
	N = base.B2i32(k == bb)
R:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aj = 0
	if aj <= N {
		v = N
		goto h
	}
	e = d
	f = aj
	g = D
	goto a
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G25
	if L == a5 {
		goto g
	}
	a6 = m.G27
	if L != a6 {
		goto S
	}
	if d != u {
		goto g
	}
	v = 1
	goto h
S:
	a7 = m.G33
	if L != a7 {
		goto g
	}
	if d != u {
		goto P
	}
	v = 1
	goto h
Q:
	bc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = bc
	goto R
O:
	E = 0
	ao = 345
	p = Fn948(m, i, E, E)
	a = m.M
	if p == 0 {
		e = 0
		f = E
		g = ao
		goto a
	}
	be = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[41])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aq == 0 {
		goto T
	}
	bg = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, p, ap)
	a = m.M
	w = bg
U:
	if w == 0 {
		e = p
		f = E
		g = ao
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		l = i
		n = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		l = i
		n = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = i
	n = w
	goto c
T:
	bh = m.Env.PyObject_GetAttr(m, p, ap)
	a = m.M
	w = bh
	goto U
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107542
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, A+106922, b)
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
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107542
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, y+106922, b+32)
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
	t = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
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
	v = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[42])))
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
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aF, b, aG, B, C, Q, D, aH, aI, o, u, aJ, aK, aL, v int32
	var R, l, E, e, S, aM, aN, T, w, aO, aP, aQ, U, V, W, X int32
	var x, aR, Y, F, d, y, h, f, aS, aT, Z, aU, G, aa, H, ab int32
	var I, ac, J, ad, ae, aV, aW, aX, af, ag, ah, ai, aj, z, c, ak int32
	var al, aY, am, aZ, an, a0, a1, g, K, a2, r, a3, a4, L, a5, a6 int32
	var a7, i, a8, a9, ba, bb, bc, N, ao, ap, bd, s, aq, ar, be, O int32
	var as, bf, bg, p, q, at, au, j, k, av, aw, ax, ay, az, aA, aB int32
	var n, A, aC, aD, aE, t int32
	var bh int64
	_, _ = aL, aQ
	P = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == P {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107542
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106922, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+23827, 359, aE+2244)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = n
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		t = n
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = n
	goto f
d:
	aB = m.G1
	Fn780(m, aB+23827, 361, aB+2244)
	a = m.M
	n = E
	goto c
b:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if j == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	h = F
	f = 0
l:
	if y != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != aT {
		goto B
	}
	if Z <= h {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	z = h + 1
	c = J
C:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if an == 0 {
		goto D
	}
	a0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a0
E:
	K = 0
	if g == K {
		p = c
		q = K
		goto e
	}
	a2 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	a3 = m.G5
	if r != a3 {
		goto F
	}
	a4 = m.G5
	if g != a4 {
		goto h
	}
	s = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		h = z
		f = c
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be <= O {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = c
	h = z
	f = c
	goto l
I:
	X = 0
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto J
	}
	j = 0
	k = X
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	W = 0
	F = W
	d = l
	y = W
	goto k
L:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	E = 0
	e = m.Env.PyList_New(m, E)
	a = m.M
	if e == E {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = m.G11
	if S == aM {
		goto M
	}
	aN = m.G13
	if S != aN {
		goto I
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T <= 1073741823 {
		goto K
	}
	F = 0
	d = l
	y = 0
	goto k
o:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto n
p:
	D = 0
	aH = m.G1
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+24050, D)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < D {
		goto L
	}
	if l2 != 0 {
		l = o
		goto n
	}
	if o != 0 {
		l = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107542
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106922, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto p
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Y == 0 {
		j = x
		k = X
		goto b
	}
	F = -1
	d = x
	y = Y
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		j = d
		k = q
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		j = d
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	k = q
	goto b
u:
	p = c
	q = K
	goto e
P:
	aj = 0
	if f != 0 {
		p = f
		q = aj
		goto e
	}
	j = d
	k = aj
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if f != 0 {
		goto Q
	}
	n = e
	goto c
A:
	ad = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		z = h
		c = ad
		goto C
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto g
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn804(m, ae, aW)
	a = m.M
	if aX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
B:
	if Z <= h {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ah <= 1073741823) {
		n = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
D:
	a1 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a1
	goto E
R:
	bd = m.Env.PyUnicode_Equal(m, g, r)
	a = m.M
	s = base.B2i32(bd != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, r, int32(2))
	a = m.M
	if i != 0 {
		goto S
	}
	p = c
	q = g
	goto e
F:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G25
	if L == a5 {
		goto h
	}
	a6 = m.G27
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G33
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G26
	if i == a8 {
		goto w
	}
	a9 = m.G14
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G26
	N = base.B2i32(i == bb)
V:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= N {
		s = N
		goto i
	}
	p = c
	q = g
	goto e
U:
	bc = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	N = bc
	goto V
G:
	bg = m.Env.PyList_Append(m, e, c)
	a = m.M
	if bg == 0 {
		h = z
		f = c
		goto l
	}
	goto u
	goto u
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aF, b, aG, B, C, Q, D, aH, aI, o, u, aJ, aK, aL, v int32
	var R, l, E, e, S, aM, aN, T, w, aO, aP, aQ, U, V, W, X int32
	var x, aR, Y, F, d, y, h, f, aS, aT, Z, aU, G, aa, H, ab int32
	var I, ac, J, ad, ae, aV, aW, aX, af, ag, ah, ai, aj, z, c, ak int32
	var al, aY, am, aZ, an, a0, a1, g, K, a2, r, a3, a4, L, a5, a6 int32
	var a7, i, a8, a9, ba, bb, bc, N, ao, ap, bd, s, aq, ar, be, O int32
	var as, bf, bg, p, q, at, au, j, k, av, aw, ax, ay, az, aA, aB int32
	var n, A, aC, aD, aE, t int32
	var bh int64
	_, _ = aL, aQ
	P = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == P {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 28486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107542
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106922, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+28445, 893, aE+2244)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = n
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		t = n
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = n
	goto f
d:
	aB = m.G1
	Fn780(m, aB+28445, 895, aB+2244)
	a = m.M
	n = E
	goto c
b:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if j == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	h = F
	f = 0
l:
	if y != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != aT {
		goto B
	}
	if Z <= h {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	z = h + 1
	c = J
C:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if an == 0 {
		goto D
	}
	a0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a0
E:
	K = 0
	if g == K {
		p = c
		q = K
		goto e
	}
	a2 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	a3 = m.G5
	if r != a3 {
		goto F
	}
	a4 = m.G5
	if g != a4 {
		goto h
	}
	s = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		h = z
		f = c
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be <= O {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = c
	h = z
	f = c
	goto l
I:
	X = 0
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto J
	}
	j = 0
	k = X
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	W = 0
	F = W
	d = l
	y = W
	goto k
L:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	E = 0
	e = m.Env.PyList_New(m, E)
	a = m.M
	if e == E {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = m.G11
	if S == aM {
		goto M
	}
	aN = m.G13
	if S != aN {
		goto I
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T <= 1073741823 {
		goto K
	}
	F = 0
	d = l
	y = 0
	goto k
o:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto n
p:
	D = 0
	aH = m.G1
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+28486, D)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < D {
		goto L
	}
	if l2 != 0 {
		l = o
		goto n
	}
	if o != 0 {
		l = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 28486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107542
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106922, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto p
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Y == 0 {
		j = x
		k = X
		goto b
	}
	F = -1
	d = x
	y = Y
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		j = d
		k = q
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		j = d
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	k = q
	goto b
u:
	p = c
	q = K
	goto e
P:
	aj = 0
	if f != 0 {
		p = f
		q = aj
		goto e
	}
	j = d
	k = aj
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if f != 0 {
		goto Q
	}
	n = e
	goto c
A:
	ad = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		z = h
		c = ad
		goto C
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto g
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn804(m, ae, aW)
	a = m.M
	if aX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
B:
	if Z <= h {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ah <= 1073741823) {
		n = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
D:
	a1 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a1
	goto E
R:
	bd = m.Env.PyUnicode_Equal(m, g, r)
	a = m.M
	s = base.B2i32(bd != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, r, int32(2))
	a = m.M
	if i != 0 {
		goto S
	}
	p = c
	q = g
	goto e
F:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G25
	if L == a5 {
		goto h
	}
	a6 = m.G27
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G33
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G26
	if i == a8 {
		goto w
	}
	a9 = m.G14
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G26
	N = base.B2i32(i == bb)
V:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= N {
		s = N
		goto i
	}
	p = c
	q = g
	goto e
U:
	bc = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	N = bc
	goto V
G:
	bg = m.Env.PyList_Append(m, e, c)
	a = m.M
	if bg == 0 {
		h = z
		f = c
		goto l
	}
	goto u
	goto u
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
	a6 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106922, b)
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
	Fn1332(m, aI+64461, 322, aI+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+106922, b+32)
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
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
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
	Fn1332(m, av+64461, au, av+2799)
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
	aQ = Fn1408(m, l3, R, b+64, F, b+80, l2, l, aP+64488, F)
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
	aL = Fn1408(m, l3, R, b+64, B, b+80, l2, l, aK+64488, B)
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
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, v, w, D, aC, aD, h, q, aE, aF, aG, r, E int32
	var c, aH, aI, aJ, aK, s, aL, aM, aN, F, G, H, I, J, aO, K int32
	var aP, aQ, L, aR, t, aS, f, N, O, aT, aU, aV, P, Q, R, aW int32
	var aX, aY, S, g, aZ, a0, x, y, T, U, V, W, j, l, X, Y int32
	var Z, aa, ab, ac, ad, d, ae, af, a1, a2, n, ag, ah, a3, a4, z int32
	var A, ai, aj, ak, al, o, am, k, an, ao, ap, aq, ar, as, at, au int32
	var B, av, aw, e, ax, i, u, ay, az, p int32
	var a5 int64
	_, _ = aG, aN
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == C {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107542
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+106922, b)
	a = m.M
b:
	I = m.G1
	Fn1463(m, I+73737, 97, I+2859)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = i
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = i
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = i
	goto c
a:
	ax = m.G1
	Fn1463(m, ax+73737, e, ax+2859)
	a = m.M
	i = 0
	goto d
j:
	if J != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G42
	K = Fn1490(m, aO, b+60, -2147483648)
	a = m.M
	if K != 0 {
		i = K
		goto d
	}
	e = 105
	goto a
y:
	H = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= H {
		J = H
		goto j
	}
	e = 104
	goto a
z:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aH = m.G26
	if c == aH {
		goto k
	}
	aI = m.G14
	if c == aI {
		goto k
	}
	aJ = m.G5
	if c != aJ {
		goto y
	}
k:
	aK = m.G26
	J = base.B2i32(c == aK)
	goto j
h:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto e
i:
	aC = m.G1
	aD = Fn1510(m, l3, l1+l2<<2, b+56, b+52, l2, v, aC+73754)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto z
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107542
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106922, b+32)
	a = m.M
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
x:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aR, t, aS)
	a = m.M
	if aQ&268435456 == 0 {
		goto C
	}
	if f == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		d = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	d = f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
E:
	af = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G32
	if a3 == a4 {
		goto G
	}
	o = d
	am = b + 60
	k = 0
	an = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ao = Fn1490(m, o, am, an)
	a = m.M
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if ao != 0 {
		i = ao
		goto d
	}
	e = 107
	goto a
C:
	if f == 0 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		g = f
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	g = f
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = m.G32
	if aZ == a0 {
		goto J
	}
	j = 0
	l = g
	X = b + 60
	Y = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = Fn1490(m, l, X, Y)
	a = m.M
	if j == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if Z != 0 {
		i = Z
		goto d
	}
	e = 109
	goto a
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto r
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV != 0 {
		goto L
	}
	e = 107
	goto a
r:
	P = Fn1469(m, t)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 107
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto s
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	e = 109
	goto a
s:
	S = Fn1469(m, t)
	a = m.M
	if S != 0 {
		g = S
		goto p
	}
	e = 109
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
J:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
N:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
O:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	j = y
	l = x
	X = b + 56
	Y = 2
	goto K
F:
	B = 107
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = B
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = B
	goto a
G:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
P:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	o = z
	am = b + 56
	k = A
	an = 2
	goto H
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, aI, D, E, P, aJ, aK, l, u, aL, aM, aN, v, Q int32
	var c, aO, aP, aQ, R, aR, S, aS, w, aT, aU, aV, T, U, aW, k int32
	var F, x, aX, aY, p, V, W, X, Y, Z, aZ, a0, a1, aa, a2, ab int32
	var a3, a4, i, G, y, ac, a5, H, a6, q, ad, ae, a7, a8, a9, af int32
	var n, ag, ah, ai, aj, ak, ba, I, al, bb, bc, bd, am, be, an, bf int32
	var bg, j, z, A, ao, bh, J, bi, r, ap, aq, bj, bk, bl, ar, o int32
	var as, at, au, av, aw, bm, K, ax, bn, bo, ay, bp, L, bq, s, az int32
	var aA, br, bs, bt, aB, B, C, d, e, f, aC, N, aD, g, h, aE int32
	var aF, aG, t int32
	var bu int64
	_, _ = aN, aV
	O = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aI = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == O {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107542
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+106922, b)
	a = m.M
c:
	aG = m.G1
	Fn1541(m, aG+59407, 289, aG+1088)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		t = g
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = g
	goto d
a:
	Fn1526(m, e)
	a = m.M
	Fn1526(m, d)
	a = m.M
	aC = m.G1
	Fn1541(m, aC+59407, f, aC+1088)
	a = m.M
	N = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == N {
		t = N
		goto d
	}
	g = N
	h = aD
	goto b
e:
	d = B
	e = 0
	f = C
	goto a
i:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[55])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto u
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = a3
v:
	G = 0
	y = 303
	if i != 0 {
		goto w
	}
	d = 0
	e = G
	f = y
	goto a
j:
	F = 0
	x = 302
	if k == F {
		B = F
		C = x
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[58])))
	p = Fn1536(m, aY)
	a = m.M
	if p == 0 {
		d = F
		e = k
		f = x
		goto a
	}
	V = Fn1617(m, k, p)
	a = m.M
	if 0 <= V {
		goto x
	}
	d = p
	e = k
	f = x
	goto a
y:
	aW = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	k = aW
	goto j
z:
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
f:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[54])))
	if aP == 0 {
		goto i
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto y
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	k = aS
	goto j
g:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto f
h:
	aJ = m.G1
	aK = Fn1588(m, l3, l1+l2<<2, b+64, b+76, l2, D, aJ+59429)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK < 0 {
		goto z
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 59429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107542
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106922, b+32)
	a = m.M
	goto c
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto h
x:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if V != 0 {
		goto i
	}
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn1590(m, a0)
	a = m.M
	B = 0
	C = x
	goto e
u:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = a4
	goto v
w:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if q == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		n = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	n = q
m:
	ag = Fn1589(m, i, n)
	a = m.M
	if 0 <= ag {
		goto D
	}
	d = i
	e = n
	f = y
	goto a
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto E
	}
	a7 = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		d = i
		e = G
		f = y
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	af = Fn1543(m, H)
	a = m.M
	if af == 0 {
		d = i
		e = G
		f = y
		goto a
	}
	n = af
	goto m
D:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if ag == 0 {
		goto F
	}
	ba = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59])))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		g = I
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[59])))
	g = bc
	h = c
	goto b
F:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto G
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	j = bf
H:
	z = 0
	A = 305
	if j == z {
		B = z
		C = A
		goto e
	}
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[56])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[60])))
	bi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, J, bi)
	a = m.M
	if r == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		o = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	o = r
p:
	as = Fn1589(m, j, o)
	a = m.M
	if 0 <= as {
		goto J
	}
	d = o
	e = j
	f = A
	goto a
G:
	bg = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	j = bg
	goto H
I:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto K
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		d = z
		e = j
		f = A
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ar = Fn1543(m, J)
	a = m.M
	if ar == 0 {
		d = z
		e = j
		f = A
		goto a
	}
	o = ar
	goto p
J:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if as == 0 {
		goto L
	}
	bm = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		g = K
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	g = bo
	h = c
	goto b
L:
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[62])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		g = s
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	g = s
	h = c
	goto b
M:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto N
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aA, bs)
	a = m.M
	if bt == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aB = Fn1543(m, L)
	a = m.M
	if aB != 0 {
		g = aB
		h = c
		goto b
	}
O:
	B = 0
	C = 308
	goto e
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107542
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+106922, b+32)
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
	m.Env.PyErr_SetString(m, aS, aQ+53058)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107542
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106922, b)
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
	m.Env.PyErr_SetString(m, a8, a6+53211)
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
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, ag, b, u, ah, v, q, w, ai, x, y, r, z, A, B, g int32
	var C, D, o, aj, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ak, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, c, al, k, ab, ac, f, ad, ae, l, n int32
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[69])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ak, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
r:
	if l2 == 6 {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	c = d
a:
	if e != 0 {
		k = e
		goto s
	}
	al = m.Env.PyImport_ImportModuleLevelObject(m, l0, ag, j, c, int32(0))
	a = m.M
	k = al
s:
	if c == 0 {
		f = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = k
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		l = f
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
t:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto u
	}
	return 0
i:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
w:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ai)
	a = m.M
	if x != 0 {
		goto x
	}
	y = 6
y:
	if x == -1 {
		goto z
	}
	r = y
A:
	if r == 0 {
		goto B
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto t
	}
j:
	v = -1
	goto k
v:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		goto D
	}
	E = 0
E:
	p = E
C:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
B:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto w
	}
	n = b
	goto d
x:
	y = 0
	goto y
z:
	r = 5
	goto A
D:
	E = -1
	goto E
u:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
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
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62116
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
	aY = m.Env.PyErr_Format(m, aX, l+106922, b)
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
	Fn3811(m, aK+62087, 5031, aK+1634)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+106922, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[73])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[73]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+940020+ag<<2)+2600))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[74])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[75])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	e = Fn3795(m, n+764928, ar, a8, c, a9, ba, bb)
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
	aO = Fn3972(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62116, H)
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
	Fn3811(m, au+62087, k, au+1634)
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
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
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
	bh = m.Env.PyErr_Format(m, bg, aE+97034, b+48)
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
	ba = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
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
	a7 = m.Env.PyErr_Format(m, a6, v+106922, b+16)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, C+97034, b)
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
	t = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	if aa < 1 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 196 {
		goto l
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+946612+ac<<2)+3644))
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
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+106922, b)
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
	Fn5594(m, aG+96883, 48, aG+1976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 96978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+106922, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[98])))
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
	aO = Fn5685(m, l3, N, b+64, b+80, l2, n, aN+96978)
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
	aJ = Fn5685(m, l3, N, b+64, b+80, l2, n, aI+96978)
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
	Fn5594(m, at+96883, 52, at+1976)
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
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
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
	bd = m.Env.PyErr_Format(m, bc, i+106922, b)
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
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[103])))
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
	g = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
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
	af = i + 107542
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
	Fn6255(m, aF+71445, c, aF+2714)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, aM, aK+68508)
	a = m.M
	c = C
	goto a
G:
	D = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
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
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62116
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
	aY = m.Env.PyErr_Format(m, aX, l+106922, b)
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
	Fn6255(m, aK+62045, 3692, aK+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+106922, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+962084+ag<<2)+uint32(_consts[117])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[115])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[116])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[118])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	e = Fn6233(m, n+820288, ar, a8, c, a9, ba, bb)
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
	aO = Fn6687(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62116, H)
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
	Fn6255(m, au+62045, k, au+2714)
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
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 49929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106922, b)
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
	Fn9238(m, az+49924, 236, az+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 49929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+106922, b+32)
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
	aI = Fn9389(m, l3, I, b+64, b+56, l2, p, aH+49929)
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
	aD = Fn9389(m, l3, I, b+64, b+56, l2, p, aC+49929)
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
	Fn9238(m, an+49924, g, an+3054)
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
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[127])))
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
	ac = Fn9245(m, D)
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
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, H, aG, y, z, I, A, J, aH, aI, K, aJ, L, aK, N int32
	var B, aL, n, aM, aN, aO, o, O, P, p, Q, C, D, R, aP, S int32
	var aQ, T, q, r, c, U, d, V, aR, aS, aT, f, aU, W, X, Y int32
	var aV, aW, aX, s, Z, aa, ab, ac, ad, aY, aZ, t, ae, af, ag, ah int32
	var u, ai, a0, a1, a2, aj, a3, e, a4, a5, E, F, ak, al, am, an int32
	var g, j, ao, ap, aq, ar, as, at, au, av, a6, a7, a8, G, aw, ax int32
	var h, i, ay, v, k, az, aA, w, aB, aC, x, aD, aE, l int32
	var a9 int64
	_, _, _, _, _, _ = aO, aT, aU, aX, a2, a8
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 54266
	aU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	W = f + 7868
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto x
	}
	X = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto z
	}
	Y = f + 29282
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, f+106922, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ab = m.G1
	Fn9238(m, ab+54231, 409, ab+3054)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		l = k
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = k
	goto c
a:
	ay = m.G1
	Fn9238(m, ay+54231, h, ay+3054)
	a = m.M
	v = i
	k = 0
	goto l
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
C:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	t = m.Env.PyObject_VectorcallMethod(m, aZ, b+112, int32(-2147483645), int32(0))
	a = m.M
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
	if t != 0 {
		goto E
	}
	h = 410
	i = c
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
F:
	d = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if d != 0 {
		goto B
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 59616
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, V+67918, b+32)
	a = m.M
	h = 410
	i = c
	goto a
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto o
	case 1:
		goto G
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	aH = m.G1
	aI = Fn9389(m, l3, l1+l2<<2, b+112, b+104, l2, y, aH+54266)
	a = m.M
	if aI < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K != 0 {
		B = K
		goto H
	}
	aJ = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto I
	}
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
I:
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	B = N
H:
	if l2 != 0 {
		q = B
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 54266
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107542
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106922, b+80)
	a = m.M
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto j
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto k
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	if C != 0 {
		q = C
		goto d
	}
	aP = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < S {
		goto M
	}
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aQ))) = S + 1
M:
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	q = T
	goto d
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	C = p
	goto o
v:
	W = f + 8549
	goto w
x:
	X = 1
	goto y
z:
	Y = f + 107542
	goto A
p:
	h = 411
	i = t
	goto a
D:
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 9146
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, av+67918, b+48)
	a = m.M
	G = 410
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = G
		i = c
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		h = G
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = G
	i = c
	goto a
E:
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
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if u == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 7323
		a0 = m.G17
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a2 = m.Env.PyErr_Format(m, a1, ai+67918, b+64)
		a = m.M
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		e = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a3
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G32
	if a4 == a5 {
		goto P
	}
	g = 0
	j = e
	ao = b + 116
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	aq = Fn9231(m, j, ao, ap)
	a = m.M
	if g == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if aq == 0 {
		goto p
	}
	v = t
	k = aq
	goto l
P:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
S:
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
	g = F
	j = E
	ao = b + 112
	ap = 3
	goto Q
}
func Fn9856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, H, aD, q, I, z, J, A, K, aE, aF, B, L, C, N int32
	var r, aG, aH, aI, aJ, aK, O, D, E, P, aL, Q, R, F, h, i int32
	var aM, aN, aO, aP, S, aQ, T, aR, j, aS, U, aT, aU, c, aV, aW int32
	var aX, aY, V, W, g, X, aZ, Y, a0, Z, aa, ab, ac, ad, ae, af int32
	var ag, e, k, ah, l, ai, s, G, d, a1, a2, t, aj, ak, al, am int32
	var an, ao, ap, aq, n, ar, as, f, u, at, au, v, av, aw, o, w int32
	var a3, a4, a5, x, ax, ay, y, az, aA, aB, p int32
	var a6 int64
	_, _ = aI, a5
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29282
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+106922, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aB = m.G1
	Fn9734(m, aB+63877, 168, aB+3039)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+106922, b+32)
	a = m.M
	goto c
x:
	o = h + 2
	goto a
y:
	o = h + 3
	goto a
f:
	aQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if U == 0 {
		goto z
	}
	aT = m.T0[U].(func(*base.Module, int32, int32) int32)(m, j, T)
	a = m.M
	c = aT
A:
	if c == 0 {
		goto i
	}
	aV = m.G26
	if c == aV {
		goto m
	}
	aW = m.G14
	if c == aW {
		goto m
	}
	aX = m.G5
	if c != aX {
		goto B
	}
m:
	aY = m.G26
	W = base.B2i32(c == aY)
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto D
	}
	if 1073741823 < g {
		goto n
	}
	X = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[134])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Z == 0 {
		goto E
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	if aa == 0 {
		goto i
	}
	e = aa
F:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		d = e
		goto b
	}
	ah = k + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if k == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		s = e
		G = ah
		goto o
	}
	l = e
G:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto b
	}
	s = l
	G = ai + 1
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	d = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if t == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		n = an
		goto r
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	n = ap
r:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		f = n
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		f = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = n
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		p = f
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
J:
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if aL == 0 {
		o = D
		goto a
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto J
	}
	F = Q
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 72 + F<<2
K:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		o = h
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto L
	}
	o = h + 1
	goto a
u:
	aJ = m.G1
	aK = Fn9836(m, l3, I, b+56, b+72, l2, q, aJ+63887)
	a = m.M
	if aK < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aE = m.G1
	aF = Fn9836(m, l3, I, b+56, b+72, l2, q, aE+63887)
	a = m.M
	if aF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
L:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto y
	}
	S = h + 4
	if S != 2 {
		h = S
		i = i + 16
		goto K
	}
	goto f
z:
	aU = m.Env.PyObject_GetAttr(m, j, T)
	a = m.M
	c = aU
	goto A
i:
	ag = m.G1
	Fn9734(m, ag+63877, 170, ag+3039)
	a = m.M
	f = 0
	goto g
E:
	af = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	if af != 0 {
		e = af
		goto F
	}
	goto i
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ae = m.G1
	Fn9734(m, ae+63877, 170, ae+3039)
	a = m.M
	f = 0
	goto g
B:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto Q
	}
	W = V
	goto C
D:
	if 1073741823 < g {
		d = c
		goto b
	}
	ab = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if g == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		s = c
		G = ab
		goto o
	}
	l = c
	goto G
H:
	aq = m.G1
	Fn9734(m, aq+63877, 171, aq+3039)
	a = m.M
	n = 0
	goto r
}
func Fn10282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, S, aJ, t, T, B, U, C, V, D, aK, aL, E, W, F int32
	var X, u, aM, aN, aO, G, aP, aQ, Y, H, I, Z, aR, aa, ab, J int32
	var k, l, aS, aT, aU, aV, ac, aW, ad, p, e, aX, ae, af, n, c int32
	var aY, ag, aZ, a0, a1, a2, a3, d, a4, a5, ah, a6, a7, a8, v, K int32
	var ai, aj, ak, al, am, q, an, ao, L, N, O, a9, ba, P, ap, bb int32
	var bc, Q, bd, be, R, g, aq, ar, as, at, au, bf, bg, o, bh, bi int32
	var w, av, aw, ax, h, i, j, ay, f, x, az, aA, aB, aC, r, y int32
	var bj, bk, bl, z, aD, aE, A, aF, aG, aH, s int32
	var bm int64
	_, _ = aO, bl
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto l
	}
	T = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 97480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+106922, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aH = m.G1
	Fn10062(m, aH+97453, 1000, aH+1036)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 97480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+106922, b+32)
	a = m.M
	goto e
w:
	r = k + 2
	goto c
x:
	r = k + 3
	goto c
h:
	aW = m.G1
	ad = 0
	p = 1001
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	ae = m.Env.PySequence_Contains(m, e, aX)
	a = m.M
	if ad <= ae {
		goto y
	}
	af = 0
	h = p
	i = af
	j = af
a:
	Fn10029(m, i)
	a = m.M
	Fn10029(m, j)
	a = m.M
	ay = m.G1
	Fn10062(m, ay+97453, h, ay+1036)
	a = m.M
	f = ad
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if e == 0 {
		s = f
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		s = f
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		s = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = f
	goto g
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto z
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
A:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		r = H
		goto c
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto A
	}
	J = aa
z:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = J
	l = b + 72 + J<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		r = k
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto C
	}
	r = k + 1
	goto c
t:
	G = 0
	aP = m.G1
	aQ = Fn10163(m, l3, T, b+56, G, b+72, l2, t, aP+97480, G)
	a = m.M
	if aQ < G {
		goto e
	}
	goto n
l:
	if l2 != 2 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aK = m.G1
	aL = Fn10163(m, l3, T, b+56, D, b+72, l2, t, aK+97480, D)
	a = m.M
	if aL < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto x
	}
	ac = k + 4
	if ac != 2 {
		k = ac
		l = l + 16
		goto B
	}
	goto h
y:
	if ae != 1 {
		goto o
	}
	n = 0
	c = Fn10277(m, e, n, n)
	a = m.M
	if c != 0 {
		goto H
	}
	h = p
	i = 0
	j = n
	goto a
o:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	f = e
	goto d
H:
	aY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aZ == 0 {
		a0 = m.G1
		a1 = m.G19
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		m.Env.PyErr_SetString(m, a2, a0+72594)
		a = m.M
		h = p
		i = c
		j = n
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	d = m.Env.PyLong_FromLong(m, a3)
	a = m.M
	if d == 0 {
		h = p
		i = c
		j = n
		goto a
	}
	a4 = m.G5
	if d != a4 {
		goto I
	}
	a5 = m.G5
	if c != a5 {
		goto p
	}
	g = 0
b:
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
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if g == 0 {
		goto o
	}
	au = 1002
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[139])))
	o = m.Env.PyNumber_Add(m, bg, e)
	a = m.M
	if o != 0 {
		goto J
	}
	h = au
	i = 0
	j = n
	goto a
k:
	g = base.B2i32(R != 0)
	goto b
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = bd - be
	goto k
s:
	if 0 <= Q {
		g = Q
		goto b
	}
	h = p
	i = c
	j = d
	goto a
p:
	bb = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	bc = Fn10182(m, bb)
	a = m.M
	Q = bc
	goto s
I:
	if c == d {
		g = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G25
	if ah == a6 {
		a7 = Fn10202(m, c, d)
		a = m.M
		Q = a7
		goto s
	}
	a8 = m.G27
	if ah != a8 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != K {
		goto L
	}
	q = int32(uint32(v) >> 3)
M:
	an = 0
	if q == an {
		g = an
		goto b
	}
	if q == 1 {
		goto K
	}
	ao = q<<2 + 8
	L = c + ao
	N = q
	O = d + ao
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		R = P
		goto k
	}
	ap = -4
	if P == 0 {
		L = L + ap
		N = N + -1
		O = O + ap
		goto N
	}
	R = P
	goto k
L:
	ai = 3
	aj = v & ai
	if aj != K&ai {
		g = 1
		goto b
	}
	ak = 1
	al = 3
	am = int32(uint32(v) >> (uint(al) % 32))
	if base.B2i32(am-int32(uint32(K)>>(uint(al)%32)) != 0)&base.B2i32(aj != ak) != 0 {
		g = ak
		goto b
	}
	q = am
	goto M
J:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	w = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	if w == 0 {
		h = au
		i = 0
		j = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(av <= 1073741823) {
		f = w
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		f = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = w
	goto d
}
func Fn10434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[141])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107542
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+106922, b)
	a = m.M
b:
	az = m.G1
	Fn10343(m, az+63104, 184, az+2132)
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
	aO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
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
	e = Fn10335(m, o, V, W)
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
	Fn10343(m, ay+63104, d, ay+2132)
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
	aG = Fn10435(m, l3, l1+l2<<2, b+56, b+52, l2, z, aF+63117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107542
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+106922, b+32)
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
	Q = Fn10336(m, B)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[142])))
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[145])))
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
	aj = Fn10336(m, E)
	a = m.M
	if aj == 0 {
		goto u
	}
	k = aj
	goto q
N:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[146])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[146])))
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
func Fn10469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107542
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+106922, b)
	a = m.M
a:
	aD = m.G1
	Fn10343(m, aD+737, 329, aD+2132)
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
	Fn10343(m, ay+737, 330, ay+2132)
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
	d = Fn10335(m, o, S, T)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[149])))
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
	Fn10343(m, ax+737, h, ax+2132)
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
	N = Fn10336(m, z)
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
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148])))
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
	aH = Fn10435(m, l3, l1+l2<<2, b+64, b+60, l2, x, aG+772)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107542
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+106922, b+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[150])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[150])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[149])))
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
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+106922, b)
	a = m.M
b:
	aC = m.G1
	Fn10774(m, aC+28654, 235, aC+3421)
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
	Fn10774(m, az+28654, 237, az+3421)
	a = m.M
	q = 0
	goto k
e:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[154])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[155])))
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
	N = Fn10781(m, A)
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
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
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
	aG = Fn10963(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, aF+28684, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106922, b+32)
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
	B = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[156])))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		g = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[156])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ak = 0
	al = Fn10766(m, p, ai, aj, ak)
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[158])))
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
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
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
	aO = m.Env.PyErr_Format(m, aN, r+106922, b)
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
	Fn10774(m, aH+6769, 689, aH+3421)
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
	bc = m.Env.PyErr_Format(m, bb, u+106922, b+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[162])))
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
	k = Fn10766(m, j, ai, aj, ak)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[163])))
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
	Fn10774(m, ay+6769, 691, ay+3421)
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
	aQ = Fn10963(m, l3, K, b+56, C, b+72, l2, q, aP+6801, C)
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
	aL = Fn10963(m, l3, K, b+56, z, b+72, l2, q, aK+6801, z)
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
	Z = Fn10781(m, G)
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
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10785(m, l0)
	a = m.M
	bc = H
	goto x
a:
	Fn10731(m, g)
	a = m.M
	Fn10731(m, d)
	a = m.M
	Fn10731(m, e)
	a = m.M
	Fn10731(m, h)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		H = Y
		goto c
	}
	bb = m.G1
	Fn10975(m)
	a = m.M
	Fn10774(m, bb+20332, f, bb+3421)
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[172])))
	aH = m.Env.PySequence_Contains(m, l, bI)
	a = m.M
	if aH < aG {
		goto A
	}
	aI = base.B2i32(aH == 1)
	bJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[173])))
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
	Fn10774(m, aL+74578, 722, aL+3421)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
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
	bC = Fn10797(m, ar, bB)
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
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	aa = Fn10765(m, v+885984, J, bi, J, bj, bk, bl)
	a = m.M
	if aa == 0 {
		t = J
		u = 705
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = 0
	w = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168])))
	ac = Fn10765(m, w+886000, ab, bm, b, bn, bo, bp)
	a = m.M
	if ac == 0 {
		t = ab
		u = 708
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	x = 0
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	ad = Fn10765(m, y+886016, x, bq, x, br, bs, bt)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[171])))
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
	bM = Fn11063(m, T, aI)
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
	j = Fn11064(m, n, bR)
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
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[174])))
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
	r = Fn11065(m, bW, o)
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
	aZ = Fn11064(m, j, r)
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
func Fn11076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aM, b, aN, A, B, I, C, aO, aP, g, s, aQ, aR, aS, t int32
	var J, k, K, aT, D, aU, l, L, u, aV, aW, aX, N, O, P, aY int32
	var aZ, a0, Q, d, R, a1, E, a2, n, S, T, a3, a4, a5, U, e int32
	var a6, a7, a8, V, W, c, X, Y, Z, aa, a9, ab, ba, ac, bb, bc int32
	var f, bd, be, v, h, ad, ae, af, ag, bf, ah, F, bg, ai, o, i int32
	var p, aj, ak, al, w, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, G, aB, aC, aD, q, x, aE, aF, y, aG, aH, aI int32
	var j, z, aJ, aK, aL, r int32
	var bh int64
	_, _ = aS, aX
	H = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aN = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == H {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+106922, b)
	a = m.M
b:
	aL = m.G1
	Fn10774(m, aL+55124, 804, aL+3421)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = j
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		r = j
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = j
	goto c
a:
	aI = m.G1
	Fn10774(m, aI+55124, 815, aI+3421)
	a = m.M
	j = 0
	goto d
e:
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	e = n
k:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[178])))
	a8 = m.Env.PyObject_GetOptionalAttr(m, d, a7, b+56)
	a = m.M
	if a8 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
C:
	c = e
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[179])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, ab)
	a = m.M
	f = bb
F:
	if f == 0 {
		y = c
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G32
	if bd != be {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bf = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[180])))
	if ah == 0 {
		goto J
	}
	o = v
	i = ah
	p = h
	aj = b + 56
	ak = 1
K:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
L:
	w = m.Env.PyObject_Vectorcall(m, o, aj, ak, i)
	a = m.M
	if p == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if w == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		j = aw
		goto d
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	j = ay
	goto d
M:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto N
	}
	aY = m.G20
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, P, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Q = Fn10781(m, D)
	a = m.M
	if Q == 0 {
		goto a
	}
	d = Q
	goto e
O:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, D, aU)
	a = m.M
	if l == 0 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	d = l
	goto e
i:
	if l2 != 1 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	k = t
	goto g
j:
	C = 0
	aO = m.G1
	aP = Fn10963(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aO+55143, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < C {
		goto O
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+106922, b+32)
	a = m.M
	goto b
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
n:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
h:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if x == 0 {
		goto a
	}
	y = x
	goto n
u:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = 0
	if G == aD {
		goto a
	}
	q = G
	x = aD
	goto h
w:
	G = 0
	goto u
A:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto R
	}
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, T, a4)
	a = m.M
	if a5 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	U = Fn10781(m, E)
	a = m.M
	if U == 0 {
		goto w
	}
	e = U
	goto k
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		G = e
		goto u
	}
	c = W
	goto D
E:
	bc = m.Env.PyObject_GetAttr(m, k, ab)
	a = m.M
	f = bc
	goto F
J:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	q = f
	x = v
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[180])))
	if ai == F {
		q = f
		x = c
		goto h
	}
	o = c
	i = ai
	p = F
	aj = b + 60
	ak = -2147483648
	goto K
}
func Fn11093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, D, aC, n, E, u, F, v, G, w, aD, aE, x, H, y int32
	var I, o, aF, aG, aH, z, aI, aJ, J, A, B, K, aK, L, N, C int32
	var h, i, aL, aM, aN, aO, O, aP, P, d, c, aQ, Q, aR, aS, R int32
	var S, aT, T, U, V, W, aU, aV, f, X, Y, aW, Z, aX, aa, aY int32
	var aZ, ab, ac, ad, ae, a0, a1, g, af, ag, a2, ah, a3, ai, a4, a5 int32
	var aj, ak, al, am, an, ao, p, q, ap, aq, j, ar, e, as, at, au int32
	var av, k, r, a6, a7, a8, s, aw, ax, t, ay, az, aA, l int32
	var a9 int64
	_, _ = aH, a8
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a9 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	E = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106922, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aA = m.G1
	Fn10774(m, aA+87165, 950, aA+3421)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, r+106922, b+32)
	a = m.M
	goto c
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
f:
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[174])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if Q == 0 {
		goto v
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, d)
	a = m.M
	R = aR
w:
	S = 0
	if S <= R {
		goto x
	}
	j = 951
b:
	ar = m.G1
	Fn10774(m, ar+87165, j, ar+3421)
	a = m.M
	e = S
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		l = e
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = e
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = e
	goto e
l:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		k = A
		goto a
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto z
	}
	C = L
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		k = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto B
	}
	k = h + 1
	goto a
q:
	z = 0
	aI = m.G1
	aJ = Fn10963(m, l3, E, b+56, z, b+72, l2, n, aI+87399, z)
	a = m.M
	if aJ < z {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	aD = m.G1
	aE = Fn10963(m, l3, E, b+56, w, b+72, l2, n, aD+87399, w)
	a = m.M
	if aE < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
B:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto u
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto A
	}
	goto f
v:
	aS = m.Env.PyObject_SetAttr(m, c, P, d)
	a = m.M
	R = aS
	goto w
x:
	aT = m.G5
	if d != aT {
		goto G
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto g
G:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		j = 954
		goto b
	}
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[184])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if aa == 0 {
		goto I
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, f)
	a = m.M
	ab = aY
J:
	if 0 <= ab {
		goto K
	}
	p = f
	q = 954
L:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		j = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
I:
	aZ = m.Env.PyObject_SetAttr(m, c, Z, f)
	a = m.M
	ab = aZ
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		j = 955
		goto b
	}
	a2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[186])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if ai == 0 {
		goto N
	}
	a4 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, g)
	a = m.M
	aj = a4
O:
	if 0 <= aj {
		goto P
	}
	p = g
	q = 955
	goto L
N:
	a5 = m.Env.PyObject_SetAttr(m, c, ah, g)
	a = m.M
	aj = a5
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		e = am
		goto g
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = ao
	goto g
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ay, b, az, A, B, J, C, aA, aB, j, v, aC, aD, aE, w int32
	var K, f, o, aF, aG, g, L, aH, D, aI, r, N, x, aJ, aK, aL int32
	var O, P, Q, aM, aN, aO, R, h, aP, aQ, E, F, S, T, U, V int32
	var s, W, p, X, Y, c, Z, aa, ab, ac, aR, aS, aT, aU, ad, ae int32
	var k, af, ag, aV, aW, d, ah, ai, aX, aY, aZ, a0, aj, ak, l, al int32
	var a1, a2, am, an, G, a3, i, q, t, y, ao, ap, aq, ar, as, H int32
	var e, at, au, n, z, av, aw, ax, u int32
	var a4 int64
	_, _ = aE, aL
	I = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	az = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 70033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107542
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+106922, b)
	a = m.M
b:
	ax = m.G1
	Fn10774(m, ax+70014, 1176, ax+3421)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		u = n
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		u = n
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = n
	goto d
a:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		n = e
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = e
	goto e
l:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = H
	goto a
x:
	as = m.G1
	Fn10774(m, as+70014, 1195, as+3421)
	a = m.M
	n = o
	goto e
c:
	ar = m.G1
	Fn10774(m, ar+70014, 1197, ar+3421)
	a = m.M
	e = 0
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = m.G32
	if aP == aQ {
		goto y
	}
	s = h
	W = b + 60
	p = 0
	X = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	Y = 0
	c = Fn10766(m, s, W, X, Y)
	a = m.M
	if p == Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if c == 0 {
		goto c
	}
	aR = m.G26
	if c == aR {
		goto n
	}
	aS = m.G14
	if c == aS {
		goto n
	}
	aT = m.G5
	if c != aT {
		goto A
	}
n:
	aU = m.G26
	ae = base.B2i32(c == aU)
B:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 0 {
		goto C
	}
	if 1073741823 < k {
		goto o
	}
	af = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	aX = m.G26
	if d == aX {
		goto q
	}
	aY = m.G14
	if d == aY {
		goto q
	}
	aZ = m.G5
	if d != aZ {
		goto E
	}
q:
	a0 = m.G26
	ak = base.B2i32(d == a0)
F:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != 0 {
		goto G
	}
	if 1073741823 < l {
		goto r
	}
	al = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G33
	if a1 != a2 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		t = f
		goto f
	}
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	i = f
	q = an
I:
	if 1073741823 < q {
		t = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	if q == 1073741823 {
		t = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = i
f:
	e = t
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto K
	}
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, Q, aN)
	a = m.M
	if aO == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	R = Fn10781(m, D)
	a = m.M
	if R == 0 {
		goto c
	}
	h = R
	goto g
L:
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	o = 0
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[188])))
	g = Fn10759(m, aG, o, o, o, o)
	a = m.M
	if g == o {
		goto x
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if r == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		h = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	h = r
	goto g
j:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	f = w
	goto i
k:
	C = 0
	aA = m.G1
	aB = Fn10963(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aA+70033, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < C {
		goto L
	}
	if l2 != 0 {
		f = j
		goto i
	}
	if j != 0 {
		f = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 70033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107542
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+106922, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
y:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
P:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	s = E
	W = b + 56
	p = F
	X = 2
	goto z
t:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aq = m.G1
	Fn10774(m, aq+70014, 1197, aq+3421)
	a = m.M
	e = 0
	goto a
A:
	ad = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad < 0 {
		y = c
		goto t
	}
	ae = ad
	goto B
E:
	aj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aj < 0 {
		y = d
		goto t
	}
	ak = aj
	goto F
C:
	if 1073741823 < k {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		goto a
	}
	H = c
	goto l
H:
	G = m.Env.PyObject_Str(m, f)
	a = m.M
	if G == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	i = G
	q = a3
	goto I
G:
	if 1073741823 < l {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l == 0 {
		H = d
		goto l
	}
	e = d
	goto a
}
func Fn12580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, n, E, v, F, w, G, as, at, x, H, y, I int32
	var o, au, av, aw, ax, ay, J, z, A, K, az, L, N, B, f, g int32
	var aA, aB, aC, aD, O, h, i, C, P, Q, aE, aF, aG, p, c, R int32
	var aH, aI, aJ, S, T, aK, aL, q, U, V, W, X, j, d, Y, aM int32
	var aN, aO, Z, aa, aP, aQ, r, ab, ac, ad, ae, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, af, ag, e, ah, ai, aj, ak, k, s int32
	var a3, a4, a5, t, al, am, u, an, ao, ap, l int32
	var a6 int64
	_, _, _, _, _ = aw, aG, aJ, aO, a5
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	a6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 74249
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+106922, b+48)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ap = m.G1
	Fn12502(m, ap+74220, 66, ap+2304)
	a = m.M
	l = 0
d:
	m.G0 = b + 160
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 74249
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 29282
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+106922, b+80)
	a = m.M
	goto b
s:
	k = f + 2
	goto a
t:
	k = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if P != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 74209
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, Q+67918, b+16)
	a = m.M
v:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn12581(m, j, b+144, b+140, b+136)
	a = m.M
	Fn12503(m, j, b+156, b+152, b+148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != 0 {
		goto w
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 46860
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, Y+67918, b)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12504(m, j, aX, aY, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn12492(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12492(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12492(m, a2)
	a = m.M
k:
	af = 70
y:
	ag = m.G1
	Fn12502(m, ag+74220, af, ag+2304)
	a = m.M
	e = 0
g:
	if i == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		l = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		l = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = e
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto z
	}
	z = l2
	A = b + 128 + l2<<2
	K = J
A:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if az == 0 {
		k = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto A
	}
	B = L
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 128 + B<<2
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		k = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto C
	}
	k = f + 1
	goto a
p:
	ax = m.G1
	ay = Fn12559(m, l3, E, b+112, b+128, l2, n, ax+74249)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	as = m.G1
	at = Fn12559(m, l3, E, b+112, b+128, l2, n, as+74249)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	goto j
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto t
	}
	O = f + 4
	if O != 2 {
		f = O
		g = g + 16
		goto B
	}
	goto e
u:
	p = Fn12565(m, P, i, h)
	a = m.M
	if p == 0 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if c == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 46860
		aH = m.G17
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, R+67918, b+32)
		a = m.M
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
H:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aL, b+112, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if q == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		e = p
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		e = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = p
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+112, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if r == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12504(m, j, aR, aS, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12557(m, j, aU, aV, aW)
	a = m.M
	af = 68
	goto y
}
