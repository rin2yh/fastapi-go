//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p105"
	"unsafe"
)

func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, R, aO, v, S, C, T, D, U, E, aP, aQ, F, V, G int32
	var W, w, aR, aS, aT, H, aU, aV, X, I, J, Y, aW, Z, aa, K int32
	var j, k, aX, aY, aZ, a0, ab, ac, d, c, a1, L, a2, n, ad, ae int32
	var a3, a4, a5, af, e, a6, a7, a8, ag, a9, ba, bb, ah, ai, aj, bc int32
	var N, bd, ak, be, bf, bg, al, am, an, bh, bi, o, p, ao, ap, O int32
	var P, aq, ar, f, x, g, y, as, at, au, av, aw, ax, bj, l, q int32
	var bk, bl, r, ay, az, aA, aB, aC, h, aD, Q, s, aE, aF, i, aG int32
	var aH, t, z, bm, bn, bo, A, aI, aJ, B, aK, aL, aM, u int32
	var bp int64
	_, _ = aT, bo
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 42308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aM = m.G1
	Fn389(m, aM+42289, 702, aM+2451)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 42308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124823, b+32)
	a = m.M
	goto c
z:
	t = j + 2
	goto b
A:
	t = j + 3
	goto b
f:
	ac = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, L, a2)
	a = m.M
	if n == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
	e = n
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+87)))
	if a7&1 != 0 {
		goto o
	}
	a8 = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	if a8 != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G35
	if ag != a9 {
		goto C
	}
	ah = 0
D:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ah == 0 {
		goto g
	}
	bc = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	bd = m.G5
	if N == bd {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	bf = m.G17
	if ak == bf {
		goto q
	}
	if be&268435456 == 0 {
		goto q
	}
E:
	bg = m.Env.PyNumber_Remainder(m, N, d)
	a = m.M
	l = bg
F:
	q = 715
	if l == 0 {
		h = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	r = Fn400(m, bl, b+60, -2147483647)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if r == 0 {
		h = q
		goto a
	}
	aA = 0
	Fn402(m, r, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		h = q
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
a:
	aD = m.G1
	Fn389(m, aD+42289, h, aD+2451)
	a = m.M
	Q = 0
	if c == Q {
		i = Q
		goto i
	}
	s = Q
s:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		i = s
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		i = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = s
i:
	if d == 0 {
		u = i
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		u = i
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = i
	goto e
t:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto G
	}
	I = l2
	J = b + 72 + l2<<2
	Y = X
H:
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if aW == 0 {
		t = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto H
	}
	K = Z
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
I:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		t = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aY != 0 {
		goto J
	}
	t = j + 1
	goto b
w:
	H = 0
	aU = m.G1
	aV = Fn526(m, l3, S, b+56, H, b+72, l2, v, aU+42308, H)
	a = m.M
	if aV < H {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	aP = m.G1
	aQ = Fn526(m, l3, S, b+56, E, b+72, l2, v, aP+42308, E)
	a = m.M
	if aQ < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a0 == 0 {
		goto A
	}
	ab = j + 4
	if ab != 2 {
		j = ab
		k = k + 16
		goto I
	}
	goto f
B:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto u
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ae, a4)
	a = m.M
	if a5 != 0 {
		goto O
	}
	h = 713
	goto a
u:
	af = Fn411(m, L)
	a = m.M
	if af != 0 {
		e = af
		goto n
	}
	h = 713
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
q:
	bj = m.Env.PyUnicode_Format(m, N, d)
	a = m.M
	l = bj
	goto F
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G43
	if bh == bi {
		goto Q
	}
	f = 0
	x = b + 60
	g = c
	y = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	as = Fn400(m, g, x, y)
	a = m.M
	if f == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if as != 0 {
		s = as
		goto s
	}
	ax = m.G1
	Fn389(m, ax+42289, 714, ax+2451)
	a = m.M
	s = 0
	goto s
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
C:
	ba = m.G35
	bb = m.Env.PyType_IsSubtype(m, ag, ba)
	a = m.M
	ah = base.B2i32(bb == 0)
	goto D
Q:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
S:
	O = 2
	P = b + 56
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		f = p
		x = P
		g = o
		y = O
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = p
		x = P
		g = o
		y = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	x = P
	g = o
	y = O
	goto j
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aM, b, aN, y, z, H, A, aO, aP, j, s, aQ, aR, aS, t int32
	var I, e, J, aT, B, aU, o, K, u, aV, aW, aX, L, N, O, aY int32
	var aZ, a0, P, c, a1, Q, a2, R, a3, a4, f, S, a5, T, a6, U int32
	var a7, a8, k, V, a9, W, X, v, C, ba, bb, bc, Y, Z, bd, be int32
	var d, aa, ab, ac, bf, bg, ad, ae, af, bh, D, w, ag, g, bi, ah int32
	var bj, ai, bk, bl, l, bm, bn, E, F, aj, ak, al, am, p, an, n int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, h, i, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, q, x, aJ, aK, aL, r int32
	var bo int64
	_, _ = aS, aX
	G = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aN = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == G {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 80597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124823, b)
	a = m.M
b:
	aL = m.G1
	Fn389(m, aL+80578, 1014, aL+2451)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = q
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		r = q
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = q
	goto c
a:
	aI = m.G1
	Fn389(m, aI+80578, 1019, aI+2451)
	a = m.M
	q = 0
	goto m
e:
	a1 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if R == 0 {
		goto y
	}
	a3 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	f = a3
z:
	S = 0
	if f != 0 {
		goto A
	}
	h = S
	i = 0
d:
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
	if f == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
B:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, O, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn411(m, B)
	a = m.M
	if P == 0 {
		goto a
	}
	c = P
	goto e
D:
	if j == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	J = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aT, B, aU)
	a = m.M
	if o == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	c = o
	goto e
k:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	e = t
	goto h
l:
	A = 0
	aO = m.G1
	aP = Fn526(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aO+80597, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < A {
		goto D
	}
	if l2 != 0 {
		e = j
		goto h
	}
	if j != 0 {
		e = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124823, b+32)
	a = m.M
	goto b
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
y:
	a4 = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	f = a4
	goto z
A:
	a5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if U == 0 {
		goto G
	}
	a7 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	k = a7
H:
	V = 0
	if k == V {
		h = S
		i = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	a9 = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if C != ba {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(v+Y)))
	if Z == 0 {
		goto o
	}
	bd = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, W, -2147483646, 0)
	a = m.M
	d = bd
K:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ac = 0
	if d != 0 {
		goto L
	}
	h = 0
	i = ac
	goto d
G:
	a8 = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	k = a8
	goto H
o:
	be = m.Env.PyObject_VectorcallDict(m, v, W, int32(-2147483646), int32(0))
	a = m.M
	d = be
	goto K
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if bb&8 == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)+28))
	Y = bc
	goto J
L:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G21
	if bf != bg {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto N
	}
	g = d
i:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[11])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ai == 0 {
		goto O
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	l = bk
P:
	if l != 0 {
		goto Q
	}
	h = 0
	i = g
	goto d
q:
	if 1073741823 < D {
		g = w
		goto i
	}
	ag = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		g = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto i
M:
	af = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if af == 0 {
		h = d
		i = ac
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bh
	w = af
	goto q
N:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	D = ae
	w = d
	goto q
O:
	bl = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	l = bl
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm == bn {
		goto R
	}
	p = c
	an = b + 64 | 4
	n = 0
	ao = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ap = Fn400(m, p, an, ao)
	a = m.M
	if n == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if ap != 0 {
		q = ap
		goto m
	}
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	p = E
	an = b + 64
	n = F
	ao = 4
	goto S
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, J, aZ, a0, j, y, a1, a2, a3, z int32
	var S, c, a4, T, a5, U, a6, A, a7, a8, a9, V, W, ba, d, X int32
	var Y, bb, bc, bd, be, Z, aa, ab, ac, ad, ae, af, ag, ah, bf, ai int32
	var bg, aj, bh, bi, k, ak, al, bj, bk, am, an, ao, ap, aq, ar, bl int32
	var as, bm, at, bn, bo, e, l, n, K, bp, au, bq, av, br, bs, i int32
	var aw, ax, ay, az, L, bt, aA, o, bu, h, aB, aC, aD, aE, aF, aG int32
	var N, bv, O, bw, aH, aI, bx, by, f, bz, bA, bB, P, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, aJ, bK, bL, bM, bN, bO, B, C, D, E, aK int32
	var p, aL, aM, aN, aO, aP, aQ, F, q, r, s, t, u, aR, v, w int32
	var aS, aT, g, G, aU, aV, aW, x int32
	var bP int64
	_, _, _ = a3, a9, bO
	Q = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aY = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	if l3 == Q {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 41200
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 125401
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+124823, b+16)
	a = m.M
b:
	aW = m.G1
	Fn389(m, aW+41181, 2956, aW+2451)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
k:
	X = 2958
	Y = 0
	if d == Y {
		aQ = X
		goto l
	}
	bb = m.G31
	if d == bb {
		goto m
	}
	bc = m.G30
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto B
	}
m:
	be = m.G31
	ac = base.B2i32(d == be)
C:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ac == 0 {
		goto D
	}
	af = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		goto a
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		x = g
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		x = g
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		x = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = g
	goto e
E:
	ba = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = ba
	goto k
F:
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	a4 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if U == 0 {
		goto E
	}
	a6 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = a6
	goto k
i:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	c = z
	goto h
j:
	J = 0
	aZ = m.G1
	a0 = Fn526(m, l3, l1+l2<<2, b+80, J, b+92, l2, H, aZ+41200, J)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 < J {
		goto F
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 41200
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 125401
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+124823, b+48)
	a = m.M
	goto b
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	goto j
o:
	if w == 0 {
		g = v
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		g = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = v
	goto a
c:
	Fn369(m, r)
	a = m.M
	Fn369(m, u)
	a = m.M
	Fn369(m, q)
	a = m.M
	aR = m.G1
	Fn389(m, aR+41181, t, aR+2451)
	a = m.M
	v = Y
	w = s
	goto o
l:
	F = 0
	q = F
	r = F
	s = F
	t = aQ
	u = F
	goto c
B:
	Z = 0
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Z <= aa {
		ac = aa
		goto C
	}
	ab = 0
	q = ab
	r = d
	s = ab
	t = X
	u = Z
	goto c
D:
	bf = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto I
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	k = bh
J:
	ak = 2960
	if k == 0 {
		aQ = ak
		goto l
	}
	al = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[13])))
	am = Fn597(m, k, bk)
	a = m.M
	if am < al {
		aw = k
		ax = al
		ay = ak
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if am == 0 {
		goto K
	}
	ap = m.G31
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		g = ap
		goto a
	}
	ar = m.G31
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	g = ar
	goto a
