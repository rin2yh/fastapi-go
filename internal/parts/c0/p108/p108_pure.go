//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p107"
	"unsafe"
)

func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 36093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+98279, b)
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
	Fn393(m, aM+36074, 702, aM+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 36093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+98279, b+32)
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
	r = Fn404(m, bl, b+60, -2147483647)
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
	Fn406(m, r, aA, aA)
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
	Fn393(m, aD+36074, h, aD+1936)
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
	aV = Fn529(m, l3, S, b+56, H, b+72, l2, v, aU+36093, H)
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
	aQ = Fn529(m, l3, S, b+56, E, b+72, l2, v, aP+36093, E)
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
	af = Fn415(m, L)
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
	as = Fn404(m, g, x, y)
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
	Fn393(m, ax+36074, 714, ax+1936)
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
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 66149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+98279, b)
	a = m.M
b:
	aL = m.G1
	Fn393(m, aL+66130, 1014, aL+1936)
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
	Fn393(m, aI+66130, 1019, aI+1936)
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
	P = Fn415(m, B)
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
	aP = Fn529(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aO+66149, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 66149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+98279, b+32)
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
	ap = Fn404(m, p, an, ao)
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
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, P, aM, q, Q, z, R, A, S, B, aN, aO, C, T, D int32
	var U, r, aP, aQ, aR, E, aS, aT, V, F, G, W, aU, X, Y, H int32
	var h, i, aV, aW, aX, aY, Z, aa, aZ, I, a0, J, a1, k, ab, ac int32
	var a2, a3, a4, ad, c, a5, ae, a6, af, a7, a8, j, a9, ba, l, n int32
	var ag, ah, K, L, ai, aj, g, e, s, t, d, ak, al, am, an, ao int32
	var ap, bb, bc, bd, be, aq, ar, as, at, bf, N, au, bg, bh, bi, O int32
	var av, bj, bk, aw, ax, ay, az, aA, aB, f, u, aC, aD, v, aE, aF int32
	var o, w, bl, bm, bn, x, aG, aH, y, aI, aJ, aK, p int32
	var bo int64
	_, _ = aR, bn
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 40353
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+98279, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn393(m, aK+40334, 1815, aK+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 40353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+98279, b+32)
	a = m.M
	goto c
x:
	o = h + 2
	goto b
y:
	o = h + 3
	goto b
f:
	aa = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, J, a1)
	a = m.M
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	c = k
n:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto A
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ae)
	a = m.M
	j = a7
B:
	if j == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G43
	if a9 == ba {
		goto D
	}
	g = c
	e = 0
	s = b + 68
	t = -2147483646
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = Fn404(m, g, s, t)
	a = m.M
	if e == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	bb = m.G31
	if d == bb {
		goto q
	}
	bc = m.G30
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto E
	}
q:
	be = m.G31
	ar = base.B2i32(d == be)
F:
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
	if ar == 0 {
		goto G
	}
	bf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		f = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	f = bh
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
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
s:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
I:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto I
	}
	H = X
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 56 + H<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		o = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto K
	}
	o = h + 1
	goto b
u:
	E = 0
	aS = m.G1
	aT = Fn529(m, l3, Q, b+64, E, b+56, l2, q, aS+40353, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aN = m.G1
	aO = Fn529(m, l3, Q, b+64, B, b+56, l2, q, aN+40353, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto y
	}
	Z = h + 4
	if Z != 2 {
		h = Z
		i = i + 16
		goto J
	}
	goto f
a:
	aB = m.G1
	Fn393(m, aB+40334, 1817, aB+1936)
	a = m.M
	f = 0
	goto g
z:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto P
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ac, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ad = Fn415(m, J)
	a = m.M
	if ad == 0 {
		goto a
	}
	c = ad
	goto n
A:
	a8 = m.Env.PyObject_GetAttr(m, I, ae)
	a = m.M
	j = a8
	goto B
t:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
C:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	aA = c
	goto t
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
R:
	K = 3
	L = b + 64
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	e = n
	s = L
	t = K
	goto i
S:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		aA = d
		goto t
	}
	goto a
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto S
	}
	ar = aq
	goto F
G:
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		f = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	f = bk
	goto g
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 34584
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+98279, b+16)
	a = m.M
b:
	aW = m.G1
	Fn393(m, aW+34565, 2956, aW+1936)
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
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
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
	a0 = Fn529(m, l3, l1+l2<<2, b+80, J, b+92, l2, H, aZ+34584, J)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 34584
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+98279, b+48)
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
	Fn373(m, r)
	a = m.M
	Fn373(m, u)
	a = m.M
	Fn373(m, q)
	a = m.M
	aR = m.G1
	Fn393(m, aR+34565, t, aR+1936)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	am = Fn600(m, k, bk)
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
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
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
	bO = m.Env.PyErr_Format(m, bN, bL+67404, b)
	a = m.M
	B = e
	C = n
	D = l
	E = i
	goto g
y:
	by = Fn729(m, O, N)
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
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+98279, b)
	a = m.M
