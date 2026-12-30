//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p103"
	"math"
	"unsafe"
)

func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 41832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+123345, b)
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
	Fn388(m, aM+41813, 702, aM+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 41832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+123345, b+32)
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
	r = Fn399(m, bl, b+60, -2147483647)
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
	Fn401(m, r, aA, aA)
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
	Fn388(m, aD+41813, h, aD+2422)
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
	aV = Fn524(m, l3, S, b+56, H, b+72, l2, v, aU+41832, H)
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
	aQ = Fn524(m, l3, S, b+56, E, b+72, l2, v, aP+41832, E)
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
	af = Fn410(m, L)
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
	as = Fn399(m, g, x, y)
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
	Fn388(m, ax+41813, 714, ax+2422)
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
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 79611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+123345, b)
	a = m.M
b:
	aL = m.G1
	Fn388(m, aL+79592, 1014, aL+2422)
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
	Fn388(m, aI+79592, 1019, aI+2422)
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
	P = Fn410(m, B)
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
	aP = Fn524(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aO+79611, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 79611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 123923
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+123345, b+32)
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
	ap = Fn399(m, p, an, ao)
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
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, A, B, I, C, aG, aH, j, r, aI, aJ, aK, s int32
	var J, c, K, k, aL, aM, h, L, N, t, aN, aO, aP, O, P, aQ int32
	var aR, aS, aT, Q, R, S, T, U, V, aU, aV, i, W, X, aW, aX int32
	var aY, aZ, Y, a0, a1, Z, aa, ab, ac, ad, D, a2, a3, u, a4, a5 int32
	var l, n, ae, af, a6, ag, a7, ah, a8, a9, f, v, ba, bb, bc, bd int32
	var w, ai, aj, ak, al, am, E, an, ao, F, ap, aq, ar, as, be, g int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, at, au, av, x, y, aw, ax int32
	var d, e, ay, o, p, az, aA, z, aB, aC, aD, q int32
	var bo int64
	var bp, bq, G float64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aF = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == H {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 103500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+123345, b)
	a = m.M
b:
	aD = m.G1
	Fn388(m, aD+103481, 1662, aD+2422)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
i:
	if o == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		q = p
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		q = p
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		q = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = p
	goto d
a:
	ay = m.G1
	Fn388(m, ay+103481, e, ay+2422)
	a = m.M
	o = d
	p = 0
	goto i
w:
	aQ = m.G31
	if h == aQ {
		goto j
	}
	aR = m.G30
	if h == aR {
		goto j
	}
	aS = m.G5
	if h != aS {
		goto x
	}
j:
	aT = m.G31
	R = base.B2i32(h == aT)
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i != 0 {
		goto B
	}
	d = 0
	e = 1665
	goto a
C:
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
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
D:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), k)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h != 0 {
		goto w
	}
	d = k
	e = 1664
	goto a
g:
	if l2 != 1 {
		goto v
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
h:
	C = 0
	aG = m.G1
	aH = Fn524(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aG+103500, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < C {
		goto C
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 103500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+123345, b+32)
	a = m.M
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto h
n:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		d = k
		e = y
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		d = k
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = k
	e = y
	goto a
x:
	Q = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= Q {
		R = Q
		goto y
	}
	x = h
	y = 1664
	goto n
o:
	d = g
	e = 1670
	goto a
G:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		d = w
		e = v
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		d = w
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = w
	e = v
	goto a
c:
	bf = m.G5
	if g != bf {
		goto H
	}
	bg = m.G1
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+123766)
	a = m.M
	bj = m.G5
	d = bj
	e = 1670
	goto a
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ab == 0 {
		goto I
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	u = 1666
	a4 = m.G25
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = Fn399(m, a5, b+60, -2147483647)
	a = m.M
	if l == D {
		d = D
		e = u
		goto a
	}
	n = 0
	Fn401(m, l, n, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		d = n
		e = u
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		d = n
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	e = u
	goto a
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G17
	if a0 != a1 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	g = c
	goto c
B:
	aW = m.G31
	if i == aW {
		goto r
	}
	aX = m.G30
	if i == aX {
		goto r
	}
	aY = m.G5
	if i != aY {
		goto K
	}
r:
	aZ = m.G31
	ab = base.B2i32(i == aZ)
	goto p
K:
	Y = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= Y {
		ab = Y
		goto p
	}
	x = i
	y = 1665
	goto n
J:
	aa = m.Env.PyObject_Str(m, c)
	a = m.M
	if aa != 0 {
		g = aa
		goto c
	}
	d = k
	e = 1669
	goto a
I:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ah == 0 {
		goto L
	}
	a8 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	f = a8
M:
	v = 1667
	if f != 0 {
		goto N
	}
	d = 0
	e = v
	goto a
L:
	a9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	f = a9
	goto M
N:
	ba = m.G31
	if f == ba {
		goto s
	}
	bb = m.G30
	if f == bb {
		goto s
	}
	bc = m.G5
	if f != bc {
		goto O
	}
s:
	bd = m.G31
	aj = base.B2i32(f == bd)
P:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if aj == 0 {
		goto Q
	}
	am = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= an {
		g = E
		goto c
	}
	aq = am + 901912
	ar = an
	as = E
R:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = be
	goto c
O:
	w = 0
	ai = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ai < w {
		goto G
	}
	aj = ai
	goto P
Q:
	ao = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		g = F
		goto c
	}
	aq = ao + 905552
	ar = ap
	as = F
	goto R
H:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bk&64 == 0 {
		goto S
	}
	bl = m.Env.PyUnicode_AsUTF8AndSize(m, g, b+56)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bp = Fn662(m, g, bl, bm)
	a = m.M
	G = bp
T:
	if base.F64_ne(G, float64(-1)) != 0 {
		goto U
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto o
	}
U:
	at = m.Env.PyFloat_FromDouble(m, G)
	a = m.M
	if at == 0 {
		goto o
	}
	o = g
	p = at
	goto i
S:
	bq = Fn663(m, g)
	a = m.M
	G = bq
	goto T
}
func Fn663(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G51
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G51
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn1198(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c + 910304
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = c + 910228
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = c + 910176
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+89092, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+89092, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn1878(m, aR+97355, 167, aR+1201)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+123345, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+915396+ak<<2)+652))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	q = Fn1992(m, bb, ba+990, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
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
	a1 = Fn1978(m, l3, R, b+64, b+96, l2, n, a0+97798)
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
	aW = Fn1978(m, l3, R, b+64, b+96, l2, n, aV+97798)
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
	Fn1878(m, av+97355, 167, av+1201)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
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
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aR, b, w, aS, aT, O, aU, aV, aW, F, aX, aY, aZ, k, a0 int32
	var a1, l, P, Q, R, S, T, G, U, a2, g, a3, a4, H, I, V int32
	var W, X, Y, Z, q, o, aa, h, ab, ac, ad, ae, af, a5, J, a6 int32
	var r, ag, ah, a7, a8, a9, ai, e, ba, aj, bb, ak, bc, bd, al, am int32
	var an, ao, ap, be, aq, bf, x, ar, as, bg, n, bh, bi, i, at, bj int32
	var K, bk, s, au, av, bl, bm, bn, aw, bo, ax, bp, ay, bq, br, az int32
	var aA, aB, bs, bt, bu, bv, bw, bx, f, by, aC, bz, aD, bA, bB, aE int32
	var aF, aG, aH, aI, aJ, bC, bD, bE, bF, p, bG, bH, aK, aL, y, z int32
	var A, aM, aN, t, u, v, B, C, D, aO, aP, c, d, L, bI, aQ int32
	var E, N int32
	var bJ int64
	j = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		N = j
	}
g:
	m.G0 = b + 48
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2035(m, l0)
	a = m.M
	N = E
	goto g
a:
	L = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bI == L {
		E = L
		goto b
	}
	aQ = m.G1
	Fn2140(m)
	a = m.M
	Fn2018(m, aQ+90818, d, aQ+2191)
	a = m.M
	E = L
	goto b
h:
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		c = B
		d = C
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		c = B
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	d = C
	goto a
c:
	if v == 0 {
		c = t
		d = u
		goto a
	}
	B = t
	C = u
	D = v
	goto h
i:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		t = l1
		u = z
		v = A
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		t = l1
		u = z
		v = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = l1
	u = z
	v = A
	goto c
j:
	y = aK
	z = aL
	A = 0
	goto i
k:
	aK = h
	aL = 188
	goto j
w:
	if l2 != 0 {
		goto x
	}
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2135(m, n, b+32, b+28, b+24)
	a = m.M
	Fn2019(m, n, b+44, b+40, b+36)
	a = m.M
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
	i = Fn2014(m, bi)
	a = m.M
	if i != 0 {
		goto y
	}
z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2020(m, n, bC, bD, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2002(m, bF)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2002(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2002(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	t = n
	u = 192
	v = i
	goto c
v:
	aT = m.G5
	if l2 == aT {
		goto A
	}
	O = 182
	if l2 == 0 {
		c = l1
		d = O
		goto a
	}
	aU = m.G1
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+34336)
	a = m.M
	c = l1
	d = O
	goto a
A:
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	k = Fn2012(m, aY, b+12, 1, aZ, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		c = l1
		d = 186
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	l = Fn2013(m, k, a1)
	a = m.M
	if l == 0 {
		aK = k
		aL = 186
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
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
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		g = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	g = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	Z = b + 16
	q = g
	o = 0
	aa = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	h = Fn2021(m, q, Z, aa)
	a = m.M
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if h != 0 {
		goto F
	}
	c = l1
	d = 188
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Z = b + 12
	q = H
	o = I
	aa = 3
	goto E
F:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a5, J, a6)
	a = m.M
	if r == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	e = r
p:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto J
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, e, aj, h)
	a = m.M
	al = bc
K:
	if 0 <= al {
		goto L
	}
	y = h
	z = 188
	A = e
	goto i
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto M
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ai = Fn2025(m, J)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = ai
	goto p
J:
	bd = m.Env.PyObject_SetAttr(m, e, aj, h)
	a = m.M
	al = bd
	goto K
L:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	be = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aq {
		goto N
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = aq + 1
N:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = m.G5
	N = bg
	goto g
f:
	by = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aD == 0 {
		goto O
	}
	bA = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, f, aC, 0)
	a = m.M
	aE = bA
P:
	if 0 <= aE {
		goto Q
	}
	B = l1
	C = 192
	D = f
	goto h
y:
	bo = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[43])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if ay == 0 {
		goto R
	}
	bq = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, i, ax, 0)
	a = m.M
	az = bq
S:
	if az < 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2020(m, n, bs, bt, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2051(m, n, bv, bw, bx)
	a = m.M
	c = n
	d = 190
	goto a
x:
	at = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bj, K, bk)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
	goto f
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto t
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, av, bm)
	a = m.M
	if bn != 0 {
		goto U
	}
	c = l1
	d = 192
	goto a