I:
	bi = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	k = bi
	goto J
r:
	q = aO
	r = 0
	s = h
	t = 2963
	u = aP
	goto c
s:
	aN = 0
	aO = aN
	aP = aN
	goto r
d:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = p
	w = h
	goto o
f:
	aK = m.Env.PyObject_RichCompare(m, h, f, int32(2))
	a = m.M
	if aK != 0 {
		p = aK
		goto d
	}
	aO = f
	aP = 0
	goto r
g:
	q = 0
	r = B
	s = C
	t = D
	u = E
	goto c
L:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if L == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bt == 0 {
		goto u
	}
	aA = m.G5
	o = m.Env.PySlice_New(m, i, aA, aA)
	a = m.M
	if o == 0 {
		B = e
		C = n
		D = l
		E = i
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, o)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if h == 0 {
		B = e
		C = n
		D = l
		E = i
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	N = m.Env.PyObject_Size(m, h)
	a = m.M
	if N == -1 {
		goto s
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	if aH == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI == 0 {
		goto y
	}
	bx = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, O, N)
	a = m.M
	f = bx
M:
	if f == 0 {
		goto s
	}
	bz = m.G5
	if f != bz {
		goto N
	}
	bA = m.G5
	bB = m.G31
	if h != bA {
		goto f
	}
	p = bB
	goto d
p:
	B = aw
	C = ax
	D = ay
	E = 0
	goto g
K:
	bl = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if at == 0 {
		goto O
	}
	bn = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	e = bn
P:
	l = 2962
	n = 0
	if e != 0 {
		goto Q
	}
	K = 0
	q = K
	r = K
	s = n
	t = l
	u = K
	goto c
O:
	bo = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	e = bo
	goto P
Q:
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[11])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if av == 0 {
		goto R
	}
	br = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	i = br
S:
	if i != 0 {
		goto L
	}
	aw = e
	ax = n
	ay = l
	goto p
R:
	bs = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	i = bs
	goto S
u:
	bK = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, bL+82676, b)
	a = m.M
	B = e
	C = n
	D = l
	E = i
	goto g
y:
	by = Fn726(m, O, N)
	a = m.M
	f = by
	goto M
N:
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G35
	if P == bC {
		goto f
	}
	bD = m.G36
	if P != bD {
		goto T
	}
	bE = m.G31
	if h == f {
		p = bE
		goto d
	}
	goto f
T:
	bF = m.G17
	if P != bF {
		goto f
	}
	bG = m.G31
	if h == f {
		p = bG
		goto d
	}
	bH = m.G30
	bI = m.G31
	bJ = m.Env.PyUnicode_Equal(m, h, f)
	a = m.M
	if bJ != 0 {
		goto U
	}
	aJ = bH
V:
	p = aJ
	goto d
U:
	aJ = bI
	goto V
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aP, b, aQ, y, z, J, A, aR, aS, h, s, aT, aU, aV, t int32
	var K, e, L, aW, B, aX, l, N, u, aY, aZ, a0, O, P, Q, a1 int32
	var a2, a3, R, S, f, a4, a5, C, D, T, U, V, W, X, n, i int32
	var Y, Z, g, aa, ab, ac, ad, ae, a6, af, a7, ag, a8, a9, ah, v int32
	var ai, aj, ba, E, bb, o, ak, al, bc, bd, be, am, an, ao, c, bf int32
	var ap, bg, aq, bh, bi, j, bj, bk, F, G, ar, as, at, au, p, k int32
	var av, aw, w, ax, ay, az, aA, aB, aC, aD, aE, bl, aF, bm, aG, bn int32
	var bo, H, aH, aI, aJ, aK, aL, d, aM, q, x, aN, aO, r int32
	var bp int64
	_, _ = aV, a0
	I = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aQ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == I {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+124823, b)
	a = m.M
b:
	S = m.G1
	Fn389(m, S+110798, 3943, S+2451)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		r = q
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		r = q
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = q
	goto c
a:
	aM = m.G1
	Fn389(m, aM+110798, d, aM+2451)
	a = m.M
	q = 0
	goto j
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G43
	if a4 == a5 {
		goto x
	}
	X = b + 60
	n = f
	i = 0
	Y = -2147483648
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	g = Fn400(m, n, X, Y)
	a = m.M
	if i == Z {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ae = 3944
	if g == 0 {
		d = ae
		goto a
	}
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ag == 0 {
		goto z
	}
	a8 = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, e, af, g)
	a = m.M
	ah = a8
A:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah < 0 {
		goto B
	}
	if 1073741823 < v {
		goto l
	}
	ai = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, ba, E, bb)
	a = m.M
	if o == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
m:
	bf = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[18])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aq == 0 {
		goto D
	}
	bh = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	j = bh
E:
	if j == 0 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G43
	if bj == bk {
		goto G
	}
	p = c
	k = 0
	av = b + 60
	aw = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	w = Fn400(m, p, av, aw)
	a = m.M
	if k == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if w != 0 {
		goto I
	}
	d = 3945
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto p
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, Q, a2)
	a = m.M
	if a3 != 0 {
		goto K
	}
	d = 3944
	goto a
L:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aW, B, aX)
	a = m.M
	if l == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	f = l
	goto d
h:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	e = t
	goto g
i:
	A = 0
	aR = m.G1
	aS = Fn526(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aR+111274, A)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < A {
		goto L
	}
	if l2 != 0 {
		e = h
		goto g
	}
	if h != 0 {
		e = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+124823, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
p:
	R = Fn411(m, B)
	a = m.M
	if R != 0 {
		f = R
		goto d
	}
	d = 3944
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
x:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	X = b + 56
	n = C
	i = D
	Y = 1
	goto y
z:
	a9 = m.Env.PyObject_SetAttr(m, e, af, g)
	a = m.M
	ah = a9
	goto A
r:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
	goto a
B:
	if 1073741823 < v {
		d = ae
		goto a
	}
	an = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 3944
	if an == 0 {
		aK = g
		aL = ao
		goto r
	}
	d = ao
	goto a
C:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto s
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, al, bd)
	a = m.M
	if be != 0 {
		goto Q
	}
	d = 3945
	goto a
s:
	am = Fn411(m, E)
	a = m.M
	if am != 0 {
		c = am
		goto m
	}
	d = 3945
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
D:
	bi = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	j = bi
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto R
	}
	d = 3945
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = as + 1
T:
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
	p = F
	k = G
	av = b + 56
	aw = 2
	goto H
I:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aG == 0 {
		goto U
	}
	bn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	H = bn
V:
	if H != 0 {
		q = H
		goto j
	}
	d = 3946
	goto a
U:
	bo = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	H = bo
	goto V
R:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = 3945
	if aI != 0 {
		d = aJ
		goto a
	}
	aK = c
	aL = aJ
	goto r
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, L, aM, p, N, y, O, z, P, aN, aO, A, Q, B, R int32
	var q, aP, aQ, aR, aS, aT, S, C, D, T, aU, U, V, E, h, i int32
	var aV, aW, aX, aY, W, aZ, X, F, d, a0, Y, a1, a2, c, Z, aa int32
	var r, ab, a3, ac, ad, f, a4, a5, ae, af, ag, ah, g, ai, a6, j int32
	var a7, a8, a9, ba, bb, k, aj, ak, bc, bd, s, al, am, an, ao, ap int32
	var aq, ar, as, at, au, l, av, aw, ax, ay, G, az, aA, aB, aC, H int32
	var be, I, J, t, aD, e, u, aE, aF, n, v, bf, bg, bh, w, aG int32
	var aH, x, aI, aJ, aK, o int32
	var bi, K int64
	_, _, _ = aR, a4, bh
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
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
	N = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 115267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+124823, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn938(m, aK+115247, 99, aK+789)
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
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 115267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, v+124823, b+32)
	a = m.M
	goto c
w:
	n = h + 2
	goto b
x:
	n = h + 3
	goto b
f:
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[21])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Y == 0 {
		goto y
	}
	a1 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a1
z:
	if c == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
A:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	if ab < 1 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a3 != 28 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23]))) = ad
	f = *(*int32)(unsafe.Add(a, uint32(ac+923540+ad<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	a4 = m.Env.PyObject_Init(m, f, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
C:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	k = Fn1080(m, a7, a6+430, a8, g, a9, ba, bb)
	a = m.M
	if k == 0 {
		l = g
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = d
		goto g
	}
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	I = d
	J = au
	t = d
D:
	if 1073741823 < J {
		e = t
		goto g
	}
	aD = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	if aD != 0 {
		e = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = e
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		o = e
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = e
	goto e
r:
	S = (2 - l2) & 3
	if S == 0 {
		E = l2
		goto E
	}
	C = l2
	D = b + 72 + l2<<2
	T = S
F:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU == 0 {
		n = C
		goto b
	}
	U = C + 1
	V = T + -1
	if V != 0 {
		C = U
		D = D + 4
		T = V
		goto F
	}
	E = U
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto H
	}
	n = h + 1
	goto b
t:
	aS = m.G1
	aT = Fn1071(m, l3, N, b+56, b+72, l2, p, aS+115267)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto r
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aN = m.G1
	aO = Fn1071(m, l3, N, b+56, b+72, l2, p, aN+115267)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
H:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto x
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto G
	}
	goto f
y:
	a2 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a2
	goto z
a:
	aC = m.G1
	Fn938(m, aC+115247, 100, aC+789)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto M
	}
	e = 0
	goto g
i:
	av = m.G1
	Fn938(m, av+33816, 100, av+789)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto a
	}
	G = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		aA = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az
N:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ae = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ae != 0 {
		g = ae
		goto B
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		l = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	l = ah
	goto i
M:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	I = H
	J = be
	t = 0
	goto D
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98661, 173, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2280))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2455, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98661, 173, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aK, b, aL, x, y, G, aM, aN, i, s, aO, aP, aQ, t, H int32
	var d, aR, I, aS, J, aT, u, aU, aV, aW, K, L, aX, k, N, O int32
	var aY, P, aZ, z, a0, n, Q, R, a1, a2, a3, S, g, a4, a5, A int32
	var B, T, U, V, W, X, o, l, Y, Z, c, aa, ab, ac, ad, C int32
	var ae, a6, af, a7, ag, a8, a9, f, ba, j, ah, bb, bc, h, ai, aj int32
	var ak, al, am, an, ao, ap, bd, aq, be, ar, bf, bg, as, v, at, bh int32
	var au, bi, av, bj, bk, D, aw, ax, p, ay, E, az, aA, aB, aC, aD int32
	var aE, aF, e, aG, q, w, aH, aI, aJ, r int32
	var bl int64
	_, _ = aQ, aW
	F = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aL = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == F {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 59971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+124823, b)
	a = m.M
b:
	aJ = m.G1
	Fn4009(m, aJ+59930, 221, aJ+2358)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	if k != 0 {
		goto v
	}
	e = 223
a:
	aG = m.G1
	Fn4009(m, aG+59930, e, aG+2358)
	a = m.M
	q = 0
w:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		r = q
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		r = q
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
x:
	aX = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	k = aX
	goto j
y:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if J == 0 {
		goto x
	}
	aT = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	k = aT
	goto j
h:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	d = t
	goto e
i:
	aM = m.G1
	aN = Fn4222(m, l3, l1+l2<<2, b+56, b+52, l2, x, aM+59971)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto y
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 59971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+124823, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
v:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aY = m.G5
	if k != aY {
		goto d
	}
	P = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, z, a0)
	a = m.M
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		g = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	g = n
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G43
	if a4 == a5 {
		goto C
	}
	X = b + 60
	o = g
	l = 0
	Y = -2147483648
D:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn4001(m, o, X, Y)
	a = m.M
	if l == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	C = 224
	if c == 0 {
		e = C
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
E:
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[44])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ag == 0 {
		goto F
	}
	a8 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	f = a8
G:
	if f != 0 {
		goto H
	}
	p = 225
I:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto g
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		aA = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto g
	}
	aA = az
J:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if f == 0 {
		e = p
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		e = p
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		e = p
		goto a
	}
	aE = f
	aF = p
K:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto a
L:
	p = 224
	goto I
M:
	if 1073741823 < v {
		e = C
		goto a
	}
	aw = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 224
	if aw == 0 {
		aE = h
		aF = ax
		goto K
	}
	e = ax
	goto a
d:
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto N
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	D = bj
O:
	if D != 0 {
		q = D
		goto w
	}
	e = 228
	goto a
B:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, R, a2)
	a = m.M
	if a3 != 0 {
		goto P
	}
	e = 224
	goto a
n:
	S = Fn4012(m, z)
	a = m.M
	if S != 0 {
		g = S
		goto l
	}
	e = 224
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
C:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
R:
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
	X = b + 56
	o = A
	l = B
	Y = 1
	goto D
F:
	a9 = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	f = a9
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ba = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[45])))
	if j == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
S:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	h = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), j)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		e = C
		goto a
	}
	bd = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ar == 0 {
		goto T
	}
	bf = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, h)
	a = m.M
	as = bf
U:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if as < 0 {
		goto M
	}
	if 1073741823 < v {
		goto d
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
T:
	bg = m.Env.PyObject_SetAttr(m, d, aq, h)
	a = m.M
	as = bg
	goto U
N:
	bk = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	D = bk
	goto O
}
func Fn4263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98146, 233, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2388))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2458, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98146, 233, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98460, 289, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[52])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[52]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2496))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2461, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98460, 289, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98771, 430, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[56])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[56]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2676))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2466, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98771, 430, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98197, 548, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[60]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2820))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2470, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98197, 548, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4009(m, aR+98084, 676, aR+2358)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[64]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+945828+ak<<2)+2964))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	p = Fn4234(m, bb, ba+2474, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4222(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4222(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4009(m, av+98084, 676, av+2358)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4633(m, aR+98871, 112, aR+2676)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[71])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+950436+ak<<2)+1652))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn4903(m, bb, ba+2900, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4894(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4894(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4633(m, av+98871, 112, av+2676)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn4633(m, aR+98820, 212, aR+2676)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[77])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+950436+ak<<2)+1724))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn4903(m, bb, ba+2902, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4894(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn4894(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn4633(m, av+98820, 212, av+2676)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, y, aT, z, A, Q, B, R, C, S, D, T, aU, U, aV int32
	var V, aW, W, aX, X, g, aY, E, aZ, F, a0, l, Y, G, H, Z int32
	var I, aa, J, ab, a1, ac, a2, ad, h, a3, ae, af, a4, a5, a6, d int32
	var ag, n, K, L, N, ah, a7, ai, aj, f, a8, a9, ak, al, am, an int32
	var c, ao, ap, aq, ar, ba, i, bb, bc, bd, be, bf, o, as, at, j int32
	var au, av, aw, ax, ay, az, e, p, aA, aB, q, aC, aD, r, aE, aF int32
	var s, aG, aH, O, t, bg, bh, bi, u, aI, aJ, v, aK, aL, w, aM int32
	var aN, x, aO, aP, aQ, k int32
	var aR, bj, bk, P int64
	_, _, _, _ = a3, a6, a8, bi
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ae = h + 6360
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 3 {
		goto z
	}
	af = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, h+124823, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aQ = m.G1
	Fn5252(m, aQ+45336, 276, aQ+2253)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, t+124823, b+32)
	a = m.M
	goto e
a:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[84])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	if ah < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 24 {
		goto s
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85]))) = aj
	f = *(*int32)(unsafe.Add(a, uint32(ai+954404+aj<<2)+2044))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	a8 = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