b:
	S = m.G1
	Fn393(m, S+86913, 3943, S+1936)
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
	Fn393(m, aM+86913, d, aM+1936)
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
	g = Fn404(m, n, X, Y)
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
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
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
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[22])))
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
	w = Fn404(m, p, av, aw)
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
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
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
	aS = Fn529(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aR+87037, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+98279, b+32)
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
	R = Fn415(m, B)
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
	am = Fn415(m, E)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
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
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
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
	J = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+98279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn941(m, aJ+56483, 64, aJ+825)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 56503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+98279, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn966(m, j, af, ag)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1073(m, l3, J, b+56, b+72, l2, o, aR+56503)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1073(m, l3, J, b+56, b+72, l2, o, aM+56503)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn941(m, aA+56483, 65, aA+825)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn948(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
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
	J = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+98279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn941(m, aJ+69813, 67, aJ+825)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 69833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+98279, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn966(m, j, af, ag)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1073(m, l3, J, b+56, b+72, l2, o, aR+69833)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1073(m, l3, J, b+56, b+72, l2, o, aM+69833)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn941(m, aA+69813, 68, aA+825)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn948(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 90598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+98279, b)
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
	Fn941(m, aK+90578, 99, aK+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 90598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, v+98279, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25])))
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	if ab < 1 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a3 != 28 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33]))) = ad
	f = *(*int32)(unsafe.Add(a, uint32(ac+779428+ad<<2)+1144))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	k = Fn1082(m, a7, a6+428, a8, g, a9, ba, bb)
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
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
	aT = Fn1073(m, l3, N, b+56, b+72, l2, p, aS+90598)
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
	aO = Fn1073(m, l3, N, b+56, b+72, l2, p, aN+90598)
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
	Fn941(m, aC+90578, 100, aC+825)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto M
	}
	e = 0
	goto g
i:
	av = m.G1
	Fn941(m, av+29268, 100, av+825)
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
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1650(m, l0)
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
	Fn1800(m)
	a = m.M
	Fn1639(m, bB+24177, q, bB+787)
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
	Fn1613(m, aN)
	a = m.M
	a3 = 0
	Fn1613(m, a3)
	a = m.M
	b4 = m.G4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn1791(m, l1, b5)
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
	m.Env.PyErr_SetString(m, bH, bF+30419)
	a = m.M
	q = ao
	goto a
I:
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[40])))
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
	bX = Fn1661(m, aX, bW)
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
func Fn2195(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+1042 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 132 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+787972+G<<2)+uint32(_consts[42]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36790
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+98279, b)
	a = m.M
a:
	aP = m.G1
	Fn1958(m, aP+36763, 308, aP+1003)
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
	Fn1958(m, aI+36763, q, aI+1003)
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
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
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
	aT = Fn2256(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, aS+36790, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 36790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+98279, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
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
	bi = Fn2008(m, ah, bh)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[46])))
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
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, y, aS, z, A, Q, B, R, C, S, D, T, E, aT, aU int32
	var U, aV, V, aW, W, f, aX, F, aY, G, aZ, k, X, H, I, Y int32
	var J, Z, K, aa, a0, ab, a1, ac, g, a2, ad, ae, a3, a4, a5, d int32
	var af, l, L, N, O, ag, a6, ah, ai, n, a7, a8, aj, ak, al, am int32
	var c, an, ao, ap, aq, a9, h, ba, bb, bc, bd, be, o, ar, as, i int32
	var at, au, av, aw, ax, ay, e, p, az, aA, q, aB, aC, r, aD, aE int32
	var s, aF, aG, P, t, bf, bg, bh, u, aH, aI, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, j int32
	var aQ, bi, bj int64
	_, _, _, _ = a2, a5, a7, bh
	aR = m.G0
	b = aR - 112
	m.G0 = b
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49105
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	a2 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = g + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+98279, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aP = m.G1
	Fn1958(m, aP+49071, 1017, aP+1003)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 49105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+98279, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	if ag < 1 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a6 != 92 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51]))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(ah+787972+ai<<2)+uint32(_consts[57])))
	base.MemoryFill(m, n, int32(0), int32(92))
	a7 = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
F:
	a9 = m.G2
	h = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	o = Fn2282(m, ba, a9+1070, bb, c, bc, bd, be)
	a = m.M
	if o == 0 {
		i = c
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		e = o
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		ax = c
		ay = o
		goto t
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		j = e
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		j = e
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = e
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	E = 0
	aT = m.G1
	aU = Fn2256(m, l3, l1+l2<<2, b+64, E, b+96, l2, z, aT+49105, E)
	a = m.M
	if aU < E {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		f = U
		goto H
	}
	aV = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto I
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	f = W
H:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aX != 0 {
		goto J
	}
	P = l2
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
	F = l2 + 1
	if F == 3 {
		d = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aY == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		d = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if aZ == 0 {
		P = G
		goto i
	}
	d = f
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		d = H
		goto a
	}
	a0 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ab {
		goto R
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
R:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	goto a
G:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	H = k
	goto u
x:
	ad = g + 6863
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto d
j:
	at = m.G1
	Fn1958(m, at+49071, 1017, at+1003)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		e = 0
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	aw = 0
	if av != 0 {
		e = aw
		goto d
	}
	ax = i
	ay = aw
	goto t
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+152))
	aj = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		i = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	i = am
	goto j
}
func Fn2906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, r, G, aN, z, aO, s, H, I, aP, aQ, aR, J, j, aS, K int32
	var aT, L, aU, aV, k, w, N, O, aW, P, aX, Q, aY, aZ, b, R int32
	var S, a0, a1, a2, a3, T, U, o, V, W, a4, A, a5, t, X, Y int32
	var a6, a7, a8, Z, l, a9, aa, ba, ab, bb, bc, n, ac, ad, bd, ae int32
	var be, af, bf, bg, e, ag, ah, bh, bi, bj, bk, ai, aj, ak, al, am int32
	var an, ao, ap, bl, B, bm, u, aq, ar, bn, bo, bp, as, x, C, at int32
	var au, h, bq, av, br, aw, bs, bt, f, y, ax, ay, az, bu, bv, i int32
	var aA, D, aB, aC, aD, bw, bx, by, bz, aE, p, q, aF, aG, E, aH int32
	var c, aI, aJ, aK, aL, bA, bB, g, v, F, d int32
	aM = m.G0
	r = aM - 16
	m.G0 = r
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		j = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	j = s
f:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto y
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, K)
	a = m.M
	k = aU