t:
	aw = Fn2025(m, K)
	a = m.M
	if aw != 0 {
		f = aw
		goto f
	}
	c = l1
	d = 192
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
R:
	br = m.Env.PyObject_SetAttr(m, i, ax, int32(0))
	a = m.M
	az = br
	goto S
O:
	bB = m.Env.PyObject_SetAttr(m, f, aC, int32(0))
	a = m.M
	aE = bB
	goto P
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		E = aH
		goto b
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	E = aJ
	goto b
}
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, J, aL, q, K, y, L, z, N, aM, aN, A, O, B, P int32
	var r, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E, g, h int32
	var aU, aV, aW, aX, U, aY, V, aZ, e, a0, W, a1, a2, d, X, a3 int32
	var a4, k, Y, F, Z, aa, ab, ac, a5, G, a6, l, ad, ae, a7, a8 int32
	var a9, af, c, ba, ag, bb, ah, bc, bd, i, be, bf, H, I, ai, aj int32
	var ak, al, n, j, am, an, bg, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, s, ay, az, aA, f, t, aB, aC, u, aD, aE, o, v, bh, bi int32
	var bj, w, aF, aG, x, aH, aI, aJ, p int32
	var bk int64
	_, _ = aQ, bj
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bk = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	K = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn2373(m, aJ+92634, 606, aJ+2299)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+123345, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[46])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if W == 0 {
		goto y
	}
	a1 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = a1
z:
	if d == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto h
	}
	F = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aa = F
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
B:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if k == 0 {
		goto n
	}
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, G, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
o:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto D
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	i = bc
E:
	if i == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G43
	if be == bf {
		goto G
	}
	n = c
	j = 0
	am = b + 64 | 4
	an = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	ao = Fn2369(m, n, am, an)
	a = m.M
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ao == 0 {
		goto a
	}
	s = ao
I:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		f = s
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		f = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		p = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	goto e
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto J
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
K:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		o = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto K
	}
	E = S
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU == 0 {
		o = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aV != 0 {
		goto M
	}
	o = g + 1
	goto b
t:
	aR = m.G1
	aS = Fn2868(m, l3, K, b+64, b+56, l2, q, aR+92659)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn2868(m, l3, K, b+64, b+56, l2, q, aM+92659)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
M:
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aX == 0 {
		goto x
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto L
	}
	goto f
y:
	a2 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = a2
	goto z
n:
	aA = m.G1
	Fn2373(m, aA+92634, 607, aA+2299)
	a = m.M
	f = 0
	goto j
a:
	ax = m.G1
	Fn2373(m, ax+92634, 608, ax+2299)
	a = m.M
	s = 0
	goto I
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn2376(m, G)
	a = m.M
	if af == 0 {
		goto a
	}
	c = af
	goto o
D:
	bd = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	i = bd
	goto E
F:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	n = H
	j = I
	am = b + 64
	an = 4
	goto H
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, J, aL, q, K, y, L, z, N, aM, aN, A, O, B, P int32
	var r, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E, g, h int32
	var aU, aV, aW, aX, U, aY, V, aZ, e, a0, W, a1, a2, d, X, a3 int32
	var a4, k, Y, F, Z, aa, ab, ac, a5, G, a6, l, ad, ae, a7, a8 int32
	var a9, af, c, ba, ag, bb, ah, bc, bd, i, be, bf, H, I, ai, aj int32
	var ak, al, n, j, am, an, bg, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, s, ay, az, aA, f, t, aB, aC, u, aD, aE, o, v, bh, bi int32
	var bj, w, aF, aG, x, aH, aI, aJ, p int32
	var bk int64
	_, _ = aQ, bj
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bk = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	K = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn2373(m, aJ+92603, 903, aJ+2299)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+123345, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[46])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if W == 0 {
		goto y
	}
	a1 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = a1
z:
	if d == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto h
	}
	F = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aa = F
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
B:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if k == 0 {
		goto n
	}
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, G, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
o:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto D
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	i = bc
E:
	if i == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G43
	if be == bf {
		goto G
	}
	n = c
	j = 0
	am = b + 64 | 4
	an = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	ao = Fn2369(m, n, am, an)
	a = m.M
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ao == 0 {
		goto a
	}
	s = ao
I:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		f = s
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		f = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		p = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	goto e
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto J
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
K:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		o = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto K
	}
	E = S
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU == 0 {
		o = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aV != 0 {
		goto M
	}
	o = g + 1
	goto b
t:
	aR = m.G1
	aS = Fn2868(m, l3, K, b+64, b+56, l2, q, aR+92628)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn2868(m, l3, K, b+64, b+56, l2, q, aM+92628)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
M:
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aX == 0 {
		goto x
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto L
	}
	goto f
y:
	a2 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = a2
	goto z
n:
	aA = m.G1
	Fn2373(m, aA+92603, 904, aA+2299)
	a = m.M
	f = 0
	goto j
a:
	ax = m.G1
	Fn2373(m, ax+92603, 905, ax+2299)
	a = m.M
	s = 0
	goto I
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn2376(m, G)
	a = m.M
	if af == 0 {
		goto a
	}
	c = af
	goto o
D:
	bd = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	i = bd
	goto E
F:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	n = H
	j = I
	am = b + 64
	an = 4
	goto H
}
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aQ, b, s, aR, aS, E, aT, aU, aV, aW, F, t, aX, G, aY int32
	var aZ, d, o, a0, a1, a2, a3, H, I, J, K, L, a4, u, a5, j int32
	var N, O, a6, a7, a8, P, h, a9, ba, bb, Q, bc, R, S, p, v int32
	var bd, be, bf, T, U, bg, bh, e, V, W, w, X, Y, bi, bj, k int32
	var Z, x, aa, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, g, bk int32
	var bl, y, z, al, am, an, ao, i, l, ap, aq, ar, n, as, at, au int32
	var av, aw, ax, ay, az, A, aA, aB, bm, aC, B, bn, aD, bo, r, aE int32
	var aF, bp, f, aG, aH, aI, bq, br, aJ, aK, C, aL, aM, aN, c, bs int32
	var aO, bt, aP int32
	D = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aP = D
	}
y:
	m.G0 = b + 16
	return aP
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = bt
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto b
	}
	aO = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, aO+78612, c, aO+2647)
	a = m.M
	goto b
j:
	aG = 360
	if f == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
z:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aJ = m.Env.PyObject_VectorcallMethod(m, br, b, int32(-2147483647), aI)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto d
	}
	C = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aM = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL
A:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aJ == 0 {
		c = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	goto b
B:
	bp = m.Env.PyObject_GetAttr(m, B, aC)
	a = m.M
	f = bp
	goto j
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if aD == 0 {
		goto B
	}
	bo = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, B, aC)
	a = m.M
	f = bo
	goto j
f:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G43
	if bk == bl {
		goto D
	}
	i = 0
	l = g
	ap = b + 4
	aq = -2147483648
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	n = Fn4403(m, l, ap, aq)
	a = m.M
	if i == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aw = 359
	if n == 0 {
		c = aw
		goto a
	}
	ax = Fn4677(m, l0, n, b+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if ax == 1 {
		goto C
	}
	if ax != 0 {
		c = aw
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = o
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = o
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 362
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto I
	}
	a9 = m.G1
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+54851)
	a = m.M
	c = 362
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 359
	goto a
v:
	aS = m.G5
	if l2 == aS {
		goto J
	}
	E = 357
	if l2 == 0 {
		c = E
		goto a
	}
	aT = m.G1
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+78268)
	a = m.M
	c = E
	goto a
J:
	aW = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if G == 0 {
		goto K
	}
	aY = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aY
L:
	o = 358
	if d == 0 {
		c = o
		goto a
	}
	a0 = m.G31
	if d == a0 {
		goto o
	}
	a1 = m.G30
	if d == a1 {
		goto o
	}
	a2 = m.G5
	if d != a2 {
		goto M
	}
o:
	a3 = m.G31
	I = base.B2i32(d == a3)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, u, a5)
	a = m.M
	if j == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	g = j
	goto f
K:
	aZ = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aZ
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, O, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	c = 359
	goto a
q:
	P = Fn4410(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 359
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	R = b + 4
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	v = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	if v != bd {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(p+T)))
	if U == 0 {
		goto r
	}
	bg = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, R, -2147483646, 0)
	a = m.M
	e = bg
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	w = 362
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = m.Env.PyObject_VectorcallMethod(m, bj, b, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		ab = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
V:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if k == 0 {
		c = w
		goto a
	}
	ad = Fn4677(m, l0, k, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if ad == 1 {
		goto W
	}
	if ad != 0 {
		c = w
		goto a
	}
	goto b
r:
	bh = m.Env.PyObject_VectorcallDict(m, p, R, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto T
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if be&8 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bf
	goto S
W:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = al + 1
Y:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	i = z
	l = y
	ap = b
	aq = 1
	goto E
}
func Fn4716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aQ, b, s, aR, aS, E, aT, aU, aV, aW, F, t, aX, G, aY int32
	var aZ, d, o, a0, a1, a2, a3, H, I, J, K, L, a4, u, a5, j int32
	var N, O, a6, a7, a8, P, h, a9, ba, bb, Q, bc, R, S, p, v int32
	var bd, be, bf, T, U, bg, bh, e, V, W, w, X, Y, bi, bj, k int32
	var Z, x, aa, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, g, bk int32
	var bl, y, z, al, am, an, ao, i, l, ap, aq, ar, n, as, at, au int32
	var av, aw, ax, ay, az, A, aA, aB, bm, aC, B, bn, aD, bo, r, aE int32
	var aF, bp, f, aG, aH, aI, bq, br, aJ, aK, C, aL, aM, aN, c, bs int32
	var aO, bt, aP int32
	D = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aP = D
	}
y:
	m.G0 = b + 16
	return aP
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = bt
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto b
	}
	aO = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, aO+28806, c, aO+2647)
	a = m.M
	goto b
j:
	aG = 367
	if f == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
z:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aJ = m.Env.PyObject_VectorcallMethod(m, br, b, int32(-2147483647), aI)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto d
	}
	C = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aM = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL
A:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aJ == 0 {
		c = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	goto b
B:
	bp = m.Env.PyObject_GetAttr(m, B, aC)
	a = m.M
	f = bp
	goto j
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if aD == 0 {
		goto B
	}
	bo = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, B, aC)
	a = m.M
	f = bo
	goto j
f:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G43
	if bk == bl {
		goto D
	}
	i = 0
	l = g
	ap = b + 4
	aq = -2147483648
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	n = Fn4403(m, l, ap, aq)
	a = m.M
	if i == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aw = 366
	if n == 0 {
		c = aw
		goto a
	}
	ax = Fn4677(m, l0, n, b+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if ax == 1 {
		goto C
	}
	if ax != 0 {
		c = aw
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = o
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = o
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 369
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto I
	}
	a9 = m.G1
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+54851)
	a = m.M
	c = 369
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 366
	goto a
v:
	aS = m.G5
	if l2 == aS {
		goto J
	}
	E = 364
	if l2 == 0 {
		c = E
		goto a
	}
	aT = m.G1
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+78268)
	a = m.M
	c = E
	goto a
J:
	aW = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if G == 0 {
		goto K
	}
	aY = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aY
L:
	o = 365
	if d == 0 {
		c = o
		goto a
	}
	a0 = m.G31
	if d == a0 {
		goto o
	}
	a1 = m.G30
	if d == a1 {
		goto o
	}
	a2 = m.G5
	if d != a2 {
		goto M
	}
o:
	a3 = m.G31
	I = base.B2i32(d == a3)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, u, a5)
	a = m.M
	if j == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	g = j
	goto f
K:
	aZ = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aZ
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, O, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	c = 366
	goto a
q:
	P = Fn4410(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 366
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	R = b + 4
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	v = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	if v != bd {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(p+T)))
	if U == 0 {
		goto r
	}
	bg = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, R, -2147483646, 0)
	a = m.M
	e = bg
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	w = 369
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = m.Env.PyObject_VectorcallMethod(m, bj, b, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		ab = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
V:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if k == 0 {
		c = w
		goto a
	}
	ad = Fn4677(m, l0, k, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if ad == 1 {
		goto W
	}
	if ad != 0 {
		c = w
		goto a
	}
	goto b
r:
	bh = m.Env.PyObject_VectorcallDict(m, p, R, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto T
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if be&8 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bf
	goto S
W:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = al + 1
Y:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	i = z
	l = y
	ap = b
	aq = 1
	goto E
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aQ, b, s, aR, aS, E, aT, aU, aV, aW, F, t, aX, G, aY int32
	var aZ, d, o, a0, a1, a2, a3, H, I, J, K, L, a4, u, a5, j int32
	var N, O, a6, a7, a8, P, h, a9, ba, bb, Q, bc, R, S, p, v int32
	var bd, be, bf, T, U, bg, bh, e, V, W, w, X, Y, bi, bj, k int32
	var Z, x, aa, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, g, bk int32
	var bl, y, z, al, am, an, ao, i, l, ap, aq, ar, n, as, at, au int32
	var av, aw, ax, ay, az, A, aA, aB, bm, aC, B, bn, aD, bo, r, aE int32
	var aF, bp, f, aG, aH, aI, bq, br, aJ, aK, C, aL, aM, aN, c, bs int32
	var aO, bt, aP int32
	D = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aP = D
	}
y:
	m.G0 = b + 16
	return aP
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = bt
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto b
	}
	aO = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, aO+54629, c, aO+2647)
	a = m.M
	goto b
j:
	aG = 395
	if f == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
z:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aJ = m.Env.PyObject_VectorcallMethod(m, br, b, int32(-2147483647), aI)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto d
	}
	C = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aM = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL
A:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aJ == 0 {
		c = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	goto b
B:
	bp = m.Env.PyObject_GetAttr(m, B, aC)
	a = m.M
	f = bp
	goto j
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if aD == 0 {
		goto B
	}
	bo = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, B, aC)
	a = m.M
	f = bo
	goto j
f:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G43
	if bk == bl {
		goto D
	}
	i = 0
	l = g
	ap = b + 4
	aq = -2147483648
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	n = Fn4403(m, l, ap, aq)
	a = m.M
	if i == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aw = 394
	if n == 0 {
		c = aw
		goto a
	}
	ax = Fn4677(m, l0, n, b+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if ax == 1 {
		goto C
	}
	if ax != 0 {
		c = aw
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = o
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = o
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 397
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto I
	}
	a9 = m.G1
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+54851)
	a = m.M
	c = 397
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 394
	goto a
v:
	aS = m.G5
	if l2 == aS {
		goto J
	}
	E = 392
	if l2 == 0 {
		c = E
		goto a
	}
	aT = m.G1
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+78268)
	a = m.M
	c = E
	goto a
J:
	aW = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if G == 0 {
		goto K
	}
	aY = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aY
L:
	o = 393
	if d == 0 {
		c = o
		goto a
	}
	a0 = m.G31
	if d == a0 {
		goto o
	}
	a1 = m.G30
	if d == a1 {
		goto o
	}
	a2 = m.G5
	if d != a2 {
		goto M
	}
o:
	a3 = m.G31
	I = base.B2i32(d == a3)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, u, a5)
	a = m.M
	if j == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	g = j
	goto f
K:
	aZ = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aZ
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, O, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	c = 394
	goto a
q:
	P = Fn4410(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 394
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	R = b + 4
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	v = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	if v != bd {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(p+T)))
	if U == 0 {
		goto r
	}
	bg = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, R, -2147483646, 0)
	a = m.M
	e = bg
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	w = 397
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = m.Env.PyObject_VectorcallMethod(m, bj, b, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		ab = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
V:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if k == 0 {
		c = w
		goto a
	}
	ad = Fn4677(m, l0, k, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if ad == 1 {
		goto W
	}
	if ad != 0 {
		c = w
		goto a
	}
	goto b
r:
	bh = m.Env.PyObject_VectorcallDict(m, p, R, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto T
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if be&8 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bf
	goto S
W:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = al + 1
Y:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	i = z
	l = y
	ap = b
	aq = 1
	goto E
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn4407(m, aR+96811, 507, aR+2647)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+123345, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[65])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[65]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+932916+ak<<2)+2444))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	q = Fn4676(m, bb, ba+2782, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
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
	a1 = Fn4667(m, l3, R, b+64, b+96, l2, n, a0+97798)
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
	aW = Fn4667(m, l3, R, b+64, b+96, l2, n, aV+97798)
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
	Fn4407(m, av+96811, 507, av+2647)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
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
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bq, b, e, br, bs, ai, bt, bu, bv, bw, K, h, bx, aj, L int32
	var ak, N, al, by, u, v, w, i, am, an, bz, bA, x, ao, ap, aq int32
	var ar, as, at, bB, B, au, av, O, P, Q, aw, ax, R, k, S, l int32
	var ay, C, az, aA, aB, aC, aD, aE, aF, n, T, o, g, U, aG, p int32
	var aH, q, aI, f, c, aJ, bC, V, bD, y, aK, aL, bE, bF, bG, aM int32
	var d, bH, bI, bJ, bK, aN, bL, aO, W, aP, X, Y, aQ, aR, Z, aS int32
	var bM, z, aT, aa, ab, aU, bN, aV, ac, r, bO, bP, bQ, D, ad, aW int32
	var ae, aX, bR, aY, af, aZ, bS, a0, A, ag, bT, E, a1, a2, bU, bV int32
	var F, a3, a4, a5, a6, a7, a8, ah, a9, bW, bX, ba, bY, j, bb, G int32
	var bc, bd, be, bf, bg, bh, s, H, bi, bj, I, bk, bl, J, bm, bn int32
	var bZ, bo, b0, bp int32
	_ = bV
	t = 0
	bq = m.G0
	b = bq - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch br {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bp = t
	}
H:
	m.G0 = b + 32
	return bp
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = b0
	goto H
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5766(m, l0)
	a = m.M
	goto w
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto a
	}
	bo = m.G1
	Fn5908(m)
	a = m.M
	Fn5753(m, bo+95476, s, bo+1449)
	a = m.M
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto I
	}
	aG = 0
	f = aG
	c = aG
j:
	aJ = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	bD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, V, bD)
	a = m.M
	if y == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		d = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	d = y
