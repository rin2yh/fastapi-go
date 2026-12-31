//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p121"
	"unsafe"
)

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
	bj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107070
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+106450, b+16)
	a = m.M
a:
	aI = m.G1
	Fn780(m, aI+89653, 145, aI+2244)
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
	Fn780(m, aE+89653, k, aE+2244)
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
	d = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
y:
	aR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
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
	aM = Fn927(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aL+90405, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106450, b+48)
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
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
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
	m.Env.PyErr_SetString(m, a4, a2+52889)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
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
	w = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aq+29027, b)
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
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+10395, 250, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+10395, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 253
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 252
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+10435, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 252
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[9])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 254
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 252
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+60537, 266, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+60537, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 269
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 268
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+60677, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 268
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[9])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 270
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 268
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 25300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106450, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+25179, 315, aE+2244)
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
	Fn780(m, aB+25179, 317, aB+2244)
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[11])))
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
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+25300, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106450, b+32)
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
	bj = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+106450, b)
	a = m.M
b:
	aw = m.G1
	Fn780(m, aw+23952, 339, aw+2244)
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
	Fn780(m, at+23952, g, at+2244)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = bi
	n = 0
	goto c
v:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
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
	aA = Fn927(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, az+24030, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107070
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+106450, b+32)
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
	s = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106450, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+23807, 359, aE+2244)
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
	Fn780(m, aB+23807, 361, aB+2244)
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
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
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+24030, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106450, b+32)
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
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 9130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+9046, 439, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+9046, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 442
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 441
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+9130, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 441
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 443
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 441
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+50067, 445, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+50067, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 448
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 447
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+50236, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 447
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 449
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 447
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+62459, 451, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+62459, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 454
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 453
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+62496, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 453
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 455
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 453
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 46293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+46198, 672, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+46198, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 675
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 674
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+46293, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 46293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106450, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 674
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[9])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 676
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 674
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aB, b, aC, C, D, O, E, aD, aE, i, w, aF, aG, aH, x int32
	var P, j, y, e, aI, Q, aJ, R, aK, z, aL, aM, aN, S, T, aO int32
	var d, aP, o, aQ, aR, F, aS, aT, aU, U, h, aV, aW, aX, aY, aZ int32
	var G, V, W, a0, p, X, Y, A, Z, aa, c, a1, ab, a2, ac, a3 int32
	var a4, f, ad, ae, af, a5, a6, g, ag, H, ah, ai, aj, a7, a8, a9 int32
	var ba, ak, q, r, s, al, am, an, ao, ap, aq, bb, ar, bc, as, bd int32
	var be, I, bf, at, bg, au, bh, bi, J, k, l, K, L, av, t, u int32
	var aw, ax, n, B, ay, az, aA, v int32
	var bj int64
	_, _ = aH, aN
	N = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aC = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == N {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, z+106450, b)
	a = m.M