z:
	w = 12
	if k == 0 {
		p = j
		q = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[61])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto A
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, k, P)
	a = m.M
	b = aY
B:
	if b == 0 {
		x = k
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	a0 = m.G31
	if b == a0 {
		goto j
	}
	a1 = m.G30
	if b == a1 {
		goto j
	}
	a2 = m.G5
	if b != a2 {
		goto C
	}
j:
	a3 = m.G31
	U = base.B2i32(b == a3)
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto E
	}
	if 1073741823 < o {
		goto k
	}
	V = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[59])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a4, A, a5)
	a = m.M
	if t == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	l = t
l:
	a9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[60])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ab == 0 {
		goto G
	}
	bb = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	n = bb
H:
	if n == 0 {
		p = l
		q = w
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto I
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	e = bf
J:
	if e == 0 {
		x = n
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bh = m.G31
	if e == bh {
		goto o
	}
	bi = m.G30
	if e == bi {
		goto o
	}
	bj = m.G5
	if e != bj {
		goto K
	}
o:
	bk = m.G31
	aj = base.B2i32(e == bk)
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if aj == 0 {
		goto M
	}
	am = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = am
		goto b
	}
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = ao
b:
	m.G0 = r + 16
	return d
q:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bA = m.G30
	bB = m.G31
	if aJ != 0 {
		goto N
	}
	g = bA
O:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		d = g
		goto b
	}
	F = v + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if v == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 2
	if 1073741821 < v {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
a:
	aI = m.G1
	Fn2867(m, aI+68045, c, aI+1585)
	a = m.M
	d = 0
	goto b
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto s
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, I, aQ)
	a = m.M
	if aR != 0 {
		goto P
	}
	c = 12
	goto a
s:
	J = Fn2873(m, z)
	a = m.M
	if J != 0 {
		j = J
		goto f
	}
	c = 12
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
y:
	aV = m.Env.PyObject_GetAttr(m, j, K)
	a = m.M
	k = aV
	goto z
Q:
	E = 13
	if 1073741823 < y {
		c = E
		goto a
	}
	aH = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = E
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		c = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
A:
	aZ = m.Env.PyObject_GetAttr(m, k, P)
	a = m.M
	b = aZ
	goto B
d:
	bq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[63])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aw == 0 {
		goto R
	}
	bs = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	f = bs
S:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < y {
		goto t
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
T:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	i = m.Env.PyObject_VectorcallMethod(m, bv, r+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto e
	}
	D = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aC = D
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB
U:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if i != 0 {
		goto V
	}
	c = 13
	goto a
h:
	C = 12
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		c = C
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = C
	goto a
C:
	T = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if T < 0 {
		p = b
		q = w
		goto c
	}
	U = T
	goto D
E:
	if 1073741823 < o {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	if o == 1073741823 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = b
	goto b
F:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto u
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Y, a7)
	a = m.M
	if a8 != 0 {
		goto W
	}
	c = 12
	goto a
u:
	Z = Fn2873(m, A)
	a = m.M
	if Z != 0 {
		l = Z
		goto l
	}
	c = 12
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
G:
	bc = m.Env.PyObject_GetAttr(m, l, aa)
	a = m.M
	n = bc
	goto H
I:
	bg = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	e = bg
	goto J
K:
	ai = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ai < 0 {
		p = e
		q = w
		goto c
	}
	aj = ai
	goto L
M:
	ap = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[66])))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bl, B, bm)
	a = m.M
	if u == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
	h = u
	goto d
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ar, bo)
	a = m.M
	if bp != 0 {
		goto Y
	}
	c = 13
	goto a
v:
	as = Fn2873(m, B)
	a = m.M
	if as != 0 {
		h = as
		goto d
	}
	c = 13
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	bt = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	f = bt
	goto S
V:
	bw = m.G31
	if i == bw {
		goto w
	}
	bx = m.G30
	if i == bx {
		goto w
	}
	by = m.G5
	if i != by {
		goto Z
	}
w:
	bz = m.G31
	aJ = base.B2i32(i == bz)
	goto q
Z:
	aE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aE {
		aJ = aE
		goto q
	}
	p = i
	q = 13
	goto c
N:
	g = bB
	goto O
}
func Fn3216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+98279, b)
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
	Fn3033(m, aR+77862, 19, aR+1449)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+98279, b+32)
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
	g = *(*int32)(unsafe.Add(a, uint32(aj+797476+ak<<2)+1392))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn3207(m, bb, ba+1681, bc, c, bd, be, bf)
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
	a1 = Fn3205(m, l3, R, b+64, b+96, l2, l, a0+77963)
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
	aW = Fn3205(m, l3, R, b+64, b+96, l2, l, aV+77963)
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
	Fn3033(m, av+77862, 19, av+1449)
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
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 73838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, x+98279, b)
	a = m.M
b:
	aH = m.G1
	Fn3033(m, aH+73814, 380, aH+1449)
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
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[79])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[80])))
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	if af < 1 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if be != 20 {
		goto o
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[83]))) = ah
	n = *(*int32)(unsafe.Add(a, uint32(ag+797476+ah<<2)+1608))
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
	bi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	e = Fn3207(m, bi, bh+1687, bj, h, bk, bl, bm)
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
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G25
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bq == bp {
		goto I
	}
	at = 51657