x:
	if c == d {
		E = 1
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+84))
	if -1 < bI {
		goto l
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bJ&64 == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if -1 < aN {
		goto y
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bL&64 == 0 {
		goto y
	}
	aO = 1
	if c == d {
		z = aO
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if W == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 1 <= aP {
		goto L
	}
	aT = 0
M:
	E = aT
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if g == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bU == f {
		goto A
	}
	bV = m.Env.PyException_SetTraceback(m, g, f)
	a = m.M
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if F == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if E != 0 {
		goto N
	}
	j = 37
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = T
	if G == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if o == 0 {
		s = j
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		s = j
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		s = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = j
	goto b
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = S
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	if C == az {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	if l2 == aw {
		n = P
		T = O
		o = Q
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ax {
		R = l2
		k = P
		S = O
		l = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax + 1
	R = l2
	k = P
	S = O
	l = Q
	goto s
F:
	bs = m.G5
	if l2 == bs {
		goto O
	}
	ai = 35
	if l2 == 0 {
		s = ai
		goto b
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+78268)
	a = m.M
	s = ai
	goto b
O:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = bw
P:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto Q
	}
	bx = m.G5
	if h != bx {
		goto R
	}
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto P
	}
	L = 0
	u = L
	v = L
	w = L
S:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	x = m.Env.PyObject_VectorcallMethod(m, bA, b+8, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	if x == aq {
		n = u
		T = v
		o = w
		goto i
	}
	ar = Fn5906(m, l0, x, b+28)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if ar == 1 {
		goto U
	}
	if ar != 0 {
		n = u
		T = v
		o = w
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = bB
	k = u
	S = v
	l = w
	goto s
R:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
V:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
W:
	by = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = N
	v = h
	w = by
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
I:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
X:
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		f = 0
		c = p
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		f = q
		c = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	f = q
	c = p
	goto j
J:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto D
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aL, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	j = 38
	goto p
D:
	aM = Fn5756(m, V)
	a = m.M
	if aM != 0 {
		d = aM
		goto x
	}
	j = 38
	goto p
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
l:
	bT = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	E = bT
	goto k
y:
	if aN&67108864 == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aa {
		goto Z
	}
	ag = 0
E:
	E = ag
	goto k
c:
	aT = z
	goto M
K:
	Z = c
aa:
	if Z == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if aS != d {
		Z = aS
		goto aa
	}
	z = aO
	goto c
L:
	X = W + 16
	Y = aP + -1
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = base.B2i32(aQ == d)
	if aQ == d {
		z = aR
		goto c
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ac
	}
	z = aR
	goto c
ab:
	bM = m.G14
	z = base.B2i32(d == bM)
	goto c
Z:
	ab = d + 16
	aU = aa
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c == bN {
		goto ae
	}
	aV = aU + -1
	if aV != 0 {
		ab = ab + 4
		aU = aV
		goto ad
	}
	ac = 0
af:
	r = *(*int32)(unsafe.Add(a, uint32(d+16+ac<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	if -1 < bP {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if bQ&64 == 0 {
		goto d
	}
	D = 1
	if c == r {
		A = D
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ad == 0 {
		goto ag
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if aW < 1 {
		goto d
	}
	ae = ad + 16
	aX = aW
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bR == r {
		A = D
		goto e
	}
	aY = aX + -1
	if aY == 0 {
		goto d
	}
	ae = ae + 4
	aX = aY
	goto ah
ae:
	ag = 1
	goto E
e:
	ag = A
	goto E
ai:
	A = 0
	goto e
d:
	a0 = ac + 1
	if a0 != aa {
		ac = a0
		goto af
	}
	goto ai
ag:
	af = c
aj:
	if af == 0 {
		goto ak
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if aZ != r {
		af = aZ
		goto aj
	}
	A = D
	goto e
ak:
	bS = m.G14
	if r == bS {
		A = D
		goto e
	}
	goto d
N:
	a9 = m.G1
	Fn5753(m, a9+95380, 37, a9+1449)
	a = m.M
	Fn5907(m, l1, b+16, b+20, b+24)
	a = m.M
	bW = m.G63
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ba = 0
	bY = m.G5
	Fn5787(m, bX, ba, ba, bY)
	a = m.M
	j = 39
	goto p
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bq, b, e, br, bs, ai, bt, bu, bv, bw, K, h, bx, aj, L int32
	var ak, N, al, by, u, v, w, i, am, an, bz, bA, x, ao, ap, aq int32
	var ar, as, at, bB, B, au, av, O, P, Q, aw, ax, R, k, S, l int32
	var ay, C, az, aA, aB, aC, aD, aE, aF, n, T, o, g, U, aG, p int32
	var aH, q, aI, f, c, aJ, bC, V, bD, y, aK, aL, bE, bF, bG, aM int32
	var d, bH, bI, bJ, bK, aN, bL, aO, W, aP, X, Y, aQ, aR, Z, aS int32
	var bM, z, aT, aa, ab, aU, bN, aV, ac, r, bO, bP, bQ, D, ad, aW int32
	var ae, aX, bR, aY, af, aZ, bS, a0, A, ag, bT, E, a1, a2, bU, bV int32
	var F, a3, a4, a5, a6, a7, a8, ah, a9, bW, bX, ba, bY, j, bb, G int32
	var bc, bd, be, bf, bg, bh, s, H, bi, bj, I, bk, bl, J, bm, bn int32
	var bZ, bo, b0, bp int32
	_ = bV
	t = 0
	bq = m.G0
	b = bq - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch br {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bp = t
	}
H:
	m.G0 = b + 32
	return bp
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = b0
	goto H
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5766(m, l0)
	a = m.M
	goto w
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto a
	}
	bo = m.G1
	Fn5908(m)
	a = m.M
	Fn5753(m, bo+95476, s, bo+1449)
	a = m.M
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto I
	}
	aG = 0
	f = aG
	c = aG
j:
	aJ = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	bD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, V, bD)
	a = m.M
	if y == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		d = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	d = y
x:
	if c == d {
		E = 1
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+84))
	if -1 < bI {
		goto l
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bJ&64 == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if -1 < aN {
		goto y
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bL&64 == 0 {
		goto y
	}
	aO = 1
	if c == d {
		z = aO
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if W == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 1 <= aP {
		goto L
	}
	aT = 0
M:
	E = aT
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if g == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bU == f {
		goto A
	}
	bV = m.Env.PyException_SetTraceback(m, g, f)
	a = m.M
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if F == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if E != 0 {
		goto N
	}
	j = 133
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = T
	if G == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if o == 0 {
		s = j
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		s = j
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		s = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = j
	goto b
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = S
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	if C == az {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	if l2 == aw {
		n = P
		T = O
		o = Q
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ax {
		R = l2
		k = P
		S = O
		l = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax + 1
	R = l2
	k = P
	S = O
	l = Q
	goto s
F:
	bs = m.G5
	if l2 == bs {
		goto O
	}
	ai = 131
	if l2 == 0 {
		s = ai
		goto b
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+78268)
	a = m.M
	s = ai
	goto b
O:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = bw
P:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto Q
	}
	bx = m.G5
	if h != bx {
		goto R
	}
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto P
	}
	L = 0
	u = L
	v = L
	w = L
S:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	x = m.Env.PyObject_VectorcallMethod(m, bA, b+8, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	if x == aq {
		n = u
		T = v
		o = w
		goto i
	}
	ar = Fn5906(m, l0, x, b+28)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if ar == 1 {
		goto U
	}
	if ar != 0 {
		n = u
		T = v
		o = w
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = bB
	k = u
	S = v
	l = w
	goto s
R:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
V:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
W:
	by = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = N
	v = h
	w = by
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
I:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
X:
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		f = 0
		c = p
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		f = q
		c = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	f = q
	c = p
	goto j
J:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto D
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aL, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	j = 134
	goto p
D:
	aM = Fn5756(m, V)
	a = m.M
	if aM != 0 {
		d = aM
		goto x
	}
	j = 134
	goto p
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
l:
	bT = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	E = bT
	goto k
y:
	if aN&67108864 == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aa {
		goto Z
	}
	ag = 0
E:
	E = ag
	goto k
c:
	aT = z
	goto M
K:
	Z = c
aa:
	if Z == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if aS != d {
		Z = aS
		goto aa
	}
	z = aO
	goto c
L:
	X = W + 16
	Y = aP + -1
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = base.B2i32(aQ == d)
	if aQ == d {
		z = aR
		goto c
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ac
	}
	z = aR
	goto c
ab:
	bM = m.G14
	z = base.B2i32(d == bM)
	goto c
Z:
	ab = d + 16
	aU = aa
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c == bN {
		goto ae
	}
	aV = aU + -1
	if aV != 0 {
		ab = ab + 4
		aU = aV
		goto ad
	}
	ac = 0
af:
	r = *(*int32)(unsafe.Add(a, uint32(d+16+ac<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	if -1 < bP {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if bQ&64 == 0 {
		goto d
	}
	D = 1
	if c == r {
		A = D
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ad == 0 {
		goto ag
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if aW < 1 {
		goto d
	}
	ae = ad + 16
	aX = aW
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bR == r {
		A = D
		goto e
	}
	aY = aX + -1
	if aY == 0 {
		goto d
	}
	ae = ae + 4
	aX = aY
	goto ah
ae:
	ag = 1
	goto E
e:
	ag = A
	goto E
ai:
	A = 0
	goto e
d:
	a0 = ac + 1
	if a0 != aa {
		ac = a0
		goto af
	}
	goto ai
ag:
	af = c
aj:
	if af == 0 {
		goto ak
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if aZ != r {
		af = aZ
		goto aj
	}
	A = D
	goto e
ak:
	bS = m.G14
	if r == bS {
		A = D
		goto e
	}
	goto d
N:
	a9 = m.G1
	Fn5753(m, a9+95439, 133, a9+1449)
	a = m.M
	Fn5907(m, l1, b+16, b+20, b+24)
	a = m.M
	bW = m.G63
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ba = 0
	bY = m.G5
	Fn5787(m, bX, ba, ba, bY)
	a = m.M
	j = 135
	goto p
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+123345, b)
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
	Fn6074(m, aT+97269, 216, aT+1687)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+943716+am<<2)+956))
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	p = Fn6209(m, bd, bc+3837, be, c, bf, bg, bh)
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
	a3 = Fn6186(m, l3, T, b+64, J, b+96, l2, l, a2+97798, J)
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
	aY = Fn6186(m, l3, T, b+64, E, b+96, l2, l, aX+97798, E)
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
	Fn6074(m, ax+97269, 216, ax+1687)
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
func Fn6499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, y, z, A, aR, aS, aT, B, C, aU, aV, o, D, aW, n int32
	var E, aX, aY, aZ, v, F, G, c, H, i, I, j, J, k, K, L int32
	var f, N, O, P, a0, Q, a1, R, a2, p, a3, a4, a5, S, a6, T int32
	var q, U, a7, V, a8, W, a9, ba, d, r, X, bb, Y, bc, Z, bd int32
	var be, e, bf, aa, bg, ab, bh, bi, l, ac, ad, bj, bk, s, ae, af int32
	var ag, ah, ai, aj, ak, al, bl, am, bm, an, bn, bo, g, ao, ap, aq int32
	var bp, bq, ar, as, w, at, au, av, aw, ax, ay, x, az, aA, aB, aC int32
	var aD, aE, aF, aG, h, aH, t, aI, aJ, aK, aL, aM, aN, aO, aP, u int32
	_, _ = aZ, a5
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	if l3 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto g
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if aR&4 == z {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	B = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	n = B
c:
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 98671
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, E+123879, b+32)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b:
	S = m.G1
	Fn6319(m, S+98189, 167, S+2770)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
h:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		u = t
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = t
	goto d
a:
	aH = m.G1
	Fn6319(m, aH+98189, h, aH+2770)
	a = m.M
	t = 0
	goto h
l:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if T < 0 {
		goto v
	}
	if 1073741823 < q {
		goto m
	}
	U = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[85])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto w
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a9
x:
	r = 175
	if d == 0 {
		h = r
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
y:
	bb = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Z == 0 {
		goto z
	}
	bd = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	e = bd
A:
	if e == 0 {
		goto n
	}
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == 0 {
		goto B
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	l = bh
C:
	if l == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if s == 0 {
		h = r
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if an == 0 {
		goto D
	}
	bn = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = bn
E:
	ao = 176
	if g == 0 {
		h = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
F:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ar = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto e
	}
	w = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		au = w
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto e
	}
	au = at
G:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if ar == 0 {
		h = ao
		goto a
	}
	t = ar
	goto h
H:
	a6 = m.Env.PyObject_SetAttr(m, c, Q, f)
	a = m.M
	T = a6
	goto l
g:
	if l2 != 4 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
J:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
K:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
L:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
M:
	L = 174
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		h = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	a0 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[84])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if R == 0 {
		goto H
	}
	a2 = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, f)
	a = m.M
	T = a2
	goto l
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aU = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if aU == C {
		goto b
	}
	aV = m.Env.PyDict_Next(m, l3, b+52, b+56, int32(0))
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aV != 1 {
		n = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		n = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = aW
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, p+123345, b)
	a = m.M
	goto b
t:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	h = aG
	goto a
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto f
	}
	x = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		aA = x
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto f
	}
	aA = az
Q:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if e == 0 {
		h = r
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		h = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 175
	if aD != 0 {
		h = aE
		goto a
	}
	aF = e
	aG = aE
	goto t
v:
	if 1073741823 < q {
		h = L
		goto a
	}
	aw = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	ax = 174
	if aw == 0 {
		aF = f
		aG = ax
		goto t
	}
	h = ax
	goto a
w:
	ba = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = ba
	goto x
z:
	be = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	e = be
	goto A
B:
	bi = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	l = bi
	goto C
D:
	bo = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = bo
	goto E
}
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aP, b, aQ, G, H, R, aR, aS, i, v, aT, aU, aV, w, S int32
	var l, T, aW, I, aX, r, U, x, aY, aZ, a0, V, W, X, a1, a2 int32
	var a3, Y, g, a4, a5, J, K, Z, aa, ab, ac, s, ad, n, ae, o int32
	var af, ag, ah, ai, aj, a6, a7, d, ak, al, a8, am, a9, an, ba, bb int32
	var h, bc, ao, bd, ap, be, bf, c, aq, ar, L, bg, as, at, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, y, bs, z, N, au, e, bt int32
	var bu, bv, f, av, O, bw, bx, by, aw, P, bz, bA, ax, ay, az, aA int32
	var A, aB, aC, aD, aE, t, B, C, aF, aG, D, E, aH, aI, p, q int32
	var aJ, j, k, aK, aL, F, aM, aN, aO, u int32
	var bB int64
	_, _ = aV, a0
	Q = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aQ = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == Q {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 33547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+123345, b)
	a = m.M
a:
	aO = m.G1
	Fn9775(m, aO+33528, 28, aO+1658)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
d:
	if j == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		u = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		u = k
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		u = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = k
	goto c
b:
	aJ = m.G1
	Fn9775(m, aJ+33528, q, aJ+1658)
	a = m.M
	j = p
	k = 0
	goto d
f:
	p = 0
	q = 30
	goto b
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G43
	if a4 == a5 {
		goto x
	}
	s = g
	ad = b + 68
	n = 0
	ae = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	o = Fn9774(m, s, ad, ae)
	a = m.M
	if n == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if o == 0 {
		goto f
	}
	aj = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[94])))
	d = m.Env.PyUnicode_Join(m, a7, o)
	a = m.M
	if d != 0 {
		goto z
	}
	t = o
	B = 30
	C = aj
n:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if C == 0 {
		p = d
		q = B
		goto b
	}
	D = B
	E = C
A:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		p = d
		q = D
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		p = d
		q = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = d
	q = D
	goto b
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto C
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Y = Fn9781(m, I)
	a = m.M
	if Y == 0 {
		goto f
	}
	g = Y
	goto g
D:
	if i == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	T = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if r == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	g = r
	goto g
k:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	l = w
	goto i
l:
	aR = m.G1
	aS = Fn9815(m, l3, l1+l2<<2, b+64, b+60, l2, G, aR+33547)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto D
	}
	if l2 != 0 {
		l = i
		goto i
	}
	if i != 0 {
		l = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 33547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+123345, b+32)
	a = m.M
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto l
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
G:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
H:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	s = J
	ad = b + 64
	n = K
	ae = 2
	goto y
z:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a8 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[95])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if an == 0 {
		goto I
	}
	ba = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l, am)
	a = m.M
	h = ba
J:
	if h != 0 {
		goto K
	}
	p = d
	q = 31
	goto b
I:
	bb = m.Env.PyObject_GetAttr(m, l, am)
	a = m.M
	h = bb
	goto J
K:
	bc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[96])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ap == 0 {
		goto L
	}
	be = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	c = be
M:
	if c != 0 {
		goto N
	}
	D = 31
	E = h
	goto A
L:
	bf = m.Env.PyObject_GetAttr(m, h, ao)
	a = m.M
	c = bf
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G17
	if L != bg {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto P
	}
	e = c
j:
	bt = m.G5
	if d != bt {
		f = d
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[97])))
	f = bv
Q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
R:
	O = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = 25
	ay = 2
	az = 7
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = Fn9818(m, b+64, 5, bz+bA+3, aw<<(uint(ax)%32)>>(uint(P)%32)+int32(uint32(aw)>>(uint(ay)%32))&az|(aA<<(uint(ax)%32)>>(uint(P)%32)+int32(uint32(aA)>>(uint(ay)%32))&az))
	a = m.M
	if A != 0 {
		goto S
	}
	t = f
	B = P
	C = e
	goto n
s:
	if 1073741823 < N {
		e = z
		goto j
	}
	au = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto j
O:
	bh = m.G36
	if L != bh {
		goto T
	}
	bi = m.G36
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = bk
t:
	if y != 0 {
		goto U
	}
	t = c
	B = 31
	C = aj
	goto n
P:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	z = c
	N = at
	goto s
T:
	bl = m.G35
	if L == bl {
		bm = m.G35
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		y = bo
		goto t
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	y = br
	goto t
U:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y
	N = bs
	goto s
S:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		j = d
		k = A
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		j = d
		k = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = d
	k = A
	goto d
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, x, aO, y, z, L, A, N, B, O, C, P, aP, aQ, Q int32
	var aR, R, aS, S, g, aT, D, aU, E, aV, k, T, F, G, U, H int32
	var V, I, W, aW, X, aX, aY, aZ, a0, h, a1, Y, Z, a2, a3, a4 int32
	var d, a5, aa, ab, ac, ad, a6, a7, c, ae, af, l, a8, a9, ba, bb int32
	var ag, ah, ai, aj, e, J, ak, bc, bd, n, al, am, an, ao, ap, aq int32
	var ar, as, at, i, au, f, o, av, aw, p, ax, ay, q, az, aA, r int32
	var aB, aC, K, s, be, bf, bg, t, aD, aE, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, aL, j int32
	var aM, bh, bi int64
	_, _, _ = a1, a4, bg
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	x = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	bh = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77745
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	Y = h + 6331
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto D
	}
	Z = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aL = m.G1
	Fn10781(m, aL+77699, 393, aL+933)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+123345, b+32)
	a = m.M
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		j = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		j = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = f
	goto d
a:
	au = m.G1
	Fn10781(m, au+77699, i, au+933)
	a = m.M
	f = 0
	goto k
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		i = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
	goto a
e:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if n != 0 {
		goto H
	}
	i = 395
	goto a
b:
	a5 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d == a5 {
		e = ab
		J = aa
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
I:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = 394
	if c == 0 {
		i = l
		goto a
	}
	a8 = m.G31
	if c == a8 {
		goto w
	}
	a9 = m.G30
	if c == a9 {
		goto w
	}
	ba = m.G5
	if c != ba {
		goto J
	}
w:
	bb = m.G31
	ah = base.B2i32(c == bb)
K:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ah != 0 {
		goto e
	}
	e = ab
	J = aa
	goto o
p:
	switch l2 + -3 {
	case 0:
		F = 0
		goto y
	case 1:
		goto L
	default:
		goto A
	}
q:
	aP = m.G1
	aQ = Fn10947(m, l3, l1+l2<<2, b+64, b+96, l2, y, aP+77745)
	a = m.M
	if aQ < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto M
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto N
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
M:
	if 2 < uint32(l2) {
		d = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT != 0 {
		goto O
	}
	K = l2
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto t
O:
	D = l2 + 1
	if D == 3 {
		d = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		K = D
		goto j
	}
	E = l2 + 2
	if E == 3 {
		d = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aV == 0 {
		K = E
		goto j
	}
	d = g
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if F != 0 {
		d = F
		goto b
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto W
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
W:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = aZ
	J = a0
	goto o
L:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	F = k
	goto y
B:
	Y = h + 7301
	goto C
D:
	Z = 3
	goto E
J:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ag < 0 {
		goto F
	}
	ah = ag
	goto K
H:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	bg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46127
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a0 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = h + 6331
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
	a3 = m.Env.PyErr_Format(m, a2, h+123345, b)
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
	Fn10781(m, aP+46081, 491, aP+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 46127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+123345, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[110])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[111])))
	if ag < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a4 != 36 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[111]))) = ai
	e = *(*int32)(unsafe.Add(a, uint32(ah+978324+ai<<2)+2972))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	q = Fn10980(m, a8, a7+6698, a9, c, ba, bb, bc)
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
	aU = Fn10947(m, l3, l1+l2<<2, b+64, b+96, l2, C, aT+46127)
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
	l = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[109])))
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
	o = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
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
	ad = h + 7301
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
	Fn10781(m, at+46081, 491, at+933)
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
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+123345, b)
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
	Fn10781(m, aR+46367, 587, aR+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[120])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 36 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[121]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+978324+ak<<2)+3044))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	p = Fn10980(m, bb, ba+6700, bc, c, bd, be, bf)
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
	a1 = Fn10947(m, l3, R, b+64, b+96, l2, l, a0+46413)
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
	aW = Fn10947(m, l3, R, b+64, b+96, l2, l, aV+46413)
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
	Fn10781(m, av+46367, 587, av+933)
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
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, x, aO, y, z, L, A, N, B, O, C, P, aP, aQ, Q int32
	var aR, R, aS, S, g, aT, D, aU, E, aV, k, T, F, G, U, H int32
	var V, I, W, aW, X, aX, aY, aZ, a0, h, a1, Y, Z, a2, a3, a4 int32
	var d, a5, aa, ab, ac, ad, a6, a7, c, ae, af, l, a8, a9, ba, bb int32
	var ag, ah, ai, aj, e, J, ak, bc, bd, n, al, am, an, ao, ap, aq int32
	var ar, as, at, i, au, f, o, av, aw, p, ax, ay, q, az, aA, r int32
	var aB, aC, K, s, be, bf, bg, t, aD, aE, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, aL, j int32
	var aM, bh, bi int64
	_, _, _ = a1, a4, bg
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	x = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	bh = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77682
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	Y = h + 6331
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto D
	}
	Z = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aL = m.G1
	Fn10781(m, aL+77636, 674, aL+933)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+123345, b+32)
	a = m.M
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		j = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		j = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = f
	goto d