b:
	aA = m.G1
	Fn780(m, aA+60592, 739, aA+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 64
	return v
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = n
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		v = n
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto c
g:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		n = u
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto d
h:
	av = m.G1
	Fn780(m, av+60592, L, av+2244)
	a = m.M
	t = K
	u = 0
	goto g
a:
	K = k
	L = l
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ao == 0 {
		goto x
	}
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if as == 0 {
		goto y
	}
	bd = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	I = bd
z:
	if I == 0 {
		goto A
	}
	t = c
	u = I
	goto g
B:
	an = m.G1
	Fn780(m, an+60592, 741, an+2244)
	a = m.M
	n = y
	goto d
q:
	if d != 0 {
		goto C
	}
	K = e
	L = 742
	goto h
D:
	aO = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aO
	goto q
E:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	y = 0
	e = Fn948(m, j, y, y)
	a = m.M
	if e == y {
		goto B
	}
	aI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if R == 0 {
		goto D
	}
	aK = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aK
	goto q
m:
	if l2 != 1 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	j = x
	goto i
n:
	E = 0
	aD = m.G1
	aE = Fn927(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, aD+60677, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < E {
		goto E
	}
	if l2 != 0 {
		j = i
		goto i
	}
	if i != 0 {
		j = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+106450, b+32)
	a = m.M
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto n
C:
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	aQ = m.G5
	if o != aQ {
		goto H
	}
	aR = m.G5
	if d != aR {
		goto e
	}
	p = 1
f:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p != 0 {
		goto I
	}
	c = e
j:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ac == 0 {
		goto J
	}
	a3 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a3
K:
	ad = 744
	if f == 0 {
		k = c
		l = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
L:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto k
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		ai = H
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		k = c
		l = ad
		goto a
	}
	a7 = m.G26
	if g == a7 {
		goto s
	}
	a8 = m.G14
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto N
	}
s:
	ba = m.G26
	ao = base.B2i32(g == ba)
	goto o
l:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		k = r
		l = s
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		k = r
		l = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
	l = s
	goto a
O:
	a0 = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(a0 != 0)
	goto f
e:
	U = 742
	h = m.Env.PyObject_RichCompare(m, d, o, int32(2))
	a = m.M
	if h != 0 {
		goto P
	}
	q = d
	r = e
	s = U
	goto l
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G25
	if F == aS {
		goto e
	}
	aT = m.G27
	if F != aT {
		goto Q
	}
	if d != o {
		goto e
	}
	p = 1
	goto f
Q:
	aU = m.G33
	if F != aU {
		goto e
	}
	if d != o {
		goto O
	}
	p = 1
	goto f
P:
	aV = m.G26
	if h == aV {
		goto t
	}
	aW = m.G14
	if h == aW {
		goto t
	}
	aX = m.G5
	if h != aX {
		goto R
	}
t:
	aY = m.G26
	G = base.B2i32(h == aY)
S:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto u
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if 0 <= G {
		p = G
		goto f
	}
	q = d
	r = e
	s = U
	goto l
R:
	aZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	G = aZ
	goto S
I:
	A = Fn948(m, j, 1, 0)
	a = m.M
	if A == 0 {
		K = e
		L = 743
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		c = A
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		c = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = A
	goto j
J:
	a4 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a4
	goto K
N:
	ak = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ak {
		ao = ak
		goto o
	}
	q = g
	r = c
	s = 744
	goto l
A:
	k = c
	l = 746
	goto a
x:
	bf = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[9])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if au == 0 {
		goto T
	}
	bh = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	J = bh
U:
	if J == 0 {
		goto V
	}
	t = c
	u = J
	goto g
y:
	be = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	I = be
	goto z
T:
	bi = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	J = bi
	goto U
V:
	k = c
	l = 747
	goto a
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 28466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106450, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+28425, 893, aE+2244)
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
	Fn780(m, aB+28425, 895, aB+2244)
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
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
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+28466, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 28466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106450, b+32)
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
func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, v, w, D, x, aC, aD, g, r, aE, aF, aG, s int32
	var E, f, aH, d, F, aI, G, aJ, H, aK, t, aL, aM, aN, I, J int32
	var aO, e, K, aP, L, aQ, N, aR, aS, h, O, P, i, aT, aU, aV int32
	var Q, R, S, u, y, aW, aX, aY, T, U, aZ, a0, c, V, W, X int32
	var z, a1, a2, n, Y, A, Z, aa, ab, a3, a4, j, ac, ad, ae, af int32
	var ag, ah, ai, a5, aj, ak, a6, a7, a8, a9, al, am, an, k, l, ao int32
	var ap, aq, ar, as, at, au, av, B, aw, o, p, ax, ay, az, q int32
	var ba int64
	_, _, _ = aG, aN, a9
	C = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aB = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == C {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+106450, b+16)
	a = m.M
a:
	az = m.G1
	Fn780(m, az+90069, 917, az+2244)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
i:
	K = 0
	if e != 0 {
		goto u
	}
	k = K
	l = 0
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if l == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	if k == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto b
	}
	au = k
v:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b:
	av = m.G1
	Fn780(m, av+90069, 918, av+2244)
	a = m.M
	B = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == B {
		q = B
		goto c
	}
	o = aw
	p = B
l:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	goto c
w:
	aO = m.Env.PyObject_GetAttr(m, f, G)
	a = m.M
	e = aO
	goto i
x:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aH = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	aI = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if H == 0 {
		goto w
	}
	aK = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, G)
	a = m.M
	e = aK
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	f = s
	goto e