J:
	m.Env.PyErr_SetString(m, bs, as+at)
	a = m.M
	o = e
	p = I
	q = F
c:
	Fn2999(m, o)
	a = m.M
	Fn2999(m, p)
	a = m.M
	aD = m.G1
	Fn3033(m, aD+73814, q, aD+1449)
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
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[78])))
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
	aM = Fn3205(m, l3, l1+l2<<2, b+64, b+76, l2, B, aL+73838)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 73838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+98279, b+32)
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
	bu = Fn3052(m, e, bt, b+64, ay)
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
	Fn3033(m, av+28916, au, av+1449)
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
	at = 51685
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
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, B, aS, C, D, S, E, T, F, U, G, V, aT, aU, W int32
	var aV, l, X, g, aW, H, aX, I, aY, n, Y, J, K, Z, L, aa int32
	var N, ab, aZ, o, ac, h, a0, ad, ae, a1, a2, a3, d, af, p, O int32
	var P, Q, ag, a4, ah, ai, e, a5, a6, aj, ak, al, am, c, an, ao int32
	var ap, aq, a7, i, a8, a9, ba, bb, bc, q, ar, as, j, at, au, av int32
	var aw, ax, ay, f, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG int32
	var R, v, bd, be, bf, w, aH, aI, x, aJ, aK, y, aL, aM, z, aN int32
	var aO, aP, k int32
	var aQ, bg, bh, A int64
	_, _, _, _ = a0, a3, a5, bf
	aR = m.G0
	b = aR - 112
	m.G0 = b
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	B = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	bg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 38838
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	a0 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = h + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, h+98279, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aP = m.G1
	Fn3792(m, aP+38792, 491, aP+969)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 38838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+98279, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	if ag < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a4 != 36 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93]))) = ai
	e = *(*int32)(unsafe.Add(a, uint32(ah+802388+ai<<2)+2972))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	a5 = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
F:
	a7 = m.G2
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	q = Fn3991(m, a8, a7+2149, a9, c, ba, bb, bc)
	a = m.M
	if q == 0 {
		j = c
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		f = q
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		ax = c
		ay = q
		goto t
	}
	f = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = f
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		k = f
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto c
n:
	switch l2 + -3 {
	case 0:
		J = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	aT = m.G1
	aU = Fn3958(m, l3, l1+l2<<2, b+64, b+96, l2, C, aT+38838)
	a = m.M
	if aU < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		g = W
		goto H
	}
	aV = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[91])))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	g = l
H:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW != 0 {
		goto J
	}
	R = l2
	goto i
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto q
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto r
J:
	H = l2 + 1
	if H == 3 {
		d = g
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if aX == 0 {
		R = H
		goto i
	}
	I = l2 + 2
	if I == 3 {
		d = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if aY == 0 {
		R = I
		goto i
	}
	d = g
	goto a
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	if J != 0 {
		d = J
		goto a
	}
	aZ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[91])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	d = o
	goto a
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	J = n
	goto u
x:
	ad = h + 6863
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	f = ay
	goto d
j:
	at = m.G1
	Fn3792(m, at+38792, 491, at+969)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		f = 0
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	aw = 0
	if av != 0 {
		f = aw
		goto d
	}
	ax = j
	ay = aw
	goto t
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aj = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto j
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, e, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+98279, b)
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
	Fn3792(m, aR+38991, 587, aR+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[102])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[103])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 36 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[103]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+802388+ak<<2)+3044))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	a8 = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	p = Fn3991(m, bb, ba+2151, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	e = p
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
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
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
	a1 = Fn3958(m, l3, R, b+64, b+96, l2, l, a0+39037)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn3958(m, l3, R, b+64, b+96, l2, l, aV+39037)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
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
	e = aA
	goto f
j:
	av = m.G1
	Fn3792(m, av+38991, 587, av+969)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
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
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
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
	T = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+98279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn4538(m, aT+77823, 72, aT+1246)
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
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+98279, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[111])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+809188+am<<2)+736))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	p = Fn4649(m, bd, bc+2585, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn4639(m, l3, T, b+64, J, b+96, l2, l, a2+77963, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn4639(m, l3, T, b+64, E, b+96, l2, l, aX+77963, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn4538(m, ax+77823, 72, ax+1246)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn4667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 8529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+98279, b)
	a = m.M
a:
	aV = m.G1
	Fn4538(m, aV+8464, 248, aV+1246)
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
	Fn4538(m, aQ+8464, o, aQ+1246)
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
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[118])))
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
	aZ = Fn4639(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, aY+8529, L)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+98279, b+32)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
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
	bp = Fn4571(m, aq, bo)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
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
func Fn5225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+98279, b)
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
	Fn5106(m, aR+77656, 96, aR+883)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[126])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+813124+ak<<2)+756))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	p = Fn5222(m, bb, ba+2940, bc, c, bd, be, bf)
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
	a1 = Fn5200(m, l3, R, b+64, b+96, l2, l, a0+77963)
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
	aW = Fn5200(m, l3, R, b+64, b+96, l2, l, aV+77963)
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
	Fn5106(m, av+77656, 96, av+883)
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
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 5616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+98279, b)
	a = m.M