a:
	au = m.G1
	Fn10781(m, au+77636, i, au+933)
	a = m.M
	f = 0
	goto k
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		i = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
	goto a
e:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if n != 0 {
		goto H
	}
	i = 676
	goto a
b:
	a5 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d == a5 {
		e = ab
		J = aa
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
I:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = 675
	if c == 0 {
		i = l
		goto a
	}
	a8 = m.G31
	if c == a8 {
		goto w
	}
	a9 = m.G30
	if c == a9 {
		goto w
	}
	ba = m.G5
	if c != ba {
		goto J
	}
w:
	bb = m.G31
	ah = base.B2i32(c == bb)
K:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ah != 0 {
		goto e
	}
	e = ab
	J = aa
	goto o
p:
	switch l2 + -3 {
	case 0:
		F = 0
		goto y
	case 1:
		goto L
	default:
		goto A
	}
q:
	aP = m.G1
	aQ = Fn10947(m, l3, l1+l2<<2, b+64, b+96, l2, y, aP+77682)
	a = m.M
	if aQ < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto M
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto N
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
M:
	if 2 < uint32(l2) {
		d = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT != 0 {
		goto O
	}
	K = l2
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto t
O:
	D = l2 + 1
	if D == 3 {
		d = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		K = D
		goto j
	}
	E = l2 + 2
	if E == 3 {
		d = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aV == 0 {
		K = E
		goto j
	}
	d = g
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if F != 0 {
		d = F
		goto b
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto W
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
W:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = aZ
	J = a0
	goto o
L:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	F = k
	goto y
B:
	Y = h + 7301
	goto C
D:
	Z = 3
	goto E
J:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ag < 0 {
		goto F
	}
	ah = ag
	goto K
H:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn11478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, E, F, Q, G, aR, aS, j, u, aT, aU, aV, v int32
	var R, i, aW, S, aX, T, aY, w, aZ, a0, a1, U, V, a2, g, p int32
	var a3, W, a4, X, a5, a6, c, Y, Z, aa, H, a7, ab, ac, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, x, ad, bj, I, y, ae, e int32
	var bk, af, bl, ag, bm, bn, d, ah, J, bo, ai, aj, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, z, bA, K, A, ak, f, B, bB, bC int32
	var bD, al, bE, bF, am, an, ao, ap, aq, ar, as, at, L, bG, h, C int32
	var au, av, bH, aw, ax, ay, k, N, q, r, O, az, bI, aA, aB, aC int32
	var bJ, aD, aE, aF, aG, aH, aI, bK, bL, bM, aJ, aK, l, n, o, aL int32
	var s, D, aM, aN, aO, t int32
	var bN int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == P {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+123345, b)
	a = m.M
a:
	aO = m.G1
	Fn11333(m, aO+105580, 128, aO+1119)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
k:
	p = 0
	if g == p {
		l = p
		n = p
		o = p
		goto b
	}
	a3 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if X == 0 {
		goto w
	}
	a5 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = a5
x:
	if c != 0 {
		goto y
	}
	Y = 0
	l = Y
	n = Y
	o = g
b:
	Fn11306(m, o)
	a = m.M
	Fn11306(m, l)
	a = m.M
	Fn11306(m, n)
	a = m.M
	aL = m.G1
	Fn11333(m, aL+105580, 129, aL+1119)
	a = m.M
	s = p
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		t = s
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		t = s
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = s
	goto c
A:
	a2 = m.Env.PyObject_GetAttr(m, i, S)
	a = m.M
	g = a2
	goto k
B:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[128])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto A
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, S)
	a = m.M
	g = aY
	goto k
i:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	i = v
	goto e
j:
	G = 0
	aR = m.G1
	aS = Fn11460(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, aR+106629, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < G {
		goto B
	}
	if l2 != 0 {
		i = j
		goto e
	}
	if j != 0 {
		i = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+123345, b+32)
	a = m.M
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto j
w:
	a6 = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = a6
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if H != a7 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto F
	}
	e = c
f:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[129])))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ag == 0 {
		goto G
	}
	bm = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, i, af)
	a = m.M
	d = bm