h:
	x = 0
	aC = m.G1
	aD = Fn927(m, l3, l1+l2<<2, b+80, x, b+76, l2, v, aC+90405, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < x {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+106450, b+48)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
u:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto B
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	h = aR
C:
	if h == 0 {
		k = K
		l = e
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto D
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+52889)
	a = m.M
E:
	an = 0
F:
	k = h
	l = an
	goto j
B:
	aS = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	h = aS
	goto C
G:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a2, b+80, int32(-2147483647), z)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		aa = A
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
I:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		an = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, a4, b+80, int32(-2147483645), int32(0))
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
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if j == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = m.G33
	if ai != a5 {
		goto J
	}
	o = f
	p = j
	goto l
D:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	R = b + 84
	S = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if y != aW {
		goto L
	}
	T = 24
M:
	U = *(*int32)(unsafe.Add(a, uint32(u+T)))
	if U == 0 {
		goto q
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, R, -2147483646, 0)
	a = m.M
	c = aZ
N:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto G
	}
	goto E
q:
	a0 = m.Env.PyObject_VectorcallDict(m, u, R, int32(-2147483646), int32(0))
	a = m.M
	c = a0
	goto N
L:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+85)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+28))
	T = aY
	goto M
J:
	aj = m.G5
	if j == aj {
		o = f
		p = aj
		goto l
	}
	ak = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ak+29027, b)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto b
	}
	au = j
	goto v
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, x, y, F, z, aF, aG, g, s, aH, aI, aJ, t int32
	var G, d, H, I, aK, aL, e, J, K, L, aM, A, aN, j, N, u int32
	var aO, aP, aQ, O, P, Q, aR, aS, aT, R, c, S, T, U, B, aU int32
	var k, V, l, W, X, aV, n, Y, Z, aW, aX, C, D, aa, ab, ac int32
	var ad, o, ae, h, af, aY, aZ, i, ag, ah, ai, aj, ak, al, v, am int32
	var an, a0, a1, a2, a3, a4, ao, ap, aq, ar, as, at, au, av, p, q int32
	var aw, ax, ay, az, f, w, aA, aB, aC, r int32
	var a5 int64
	_, _, _ = aJ, aQ, a4
	E = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aE = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 14984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106450, b+16)
	a = m.M
a:
	aC = m.G1
	Fn780(m, aC+14957, 1068, aC+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = f
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = f
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = f
	goto d
k:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q == 0 {
		f = p
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		f = p
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto c
m:
	p = 0
	q = av
	goto k
n:
	au = m.G1
	Fn780(m, au+14957, as, au+2244)
	a = m.M
	av = at
	goto m
e:
	as = 1077
	at = 0
	goto n
y:
	ar = m.G1
	Fn780(m, ar+14957, 1076, ar+2244)
	a = m.M
	f = 0
	goto c
f:
	S = m.Env.PyObject_Size(m, d)
	a = m.M
	if S == -1 {
		goto b
	}
	T = m.Env.PyObject_Size(m, e)
	a = m.M
	if T == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if B == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aU == 0 {
		goto o
	}
	k = m.Env.PyLong_FromSsize_t(m, S-T)
	a = m.M
	if k == 0 {
		goto b
	}
	V = m.G5
	l = m.Env.PySlice_New(m, V, k, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto z
	}
	o = c
	ae = b + 84
	h = 0
	af = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	i = Fn772(m, o, ae, af)
	a = m.M
	if h == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if i == 0 {
		goto e
	}
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto B
	}
	as = 1078
	at = i
	goto n
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn783(m, A)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto f
E:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aL, b+80, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto t
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto y
	}
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if j == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	c = j
	goto f
i:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto h
j:
	z = 0
	aF = m.G1
	aG = Fn927(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+14984, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < z {
		goto E
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 14984
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 107070
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106450, b+48)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
b:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aq = m.G1
	Fn780(m, aq+14957, 1077, aq+2244)
	a = m.M
	av = 0
	goto m
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = m.G1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, a1+71406, b)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	o = C
	ae = b + 80
	h = D
	af = 3
	goto A
B:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
K:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	p = v
	q = i
	goto k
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
	a6 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106450, b)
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
	Fn1332(m, aI+64032, 322, aI+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+106450, b+32)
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
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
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
	Fn1332(m, av+64032, au, av+2799)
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
	aQ = Fn1408(m, l3, R, b+64, F, b+80, l2, l, aP+64059, F)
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
	aL = Fn1408(m, l3, R, b+64, B, b+80, l2, l, aK+64059, B)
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+106450, b)
	a = m.M