b:
	aI = m.G1
	Fn5106(m, aI+5591, 126, aI+883)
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
	Fn5106(m, aE+5591, d, aE+883)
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
	an = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[136])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[137])))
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
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[135])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[139])))
	h = Fn5099(m, a0)
	a = m.M
	if h == 0 {
		goto l
	}
	a1 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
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
	Fn5137(m, a6, z, z, z)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	if aR == 0 {
		goto n
	}
	aS = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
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
	aM = Fn5200(m, l3, l1+l2<<2, b+56, b+52, l2, x, aL+5616)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 5616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+98279, b+32)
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
	aj = Fn5109(m, B)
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
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[141])))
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
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 49975
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+98279, b)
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
	Fn5456(m, aO+49932, 455, aO+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49975
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+98279, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	if ae < 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a3 != 16 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+815524+ag<<2)+2668))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	k = Fn5447(m, j+703680, 0, a6, c, a7, a8, a9)
	a = m.M
	if k != 0 {
		goto D
	}
	P = c
	Q = 456
o:
	ao = m.G1
	Fn5456(m, ao+49932, Q, ao+939)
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
	aX = Fn5575(m, l3, T, b+64, H, b+80, l2, p, aW+49975, H)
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
	aS = Fn5575(m, l3, T, b+64, D, b+80, l2, p, aR+49975, D)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[150])))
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
	Fn5456(m, ax+49932, 461, ax+939)
	a = m.M
	l = 0
	goto t
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, K, o, L, w, N, x, O, y, P, z, aL, aM, A int32
	var Q, B, R, C, S, p, aN, aO, aP, D, aQ, aR, T, U, E, F int32
	var aS, G, H, g, h, aT, aU, aV, aW, V, c, W, j, k, X, aX int32
	var aY, d, Y, Z, q, aZ, a0, a1, a2, aa, ab, ac, ad, ae, af, ag int32
	var a3, ah, a4, ai, a5, a6, e, aj, ak, a7, a8, r, al, I, am, an int32
	var ao, ap, aq, ar, as, at, au, av, i, aw, f, ax, ay, az, aA, aB int32
	var aC, l, s, a9, ba, bb, t, aD, aE, u, aF, aG, v, aH, aI, aJ int32
	var n int32
	var bc, bd int64
	_, _ = aP, bb
	J = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == J {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+98279, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aJ = m.G1
	Fn5456(m, aJ+35375, 519, aJ+939)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+98279, b+32)
	a = m.M
	goto c
x:
	l = h + 2
	goto b
y:
	l = h + 3
	goto b
z:
	l = l2 + F
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
A:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	q = 520
	if d == 0 {
		i = q
		goto a
	}
	aZ = m.G31
	if d == aZ {
		goto p
	}
	a0 = m.G30
	if d == a0 {
		goto p
	}
	a1 = m.G5
	if d != a1 {
		goto B
	}
p:
	a2 = m.G31
	ab = base.B2i32(d == a2)
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if ab != 0 {
		goto D
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		f = ae
		goto g
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	f = ag
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		H = l2
		goto E
	}
	E = b + 80 + l2<<2
	F = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		goto z
	}
	G = F + 1
	if U^G != 3 {
		E = E + 4
		F = G
		goto F
	}
	H = l2 + G
E:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + H<<2
	h = H
G:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		l = h
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto H
	}
	l = h + 1
	goto b
u:
	D = 0
	aQ = m.G1
	aR = Fn5575(m, l3, L, b+64, D, b+80, l2, o, aQ+35476, D)
	a = m.M
	if aR < D {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = 0
	aL = m.G1
	aM = Fn5575(m, l3, L, b+64, z, b+80, l2, o, aL+35476, z)
	a = m.M
	if aM < z {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
H:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto y
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto G
	}
	goto f
a:
	aw = m.G1
	Fn5456(m, aw+35375, i, aw+939)
	a = m.M
	f = 0
	goto g
O:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		i = q
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto a
B:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aa < 0 {
		goto O
	}
	ab = aa
	goto C
D:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[154])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto P
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = a5
Q:
	aj = 522
	if e == 0 {
		i = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto k
	}
	I = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		an = I
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto k
	}
	an = am
S:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if r == 0 {
		i = aj
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto g
P:
	a6 = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = a6
	goto Q
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 89268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+98279, b)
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
	Fn6817(m, aK+89178, 40, aK+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 89268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, w+98279, b+32)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[158])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[159])))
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
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[160])))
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
	aT = Fn7073(m, l3, S, b+64, E, b+56, l2, q, aS+89268, E)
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
	aO = Fn7073(m, l3, S, b+64, B, b+56, l2, q, aN+89268, B)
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
	Fn6817(m, aA+89178, e, aA+2180)
	a = m.M
	f = 0
	goto i
h:
	ah = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[158])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[162])))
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
	bn = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	au = Fn6815(m, n, as, at)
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
	K = Fn6820(m, J)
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
	ak = Fn6820(m, N)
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
func Fn7086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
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
	T = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+98279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn6817(m, aT+77774, 59, aT+2180)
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
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+98279, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[167])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[168])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[168]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+825892+am<<2)+1960))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	p = Fn7083(m, bd, bc+3879, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7073(m, l3, T, b+64, J, b+96, l2, l, a2+77963, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7073(m, l3, T, b+64, E, b+96, l2, l, aX+77963, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn6817(m, ax+77774, 59, ax+2180)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 89268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+98279, b)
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
	Fn6817(m, aK+89229, 64, aK+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 89268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, w+98279, b+32)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[158])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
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
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[160])))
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
	aT = Fn7073(m, l3, S, b+64, E, b+56, l2, q, aS+89268, E)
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
	aO = Fn7073(m, l3, S, b+64, B, b+56, l2, q, aN+89268, B)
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
	Fn6817(m, aA+89229, e, aA+2180)
	a = m.M
	f = 0
	goto i