H:
	if d != 0 {
		goto I
	}
	ah = 0
	l = ah
	n = ah
	o = e
	goto b
m:
	if 1073741823 < I {
		e = y
		goto f
	}
	ae = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		e = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = y
	goto f
E:
	a8 = m.G36
	if H != a8 {
		goto J
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = bb
n:
	if x != 0 {
		goto K
	}
	ad = 0
	l = c
	n = ad
	o = ad
	goto b
F:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	I = ac
	y = c
	goto m
J:
	bc = m.G35
	if H == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		x = bf
		goto n
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[130])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	x = bi
	goto n
K:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bj
	y = x
	goto m
G:
	bn = m.Env.PyObject_GetAttr(m, i, af)
	a = m.M
	d = bn
	goto H
I:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if J != bo {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto M
	}
	f = d
g:
	B = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bE + bF + 3
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	as = an<<(uint(ao)%32)>>(uint(ap)%32) + int32(uint32(an)>>(uint(aq)%32))&ar | (al<<(uint(ao)%32)>>(uint(ap)%32) + int32(uint32(al)>>(uint(aq)%32))&ar)
	at = 4
	if as < at {
		goto N
	}
	L = at
O:
	bG = *(*int32)(unsafe.Add(a, uint32(B+531968+L<<2)))
	h = m.Env.PyUnicode_New(m, am, bG)
	a = m.M
	if h == 0 {
		goto d
	}
	C = L >> 1
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if au&32 == 0 {
		goto P
	}
	if au&64 != 0 {
		goto Q
	}
	av = 28
R:
	aw = h + av
S:
	ax = int32(base.Ui32(int32(2147483647)) >> (uint(C) % 32))
	if ax < am {
		goto o
	}
	ay = 0
	k = ay
	N = ay
T:
	q = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		aD = k
		goto U
	}
	if ax-r < k {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if O&32 == 0 {
		goto V
	}
	if O&64 != 0 {
		goto W
	}
	az = 28
X:
	aA = q + az
Y:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(C)%32) {
		goto Z
	}
	aB = r << (uint(C) % 32)
	if aB == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aw)+int64(k<<(uint(C)%32))), aA, aB)
h:
	aD = r + k
U:
	aE = N + 4
	if aE != 20 {
		k = aD
		N = aE
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	s = h
	goto z
r:
	if 1073741823 < K {
		f = A
		goto g
	}
	ak = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		f = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = A
	goto g
L:
	bp = m.G36
	if J != bp {
		goto aa
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bs
s:
	if z != 0 {
		goto ab
	}
	l = d
	n = 0
	o = e
	goto b
M:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	K = aj
	A = d
	goto r
aa:
	bt = m.G35
	if J == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bw
		goto s
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[130])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	z = bz
	goto s
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bA
	A = z
	goto r
d:
	l = 0
	n = f
	o = e
	goto b
N:
	L = as
	goto O
P:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aw = bH
	goto S
Q:
	av = 20
	goto R
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
o:
	bK = m.G1
	bL = m.G44
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+63051)
	a = m.M
	goto t
V:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aA = bI
	goto Y
W:
	az = 20
	goto X
Z:
	aC = 0
	bJ = m.Env.PyUnicode_CopyCharacters(m, h, k, q, aC, r)
	a = m.M
	if bJ < aC {
		goto t
	}
	goto h
	goto h
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+123345, b)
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
	Fn11527(m, aT+97230, 72, aT+1262)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+985124+am<<2)+736))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	p = Fn11638(m, bd, bc+7134, be, c, bf, bg, bh)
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
	a3 = Fn11628(m, l3, T, b+64, J, b+96, l2, l, a2+97798, J)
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
	aY = Fn11628(m, l3, T, b+64, E, b+96, l2, l, aX+97798, E)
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
	Fn11527(m, ax+97230, 72, ax+1262)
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
func Fn11865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, a2, B, C, R, D, a3, a4, j, E, S, F, T, k int32
	var a5, U, V, a6, a7, a8, W, X, G, Y, w, H, o, p, Z, a9 int32
	var aa, ba, I, bb, q, ab, ac, bc, bd, be, bf, bg, ad, e, bh, ae int32
	var bi, af, bj, bk, g, x, ag, bl, bm, J, K, ah, ai, aj, ak, al int32
	var r, l, am, L, an, ao, ap, aq, ar, bn, bo, as, bp, at, bq, h int32
	var au, br, N, bs, s, av, aw, bt, bu, bv, ax, bw, ay, az, aA, f int32
	var bx, aB, by, aC, bz, bA, i, y, aD, bB, bC, O, P, aE, aF, aG int32
	var aH, t, aI, n, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, d, aV, z, u, aW, aX, A, aY, aZ, a0, v int32
	var bD int64
	_ = a8
	Q = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	a2 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	if l3 == Q {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B <= -1 {
		goto b
	}
	if B == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 57741
	a5 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	if -1 < l2 {
		goto A
	}
	U = k + 7301
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = k + 30434
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+123345, b)
	a = m.M
b:
	a0 = m.G1
	Fn11698(m, a0+57727, 37, a0+1714)
	a = m.M
	v = 0
c:
	m.G0 = b + 32
	return v
k:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
E:
	a9 = m.G5
	if p != a9 {
		h = p
		goto l
	}
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if q == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	e = q
m:
	bh = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[149])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if af == 0 {
		goto G
	}
	bj = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bj
H:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto I
	}
	if 1073741823 < x {
		goto n
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G43
	if bl == bm {
		goto J
	}
	al = b + 28
	r = g
	l = 0
	am = -2147483648
K:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	an = Fn11686(m, r, al, am, L)
	a = m.M
	if l == L {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bn = m.G5
	if an != 0 {
		goto L
	}
	c = 40
	d = bn
a:
	aV = m.G1
	Fn11698(m, aV+57727, c, aV+1714)
	a = m.M
	z = d
	u = 0
M:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		v = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		v = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = u
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = o
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
	o = w
	goto d
N:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= Y {
		o = G
		goto d
	}
	w = G
	H = Y
	goto f
O:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto P
	case 1:
		goto N
	default:
		goto z
	}
j:
	D = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, l1+l2<<2, b+24, D, b+20, l2, B, a3+57741, D)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a4 < D {
		goto O
	}
	if j != 0 {
		p = j
		goto k
	}
	E = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if S < 1073741824 {
		w = E
		H = S
		goto f
	}
	o = E
	goto d
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	goto j
P:
	F = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if T < 1073741824 {
		w = F
		H = T
		goto f
	}
	o = F
	goto d
A:
	U = k + 6331
	goto B
C:
	V = k + 123923
	goto D
q:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	c = aS
	d = aT
	goto a
g:
	bx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[147])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aC == 0 {
		goto R
	}
	bz = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	i = bz
S:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto T
	}
	if 1073741823 < y {
		goto r
	}
	aD = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G43
	if bB == bC {
		goto U
	}
	t = i
	aI = b + 28
	n = 0
	aJ = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aK = 0
	aL = Fn11686(m, t, aI, aJ, aK)
	a = m.M
	if n == aK {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if aL != 0 {
		z = h
		u = aL
		goto M
	}
	c = 41
	d = h
	goto a
I:
	bw = m.G5
	if x <= 1073741823 {
		goto W
	}
	c = 40
	d = bw
	goto a
l:
	au = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[146])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, br, N, bs)
	a = m.M
	if s == 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	f = s
	goto g
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto t
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.G5
	bf = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if bf != 0 {
		goto Y
	}
	c = 40
	d = be
	goto a
t:
	bg = m.G5
	ad = Fn11701(m, I)
	a = m.M
	if ad != 0 {
		e = ad
		goto m
	}
	c = 40
	d = bg
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bk = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bk
	goto H
J:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	al = b + 24
	r = J
	l = K
	am = 1
	goto K
L:
	bo = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < as {
		goto v
	}
	bp = m.G5
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = at
	if at != 0 {
		goto v
	}
	bq = m.G5
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
v:
	h = an
	goto l
X:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto w
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aw, bu)
	a = m.M
	if bv != 0 {
		goto ab
	}
	c = 41
	d = h
	goto a
w:
	ax = Fn11701(m, N)
	a = m.M
	if ax != 0 {
		f = ax
		goto g
	}
	c = 41
	d = h
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
W:
	ay = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	az = m.G5
	aA = 40
	if ay != 0 {
		c = aA
		d = az
		goto a
	}
	aS = aA
	aT = az
	aU = e
	goto q
R:
	bA = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	i = bA
	goto S
T:
	if y <= 1073741823 {
		goto ac
	}
	c = 41
	d = h
	goto a
U:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	t = O
	aI = b + 24
	n = P
	aJ = 2
	goto V
ac:
	aQ = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 41
	if aQ != 0 {
		c = aR
		d = h
		goto a
	}
	aS = aR
	aT = h
	aU = f
	goto q
}
func Fn11924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, A, aX, l, T, B, U, C, V, D, W, E, X, F, aY int32
	var aZ, G, Y, H, Z, I, aa, J, ab, n, a0, a1, a2, K, a3, a4 int32
	var ac, ad, L, ae, N, a5, af, ag, O, g, h, a6, a7, a8, a9, ah int32
	var ai, aj, o, P, Q, R, S, ak, ba, al, am, c, bb, bc, an, ao int32
	var ap, aq, d, ar, as, at, au, bd, p, be, bf, av, bg, q, aw, ax int32
	var i, ay, az, aA, aB, aC, aD, e, r, aE, aF, s, aG, aH, t, aI int32
	var aJ, u, aK, aL, j, v, bh, bi, bj, w, aM, aN, x, aO, aP, y int32
	var aQ, aR, z, aS, aT, aU, k int32
	var aV, bk, bl, f int64
	_, _, _ = a2, bb, bj
	aW = m.G0
	b = aW - 112
	m.G0 = b
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	A = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 14042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aU = m.G1
	Fn11698(m, aU+14000, 497, aU+1714)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+123345, b+32)
	a = m.M
	goto b
x:
	j = h + 2
	goto a
y:
	j = h + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[153])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[154])))
	if ak < 1 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ba != 56 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[154]))) = am
	c = *(*int32)(unsafe.Add(a, uint32(al+985988+am<<2)+2240))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	bb = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bd = m.G2
	p = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	q = Fn11910(m, be, bd+7246, bf, d, av, av, bg)
	a = m.M
	if q == 0 {
		i = d
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		e = q
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		aC = d
		aD = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		k = e
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		O = l2
		goto E
	}
	L = b + 96 + l2<<2
	ae = ad
	N = l2
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto F
	}
	O = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + O<<2
	h = O
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 == 0 {
		j = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a7 != 0 {
		goto H
	}
	j = h + 1
	goto a
u:
	K = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, T, b+64, K, b+96, l2, l, a3+14042, K)
	a = m.M
	if a4 < K {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = 0
	aY = m.G1
	aZ = Fn11866(m, l3, T, b+64, F, b+96, l2, l, aY+14042, F)
	a = m.M
	if aZ < F {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a8 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a9 == 0 {
		goto y
	}
	ah = 4
	ai = h + ah
	if ai != ah {
		g = g + 16
		h = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = aD
	goto f
j:
	ay = m.G1
	Fn11698(m, ay+14000, 497, ay+1714)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		e = 0
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	aB = 0
	if aA != 0 {
		e = aB
		goto f
	}
	aC = i
	aD = aB
	goto s
r:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		d = an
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
func Fn11962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aO, b, e, J, A, B, K, C, L, aP, aQ, N, aR, O, aS int32
	var P, n, aT, D, aU, E, Q, F, R, aV, S, aW, T, o, aX, aY int32
	var aZ, p, U, q, V, a0, a1, a2, W, a3, c, a4, a5, d, X, Y int32
	var a6, a7, a8, Z, a9, ba, bb, G, bc, bd, be, bf, bg, bh, aa, ab int32
	var bi, bj, H, I, ac, ad, ae, af, h, i, ag, ah, ai, aj, ak, al int32
	var am, an, ao, f, g, ap, aq, ar, as, r, at, au, j, av, s, t int32
	var aw, ax, u, ay, az, v, aA, aB, aC, aD, aE, w, bk, bl, bm, x int32
	var aF, aG, y, aH, aI, z, aJ, aK, aL, aM, aN, k int32
	var bn, bo int64
	_, _, _ = aZ, a2, bm
	l = 0
	aO = m.G0
	b = aO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == l {
		k = l
		goto a
	}
	J = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	if l3 == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+123345, b+16)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aN = m.G1
	Fn11698(m, aN+317, 1062, aN+1714)
	a = m.M
	k = l
a:
	m.G0 = b + 112
	return k
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 357
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 30434
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+123345, b+48)
	a = m.M
	goto f
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if q != 0 {
		goto z
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 34034
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, V+76954, b)
	a = m.M
A:
	j = 1063
d:
	av = m.G1
	Fn11698(m, av+317, j, av+1714)
	a = m.M
	s = 0
B:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aC {
		k = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = s
	goto a
o:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	aV = m.G31
	S = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < S {
		goto E
	}
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(aW))) = S + 1
E:
	T = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	p = T
	goto c
p:
	aP = m.G1
	aQ = Fn11866(m, l3, l1+l2<<2, b+80, e, b+96, l2, A, aP+357, 1)
	a = m.M
	if aQ < 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N != 0 {
		n = N
		goto F
	}
	aR = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < O {
		goto G
	}
	aS = m.G31
	*(*int32)(unsafe.Add(a, uint32(aS))) = O + 1
G:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	n = P
F:
	if 1 < uint32(l2) {
		p = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		aE = l2
		goto s
	}
	D = l2 + 1
	if D == 2 {
		p = n
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		aE = D
		goto s
	}
	p = n
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto p
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto q
e:
	if c == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto m
	}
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
	r = 1064
	if f == 0 {
		j = r
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		j = r
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		j = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = r
	goto d
z:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		c = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c = a3
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		X = 0
		f = X
		g = X
		goto e
	}
	Y = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[161])))
	a8 = m.Env.PyDict_SetItem(m, d, a7, a5)
	a = m.M
	if !(Y <= a8) {
		f = d
		g = Y
		goto e
	}
	Z = 0
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	bb = m.Env.PyDict_SetItem(m, d, ba, p)
	a = m.M
	if !(Z <= bb) {
		f = d
		g = Z
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(G)+84))
	bd = m.G28
	if G == bd {
		goto t
	}
	if bc&536870912 != 0 {
		goto t
	}
	be = m.G28
	bf = m.Env.PyType_IsSubtype(m, G, be)
	a = m.M
	if bf == 0 {
		goto K
	}
t:
	bg = Fn11963(m, d, e)
	a = m.M
	aa = bg
L:
	ab = 0
	if ab <= aa {
		goto M
	}
	f = ab
	g = d
	goto e
K:
	bh = Fn11964(m, d, e)
	a = m.M
	aa = bh
	goto L
M:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G43
	if bi == bj {
		goto N
	}
	h = 0
	i = c
	ag = b + 84
	ah = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ai = m.Env.PyObject_VectorcallDict(m, i, ag, ah, d)
	a = m.M
	if h == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if ai != 0 {
		s = ai
		goto B
	}
	goto A
N:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	h = I
	i = H
	ag = b + 80
	ah = 2
	goto O
}
func Fn12070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, d, P, Q, f, R, S, T, A, B, U, a6, a7, C int32
	var V, D, p, g, E, F, W, G, a8, X, Y, a9, ba, Z, aa, bb int32
	var H, ab, q, ac, n, bc, ad, bd, I, ae, af, ag, J, ah, be, ai int32
	var aj, bf, ak, bg, al, am, an, bh, bi, K, ao, L, ap, aq, bj, N int32
	var ar, as, r, O, at, bk, au, av, h, bl, s, bm, bn, bo, t, aw int32
	var ax, bp, ay, az, aA, aB, aC, aD, aE, aF, aG, e, aH, aI, aJ, u int32
	var v, i, w, bq, c, br, aK, x, aL, aM, o, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, j, y, aX, aY, aZ, a0, a1, a2, a3, k int32
	var z, a4 int64
	_, _ = bl, bo
	l = 0
	a5 = m.G0
	b = a5 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		k = l
		goto a
	}
	P = 1
	if P < l2 {
		goto u
	}
	Q = P
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, Q+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		k = l
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S == 0 {
		a3 = l
		goto i
	}
	k = l
a:
	m.G0 = b + 32
	return k
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = a3
	goto a
w:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	if l3 == T {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+87)))
	if a7&4 == 0 {
		goto y
	}
	C = l1 + l2<<2
	V = b + 24
	D = 0
z:
	p = D << 2
	g = *(*int32)(unsafe.Add(a, uint32(l3+16+p)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		goto A
	}
	F = V
	W = E
	G = b + 24
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a8 == g {
		goto C
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		F = F + X
		W = Y
		G = G + X
		goto B
	}
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = m.G17
	if a9 != ba {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Z != -1 {
		H = E
		ab = Z
		goto E
	}
	aa = m.Env.PyObject_Hash(m, g)
	a = m.M
	if aa == -1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = bb
	ab = aa
E:
	if H == 0 {
		goto f
	}
	q = 0
	ac = H
F:
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab != bc {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ad != bd {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ae = 2
	af = 7
	ag = int32(uint32(I)>>(uint(ae)%32)) & af
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag != int32(uint32(J)>>(uint(ae)%32))&af {
		goto c
	}
	if I&32 == 0 {
		goto G
	}
	if I&64 != 0 {
		goto H
	}
	ah = 28
I:
	ai = n + ah
J:
	if J&32 == 0 {
		goto K
	}
	if J&64 != 0 {
		goto L
	}
	aj = 28
M:
	ak = g + aj
N:
	bg = m.Env.Memcmp(m, ai, ak, ag*ad)
	a = m.M
	if bg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q >> 2
O:
	K = *(*int32)(unsafe.Add(a, uint32(C+p)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
l:
	aq = D + 1
	if aq != A {
		D = aq
		goto z
	}
m:
	as = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[163])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[164])))
	if at < 1 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bk != 32 {
		goto n
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164]))) = av
	h = *(*int32)(unsafe.Add(a, uint32(au+988676+av<<2)+304))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	bl = m.Env.PyObject_Init(m, h, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
S:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
T:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	i = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	c = m.Env.X_PyObject_GC_New(m, bq)
	a = m.M
	if c == 0 {
		o = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	br = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br + 7422
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
U:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(x)
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	if i == x {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if v == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	if w == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		j = c
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		j = c
		goto d
	}
	aV = e
	aW = c
X:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	j = aW
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		k = j
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		k = j
		goto a
	}
	a3 = j
	goto i
u:
	Q = l2
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto o
g:
	aN = m.G1
	Fn11985(m, aN+90884, 12, aN+2054)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		j = 0
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	aQ = 0
	if aP != 0 {
		j = aQ
		goto d
	}
	aV = o
	aW = aQ
	goto X
e:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aG = m.G1
	Fn11985(m, aG+90884, 12, aG+2054)
	a = m.M
	k = 0
	goto a
n:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ay = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ay != 0 {
		e = ay
		goto Q
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		o = az
		goto g
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	o = aB
	goto g
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, s+123345, b)
	a = m.M
	goto b
j:
	if l2 < 1 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	goto m
y:
	bj = Fn12072(m, l3, b+20, d, b+24, 0)
	a = m.M
	if -1 < bj {
		goto m
	}
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(C+p)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	goto l
f:
	bh = *(*int32)(unsafe.Add(a, uint32(C+p)))
	bi = m.Env.PyDict_SetItem(m, d, g, bh)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto l
D:
	am = b + 20
	an = Fn12071(m, g, am, am, b+28)
	a = m.M
	if an == 1 {
		goto O
	}
	if an == -1 {
		goto b
	}
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(V+q)))
	if al != 0 {
		q = q + 4
		ac = al
		goto F
	}
	goto f