b:
	I = m.G1
	Fn1463(m, I+73265, 97, I+2859)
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
	Fn1463(m, ax+73265, e, ax+2859)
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
	aD = Fn1510(m, l3, l1+l2<<2, b+56, b+52, l2, v, aC+73282)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106450, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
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
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+106450, b)
	a = m.M
c:
	aG = m.G1
	Fn1541(m, aG+58978, 289, aG+1088)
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
	Fn1541(m, aC+58978, f, aC+1088)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[45])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[41])))
	if aP == 0 {
		goto i
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[42])))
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
	aK = Fn1588(m, l3, l1+l2<<2, b+64, b+76, l2, D, aJ+59000)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 59000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106450, b+32)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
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
	I = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[46])))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		g = I
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	g = bc
	h = c
	goto b
F:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[43])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[47])))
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
	K = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		g = K
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48])))
	g = bo
	h = c
	goto b
L:
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[49])))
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
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 64743
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29262
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn2841(m, aA+64326, 68, aA+2281)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+106450, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[54])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn2848(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn2888(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+64743, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 8549
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn2841(m, am+64326, 69, am+2281)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn2847(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 29429
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29262
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+106450, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn2841(m, aA+29374, 71, aA+2281)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 29429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+106450, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn2848(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn2888(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+29429, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 8549
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn2841(m, am+29374, 72, am+2281)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn2847(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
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
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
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
	aO = Fn4926(m, l3, l1+l2<<2, b+64, b+112, G, B, aN+27124)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 27124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, aE+96562, b+48)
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
	Fn4659(m, aI+27097, 742, aI+1823)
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
	Fn4659(m, av+27097, 742, av+1823)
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
	ba = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 27124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+106450, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 27124
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, C+96562, b)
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
	t = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[70])))
	if aa < 1 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 196 {
		goto l
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+943364+ac<<2)+3644))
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
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+106450, b)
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
	Fn5594(m, aG+96411, 48, aG+1976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 96506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+106450, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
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
	aO = Fn5685(m, l3, N, b+64, b+80, l2, n, aN+96506)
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
	aJ = Fn5685(m, l3, N, b+64, b+80, l2, n, aI+96506)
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
	Fn5594(m, at+96411, 52, at+1976)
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
	Fn6255(m, aF+70973, c, aF+2714)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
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
	m.Env.PyErr_SetString(m, aM, aK+68036)
	a = m.M
	c = C
	goto a
G:
	D = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[81])))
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
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106450, b)
	a = m.M