h:
	ah = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[158])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[162])))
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
	bn = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	au = Fn6815(m, n, as, at)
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
	K = Fn6820(m, J)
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
	ak = Fn6820(m, N)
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
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+98279, b)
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
	Fn6817(m, aS+77723, 280, aS+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98279, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 76 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+825892+al<<2)+2356))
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
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	p = Fn7083(m, bc, bb+3888, bd, c, be, bf, bg)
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
	a2 = Fn7073(m, l3, S, b+64, J, b+96, l2, k, a1+77963, J)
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
	aX = Fn7073(m, l3, S, b+64, E, b+96, l2, k, aW+77963, E)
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
	Fn6817(m, aw+77723, 280, aw+2180)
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
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6817(m, aO+50321, 598, aO+2180)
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
	aR = Fn7073(m, l3, l1+l2<<2, b+40, e, b+32, I, y, aQ+50395, 1)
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
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[183])))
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
	Fn6817(m, aB+50321, 603, aB+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+98279, b)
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
	Fn6817(m, as+50321, ar, as+2180)
	a = m.M
	r = aj
	goto j
J:
	aq = m.G1
	Fn6817(m, aq+50321, 603, aq+2180)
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
	a3 = m.Env.Py_EnterRecursiveCall(m, a2+15237)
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
	m.Env.PyErr_SetString(m, a7, a5+46857)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[184])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[185])))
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
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, aP, b, e, B, C, k, D, E, F, y, z, G, A, H, I int32
	var aQ, aR, aS, aT, s, J, t, K, c, d, aU, L, aV, N, aW, u int32
	var aX, aY, aZ, v, O, P, w, Q, R, S, a0, f, n, T, U, g int32
	var V, W, h, a1, X, a2, a3, Y, a4, a5, a6, a7, Z, l, aa, ab int32
	var ac, ad, ae, af, a8, ag, a9, ah, ba, bb, ai, aj, ak, bc, bd, be int32
	var x, al, am, an, ao, ap, aq, ar, as, r, at, au, i, j, av, aw int32
	var ax, ay, az, aA, aB, p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, o int32
	_ = aZ
	q = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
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
	Fn6817(m, aO+50275, 741, aO+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	I = 0
	aQ = m.G1
	aR = Fn7073(m, l3, l1+l2<<2, b+36, e, b+24, I, y, aQ+50301, 1)
	a = m.M
	if aR < I {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = aS
	d = aT
o:
	aU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[186])))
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
	Fn6817(m, aB+50275, 746, aB+2180)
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+98279, b)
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
	Fn6817(m, as+50275, ar, as+2180)
	a = m.M
	r = aj
	goto j
J:
	aq = m.G1
	Fn6817(m, aq+50275, 746, aq+2180)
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
	a3 = m.Env.Py_EnterRecursiveCall(m, a2+15237)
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
	m.Env.PyErr_SetString(m, a7, a5+46857)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[184])))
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
	ar = 750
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
	bc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	x = m.Env.PyObject_VectorcallMethod(m, be, b+36, int32(-2147483645), int32(0))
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
		ar = 751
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
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, r, s, z, aj, ak, f, l, al, am, an, n, A int32
	var t, B, ao, u, ap, h, C, o, aq, ar, as, D, E, F, at, au int32
	var av, G, c, aw, H, ax, I, ay, az, e, p, J, aA, aB, v, w int32
	var K, L, N, O, g, i, P, Q, d, R, S, T, U, V, W, aC int32
	var aD, X, Y, x, Z, aa, ab, ac, ad, j, q, ae, af, ag, k int32
	var aE int64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ai = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 75798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+98279, b)
	a = m.M
b:
	ag = m.G1
	Fn7806(m, ag+75777, 138, ag+1614)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		k = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = j
	goto c
a:
	ad = m.G1
	Fn7806(m, ad+75777, 139, ad+1614)
	a = m.M
	j = 0
	goto j
d:
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[190])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto p
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ay
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto r
	}
	if 1073741823 < p {
		goto k
	}
	J = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G43
	if aA == aB {
		goto s
	}
	g = 0
	i = e
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn7798(m, i, P, Q)
	a = m.M
	if g == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
u:
	W = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	X = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		aa = x
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
v:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if X == 0 {
		goto a
	}
	j = X
	goto j
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, F, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn7809(m, u)
	a = m.M
	if G == 0 {
		goto a
	}
	c = G
	goto d
y:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if h == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto d
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	t = n
	goto g
i:
	aj = m.G1
	ak = Fn7891(m, l3, l1+l2<<2, b+56, b+52, l2, r, aj+75798)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto y
	}
	if l2 != 0 {
		t = f
		goto g
	}
	if f != 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = az
	goto q
r:
	if 1073741823 < p {
		goto a
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	g = w
	i = v
	P = b + 56
	Q = 2
	goto t
}
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aT, b, d, F, G, g, H, I, aU, B, C, J, K, L, aV int32
	var aW, h, N, O, P, Q, R, S, T, U, V, W, u, X, v, aX int32
	var aY, aZ, i, n, a0, a1, a2, Y, Z, aa, w, D, a3, a4, a5, ab int32
	var ac, a6, a7, j, ad, ae, r, a8, af, a9, ag, ba, bb, c, ah, ai int32
	var e, bc, aj, bd, be, ak, bf, bg, bh, bi, al, x, am, an, ao, ap int32
	var aq, ar, y, as, k, bj, at, bk, au, bl, bm, av, z, aw, ax, ay int32
	var az, aA, o, aB, aC, aD, aE, f, aF, E, aG, s, t, aH, aI, q int32
	var aJ, aK, aL, aM, aN, A, bn, bo, bp, aO, aP, aQ, aR, aS, p int32
	var bq int64
	_, _ = aZ, bp
	l = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		p = l
		goto c
	}
	F = 1
	if F < l2 {
		goto w
	}
	G = F