G:
	be = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ai = be
	goto J
H:
	ah = 20
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ak = bf
	goto N
L:
	aj = 20
	goto M
}
func Fn12214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+123345, b)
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
	Fn12095(m, aR+96895, 96, aR+847)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[172])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+989060+ak<<2)+756))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	p = Fn12211(m, bb, ba+7489, bc, c, bd, be, bf)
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
	a1 = Fn12189(m, l3, R, b+64, b+96, l2, l, a0+97798)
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
	aW = Fn12189(m, l3, R, b+64, b+96, l2, l, aV+97798)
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
	Fn12095(m, av+96895, 96, av+847)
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
func Fn12796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aT, b, P, C, D, Q, E, R, aU, aV, S, aW, T, aX, U int32
	var F, V, aY, o, W, G, aZ, p, a0, a1, a2, q, X, Y, r, Z int32
	var H, I, aa, a3, ab, a4, ac, ad, a5, s, ae, J, K, af, a6, a7 int32
	var L, a8, i, ag, h, a9, ah, ai, aj, ba, bb, bc, t, ak, al, u int32
	var am, an, ao, ap, bd, be, bf, aq, d, bg, ar, bh, as, bi, bj, f int32
	var v, at, bk, bl, j, k, au, av, N, O, aw, ax, c, e, w, x int32
	var bm, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, l, y, aN, aO, z, aP, aQ, A, aR, aS, n int32
	var bn, bo int64
	_, _, _ = a2, a9, bc
	B = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	P = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	if l3 == B {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 82799
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ah = h + 6331
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto A
	}
	ai = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto C
	}
	aj = h + 30434
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+123345, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ao = m.G1
	Fn12714(m, ao+82792, 361, ao+3029)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = l
	goto c
a:
	aM = m.G1
	Fn12714(m, aM+82792, 372, aM+3029)
	a = m.M
	l = 0
	goto q
i:
	bg = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[184])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if as == 0 {
		goto E
	}
	bi = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	f = bi
F:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < v {
		goto r
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = m.G43
	if bk == bl {
		goto H
	}
	c = 0
	e = f
	w = b + 80 | 4
	x = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[185])))
	if g == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
J:
	az = m.Env.PyObject_Vectorcall(m, e, w, x, g)
	a = m.M
	if c == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if az == 0 {
		goto a
	}
	l = az
	goto q
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto L
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aq = Fn12720(m, L)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto i
l:
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[182])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a7, L, a8)
	a = m.M
	if i == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	d = i
	goto i
n:
	switch l2 + -1 {
	case 0:
		H = B
		goto u
	case 1:
		goto M
	default:
		goto x
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
o:
	aU = m.G1
	aV = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, C, aU+82799)
	a = m.M
	if aV < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		F = S
		goto N
	}
	aW = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < T {
		goto O
	}
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(aX))) = T + 1
O:
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	F = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		G = V
		goto P
	}
	aY = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[181])))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	G = o
P:
	if l2 != 0 {
		J = F
		K = G
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aZ != 0 {
		J = F
		K = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 82799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, p+123345, b+32)
	a = m.M
	goto d
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto o
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if H != 0 {
		ad = H
		goto U
	}
	a3 = m.G30
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = ac
U:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[181])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	J = ad
	K = s
	goto l
M:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	H = r
	goto u
y:
	ah = h + 7301
	goto z
A:
	ai = 1
	goto B
C:
	aj = h + 123923
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	f = bj
	goto F
v:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
G:
	if 1073741823 < v {
		goto a
	}
	aK = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto a
	}
	aL = d
	goto v
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
Z:
	N = 2
	O = b + 80
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		c = k
		e = j
		w = O
		x = N
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		c = k
		e = j
		w = O
		x = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = k
	e = j
	w = O
	x = N
	goto j
I:
	if c == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		aL = e
		goto v
	}
	goto a
	goto a
}
func Fn13332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aP, b, aQ, z, A, J, aR, K, aS, h, r, aT, aU, aV, s int32
	var L, i, N, aW, B, aX, n, O, t, aY, aZ, a0, P, Q, R, a1 int32
	var a2, a3, S, T, j, U, V, u, C, a4, a5, a6, W, X, a7, a8 int32
	var c, Y, Z, aa, ab, ac, a9, ba, v, ad, D, ae, af, ag, ah, ai int32
	var aj, bb, E, bc, o, ak, al, bd, be, bf, am, d, bg, an, bh, ao int32
	var bi, bj, f, w, ap, bk, bl, F, G, aq, ar, as, at, p, au, k int32
	var av, aw, g, ax, ay, az, aA, H, bm, aB, bn, aC, bo, bp, aD, x int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, e, aM, l, y, aN, aO, q int32
	var bq int64
	_, _ = aV, a0
	I = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aQ = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == I {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+123345, b)
	a = m.M
b:
	T = m.G1
	Fn13203(m, T+100467, 71, T+2568)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = l
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		q = l
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		q = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = l
	goto c
a:
	aM = m.G1
	Fn13203(m, aM+100467, e, aM+2568)
	a = m.M
	l = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
	C = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[190])))
	if C != a4 {
		goto x
	}
	W = 24
y:
	X = *(*int32)(unsafe.Add(a, uint32(u+W)))
	if X == 0 {
		goto l
	}
	a7 = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, U, -2147483646, 0)
	a = m.M
	c = a7
z:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aa = 72
	if c == 0 {
		e = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
A:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	D = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		af = D
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
B:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if v == 0 {
		e = aa
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[192])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, E, bc)
	a = m.M
	if o == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	d = o
o:
	bg = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[193])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ao == 0 {
		goto D
	}
	bi = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	f = bi
E:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < w {
		goto p
	}
	ap = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = m.G43
	if bk == bl {
		goto G
	}
	p = f
	au = b + 68
	k = 0
	av = -2147483648
H:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	g = Fn13193(m, p, au, av)
	a = m.M
	if k == aw {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	H = 73
	if g == 0 {
		e = H
		goto a
	}
	bm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[194])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if aC == 0 {
		goto I
	}
	bo = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, i, aB, g)
	a = m.M
	aD = bo
J:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD < 0 {
		goto K
	}
	if 1073741823 < x {
		goto r
	}
	aE = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		l = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	l = aH
	goto d
L:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto s
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, R, a2)
	a = m.M
	if a3 != 0 {
		goto M
	}
	e = 72
	goto a
N:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[187])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, B, aX)
	a = m.M
	if n == 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		j = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	j = n
	goto e
j:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	i = s
	goto h
k:
	aR = m.G1
	K = 0
	aS = Fn13324(m, l3, l1+l2<<2, b+64, b+60, l2, z, aR+103078, K)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < K {
		goto N
	}
	if l2 != 0 {
		i = h
		goto h
	}
	if h != 0 {
		i = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+123345, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto k
s:
	S = Fn13206(m, B)
	a = m.M
	if S != 0 {
		j = S
		goto e
	}
	e = 72
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
l:
	a8 = m.Env.PyObject_VectorcallDict(m, u, U, int32(-2147483646), int32(0))
	a = m.M
	c = a8
	goto z
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if a5&8 == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	W = a6
	goto y
i:
	e = 73
	goto a
C:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn13206(m, E)
	a = m.M
	if am == 0 {
		goto i
	}
	d = am
	goto o
D:
	bj = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	f = bj
	goto E
t:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto i
F:
	aJ = 73
	if 1073741823 < w {
		e = aJ
		goto a
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		e = aJ
		goto a
	}
	aL = d
	goto t
G:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	p = F
	au = b + 64
	k = G
	av = 1
	goto H
I:
	bp = m.Env.PyObject_SetAttr(m, i, aB, g)
	a = m.M
	aD = bp
	goto J
K:
	if 1073741823 < x {
		e = H
		goto a
	}
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI == 0 {
		aL = g
		goto t
	}
	e = H
	goto a
}
func Fn14075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+123345, b)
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
	Fn13806(m, aT+97181, 59, aT+2798)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 97798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[198])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[199])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[199]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+1001828+am<<2)+1960))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	p = Fn14072(m, bd, bc+8428, be, c, bf, bg, bh)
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
	a3 = Fn14062(m, l3, T, b+64, J, b+96, l2, l, a2+97798, J)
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
	aY = Fn14062(m, l3, T, b+64, E, b+96, l2, l, aX+97798, E)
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
	Fn13806(m, ax+97181, 59, ax+2798)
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
func Fn14164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn13806(m, aO+60408, 741, aO+2798)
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
	aR = Fn14062(m, l3, l1+l2<<2, b+36, e, b+24, I, y, aQ+60434, 1)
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
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[205])))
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
	Fn13806(m, aB+60408, 746, aB+2798)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+123345, b)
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
	Fn13806(m, as+60408, ar, as+2798)
	a = m.M
	r = aj
	goto j
J:
	aq = m.G1
	Fn13806(m, aq+60408, 746, aq+2798)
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
	a3 = m.Env.Py_EnterRecursiveCall(m, a2+19374)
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
	m.Env.PyErr_SetString(m, a7, a5+55649)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[206])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[207])))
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