F:
	ba = m.G2
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	o = Fn5479(m, bb, ba+3311, bc, c, bd, be, bf)
	a = m.M
	if o == 0 {
		j = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = o
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = o
		goto t
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		k = e
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto c
n:
	switch l2 + -3 {
	case 0:
		G = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	aU = m.G1
	U = 0
	aV = Fn5469(m, l3, l1+l2<<2, b+64, b+96, l2, z, aU+45370, U)
	a = m.M
	if aV < U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		g = V
		goto H
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto I
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
I:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	g = X
H:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aY != 0 {
		goto J
	}
	O = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
J:
	E = l2 + 1
	if E == 3 {
		d = g
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aZ == 0 {
		O = E
		goto i
	}
	F = l2 + 2
	if F == 3 {
		d = g
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a0 == 0 {
		O = F
		goto i
	}
	d = g
	goto a
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		d = G
		goto a
	}
	a1 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ac {
		goto R
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	goto a
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	G = l
	goto u
x:
	ae = h + 7330
	goto y
z:
	af = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = az
	goto d
j:
	au = m.G1
	Fn5252(m, au+45336, 276, au+2253)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		e = 0
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto d
	}
	ay = j
	az = ax
	goto t
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto B
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = an
	goto j
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5574(m, aR+98917, 29, aR+2052)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+957140+ak<<2)+440))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	p = Fn5676(m, bb, ba+3518, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn5674(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn5674(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5574(m, av+98917, 29, av+2052)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5725(m, aR+47180, 308, aR+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[105])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+957700+ak<<2)+1544))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	p = Fn5926(m, bb, ba+3629, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn5896(m, l3, R, b+64, b+96, l2, l, a0+47209)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn5896(m, l3, R, b+64, b+96, l2, l, aV+47209)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5725(m, av+47180, 308, av+1056)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6638(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+4119 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[111]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+962772+u<<2+1932))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6553(m, aR+98618, 205, aR+2799)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[116]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+962772+ak<<2)+1824))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	p = Fn6728(m, bb, ba+4138, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6710(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn6710(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6553(m, av+98618, 205, av+2799)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aJ, b, aK, H, I, W, aL, aM, l, w, aN, aO, aP, x, X int32
	var h, aQ, aR, aS, aT, Y, aU, aV, y, aW, aX, aY, Z, aa, ab, z int32
	var ac, g, aZ, ad, a0, ae, a1, a2, i, s, af, ag, a3, ah, a4, ai int32
	var a5, a6, c, aj, ak, al, J, a7, am, an, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, A, bj, B, K, ao, e, bk, ap, bl, aq, bm int32
	var bn, d, L, bo, ar, as, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, C, bA, D, N, at, f, bB, E, bC, bD, bE, au, j, O, bF int32
	var bG, bH, av, bI, bJ, bK, aw, P, Q, R, S, ax, F, ay, az, aA int32
	var aB, aC, aD, T, n, o, k, p, q, aE, U, t, u, aF, aG, r int32
	var G, aH, aI, v int32
	var bL int64
	_, _ = aP, aY
	V = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aK = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == V {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125401
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+124823, b)
	a = m.M
b:
	ac = m.G1
	Fn7794(m, ac+107007, 48, ac+729)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		v = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		v = r
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aI
	if aI != 0 {
		v = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = r
	goto c
e:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		r = u
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		r = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto d
a:
	Fn7773(m, p)
	a = m.M
	Fn7773(m, o)
	a = m.M
	Fn7773(m, n)
	a = m.M
	aE = m.G1
	Fn7794(m, aE+107007, q, aE+729)
	a = m.M
	U = 0
	if k == U {
		r = U
		goto d
	}
	t = k
	u = U
	goto e
k:
	aZ = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[124])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ae == 0 {
		goto v
	}
	a1 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	i = a1
w:
	s = 52
	af = 0
	if i != 0 {
		goto x
	}
	ag = 0
	n = ag
	o = ag
	k = g
	p = af
	q = s
	goto a
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 0 {
		g = ab
		goto k
	}
	z = 0
	n = z
	o = z
	k = z
	p = z
	q = 51
	goto a
z:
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
f:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
	aS = m.Env.PyObject_GetOptionalAttr(m, h, aR, b+64)
	a = m.M
	if aS != 0 {
		goto y
	}
	aT = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Y {
		goto A
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y + 1
A:
	aV = m.G5
	g = aV
	goto k
i:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	h = x
	goto f
j:
	aL = m.G1
	aM = Fn7905(m, l3, l1+l2<<2, b+64, b+60, l2, H, aL+108023)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM < 0 {
		goto z
	}
	if l2 != 0 {
		h = l
		goto f
	}
	if l != 0 {
		h = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+124823, b+32)
	a = m.M
	goto b
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto j
v:
	a2 = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	i = a2
	goto w
x:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto D
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = a5
E:
	if c != 0 {
		goto F
	}
	aj = 0
	n = aj
	o = aj
	k = g
	p = i
	q = s
	goto a
D:
	a6 = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	c = a6
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if J != a7 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto H
	}
	e = c
g:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[127])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aq == 0 {
		goto I
	}
	bm = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	d = bm
J:
	if d != 0 {
		goto K
	}
	T = 0
m:
	n = T
	o = 0
	k = g
	p = e
	q = s
	goto a
n:
	if 1073741823 < K {
		e = B
		goto g
	}
	ao = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		e = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = B
	goto g
G:
	a8 = m.G36
	if J != a8 {
		goto L
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = bb
o:
	if A != 0 {
		goto M
	}
	n = 0
	o = c
	k = g
	p = af
	q = s
	goto a
H:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	B = c
	K = an
	goto n
L:
	bc = m.G35
	if J == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = bf
		goto o
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[126])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	A = bi
	goto o
M:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	B = A
	K = bj
	goto n
I:
	bn = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	d = bn
	goto J
K:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if L != bo {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto O
	}
	f = d
h:
	bB = m.G1
	E = m.Env.PyObject_Repr(m, g)
	a = m.M
	if E == 0 {
		T = f
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bE = m.G17
	if bD == bE {
		j = E
		goto P
	}
	au = Fn7906(m, E, bC)
	a = m.M
	if au == 0 {
		T = f
		goto m
	}
	j = au
P:
	O = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	F = Fn7907(m, b+64, 6, bI+bJ+bK+19, aw<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aw)>>(uint(R)%32))&S|(av<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(av)>>(uint(R)%32))&S)|(ax<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(ax)>>(uint(R)%32))&S))
	a = m.M
	if F != 0 {
		goto Q
	}
	n = f
	o = j
	k = g
	p = e
	q = s
	goto a
p:
	if 1073741823 < N {
		f = D
		goto h
	}
	at = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = D
	goto h
N:
	bp = m.G36
	if L != bp {
		goto R
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bs
q:
	if C != 0 {
		goto S
	}
	n = 0
	o = d
	k = g
	p = e
	q = s
	goto a
O:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	D = d
	N = as
	goto p
R:
	bt = m.G35
	if L == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bw
		goto q
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	C = bz
	goto q
S:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C
	N = bA
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		t = g
		u = F
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		t = g
		u = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = g
	u = F
	goto e
}
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aQ, b, i, aR, aS, G, aT, aU, aV, h, H, aW, p, aX, I int32
	var aY, J, aZ, a0, d, a1, K, a2, L, a3, a4, j, N, O, a5, a6 int32
	var n, P, Q, R, S, T, U, V, W, v, X, Y, q, Z, aa, ab int32
	var ac, r, ad, ae, a7, af, w, a8, ag, a9, ba, e, ah, ai, aj, bb int32
	var bc, s, ak, x, al, am, an, ao, ap, bd, aq, y, be, ar, bf, bg int32
	var f, as, at, au, bh, bi, t, av, z, aw, ax, ay, az, aA, bj, aB int32
	var A, bk, aC, bl, bm, k, o, bn, aD, B, bo, aE, bp, bq, g, aF int32
	var C, br, bs, D, aG, E, aH, aI, aJ, u, l, aK, aL, aM, aN, c int32
	var bt, aO, bu, aP int32
	F = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aP = F
	}
v:
	m.G0 = b + 16
	return aP
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = bu
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8211(m, l0)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto b
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto b
	}
	aO = m.G1
	Fn8376(m)
	a = m.M
	Fn8198(m, aO+45456, c, aO+1478)
	a = m.M
	goto b
h:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[133])))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto x
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, w, af)
	a = m.M
	e = a9
y:
	ah = 250
	if e == 0 {
		c = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bc, b+4, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto c
	}
	x = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		am = x
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto c
	}
	am = al
A:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if s == 0 {
		c = ah
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bd = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[135])))
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ar == 0 {
		goto B
	}
	bf = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, y, aq)
	a = m.M
	f = bf
C:
	as = 251
	if f == 0 {
		c = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
D:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bi, b+4, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto d
	}
	z = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		ax = z
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw
E:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if t == 0 {
		c = as
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	bj = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aC == 0 {
		goto F
	}
	bl = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, A, aB)
	a = m.M
	k = bl
G:
	o = 252
	if k == 0 {
		c = o
		goto a
	}
	bn = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[133])))
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aE == 0 {
		goto H
	}
	bp = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, B, aD)
	a = m.M
	g = bp
I:
	if g != 0 {
		goto J
	}
	l = 0
k:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		c = o
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		c = o
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = o
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	r = 249
	if d == 0 {
		c = r
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		c = r
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
u:
	if l2 != 0 {
		goto h
	}
	c = 249
	goto a
t:
	aS = m.G5
	if l2 == aS {
		goto K
	}
	G = 242
	if l2 == 0 {
		c = G
		goto a
	}
	aT = m.G1
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+79133)
	a = m.M
	c = G
	goto a
K:
	h = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		p = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = aW
L:
	aX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[131])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if J == 0 {
		goto M
	}
	aZ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, p, I)
	a = m.M
	d = aZ
N:
	if d == 0 {
		goto m
	}
	a1 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[132])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if L == 0 {
		goto O
	}
	a3 = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	j = a3