b:
	aB = m.G1
	Fn7008(m, aB+39327, 31, aB+808)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn7008(m, aw+39327, n, aw+808)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 44
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 41
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn7109(m, l3, F, b+64, b+60, l2, s, aG+39483)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+106450, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn7109(m, l3, F, b+64, b+60, l2, s, aE+39483)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn7011(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 41
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 42
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7011(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 41
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 41
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, D, E, O, F, aM, aN, j, y, aO, aP, aQ, z int32
	var P, o, Q, A, R, aR, S, T, p, aS, B, aT, aU, aV, U, V int32
	var aW, W, X, Y, Z, aa, ab, c, ac, ad, aX, G, aY, q, ae, af int32
	var aZ, a0, a1, ag, e, a2, a3, H, I, ah, ai, aj, ak, r, al, l int32
	var am, a4, d, an, ao, ap, aq, s, J, t, a5, a6, a7, a8, u, a9 int32
	var ba, K, L, ar, as, at, au, av, v, n, aw, f, ax, ay, az, aA int32
	var aB, aC, w, aD, aE, g, h, aF, i, k, aG, aH, C, aI, aJ, x int32
	var bb int64
	_, _, _ = aQ, aS, aV
	N = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 22966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107070
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+106450, b)
	a = m.M
b:
	ab = m.G1
	Fn8855(m, ab+22956, 1182, ab+1770)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = i
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto d
a:
	aF = m.G1
	Fn8855(m, aF+22956, h, aF+1770)
	a = m.M
	i = 0
	k = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
v:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if q == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		e = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	e = q
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G32
	if a2 == a3 {
		goto x
	}
	r = e
	al = b + 60
	l = 0
	am = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	d = Fn8843(m, r, al, am)
	a = m.M
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = 1183
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	u = Fn8839(m, t+853624, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G32
	if a9 == ba {
		goto A
	}
	av = b + 60
	v = d
	n = J
	aw = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn8843(m, v, av, aw)
	a = m.M
	if n == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if f == 0 {
		g = c
		h = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		i = f
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	k = c
	goto c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+152))
	W = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 1182
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		h = X
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	h = X
	goto a
C:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+982836+T<<2)+2976))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	aS = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto k
h:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto g
i:
	F = 0
	aM = m.G1
	aN = Fn9016(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+22966, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < F {
		goto C
	}
	if l2 != 0 {
		o = j
		goto g
	}
	if j != 0 {
		o = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 22966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+106450, b+32)
	a = m.M
	goto b
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
w:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 1183
	goto a
q:
	ag = Fn8853(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 1183
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = H
	al = b + 56
	l = I
	am = 2
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = c
		h = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = c
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = c
	h = s
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
I:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = b + 56
	v = K
	n = L
	aw = 2
	goto B
}
func Fn9417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 54097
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
	Y = f + 29262
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, f+106450, b)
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
	Fn9199(m, ab+54062, 409, ab+3054)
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
	Fn9199(m, ay+54062, h, ay+3054)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 59187
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, V+67446, b+32)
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
	aI = Fn9350(m, l3, l1+l2<<2, b+112, b+104, l2, y, aH+54097)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 54097
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106450, b+80)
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
	Y = f + 107070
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
	a8 = m.Env.PyErr_Format(m, a7, av+67446, b+48)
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
		a2 = m.Env.PyErr_Format(m, a1, ai+67446, b+64)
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
	aq = Fn9192(m, j, ao, ap)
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
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+106450, b)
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
	Fn9695(m, aB+63448, 168, aB+3039)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+106450, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[103])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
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
	aK = Fn9797(m, l3, I, b+56, b+72, l2, q, aJ+63458)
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
	aF = Fn9797(m, l3, I, b+56, b+72, l2, q, aE+63458)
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
	Fn9695(m, ag+63448, 170, ag+3039)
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
	Fn9695(m, ae+63448, 170, ae+3039)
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
	Fn9695(m, aq+63448, 171, aq+3039)
	a = m.M
	n = 0
	goto r
}
func Fn9819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+106450, b)
	a = m.M
a:
	av = m.G1
	Fn9695(m, av+10500, 191, av+3039)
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
	Fn9695(m, as+10500, r, as+3039)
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
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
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
	az = Fn9797(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+10510)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+106450, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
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
	Fn9695(m, aq+10500, 200, aq+3039)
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
	Fn9695(m, an+10500, 196, an+3039)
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
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[107])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[108])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[104])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105])))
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
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 97008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+106450, b)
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
	Fn10023(m, aH+96981, 1000, aH+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 97008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29262
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+106450, b+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[112])))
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
	Fn9990(m, i)
	a = m.M
	Fn9990(m, j)
	a = m.M
	ay = m.G1
	Fn10023(m, ay+96981, h, ay+1036)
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
	aQ = Fn10124(m, l3, T, b+56, G, b+72, l2, t, aP+97008, G)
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
	aL = Fn10124(m, l3, T, b+56, D, b+72, l2, t, aK+97008, D)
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
	c = Fn10238(m, e, n, n)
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
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[113])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aZ == 0 {
		a0 = m.G1
		a1 = m.G19
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		m.Env.PyErr_SetString(m, a2, a0+72122)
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[113])))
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
	bc = Fn10143(m, bb)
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
		a7 = Fn10163(m, c, d)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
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
func Fn10945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 28664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+106450, b)
	a = m.M
b:
	aC = m.G1
	Fn10735(m, aC+28634, 235, aC+3421)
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
	Fn10735(m, az+28634, 237, az+3421)
	a = m.M
	q = 0
	goto k
e:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[119])))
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
	N = Fn10742(m, A)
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
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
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
	aG = Fn10924(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, aF+28664, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106450, b+32)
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
	B = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[120])))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		g = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ak = 0
	al = Fn10727(m, p, ai, aj, ak)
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[122])))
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
func Fn11023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10746(m, l0)
	a = m.M
	bc = H
	goto x