x:
	g = m.Env.PyTuple_FromArray(m, l1+4, G+-1)
	a = m.M
	if g != 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		p = l
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		aN = l
		goto g
	}
	p = l
c:
	m.G0 = b + 80
	return p
b:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aS = m.G1
	Fn7966(m, aS+78718, 138, aS+1698)
	a = m.M
	p = l
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 98896
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+98279, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = aN
	goto c
y:
	aU = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	if l2 == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
z:
	K = 1
	if l2 < K {
		goto B
	}
	L = K
C:
	aV = m.G1
	aW = Fn8112(m, l3, l1+l2<<2, b+64, d, b+60, L, B, aV+81865, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 0 {
		goto D
	}
	if 0 < l2 {
		i = h
		goto e
	}
	N = (1 - l2) & 7
	if N == 0 {
		S = l2
		goto E
	}
	O = l2
	P = N
F:
	if h == 0 {
		goto j
	}
	Q = O + 1
	R = P + -1
	if R != 0 {
		O = Q
		P = R
		goto F
	}
	S = Q
E:
	if uint32(l2+6) < 7 {
		i = h
		goto e
	}
	T = S + -1
G:
	if h == 0 {
		goto j
	}
	U = T + 8
	if U != 0 {
		T = U
		goto G
	}
	i = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto H
	}
	a0 = m.G1
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+46286)
	a = m.M
	f = 139
a:
	aF = m.G1
	Fn7966(m, aF+78718, f, aF+1698)
	a = m.M
	E = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == E {
		q = E
		goto f
	}
	s = aG
	t = E
l:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		q = t
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		q = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	q = t
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		p = q
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		p = q
		goto c
	}
	aN = q
	goto g
w:
	G = l2
	goto x
k:
	if l2 < 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = u
	goto e
B:
	L = l2
	goto C
D:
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
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+98279, b)
	a = m.M
	goto b
H:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[194])))
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	if D != a3 {
		goto L
	}
	ab = 24
M:
	ac = *(*int32)(unsafe.Add(a, uint32(w+ab)))
	if ac == 0 {
		goto n
	}
	a6 = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, Z, -2147483646, 0)
	a = m.M
	j = a6
N:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	r = 139
	if j == 0 {
		f = r
		goto a
	}
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[196])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ag == 0 {
		goto O
	}
	ba = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, af)
	a = m.M
	c = ba
P:
	if c == 0 {
		o = j
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	if aj == 0 {
		goto R
	}
	bd = m.G1
	be = m.Env.Py_EnterRecursiveCall(m, bd+15237)
	a = m.M
	if be != 0 {
		o = e
		goto d
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ak != 0 {
		x = ak
		goto q
	}
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf != 0 {
		o = e
		goto d
	}
	bg = m.G1
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+46857)
	a = m.M
	o = e
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if c == 0 {
		f = r
		goto a
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
	goto a
n:
	a7 = m.Env.PyObject_VectorcallDict(m, w, Z, int32(-2147483646), int32(0))
	a = m.M
	j = a7
	goto N
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if a4&8 == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ab = a5
	goto M
O:
	bb = m.Env.PyObject_GetAttr(m, j, af)
	a = m.M
	c = bb
	goto P
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	y = 140
	as = 0
	k = m.Env.PyList_New(m, as)
	a = m.M
	if k == as {
		f = y
		goto a
	}
	bj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[197])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if au == 0 {
		goto S
	}
	bl = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, i, at, k)
	a = m.M
	av = bl
T:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if av < 0 {
		goto U
	}
	if 1073741823 < z {
		goto v
	}
	aw = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		s = i
		t = ax
		goto l
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	s = i
	t = az
	goto l
R:
	al = m.Env.PyObject_Call(m, c, g, e)
	a = m.M
	if al == 0 {
		o = e
		goto d
	}
	x = al
	goto q
S:
	bm = m.Env.PyObject_SetAttr(m, i, at, k)
	a = m.M
	av = bm
	goto T
U:
	if 1073741823 < z {
		f = y
		goto a
	}
	aA = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = y
	goto a
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aG, b, aH, y, z, H, aI, aJ, f, t, aK, aL, aM, u, I int32
	var c, A, J, B, aN, aO, g, K, aP, aQ, l, L, N, O, P, Q int32
	var aR, C, aS, n, R, v, aT, aU, aV, S, T, U, aW, aX, aY, V int32
	var d, aZ, a0, D, E, W, X, Y, Z, o, i, aa, ab, p, ac, ad int32
	var ae, af, ag, ah, a1, ai, a2, a3, F, a4, a5, aj, a6, ak, a7, a8 int32
	var a9, ba, h, al, am, an, bb, bc, w, ao, ap, aq, ar, as, bd, be int32
	var bf, at, au, av, aw, ax, q, r, ay, j, k, az, aA, aB, aC, e int32
	var x, aD, aE, aF, s int32
	var bg int64
	_, _ = aM, aV
	G = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aH = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == G {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 91184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b)
	a = m.M