P:
	if j == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	n = m.Env.PyObject_VectorcallMethod(m, a6, b+4, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	T = 249
	if n == 0 {
		c = T
		goto a
	}
	U = Fn8375(m, l0, n, b+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if U == 1 {
		goto Q
	}
	if U != 0 {
		c = T
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto s
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto h
M:
	a0 = m.Env.PyObject_GetAttr(m, p, I)
	a = m.M
	d = a0
	goto N
O:
	a4 = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	j = a4
	goto P
Q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
x:
	ba = m.Env.PyObject_GetAttr(m, w, af)
	a = m.M
	e = ba
	goto y
B:
	bg = m.Env.PyObject_GetAttr(m, y, aq)
	a = m.M
	f = bg
	goto C
F:
	bm = m.Env.PyObject_GetAttr(m, A, aB)
	a = m.M
	k = bm
	goto G
H:
	bq = m.Env.PyObject_GetAttr(m, B, aD)
	a = m.M
	g = bq
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
R:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	D = m.Env.PyObject_VectorcallMethod(m, bs, b+4, int32(-2147483647), C)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto f
	}
	E = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		aI = E
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH
S:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if D == 0 {
		l = C
		goto k
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto w
	}
	l = D
	goto k
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, bD, bE, ao, bF, bG, bH, bI, ap, Q, bJ, aq, bK, bL, c int32
	var ar, bM, bN, as, at, au, r, bO, av, bP, R, D, E, F, aw, z int32
	var l, h, n, i, A, B, ax, ay, az, aA, aB, aC, aD, aE, aF, s int32
	var t, u, v, w, x, y, aG, aH, aI, aJ, aK, aL, aM, S, T, U int32
	var V, C, d, W, X, G, j, Y, o, aN, k, bQ, bR, aO, bS, Z int32
	var aP, aa, aQ, aR, ab, ac, aS, aT, ad, H, aU, aV, bT, ae, p, bU int32
	var aW, af, aX, bV, bW, bX, aY, ag, aZ, bY, ah, ai, aj, ak, al, bZ int32
	var b0, b1, a0, b2, b3, I, a1, J, a2, a3, b4, b5, b6, K, a4, a5 int32
	var a6, a7, L, a8, a9, ba, bb, bc, bd, am, be, b7, bf, N, bg, bh int32
	var bi, O, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, f, g, bz, bA, q, an, b8, bB, P, bC int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bD {
	case 0:
		goto z
	case 1:
		goto A
	default:
		bC = e
	}
B:
	return bC
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8884(m, l0)
	a = m.M
	bC = P
	goto B
a:
	an = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == an {
		P = an
		goto d
	}
	bB = m.G1
	Fn9035(m)
	a = m.M
	Fn8873(m, bB+29543, q, bB+775)
	a = m.M
	P = an
	goto d
b:
	if g == 0 {
		q = f
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		q = f
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		q = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = f
	goto a
r:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	f = bx
	g = by
	goto b
f:
	G = S
	j = T
	Y = U
	o = V
	aN = W
	k = X
g:
	switch G {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	Fn8847(m, aN)
	a = m.M
	a3 = 0
	Fn8847(m, a3)
	a = m.M
	b4 = m.G4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn9026(m, l1, b5)
	a = m.M
	if b6 == a3 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a4
	if K == a4 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Y
	if L == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd == 0 {
		goto F
	}
k:
	G = 1
	goto g
s:
	S = 0
	T = aG
	U = aH
	V = aI
	C = aJ
	d = aK
	W = aL
	X = aM
	goto f
G:
	S = 2
	T = n
	U = i
	V = B
	C = A
	d = z
	W = l
	X = h
	goto f
c:
	S = 1
	T = s
	U = t
	V = u
	C = v
	d = w
	W = x
	X = y
	goto f
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto H
	}
	f = 309
	g = r
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l2 == l {
		goto G
	}
	if h == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if n == 0 {
		s = n
		t = i
		u = B
		v = A
		w = z
		x = l
		y = h
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		s = n
		t = i
		u = B
		v = A
		w = z
		x = l
		y = h
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC == 0 {
		aG = n
		aH = i
		aI = B
		aJ = A
		aK = z
		aL = l
		aM = h
		goto s
	}
	s = n
	t = i
	u = B
	v = A
	w = z
	x = l
	y = h
	goto c
z:
	bE = m.G5
	if l2 == bE {
		goto I
	}
	ao = 304
	if l2 == 0 {
		q = ao
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+34698)
	a = m.M
	q = ao
	goto a
I:
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto J
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Q, ap)
	a = m.M
	c = bK
K:
	if c != 0 {
		goto L
	}
	q = 309
	goto a
J:
	bL = m.Env.PyObject_GetAttr(m, Q, ap)
	a = m.M
	c = bL
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G20
	if ar == bM {
		goto M
	}
	bN = m.G21
	if ar != bN {
		goto N
	}
M:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto O
	}
	s = c
	t = e
	u = 0
	v = 0
	w = c
	x = e
	y = e
	goto c
u:
	if 1073741823 < R {
		s = c
		t = e
		u = D
		v = E
		w = F
		x = e
		y = e
		goto c
	}
	aw = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		s = c
		t = e
		u = D
		v = E
		w = F
		x = e
		y = e
		goto c
	}
	aG = c
	aH = e
	aI = D
	aJ = E
	aK = F
	aL = e
	aM = e
	goto s
N:
	r = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if r == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	if av == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bP
	D = -1
	E = av
	F = r
	goto u
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = 0
	R = at
	D = au
	E = au
	F = c
	goto u
H:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 309
	if aE != 0 {
		f = aF
		g = r
		goto b
	}
	bw = c
	bx = aF
	by = r
	goto r
F:
	G = 0
	goto g
e:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		P = bt
		goto d
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	P = bv
	goto d
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
E:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Y
	if O == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	bn = 311
	if j == 0 {
		f = bn
		g = d
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		f = bn
		g = d
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	bq = 311
	if bp == 0 {
		bw = j
		bx = bq
		by = d
		goto r
	}
	f = bq
	g = d
	goto b
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		bf = am
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = b7
R:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return J
D:
	if C != 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ != bR {
		goto T
	}
	if aO <= o {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bS+o<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aP < 1073741824 {
		aR = aP
		ab = Z
		goto w
	}
	ac = Z
x:
	aT = ac
	ad = o + 1
U:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if H == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ae = bT
V:
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	if p == 0 {
		goto W
	}
	bU = m.G5
	if p != bU {
		goto X
	}
W:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aW != 0 {
		ae = aW
		goto V
	}
	af = 0
	ah = af
	ai = af
	aj = af
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if b0&16 == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if a0 == 0 {
		goto y
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	I = b2
Z:
	a1 = 0
	if I == a1 {
		a2 = a1
		goto aa
	}
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if J != 0 {
		goto Q
	}
	a2 = I
aa:
	G = 2
	j = ah
	Y = ai
	o = ad
	aN = a2
	k = aj
	goto g
C:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
X:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aZ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aZ + 1
ac:
	bY = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	ah = bY
	ai = p
	aj = ag
	goto Y
ad:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto e
	}
	bV = m.G22
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = Fn8895(m, aX, bW)
	a = m.M
	if bX != 0 {
		goto P
	}
	f = 309
	g = d
	goto b
S:
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aS == 0 {
		goto ad
	}
	aT = aS
	ad = o
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
	ac = ab
	goto x
T:
	if aO <= o {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+o<<2+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aQ {
		ac = aa
		goto x
	}
	aR = aQ
	ab = aa
	goto w
y:
	b3 = m.Env.PyObject_GetAttr(m, ak, al)
	a = m.M
	I = b3
	goto Z
}
func Fn9550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aQ, b, aR, C, D, N, E, aS, aT, n, v, aU, aV, aW, w int32
	var O, i, aX, P, aY, Q, aZ, x, a0, a1, a2, R, S, a3, e, a4 int32
	var T, a5, U, a6, a7, a8, a9, V, F, W, ba, bb, X, Y, Z, y int32
	var bc, aa, ab, G, d, z, g, f, bd, be, ac, bf, H, ad, I, ae int32
	var af, J, K, ag, ah, bg, bh, bi, ai, aj, ak, al, am, t, c, an int32
	var ao, ap, aq, bj, bk, h, ar, as, at, au, bl, bm, bn, bo, av, aw int32
	var ax, ay, az, bp, bq, br, A, aA, aB, aC, aD, j, o, k, l, aE int32
	var aF, aG, aH, p, q, aI, r, s, aJ, aK, aL, aM, B, aN, aO, aP int32
	var u int32
	var bs int64
	_, _ = aW, a2
	L = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aR = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == L {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 43158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+124823, b)
	a = m.M
a:
	aP = m.G1
	Fn9193(m, aP+43131, 308, aP+967)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
m:
	if e != 0 {
		goto z
	}
	p = 0
	q = 309
b:
	aI = m.G1
	Fn9193(m, aI+43131, q, aI+967)
	a = m.M
	r = p
	s = 0
n:
	if e == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		u = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = s
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		u = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = s
	goto c
A:
	a3 = m.Env.PyObject_GetAttr(m, i, P)
	a = m.M
	e = a3
	goto m
B:
	if n == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[141])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto A
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, i, P)
	a = m.M
	e = aZ
	goto m
k:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	i = w
	goto i
l:
	E = 0
	aS = m.G1
	aT = Fn9492(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, aS+43158, E)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < E {
		goto B
	}
	if l2 != 0 {
		i = n
		goto i
	}
	if n != 0 {
		i = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 43158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+124823, b+32)
	a = m.M
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
z:
	a4 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[141])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if U == 0 {
		goto E
	}
	a6 = m.G5
	a7 = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, i, T, a6)
	a = m.M
	V = a7
F:
	F = 0
	if F <= V {
		goto G
	}
	p = F
	q = 310
	goto b
E:
	a8 = m.G5
	a9 = m.Env.PyObject_SetAttr(m, i, T, a8)
	a = m.M
	V = a9
	goto F
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G20
	if W == ba {
		goto H
	}
	bb = m.G21
	if W != bb {
		goto I
	}
H:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		G = X
		d = e
		z = X
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	Z = 0
	G = Z
	d = e
	z = Z
o:
	g = G
	f = 0
d:
	if z != 0 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G20
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd != be {
		goto K
	}
	if ac <= g {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bf+g<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		af = ad
		J = H
		goto p
	}
	K = H
q:
	t = g + 1
	c = K
L:
	if f == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
M:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = 0
	au = 312
	if h != 0 {
		goto N
	}
	j = c
	o = d
	k = au
	l = at
f:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if l == 0 {
		p = j
		q = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		p = j
		q = k
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		p = j
		q = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = j
	q = k
	goto b
I:
	y = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if y == 0 {
		p = F
		q = 311
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if aa != 0 {
		G = -1
		d = y
		z = aa
		goto o
	}
	ab = 0
	j = ab
	o = y
	k = 311
	l = ab
	goto f
e:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		r = f
		s = ak
		goto n
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	r = f
	s = am
	goto n
J:
	ag = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ag != 0 {
		t = g
		c = ag
		goto L
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto e
	}
	bg = m.G22
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn9243(m, ah, bh)
	a = m.M
	if bi != 0 {
		goto O
	}
	j = f
	o = d
	k = 311
	l = 0
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto q
K:
	if ac <= g {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto q
	}
	af = ae
	J = I
	goto p
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
N:
	bl = m.G31
	if h == bl {
		goto u
	}
	bm = m.G30
	if h == bm {
		goto u
	}
	bn = m.G5
	if h != bn {
		goto P
	}
u:
	bo = m.G31
	aw = base.B2i32(h == bo)
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aw != 0 {
		g = t
		f = c
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
R:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	A = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if A != 0 {
		goto S
	}
	j = c
	o = d
	k = 313
	l = at
	goto f
P:
	av = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= av {
		aw = av
		goto Q
	}
	j = c
	o = d
	k = au
	l = h
	goto f
S:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		g = t
		f = c
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		g = t
		f = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = t
	f = c
	goto d
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn10270(m, aR+98573, 19, aR+1767)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[147])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+990932+ak<<2)+1392))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	p = Fn10445(m, bb, ba+6392, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn10443(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn10443(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn10270(m, av+98573, 19, av+1767)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, aK, B, C, L, aL, aM, j, v, aN, aO, aP, w, N int32
	var f, aQ, O, aR, P, aS, x, aT, aU, aV, Q, R, aW, d, D, E int32
	var aX, S, aY, T, aZ, a0, a1, a2, U, a3, a4, a5, V, W, c, X int32
	var Y, a6, a7, a8, a9, Z, aa, ab, k, ac, ba, ad, bb, ae, bc, bd int32
	var g, F, G, H, y, af, be, ag, ah, n, bf, bg, ai, aj, ak, al int32
	var h, am, an, bh, r, bi, bj, bk, bl, bm, e, ao, ap, aq, ar, bn int32
	var bo, I, as, bp, bq, br, bs, at, s, au, av, aw, ax, bt, ay, bu int32
	var i, az, aA, t, J, l, aB, aC, o, p, q, aD, aE, z, A, aF int32
	var aG, aH, u int32
	var bv, aI int64
	var bw float64
	_, _, _, _ = aP, aV, bf, bu
	K = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aK = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == K {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 91403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, x+124823, b)
	a = m.M
b:
	aH = m.G1
	Fn10270(m, aH+91379, 380, aH+1767)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
j:
	D = 383
	E = 0
	if d == E {
		aB = D
		goto k
	}
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[156])))
	aY = m.G31
	if d == S {
		c = aY
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G36
	if T != aZ {
		goto w
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	a1 = m.G30
	a2 = m.G31
	if a0&1 != 0 {
		goto x
	}
	U = a1
y:
	c = U
e:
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
	a6 = m.G31
	if c == a6 {
		goto m
	}
	a7 = m.G30
	if c == a7 {
		goto m
	}
	a8 = m.G5
	if c != a8 {
		goto z
	}
m:
	a9 = m.G31
	ab = base.B2i32(c == a9)
A:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto B
	}
	if 1073741823 < k {
		goto n
	}
	ac = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ba = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[157])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ae == 0 {
		goto C
	}
	bc = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	g = bc
D:
	F = 384
	if g == 0 {
		aB = F
		goto k
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	if af < 1 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if be != 20 {
		goto o
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160]))) = ah
	n = *(*int32)(unsafe.Add(a, uint32(ag+990932+ah<<2)+1608))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	bf = m.Env.PyObject_Init(m, n, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	h = n
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
G:
	bh = m.G2
	r = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	e = Fn10445(m, bi, bh+6398, bj, h, bk, bl, bm)
	a = m.M
	if e == 0 {
		s = h
		goto f
	}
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
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bo)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if bn == I {
		goto H
	}
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[149])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G25
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bq == bp {
		goto I
	}
	at = 62585
J:
	m.Env.PyErr_SetString(m, bs, as+at)
	a = m.M
	o = e
	p = I
	q = F
c:
	Fn10236(m, o)
	a = m.M
	Fn10236(m, p)
	a = m.M
	aD = m.G1
	Fn10270(m, aD+91379, q, aD+1767)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		u = E
		goto d
	}
	z = aE
	A = E
K:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		u = A
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		u = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = A
	goto d
L:
	aW = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	d = aW
	goto j
M:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	aQ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if P == 0 {
		goto L
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	d = aS
	goto j
h:
	if l2 != 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	f = w
	goto g
i:
	aL = m.G1
	aM = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, B, aL+91403)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM < 0 {
		goto M
	}
	if l2 != 0 {
		f = j
		goto g
	}
	if j != 0 {
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+124823, b+32)
	a = m.M
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
k:
	aC = 0
	o = aC
	p = aC
	q = aB
	goto c
w:
	a3 = m.G35
	if T != a3 {
		goto P
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a4 = m.G30
	a5 = m.G31
	if base.F64_eq(bw, float64(0)) != 0 {
		goto Q
	}
	V = a4
R:
	c = V
	goto e
x:
	U = a2
	goto y
P:
	W = m.Env.PyObject_RichCompare(m, d, S, int32(2))
	a = m.M
	if W != 0 {
		c = W
		goto e
	}
	o = d
	p = 0
	q = D
	goto c
Q:
	V = a5
	goto R
z:
	Z = 0
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < Z {
		o = Z
		p = c
		q = D
		goto c
	}
	ab = aa
	goto A
a:
	z = f
	A = l
	goto K
r:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = J
	goto a
H:
	bt = m.G5
	ay = 0
	bu = Fn10289(m, e, bt, b+64, ay)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(ay)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 0 {
		goto S
	}
	o = e
	p = 0
	q = F
	goto c
f:
	au = 384
	av = m.G1
	Fn10270(m, av+33650, au, av+1767)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	o = 0
	p = g
	q = au
	goto c
o:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+152))
	ai = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if ai != 0 {
		h = ai
		goto E
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		s = aj
		goto f
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	s = al
	goto f
B:
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		l = c
		goto a
	}
	J = c
	goto r
C:
	bd = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	g = bd
	goto D
I:
	at = 62613
	goto J
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	if t == 1073741823 {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		l = i
		goto a
	}
	J = i
	goto r
}
func Fn11910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aW, b, aX, J, K, T, L, aY, aZ, j, w, a0, a1, a2, x int32
	var U, i, a3, V, a4, W, a5, a6, y, a7, a8, a9, X, Y, ba, bb int32
	var Z, aa, bc, ab, bd, ac, be, bf, e, ad, bg, bh, ae, af, ag, ah int32
	var ai, z, bi, aj, bj, A, N, B, C, ak, D, d, s, g, f, bk int32
	var bl, al, bm, O, am, P, an, ao, Q, R, ap, aq, bn, bo, bp, ar int32
	var as, at, au, av, t, c, aw, ax, ay, az, bq, br, h, aA, aB, bs int32
	var bt, bu, bv, aC, aD, aE, aF, aG, aH, bw, bx, E, aI, aJ, aK, aL int32
	var F, u, G, H, aM, aN, k, l, n, aO, aP, o, p, aQ, q, r int32
	var aR, aS, I, aT, aU, aV, v int32
	var by int64
	_, _ = a2, a9
	S = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aX = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == S {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 9019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125401
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+124823, b)
	a = m.M
a:
	aV = m.G1
	Fn11780(m, aV+8954, 248, aV+1262)
	a = m.M
	v = 0
c:
	m.G0 = b + 64
	return v
n:
	aa = 0
	if aa <= Z {
		goto A
	}
	o = 249
	p = 0
b:
	aQ = m.G1
	Fn11780(m, aQ+8954, o, aQ+1262)
	a = m.M
	q = p
	r = aa
o:
	if q == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		v = r
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		v = r
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aU
	if aU != 0 {
		v = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = r
	goto c
B:
	ba = m.G31
	bb = m.Env.PyObject_SetAttr(m, i, V, ba)
	a = m.M
	Z = bb
	goto n
C:
	if j == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[166])))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if W == 0 {
		goto B
	}
	a5 = m.G31
	a6 = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, i, V, a5)
	a = m.M
	Z = a6
	goto n
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	i = x
	goto g
m:
	L = 0
	aY = m.G1
	aZ = Fn11882(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, aY+9019, L)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < L {
		goto C
	}
	if l2 != 0 {
		i = j
		goto g
	}
	if j != 0 {
		i = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+124823, b+32)
	a = m.M
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
A:
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ac == 0 {
		goto F
	}
	be = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	e = be
G:
	if e != 0 {
		goto H
	}
	o = 251
	p = 0
	goto b
F:
	bf = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	e = bf
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G20
	if ad == bg {
		goto I
	}
	bh = m.G21
	if ad != bh {
		goto J
	}
I:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto K
	}
	D = 0
	d = e
	s = 0
h:
	g = D
	f = 0