a:
	Fn10692(m, g)
	a = m.M
	Fn10692(m, d)
	a = m.M
	Fn10692(m, e)
	a = m.M
	Fn10692(m, h)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		H = Y
		goto c
	}
	bb = m.G1
	Fn10936(m)
	a = m.M
	Fn10735(m, bb+20312, f, bb+3421)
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[131])))
	aH = m.Env.PySequence_Contains(m, l, bI)
	a = m.M
	if aH < aG {
		goto A
	}
	aI = base.B2i32(aH == 1)
	bJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[132])))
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
	Fn10735(m, aL+74106, 722, aL+3421)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[130])))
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
	bC = Fn10758(m, ar, bB)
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
	m.Env.PyErr_SetString(m, bh, bf+38840)
	a = m.M
	t = I
	u = Z
	goto b
H:
	J = 0
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	aa = Fn10726(m, v+882736, J, bi, J, bj, bk, bl)
	a = m.M
	if aa == 0 {
		t = J
		u = 705
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = 0
	w = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	ac = Fn10726(m, w+882752, ab, bm, b, bn, bo, bp)
	a = m.M
	if ac == 0 {
		t = ab
		u = 708
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	x = 0
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	ad = Fn10726(m, y+882768, x, bq, x, br, bs, bt)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[130])))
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
	bM = Fn11024(m, T, aI)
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
	j = Fn11025(m, n, bR)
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
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[133])))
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
	r = Fn11026(m, bW, o)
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
	aZ = Fn11025(m, j, r)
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
func Fn11040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, o, K, w, L, x, N, y, aI, aJ, z, O, A int32
	var P, p, aK, aL, aM, B, aN, aO, Q, C, D, R, aP, S, T, E int32
	var e, f, aQ, aR, aS, aT, U, V, aU, F, aV, G, aW, i, W, X int32
	var aX, aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, c, q, ab, a4, ac int32
	var a5, ad, a6, a7, g, a8, a9, H, I, ae, af, ag, ah, j, ai, h int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r int32
	var ax, ay, s, az, aA, l, t, ba, bb, bc, u, aB, aC, v, aD, aE int32
	var aF, n int32
	var bd int64
	_, _ = aM, bc
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106450, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aF = m.G1
	Fn10735(m, aF+56070, 842, aF+3421)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 56143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+106450, b+32)
	a = m.M
	goto c
v:
	l = e + 2
	goto b
w:
	l = e + 3
	goto b
f:
	V = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto y
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = a2
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto A
	}
	if 1073741823 < q {
		goto m
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[138])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto B
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, F, ac)
	a = m.M
	g = a6
C:
	if g == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	j = c
	ai = b + 68
	h = 0
	aj = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ak = 0
	al = Fn10727(m, j, ai, aj, ak)
	a = m.M
	if h == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = k
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		n = k
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto H
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
I:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto I
	}
	E = S
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		l = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto K
	}
	l = e + 1
	goto b
s:
	B = 0
	aN = m.G1
	aO = Fn10924(m, l3, K, b+64, B, b+56, l2, o, aN+56143, B)
	a = m.M
	if aO < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aI = m.G1
	aJ = Fn10924(m, l3, K, b+64, y, b+56, l2, o, aI+56143, y)
	a = m.M
	if aJ < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto w
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto J
	}
	goto f
a:
	aw = m.G1
	Fn10735(m, aw+56070, 843, aw+3421)
	a = m.M
	k = 0
	goto G
x:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn10742(m, G)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto l
y:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = a3
	goto z
q:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	av = c
	goto q
A:
	if 1073741823 < q {
		goto a
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		av = d
		goto q
	}
	goto a
B:
	a7 = m.Env.PyObject_GetAttr(m, F, ac)
	a = m.M
	g = a7
	goto C
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = H
	ai = b + 64
	h = I
	aj = 3
	goto F
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a9 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106450, b)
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
	Fn10735(m, aA+86693, 950, aA+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, r+106450, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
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
	Fn10735(m, ar+86693, j, ar+3421)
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
	aJ = Fn10924(m, l3, E, b+56, z, b+72, l2, n, aI+86927, z)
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
	aE = Fn10924(m, l3, E, b+56, w, b+72, l2, n, aD+86927, w)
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[141])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[142])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[143])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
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
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 69561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+106450, b)
	a = m.M
b:
	ax = m.G1
	Fn10735(m, ax+69542, 1176, ax+3421)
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
	Fn10735(m, as+69542, 1195, as+3421)
	a = m.M
	n = o
	goto e