a:
	aF = m.G1
	Fn8957(m, aF+91169, 25, aF+1199)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = e
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = e
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto d
f:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if j == 0 {
		e = k
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto b
c:
	ay = m.G1
	Fn8957(m, ay+91169, r, ay+1199)
	a = m.M
	j = q
	k = 0
	goto f
m:
	q = 0
	r = 31
	goto c
e:
	ax = m.G1
	Fn8957(m, ax+91169, 30, ax+1199)
	a = m.M
	e = 0
	goto b
x:
	if 1073741823 < B {
		goto e
	}
	aw = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G43
	if aZ == a0 {
		goto y
	}
	o = d
	i = 0
	aa = b + 68
	ab = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = Fn8977(m, o, aa, ab)
	a = m.M
	if i == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ag = 31
	if p != 0 {
		goto A
	}
	q = 0
	r = ag
	goto c
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto C
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn8998(m, C)
	a = m.M
	if V == 0 {
		goto m
	}
	d = V
	goto g
D:
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto E
	}
	J = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	B = J
E:
	aN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[199])))
	if g == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
F:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[200])))
	l = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483647), g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if l == 0 {
		goto e
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[201])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if n == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	d = n
	goto g
j:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto i
k:
	aI = m.G1
	aJ = Fn8997(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+91184)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto D
	}
	if l2 != 0 {
		c = f
		goto i
	}
	if f != 0 {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 91184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+98279, b+32)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
J:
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
	o = D
	i = E
	aa = b + 64
	ab = 2
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	ai = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	a3 = m.G17
	F = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a2 != F {
		goto K
	}
	aj = 24
L:
	a6 = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	if ak == 0 {
		goto r
	}
	a7 = m.G17
	a8 = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, a7, ai, -2147483646, 0)
	a = m.M
	h = a8
M:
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
	if h != 0 {
		goto N
	}
	q = 0
	r = ag
	goto c
r:
	a9 = m.G17
	ba = m.Env.PyObject_VectorcallDict(m, a9, ai, int32(-2147483646), int32(0))
	a = m.M
	h = ba
	goto M
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a4&8 == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aj = a5
	goto L
N:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if w == 0 {
		q = h
		r = 32
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[206])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[207])))
	bf = m.Env.PyObject_SetItem(m, c, bd, be)
	a = m.M
	if !(0 <= bf) {
		q = h
		r = 33
		goto c
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = h
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = h
	k = av
	goto f
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aL, b, P, o, Q, A, R, B, S, C, T, D, aM, aN, E int32
	var U, F, V, G, W, p, aO, aP, aQ, H, aR, aS, X, Y, I, J int32
	var aT, K, L, f, g, aU, aV, aW, aX, Z, aY, h, aa, k, aZ, a0 int32
	var i, ab, ac, a1, a2, a3, ad, ae, af, a4, a5, ag, a6, a7, a8, c int32
	var ah, a9, ba, ai, aj, ak, bb, N, al, am, d, bc, bd, be, q, an int32
	var ao, ap, aq, ar, as, r, s, at, au, av, aw, e, ax, j, t, ay int32
	var az, u, aA, aB, v, aC, aD, l, w, bf, bg, bh, x, aE, aF, y int32
	var aG, aH, z, aI, aJ, aK, n int32
	var bi, bj int64
	_, _ = aQ, bh
	O = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == O {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+98279, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aK = m.G1
	Fn9448(m, aK+60391, 263, aK+741)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+98279, b+32)
	a = m.M
	goto c
w:
	l = g + 2
	goto b
x:
	l = g + 3
	goto b
y:
	l = l2 + J
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
z:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if i != 0 {
		goto A
	}
	e = 265
a:
	ax = m.G1
	Fn9448(m, ax+60391, e, ax+741)
	a = m.M
	j = 0
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		n = j
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		n = j
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		n = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = j
	goto e
p:
	X = 3
	Y = l2 & X
	if Y == X {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if aT == 0 {
		goto y
	}
	K = J + 1
	if Y^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + L<<2
	g = L
D:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto E
	}
	l = g + 1
	goto b
t:
	H = 0
	aR = m.G1
	aS = Fn9537(m, l3, Q, b+64, H, b+80, l2, o, aR+60525, H)
	a = m.M
	if aS < H {
		goto c
	}
	goto p
k:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aM = m.G1
	aN = Fn9537(m, l3, Q, b+64, D, b+80, l2, o, aM+60525, D)
	a = m.M
	if aN < D {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto p
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
E:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto x
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto f
A:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[211])))
	a3 = m.Env.PyObject_SetItem(m, k, a2, i)
	a = m.M
	if 0 <= a3 {
		goto L
	}
	r = i
	s = 265
M:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = s
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		e = s
		goto a
	}
	av = r
	aw = s
N:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aw
	goto a
L:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = m.G9
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[211])))
	if af == a4 {
		goto O
	}
	a6 = m.G28
	if af != a6 {
		goto P
	}
O:
	a7 = Fn9573(m, k, ag)
	a = m.M
	c = a7
Q:
	ah = 266
	if c == 0 {
		e = ah
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G17
	if a9 != ba {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = c
		goto S
	}
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	N = aj
	al = c
T:
	if 1073741823 < N {
		goto r
	}
	am = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = al
S:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	be = m.Env.PyObject_SetItem(m, k, bd, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if be < 0 {
		goto U
	}
	if 1073741823 < q {
		goto s
	}
	an = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto o
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto o
P:
	a8 = m.Env.PyObject_GetItem(m, k, ag)
	a = m.M
	c = a8
	goto Q
R:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		r = c
		s = 266
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bb
	al = ak
	goto T
U:
	if 1073741823 < q {
		e = ah
		goto a
	}
	ar = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 266
	if ar != 0 {
		e = as
		goto a
	}
	av = d
	aw = as
	goto N
}