d:
	if s != 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G20
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != bl {
		goto M
	}
	if al <= g {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bm+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if am < 1073741824 {
		ao = am
		Q = O
		goto p
	}
	R = O
q:
	t = g + 1
	c = R
N:
	if f == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
O:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h != 0 {
		goto P
	}
	k = 252
	l = c
	n = d
j:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		o = k
		p = l
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		o = k
		p = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = k
	p = l
	goto b
k:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if H == 0 {
		o = F
		p = G
		goto b
	}
	k = F
	l = G
	n = H
	goto j
t:
	if 1073741823 < N {
		D = A
		d = B
		s = C
		goto h
	}
	ak = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		D = A
		d = B
		s = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = A
	d = B
	s = C
	goto h
J:
	ah = 251
	ai = 0
	z = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if z != 0 {
		goto Q
	}
	F = ah
	u = e
	G = ai
	H = 0
	goto k
K:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = 0
	A = ag
	N = af
	B = e
	C = ag
	goto t
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	if aj == 0 {
		F = ah
		u = e
		G = ai
		H = z
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	A = -1
	N = bj
	B = z
	C = aj
	goto t
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		q = f
		r = at
		goto o
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	q = f
	r = av
	goto o
L:
	ap = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ap != 0 {
		t = g
		c = ap
		goto N
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto e
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = Fn11813(m, aq, bo)
	a = m.M
	if bp != 0 {
		goto R
	}
	k = 251
	l = f
	n = d
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
	R = Q
	goto q
M:
	if al <= g {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		R = P
		goto q
	}
	ao = an
	Q = P
	goto p
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
P:
	bs = m.G31
	if h == bs {
		goto v
	}
	bt = m.G30
	if h == bt {
		goto v
	}
	bu = m.G5
	if h != bu {
		goto S
	}
v:
	bv = m.G31
	aD = base.B2i32(h == bv)
T:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aD != 0 {
		g = t
		f = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
U:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if E != 0 {
		goto V
	}
	k = 253
	l = c
	n = d
	goto j
S:
	aC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto T
	}
	F = 252
	u = h
	G = c
	H = d
	goto k
V:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		g = t
		f = c
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		g = t
		f = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = t
	f = c
	goto d
}
func Fn12471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn12351(m, aR+98049, 96, aR+847)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+124823, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+1006580+ak<<2)+756))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn12468(m, bb, ba+7659, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn12446(m, l3, R, b+64, b+96, l2, l, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn12446(m, l3, R, b+64, b+96, l2, l, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn12351(m, av+98049, 96, av+847)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn12473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aJ, b, aK, x, y, F, aL, aM, j, q, aN, aO, aP, r, G int32
	var c, aQ, aR, aS, H, aT, I, aU, s, aV, aW, aX, J, K, aY, g int32
	var L, aZ, a0, h, a1, N, a2, O, a3, a4, k, P, Q, R, S, T int32
	var U, a5, a6, z, a7, V, a8, W, a9, ba, e, X, Y, Z, bb, bc int32
	var t, aa, A, ab, ac, ad, ae, af, ag, bd, B, be, l, ah, ai, bf int32
	var bg, bh, aj, ak, al, am, f, bi, an, bj, ao, bk, bl, i, u, ap int32
	var bm, aq, bn, ar, bo, bp, as, at, au, bq, av, br, aw, bs, bt, bu int32
	var bv, ax, ay, az, aA, v, w, aB, aC, C, aD, d, aE, D, aF, n int32
	var o, aG, aH, aI, p int32
	var bw int64
	_, _ = aP, aX
	E = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aK = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == E {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125401
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124823, b)
	a = m.M
b:
	aI = m.G1
	Fn12351(m, aI+6120, 126, aI+847)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		p = n
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	goto c
a:
	aE = m.G1
	Fn12351(m, aE+6120, d, aE+847)
	a = m.M
	D = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF == D {
		p = D
		goto c
	}
	n = D
	o = aF
	goto d
x:
	C = 129
	if 1073741823 < u {
		d = C
		goto a
	}
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = C
	goto a
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		d = w
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = w
	goto a
e:
	bi = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[184])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ao == 0 {
		goto y
	}
	bk = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bk
z:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto x
	}
	if 1073741823 < u {
		goto k
	}
	ap = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[185])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ar == 0 {
		goto A
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, i)
	a = m.M
	as = bo
B:
	if 0 <= as {
		goto C
	}
	v = i
	w = 129
	goto j
l:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	am = 127
	if h == 0 {
		d = am
		goto a
	}
	v = h
	w = am
	goto j
n:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[182])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto D
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = a9
E:
	X = 128
	if e == 0 {
		d = X
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
F:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto f
	}
	A = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		ac = A
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab
G:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if t == 0 {
		d = X
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	ag = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	be = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, B, be)
	a = m.M
	if l == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	f = l
	goto e
p:
	L = 127
	if g == 0 {
		d = L
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[187])))
	h = Fn12344(m, a0)
	a = m.M
	if h == 0 {
		goto l
	}
	a1 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[188])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if O == 0 {
		goto I
	}
	a3 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	k = a3
J:
	if k == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if g == k {
		goto n
	}
	a5 = m.G23
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	z = 0
	Fn12382(m, a6, z, z, z)
	a = m.M
	d = L
	goto a
K:
	aY = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = aY
	goto p
L:
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[181])))
	if aR == 0 {
		goto n
	}
	aS = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[185])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if I == 0 {
		goto K
	}
	aU = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = aU
	goto p
h:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	aL = m.G1
	aM = Fn12446(m, l3, l1+l2<<2, b+56, b+52, l2, x, aL+6145)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto L
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+124823, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
I:
	a4 = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	k = a4
	goto J
D:
	ba = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = ba
	goto E
H:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ai, bg)
	a = m.M
	if bh != 0 {
		goto O
	}
	d = 129
	goto a
t:
	aj = Fn12354(m, B)
	a = m.M
	if aj != 0 {
		f = aj
		goto e
	}
	d = 129
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
y:
	bl = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bl
	goto z
A:
	bp = m.Env.PyObject_SetAttr(m, c, aq, i)
	a = m.M
	as = bp
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[189])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aw == 0 {
		goto P
	}
	bs = m.G5
	bt = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, bs)
	a = m.M
	ax = bt
Q:
	if 0 <= ax {
		goto R
	}
	d = 131
	goto a
P:
	bu = m.G5
	bv = m.Env.PyObject_SetAttr(m, c, av, bu)
	a = m.M
	ax = bv
	goto Q
R:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		n = ay
		o = c
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	n = aA
	o = c
	goto d
}
func Fn12893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, b, S, p, T, A, U, B, V, C, W, D, aR, aS, E int32
	var X, F, Y, G, Z, q, aT, aU, aV, H, aW, aX, aa, ab, I, J int32
	var aY, K, L, e, f, aZ, a0, a1, a2, ac, ad, r, N, g, O, ae int32
	var a3, af, ag, i, a4, a5, ah, ai, aj, ak, al, c, am, an, j, a6 int32
	var a7, a8, a9, k, P, Q, ao, ap, ba, bb, s, aq, ar, as, at, au int32
	var av, aw, ax, l, ay, az, h, d, aA, aB, t, aC, aD, u, aE, aF int32
	var v, aG, aH, n, w, bc, bd, be, x, aI, aJ, y, aK, aL, z, aM int32
	var aN, aO, o int32
	var bf, bg, aP int64
	_, _, _ = aV, a4, be
	R = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == R {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aO = m.G1
	Fn12702(m, aO+60818, 455, aO+903)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124823, b+32)
	a = m.M
	goto b
x:
	n = f + 2
	goto a
y:
	n = f + 3
	goto a
z:
	n = l2 + J
	goto a
e:
	ad = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[192])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[193])))
	if ae < 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a3 != 16 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[193]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+1008980+ag<<2)+2668))
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(i))) = aP
	a4 = m.Env.PyObject_Init(m, i, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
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
	j = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	k = Fn12693(m, j+885312, 0, a6, c, a7, a8, a9)
	a = m.M
	if k != 0 {
		goto D
	}
	P = c
	Q = 456
o:
	ao = m.G1
	Fn12702(m, ao+60818, Q, ao+903)
	a = m.M
	h = P
	d = 0
h:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		o = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		o = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = d
	goto d
q:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		L = l2
		goto E
	}
	I = b + 80 + l2<<2
	J = 0
F:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == 0 {
		goto z
	}
	K = J + 1
	if ab^K != 3 {
		I = I + 4
		J = K
		goto F
	}
	L = l2 + K
E:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + L<<2
	f = L
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ == 0 {
		n = f
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a0 != 0 {
		goto H
	}
	n = f + 1
	goto a
u:
	H = 0
	aW = m.G1
	aX = Fn12822(m, l3, T, b+64, H, b+80, l2, p, aW+60861, H)
	a = m.M
	if aX < H {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aR = m.G1
	aS = Fn12822(m, l3, T, b+64, D, b+80, l2, p, aR+60861, D)
	a = m.M
	if aS < D {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a2 == 0 {
		goto y
	}
	ac = f + 4
	if ac != 3 {
		e = e + 16
		f = ac
		goto G
	}
	goto e
D:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if s == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		l = au
		goto t
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	l = aw
t:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		h = c
		d = l
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		h = c
		d = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	d = l
	goto h
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ah = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto A
	}
	ai = 455
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		P = aj
		Q = ai
		goto o
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	P = al
	Q = ai
	goto o
P:
	ax = m.G1
	Fn12702(m, ax+60818, 461, ax+903)
	a = m.M
	l = 0
	goto t
}
func Fn14329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, R, aM, q, S, z, T, A, U, B, aN, aO, C, V, D int32
	var W, r, aP, aQ, aR, E, aS, aT, X, F, G, Y, aU, Z, aa, H int32
	var g, h, aV, aW, aX, aY, ab, ac, aZ, I, a0, J, a1, j, ad, ae int32
	var af, a2, a3, a4, K, a5, L, k, ag, ah, a6, N, a7, l, ai, aj int32
	var a8, a9, ba, ak, c, bb, al, bc, am, bd, be, d, s, an, bf, bg int32
	var O, P, ao, ap, aq, ar, n, as, i, at, bh, au, av, aw, ax, ay int32
	var Q, az, e, aA, bi, t, aB, f, u, aC, aD, v, aE, aF, o, w int32
	var bj, bk, bl, x, aG, aH, y, aI, aJ, aK, p int32
	var bm, bn int64
	_, _ = aR, bl
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 113813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30796
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124823, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aK = m.G1
	Fn14065(m, aK+113723, 40, aK+2827)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 113813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, w+124823, b+32)
	a = m.M
	goto c
A:
	o = g + 2
	goto b
B:
	o = g + 3
	goto b
f:
	ac = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[202])))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a0, J, a1)
	a = m.M
	if j == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad < 1073741824 {
		goto D
	}
	if I == j {
		goto h
	}
n:
	bi = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[203])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		f = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
o:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 56 + l2<<2
	Y = X
F:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto F
	}
	H = Z
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 56 + H<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV == 0 {
		o = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aW != 0 {
		goto H
	}
	o = g + 1
	goto b
x:
	E = 0
	aS = m.G1
	aT = Fn14322(m, l3, S, b+64, E, b+56, l2, q, aS+113813, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aN = m.G1
	aO = Fn14322(m, l3, S, b+64, B, b+56, l2, q, aN+113813, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
H:
	aX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aX == 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aY == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto G
	}
	goto f
a:
	aA = m.G1
	Fn14065(m, aA+113723, e, aA+2827)
	a = m.M
	f = 0
	goto i
h:
	ah = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, N, a7)
	a = m.M
	if l == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		c = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	c = l
p:
	bb = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[205])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if am == 0 {
		goto N
	}
	bd = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bd
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto P
	}
	if 1073741823 < s {
		goto q
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G43
	if bf == bg {
		goto Q
	}
	n = d
	as = b + 64 | 4
	i = 0
	at = -2147483645
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bh = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	au = Fn14063(m, n, as, at)
	a = m.M
	if i == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if au != 0 {
		f = au
		goto i
	}
	e = 43
	goto a
s:
	if 1073741823 < L {
		goto t
	}
	ag = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if I != k {
		goto n
	}
	goto h
C:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto u
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto S
	}
	e = 42
	goto a
D:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	L = ae
	k = j
	goto s
u:
	K = Fn14068(m, J)
	a = m.M
	if K != 0 {
		goto T
	}
	e = 42
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5
	k = K
	goto s
t:
	if I != k {
		goto n
	}
	goto h
M:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto v
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aj, a9)
	a = m.M
	if ba != 0 {
		goto U
	}
	e = 43
	goto a
v:
	ak = Fn14068(m, N)
	a = m.M
	if ak != 0 {
		c = ak
		goto p
	}
	e = 43
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	be = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = be
	goto O
P:
	Q = 43
	if 1073741823 < s {
		e = Q
		goto a
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = Q
	goto a
Q:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
V:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = O
	as = b + 64
	i = P
	at = 4
	goto R
}
func Fn14337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, R, aM, q, S, z, T, A, U, B, aN, aO, C, V, D int32
	var W, r, aP, aQ, aR, E, aS, aT, X, F, G, Y, aU, Z, aa, H int32
	var g, h, aV, aW, aX, aY, ab, ac, aZ, I, a0, J, a1, j, ad, ae int32
	var af, a2, a3, a4, K, a5, L, k, ag, ah, a6, N, a7, l, ai, aj int32
	var a8, a9, ba, ak, c, bb, al, bc, am, bd, be, d, s, an, bf, bg int32
	var O, P, ao, ap, aq, ar, n, as, i, at, bh, au, av, aw, ax, ay int32
	var Q, az, e, aA, bi, t, aB, f, u, aC, aD, v, aE, aF, o, w int32
	var bj, bk, bl, x, aG, aH, y, aI, aJ, aK, p int32
	var bm, bn int64
	_, _ = aR, bl
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 113813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30796
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124823, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aK = m.G1
	Fn14065(m, aK+113774, 64, aK+2827)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 113813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, w+124823, b+32)
	a = m.M
	goto c
A:
	o = g + 2
	goto b
B:
	o = g + 3
	goto b
f:
	ac = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a0, J, a1)
	a = m.M
	if j == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad < 1073741824 {
		goto D
	}
	if I == j {
		goto h
	}
n:
	bi = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[203])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		f = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
o:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 56 + l2<<2
	Y = X
F:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto F
	}
	H = Z
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 56 + H<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV == 0 {
		o = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aW != 0 {
		goto H
	}
	o = g + 1
	goto b
x:
	E = 0
	aS = m.G1
	aT = Fn14322(m, l3, S, b+64, E, b+56, l2, q, aS+113813, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aN = m.G1
	aO = Fn14322(m, l3, S, b+64, B, b+56, l2, q, aN+113813, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
H:
	aX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aX == 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aY == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto G
	}
	goto f
a:
	aA = m.G1
	Fn14065(m, aA+113774, e, aA+2827)
	a = m.M
	f = 0
	goto i
h:
	ah = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, N, a7)
	a = m.M
	if l == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		c = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	c = l
p:
	bb = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[205])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if am == 0 {
		goto N
	}
	bd = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bd
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto P
	}
	if 1073741823 < s {
		goto q
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G43
	if bf == bg {
		goto Q
	}
	n = d
	as = b + 64 | 4
	i = 0
	at = -2147483645
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bh = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	au = Fn14063(m, n, as, at)
	a = m.M
	if i == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if au != 0 {
		f = au
		goto i
	}
	e = 67
	goto a
s:
	if 1073741823 < L {
		goto t
	}
	ag = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if I != k {
		goto n
	}
	goto h
C:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto u
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto S
	}
	e = 66
	goto a
D:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	L = ae
	k = j
	goto s
u:
	K = Fn14068(m, J)
	a = m.M
	if K != 0 {
		goto T
	}
	e = 66
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5
	k = K
	goto s
t:
	if I != k {
		goto n
	}
	goto h
M:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto v
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aj, a9)
	a = m.M
	if ba != 0 {
		goto U
	}
	e = 67
	goto a
v:
	ak = Fn14068(m, N)
	a = m.M
	if ak != 0 {
		c = ak
		goto p
	}
	e = 67
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	be = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = be
	goto O
P:
	Q = 67
	if 1073741823 < s {
		e = Q
		goto a
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = Q
	goto a
Q:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
V:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = O
	as = b + 64
	i = P
	at = 4
	goto R
}
func Fn14375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn14065(m, aS+98284, 280, aS+2827)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+124823, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[212])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[213])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 76 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+1019348+al<<2)+2356))
	base.MemoryFill(m, o, int32(0), int32(76))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	p = Fn14332(m, bc, bb+8610, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn14322(m, l3, S, b+64, J, b+96, l2, k, a1+98952, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn14322(m, l3, S, b+64, E, b+96, l2, k, aW+98952, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn14065(m, aw+98284, 280, aw+2827)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn14410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, aP, b, e, B, C, k, D, E, F, y, z, G, A, H, I int32
	var aQ, aR, aS, aT, s, J, t, K, c, d, aU, L, aV, N, aW, u int32
	var aX, aY, aZ, v, O, P, w, Q, R, S, a0, f, n, T, U, g int32
	var V, W, h, a1, X, a2, a3, Y, a4, a5, a6, a7, Z, l, aa, ab int32
	var ac, ad, ae, af, a8, ag, a9, ah, ba, bb, ai, aj, ak, bc, bd, x int32
	var al, am, an, ao, ap, aq, ar, as, r, at, au, i, j, av, aw, ax int32
	var ay, az, aA, aB, p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, o int32
	_ = aZ
	q = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == q {
		o = q
		goto a
	}
	B = 2
	if B < l2 {
		goto A
	}
	C = B
B:
	k = m.Env.PyTuple_FromArray(m, l1+8, C+-2)
	a = m.M
	if k != 0 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		o = q
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		aK = q
		goto k
	}
	o = q
a:
	m.G0 = b + 48
	return o
d:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aO = m.G1
	Fn14065(m, aO+61207, 598, aO+2827)
	a = m.M
	o = 0
	goto a
D:
	aL = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = aK
	goto a
C:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if l3 == F {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto m
	}
	if uint32(l2) < 2 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	I = 0
	aQ = m.G1
	aR = Fn14322(m, l3, l1+l2<<2, b+40, e, b+32, I, y, aQ+61334, 1)
	a = m.M
	if aR < I {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = aS
	d = aT
o:
	aU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[219])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if N == 0 {
		goto H
	}
	aW = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aW
I:
	if f == 0 {
		goto J
	}
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n != 0 {
		goto K
	}
	T = 0
	i = T
	j = T
c:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if i == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aB = m.G1
	Fn14065(m, aB+61207, 603, aB+2827)
	a = m.M
L:
	p = 0
g:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if c == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		o = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		o = p
		goto a
	}
	aK = p
	goto k
A:
	C = l2
	goto B
H:
	a0 = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = a0
	goto I
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S < 1073741824 {
		goto D
	}
	goto d
G:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 61334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124823, b)
	a = m.M
	goto b
m:
	if l2 < 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		c = t
		d = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	c = t
	d = s
	goto o
j:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		p = r
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		p = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = r
	goto g
s:
	as = m.G1
	Fn14065(m, as+61207, ar, as+2827)
	a = m.M
	r = aj
	goto j
J:
	aq = m.G1
	Fn14065(m, aq+61207, 603, aq+2827)
	a = m.M
	goto L
K:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	g = m.Env.PyNumber_Add(m, n, k)
	a = m.M
	if g == 0 {
		i = n
		j = 0
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	h = m.Env.PyDict_Copy(m, e)
	a = m.M
	if h == 0 {
		i = 0
		j = g
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if X == 0 {
		goto O
	}
	a2 = m.G1
	a3 = m.Env.Py_EnterRecursiveCall(m, a2+19531)
	a = m.M
	if a3 != 0 {
		i = h
		j = g
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, f, g, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		l = Y
		goto u
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 != 0 {
		i = h
		j = g
		goto c
	}
	a5 = m.G1
	a6 = m.G12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+56327)
	a = m.M
	i = h
	j = g
	goto c
u:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto w
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto x
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[220])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto P
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l, ag, c)
	a = m.M
	ai = ba
Q:
	aj = 0
	if aj <= ai {
		goto R
	}
	ar = 607
	goto s
O:
	Z = m.Env.PyObject_Call(m, f, g, h)
	a = m.M
	if Z == 0 {
		i = h
		j = g
		goto c
	}
	l = Z
	goto u
P:
	bb = m.Env.PyObject_SetAttr(m, l, ag, c)
	a = m.M
	ai = bb
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bd, b+40, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto y
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if x == 0 {
		ar = 608
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		r = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	r = c
	goto j
}