c:
	ar = m.G1
	Fn10735(m, ar+69542, 1197, ar+3421)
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
	c = Fn10727(m, s, W, X, Y)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[148])))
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
	R = Fn10742(m, D)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[146])))
	g = Fn10720(m, aG, o, o, o, o)
	a = m.M
	if g == o {
		goto x
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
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
	aB = Fn10924(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aA+69561, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 69561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107070
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+106450, b+32)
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
	Fn10735(m, aq+69542, 1197, aq+3421)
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
func Fn12428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aU, b, G, i, H, I, X, J, Y, K, Z, L, aa, N, ab int32
	var aV, aW, ac, aX, ad, aY, ae, j, af, k, ag, l, ah, n, ai, o int32
	var aZ, O, a0, P, p, aj, ak, q, al, am, an, r, ao, Q, R, S int32
	var T, ap, U, aq, a1, ar, a2, as, V, s, at, W, t, au, d, a3 int32
	var av, aw, a4, a5, a6, e, f, g, a7, a8, u, v, ax, ay, w, az int32
	var aA, x, aB, aC, y, aD, aE, z, aF, aG, aH, A, a9, ba, bb, B int32
	var aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ, aR, aS, h int32
	var aT, bc, bd, be int64
	_, _, _ = a3, a6, bb
	c = 0
	aU = m.G0
	b = aU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == c {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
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
		goto r
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 58018
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 29262
	a3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	av = d + 7868
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 2 {
		goto A
	}
	aw = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, d+106450, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aS = m.G1
	Fn12340(m, aS+58005, 70, aS+2383)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 58018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29262
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+106450, b+32)
	a = m.M
	goto d
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = Fn12429(m, a7, a8, g, e, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		h = u
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		h = u
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = u
	goto c
m:
	P = 0
	switch l2 + -2 {
	case 0:
		Q = P
		R = c
		S = P
		goto t
	case 1:
		am = P
		an = c
		goto u
	case 2:
		ak = c
		goto v
	case 3:
		goto C
	default:
		goto x
	}
n:
	aV = m.G1
	aW = Fn12418(m, l3, l1+l2<<2, b+64, b+96, l2, H, aV+58018)
	a = m.M
	if aW < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		j = ac
		goto D
	}
	aX = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto E
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
E:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	j = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		l = af
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	l = k
F:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		o = ah
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = n
H:
	if 1 < uint32(l2) {
		e = l
		f = o
		g = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		aH = l2
		goto s
	}
	O = l2 + 1
	if O == 2 {
		e = l
		f = o
		g = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if a0 == 0 {
		aH = O
		goto s
	}
	e = l
	f = o
	g = j
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto Q
	}
	a1 = m.G26
	ar = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ar {
		goto R
	}
	a2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a2))) = ar + 1
R:
	as = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	V = as
Q:
	if Q != 0 {
		W = Q
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	W = s
S:
	if R != 0 {
		e = W
		f = R
		g = V
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	e = W
	f = t
	g = V
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	Q = am
	R = an
	S = r
	goto t
v:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	am = q
	an = ak
	goto u
C:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	ak = p
	goto v
y:
	av = d + 8549
	goto z
A:
	aw = 2
	goto B
}
func Fn12541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	a6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 73777
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+106450, b+48)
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
	Fn12463(m, ap+73748, 66, ap+2304)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 73777
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+106450, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 73737
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, Q+67446, b+16)
	a = m.M
v:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn12542(m, j, b+144, b+140, b+136)
	a = m.M
	Fn12464(m, j, b+156, b+152, b+148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != 0 {
		goto w
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 46748
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, Y+67446, b)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12465(m, j, aX, aY, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn12453(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12453(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12453(m, a2)
	a = m.M
k:
	af = 70
y:
	ag = m.G1
	Fn12463(m, ag+73748, af, ag+2304)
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
	ay = Fn12520(m, l3, E, b+112, b+128, l2, n, ax+73777)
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
	at = Fn12520(m, l3, E, b+112, b+128, l2, n, as+73777)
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
	p = Fn12526(m, P, i, h)
	a = m.M
	if p == 0 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if c == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 46748
		aH = m.G17
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, R+67446, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[154])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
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
	Fn12465(m, j, aR, aS, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12518(m, j, aU, aV, aW)
	a = m.M
	af = 68
	goto y
}
