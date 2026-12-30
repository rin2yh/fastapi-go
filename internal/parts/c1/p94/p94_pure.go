//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p93"
	"unsafe"
)

func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, c, aY, k, l, F, aZ, a0, a1, G, a2, a3, H, I, u, a4 int32
	var J, b, w, K, f, a5, a6, L, a7, x, N, y, O, z, P, A int32
	var Q, R, a8, a9, ba, S, T, U, V, W, X, Y, v, Z, aa, ab int32
	var bb, B, bc, s, ac, ad, bd, be, bf, ae, d, bg, bh, af, bi, bj int32
	var bk, ag, bl, bm, C, D, ah, ai, aj, ak, n, al, g, am, bn, bo int32
	var bp, bq, h, an, e, ao, ap, aq, ar, as, at, au, av, aw, br, bs int32
	var bt, bu, ax, ay, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, o, p, q, t, r, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, i, E, bA, aV, j, aW int32
	_, _ = a1, bk
	aX = m.G0
	c = aX - 32
	m.G0 = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aY != 0 {
		aW = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	i = 266
a:
	E = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bA == E {
		j = E
		goto b
	}
	aV = m.G1
	Fn1094(m)
	a = m.M
	Fn969(m, aV+31976, i, aV+4316)
	a = m.M
	j = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn982(m, l0)
	a = m.M
	aW = j
w:
	m.G0 = c + 32
	return aW
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 85806
		aZ = m.G37
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a1 = m.Env.PyErr_Format(m, a0, F+9457, c)
		a = m.M
		i = 267
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = m.G30
	if G == a2 {
		goto y
	}
	a3 = m.G31
	if G != a3 {
		goto z
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		I = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	I = 0
A:
	b = l
	w = I
	K = 0
B:
	f = K
C:
	if w != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 != a6 {
		goto E
	}
	if L <= f {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(a7+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N < 1073741824 {
		z = x
		P = N
		goto h
	}
	A = x
i:
	X = A
	Y = f + 1
F:
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	if v == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	ab = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bb, B, bc)
	a = m.M
	if s == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
j:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh != 0 {
		goto H
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 19007
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, af+55760, c+16)
	a = m.M
	ag = 0
	o = d
	p = ag
	q = 266
	t = b
	r = ag
k:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if p == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if o == 0 {
		i = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		i = q
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = q
	goto a
m:
	o = 0
	p = aJ
	q = aK
	t = aL
	r = aM
	goto k
n:
	aI = 0
	aJ = aI
	aK = aG
	aL = aH
	aM = aI
	goto m
o:
	aG = 267
	aH = aF
	goto n
z:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		i = 267
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	if J == 0 {
		aF = u
		goto o
	}
	b = u
	w = J
	K = -1
	goto B
p:
	aG = 266
	aH = b
	goto n
I:
	bv = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto J
	}
	bw = m.G12
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = m.G12
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	by = m.G12
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bz = m.G12
	j = bz
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	U = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		j = U
		goto b
	}
	W = m.G11
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	j = W
	goto b
D:
	Q = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Q != 0 {
		X = Q
		Y = f
		goto F
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto c
	}
	a8 = m.G25
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn993(m, R, a9)
	a = m.M
	if ba == 0 {
		aF = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	A = z
	goto i
E:
	if L <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		A = y
		goto i
	}
	z = y
	P = O
	goto h
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ad, be)
	a = m.M
	if bf == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn972(m, B)
	a = m.M
	if ae == 0 {
		goto p
	}
	d = ae
	goto j
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G21
	if bl == bm {
		goto L
	}
	n = d
	al = -2147483647
	g = 0
	am = c + 24
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bp
	bq = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	if h == 0 {
		av = n
		aw = g
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
O:
	e = m.Env.PyObject_Vectorcall(m, n, am, al, h)
	a = m.M
	if g == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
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
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto P
	}
	au = 0
	av = au
	aw = au
N:
	o = av
	p = 0
	q = 266
	t = b
	r = aw
	goto k
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	n = C
	al = 2
	g = D
	am = c + 20
	goto M
P:
	br = m.G12
	if e == br {
		goto u
	}
	bs = m.G11
	if e == bs {
		goto u
	}
	bt = m.G5
	if e != bt {
		goto S
	}
u:
	bu = m.G12
	az = base.B2i32(e == bu)
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if az == 0 {
		f = Y
		goto C
	}
	goto I
S:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax <= ay {
		az = ay
		goto T
	}
	aJ = e
	aK = 266
	aL = b
	aM = ax
	goto m
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, as, b, at, y, z, F, au, av, j, t, aw, ax, ay, u, G int32
	var d, H, az, A, aA, p, I, v, aB, aC, aD, J, K, L, aE, aF int32
	var aG, N, k, O, P, Q, R, S, T, aH, U, aI, V, aJ, aK, e int32
	var B, aL, q, aM, aN, aO, C, aP, aQ, aR, aS, aT, aU, aV, aW, W int32
	var X, c, Y, Z, aX, aY, aZ, a0, aa, ab, ac, l, ad, a1, ae, a2 int32
	var af, a3, a4, f, a5, ag, a6, ah, a7, a8, a9, ba, ai, bb, bc, bd int32
	var aj, ak, g, al, am, r, D, an, n, o, ao, be, w, x, h, i int32
	var ap, aq, ar, s int32
	var bf int64
	var bg float64
	_, _ = ay, aD
	E = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	at = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == E {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, v+94797, b)
	a = m.M
c:
	ar = m.G1
	Fn1806(m, ar+7172, 944, ar+2056)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		s = i
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
g:
	if w == 0 {
		s = x
		goto d
	}
	h = w
	i = x
	goto a
b:
	Fn1763(m, n)
	a = m.M
	Fn1763(m, o)
	a = m.M
	ao = m.G1
	Fn1806(m, ao+7172, 946, ao+2056)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = be
	x = 0
	goto g
m:
	an = 0
	n = an
	o = an
	goto b
h:
	O = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if O != -1 {
		goto v
	}
	n = k
	o = 0
	goto b
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	N = Fn1813(m, A)
	a = m.M
	if N == 0 {
		goto m
	}
	k = N
	goto h
y:
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
i:
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	aA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, az, A, aA)
	a = m.M
	if p == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		k = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	k = p
	goto h
k:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d = u
	goto i
l:
	au = m.G1
	av = Fn2072(m, l3, l1+l2<<2, b+64, b+76, l2, y, au+7199)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto y
	}
	if l2 != 0 {
		d = j
		goto i
	}
	if j != 0 {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+94797, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if O != 0 {
		goto B
	}
	R = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		w = d
		x = R
		goto g
	}
	T = m.G11
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	w = d
	x = T
	goto g
B:
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto C
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	e = aJ
D:
	B = 0
	if e != 0 {
		goto E
	}
	n = 0
	o = B
	goto b
C:
	aK = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	e = aK
	goto D
E:
	aL = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	aM = m.G5
	if q != aM {
		goto F
	}
	aN = m.G5
	aO = m.G12
	if e != aN {
		goto e
	}
	c = aO
f:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = m.G12
	if c == aX {
		goto p
	}
	aY = m.G11
	if c == aY {
		goto p
	}
	aZ = m.G5
	if c != aZ {
		goto G
	}
p:
	a0 = m.G12
	ac = base.B2i32(c == a0)
H:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto I
	}
	if 1073741823 < l {
		goto q
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto J
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = a3
K:
	if f != 0 {
		goto L
	}
	n = 0
	o = B
	goto b
e:
	X = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if X == 0 {
		n = e
		o = B
		goto b
	}
	c = X
	goto f
F:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G33
	if C == aP {
		goto e
	}
	aQ = m.G34
	if C != aQ {
		goto M
	}
	aR = m.G12
	if e == q {
		c = aR
		goto f
	}
	goto e
M:
	aS = m.G20
	if C != aS {
		goto e
	}
	aT = m.G12
	if e == q {
		c = aT
		goto f
	}
	aU = m.G11
	aV = m.G12
	aW = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	if aW != 0 {
		goto N
	}
	W = aU
O:
	c = W
	goto f
N:
	W = aV
	goto O
G:
	aa = 0
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa <= ab {
		ac = ab
		goto H
	}
	n = aa
	o = c
	goto b
r:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = d
	i = D
	goto a
L:
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9])))
	a6 = m.G12
	if f == ag {
		g = a6
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G34
	if ah != a7 {
		goto P
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	a9 = m.G11
	ba = m.G12
	if a8&1 != 0 {
		goto Q
	}
	ai = a9
R:
	g = ai
j:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		h = d
		i = g
		goto a
	}
	D = g
	goto r
I:
	if 1073741823 < l {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		D = c
		goto r
	}
	h = d
	i = c
	goto a
J:
	a4 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = a4
	goto K
P:
	bb = m.G33
	if ah != bb {
		goto S
	}
	bg = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bc = m.G11
	bd = m.G12
	if base.F64_eq(bg, float64(0)) != 0 {
		goto T
	}
	aj = bc
U:
	g = aj
	goto j
Q:
	ai = ba
	goto R
S:
	ak = m.Env.PyObject_RichCompare(m, f, ag, int32(2))
	a = m.M
	if ak != 0 {
		g = ak
		goto j
	}
	n = 0
	o = f
	goto b
T:
	aj = bd
	goto U
}
func Fn2178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, o, K, A, L, B, N, aF, aG, C, O, D, P int32
	var p, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, i, j int32
	var aN, aO, aP, aQ, U, V, q, H, I, W, aR, X, Y, d, aS, aT int32
	var Z, aa, ab, ac, e, ad, ae, r, s, g, t, aU, c, af, aV, ag int32
	var u, ah, ai, k, aj, ak, al, am, an, ao, ap, aq, ar, as, f, v int32
	var at, au, w, av, aw, l, x, aW, aX, aY, y, ax, ay, z, az, aA int32
	var aB, n int32
	var aZ, h, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 5087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+94797, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aB = m.G1
	Fn1806(m, aB+5060, 1243, aB+2056)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+94797, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	V = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != 60 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13]))) = Y
	d = *(*int32)(unsafe.Add(a, uint32(X+826084+Y<<2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	aS = m.Env.PyObject_Init(m, d, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
x:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		k = e
		goto h
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+67)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 935
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if g == u {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if s == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		f = c
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = c
		goto f
	}
	ar = e
	as = c
B:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = f
	goto d
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
D:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		l = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto D
	}
	G = S
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = G
	j = b + 72 + G<<2
E:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		l = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto F
	}
	l = i + 1
	goto a
q:
	aK = m.G1
	aL = Fn2072(m, l3, K, b+56, b+72, l2, o, aK+5087)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn2072(m, l3, K, b+56, b+72, l2, o, aF+5087)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
F:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto u
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto E
	}
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto m
h:
	aj = m.G1
	Fn1806(m, aj+5060, 1243, aj+2056)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = 0
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	am = 0
	if al != 0 {
		f = am
		goto f
	}
	ar = k
	as = am
	goto B
l:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		e = Z
		goto v
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		k = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	k = ac
	goto h
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aF, b, N, l, O, y, P, z, Q, A, R, aG, aH, B, S int32
	var C, T, D, U, n, aI, aJ, aK, aL, aM, V, W, E, F, aN, G int32
	var H, f, g, aO, aP, aQ, aR, X, Y, o, I, J, K, Z, aS, aa int32
	var ab, c, aT, aU, ac, ad, ae, af, d, ag, ah, ai, aV, p, aW, aX int32
	var aj, aY, q, ak, al, i, am, an, ao, ap, aq, ar, e, r, as, at int32
	var s, au, av, t, aw, ax, j, u, aZ, a0, a1, v, ay, az, w, aA int32
	var aB, x, aC, aD, aE, k int32
	var a2, a3, h int64
	_, _, _ = aK, aT, a1
	L = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aE = m.G1
	Fn1806(m, aE+46184, 1283, aE+2056)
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
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+94797, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aS != 48 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+826084+ab<<2)+uint32(_consts[23])))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aT = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	q = Fn2089(m, aW, aV+936, aX, d, aj, aj, aY)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = q
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		k = e
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		j = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aL = m.G1
	aM = Fn2072(m, l3, O, b+64, b+80, l2, l, aL+46211)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aG = m.G1
	aH = Fn2072(m, l3, O, b+64, b+80, l2, l, aG+46211)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
i:
	am = m.G1
	Fn1806(m, am+46184, 1283, am+2056)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = i
	ar = ap
	goto p
o:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn1806(m, aD+19833, 1300, aD+2056)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 19860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+94797, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 104 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+826084+aa<<2)+uint32(_consts[31])))
	base.MemoryFill(m, n, int32(0), int32(104))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	p = Fn2089(m, aV, aU+938, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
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
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn2072(m, l3, N, b+64, b+80, l2, j, aK+19860)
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
	aG = Fn2072(m, l3, N, b+64, b+80, l2, j, aF+19860)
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
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn1806(m, al+19833, 1300, al+2056)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, j, aH, t, o, I, aI, aJ, aK, J, aL, aM, K, L, u, aN int32
	var N, c, w, O, k, aO, aP, P, aQ, x, Q, y, R, z, S, A int32
	var T, U, aR, aS, aT, V, W, X, Y, Z, aa, ab, v, ac, ad, aU int32
	var ae, B, aV, af, aW, aX, d, p, C, ag, ah, aY, aZ, b, ai, D int32
	var aj, ak, al, a0, q, a1, a2, E, a3, a4, a5, a6, g, a7, a8, a9 int32
	var ba, bb, F, am, an, ao, bc, r, bd, be, G, bf, bg, bh, h, bi int32
	var bj, bk, bl, bm, H, ap, aq, bn, s, ar, as, at, au, bo, av, bp int32
	var aw, bq, ax, br, bs, ay, e, i, f, az, aA, aB, aC, l, bt, aD int32
	var aE, n, aF int32
	_ = aK
	aG = m.G0
	j = aG - 16
	m.G0 = j
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aH != 0 {
		aF = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	l = 1450
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt != 0 {
		goto y
	}
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	aF = n
w:
	m.G0 = j + 16
	return aF
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if o == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = I + 85806
		aI = m.G37
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, I+9457, j)
		a = m.M
		l = 1451
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = m.G30
	if J == aL {
		goto z
	}
	aM = m.G31
	if J != aM {
		goto A
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		L = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	L = 0
B:
	c = o
	w = L
	O = 0
C:
	k = O
D:
	if w != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G30
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != aP {
		goto F
	}
	if P <= k {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aQ+k<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		z = x
		S = Q
		goto l
	}
	A = x
m:
	aa = A
	ab = k + 1
G:
	v = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	if v == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aU = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if af == 0 {
		goto H
	}
	aW = m.T0[af].(func(*base.Module, int32, int32) int32)(m, B, ae)
	a = m.M
	d = aW
I:
	p = 1450
	C = 0
	if d == C {
		e = p
		i = c
		f = C
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
J:
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	b = m.Env.PyObject_VectorcallMethod(m, aZ, j+8, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ak = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if b == 0 {
		e = p
		i = c
		f = C
		goto a
	}
	a0 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[37])))
	a1 = m.G5
	if q != a1 {
		goto L
	}
	a2 = m.G5
	if b != a2 {
		goto e
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	bo = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < av {
		goto M
	}
	bp = m.G12
	*(*int32)(unsafe.Add(a, uint32(bp))) = av + 1
M:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = m.G12
	if 1073741823 < aw {
		n = bq
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	br = m.G12
	if ax != 0 {
		n = br
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bs = m.G12
	n = bs
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		l = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		l = e
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto b
o:
	e = 1451
	i = ay
	f = 0
	goto a
A:
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		l = 1451
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if N == 0 {
		ay = u
		goto o
	}
	c = u
	w = N
	O = -1
	goto C
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	X = m.G11
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		n = X
		goto c
	}
	Z = m.G11
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	n = Z
	goto c
E:
	T = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if T != 0 {
		aa = T
		ab = k
		goto G
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto d
	}
	aR = m.G25
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = Fn1841(m, U, aS)
	a = m.M
	if aT == 0 {
		ay = c
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto m
F:
	if P <= k {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto m
	}
	z = y
	S = R
	goto l
H:
	aX = m.Env.PyObject_GetAttr(m, B, ae)
	a = m.M
	d = aX
	goto I
q:
	if ao != 0 {
		goto j
	}
	bc = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	bd = m.G5
	if r != bd {
		goto N
	}
	be = m.G5
	if b != be {
		goto f
	}
	s = 1
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if s == 0 {
		k = ab
		goto D
	}
	goto k
e:
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g != 0 {
		goto O
	}
	e = p
	i = c
	f = b
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = m.G33
	if E == a3 {
		goto e
	}
	a4 = m.G34
	if E != a4 {
		goto P
	}
	if b == q {
		goto j
	}
	goto e
P:
	a5 = m.G20
	if E != a5 {
		goto e
	}
	if b == q {
		goto j
	}
	a6 = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	ao = base.B2i32(a6 != 0)
	goto q
O:
	a7 = m.G12
	if g == a7 {
		goto s
	}
	a8 = m.G11
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto Q
	}
s:
	ba = m.G12
	F = base.B2i32(g == ba)
R:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if 0 <= F {
		ao = F
		goto q
	}
	e = p
	i = c
	f = b
	goto a
Q:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	F = bb
	goto R
S:
	bn = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	s = base.B2i32(bn != 0)
	goto g
f:
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h != 0 {
		goto T
	}
	e = p
	i = c
	f = b
	goto a
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = m.G33
	if G == bf {
		goto f
	}
	bg = m.G34
	if G != bg {
		goto U
	}
	if b != r {
		goto f
	}
	s = 1
	goto g
U:
	bh = m.G20
	if G != bh {
		goto f
	}
	if b != r {
		goto S
	}
	s = 1
	goto g
T:
	bi = m.G12
	if h == bi {
		goto u
	}
	bj = m.G11
	if h == bj {
		goto u
	}
	bk = m.G5
	if h != bk {
		goto V
	}
u:
	bl = m.G12
	H = base.B2i32(h == bl)
W:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if 0 <= H {
		s = H
		goto g
	}
	e = p
	i = c
	f = b
	goto a
V:
	bm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	H = bm
	goto W
y:
	aD = 0
	Fn2095(m, aD)
	a = m.M
	aE = m.G1
	Fn1806(m, aE+31976, l, aE+2056)
	a = m.M
	n = aD
	goto c
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, p, K, y, L, z, N, aE, aF, A, O, B, P int32
	var q, aG, aH, aI, aJ, aK, Q, C, D, R, aL, S, T, E, g, h int32
	var aM, aN, aO, aP, U, V, i, aQ, F, aR, k, W, X, aS, aT, aU int32
	var Y, c, aV, Z, aW, aa, aX, aY, d, r, ab, aZ, a0, G, H, ac int32
	var ad, ae, af, l, ag, j, ah, a1, a2, ai, s, aj, ak, al, am, an int32
	var ao, a3, a4, ap, aq, I, ar, e, as, f, t, at, au, u, av, aw int32
	var n, v, a5, a6, a7, w, ax, ay, x, az, aA, aB, o int32
	var a8 int64
	_, _ = aI, a7
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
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
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+94797, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aB = m.G1
	Fn2738(m, aB+53744, 26, aB+2209)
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
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 53815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+94797, b+32)
	a = m.M
	goto c
w:
	n = g + 2
	goto b
x:
	n = g + 3
	goto b
f:
	V = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, F, aR)
	a = m.M
	if k == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	c = k
m:
	aV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[43])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if aa == 0 {
		goto z
	}
	aX = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aX
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < r {
		goto n
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G21
	if aZ == a0 {
		goto C
	}
	l = d
	ag = b + 60
	j = 0
	ah = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ai = 0
	s = Fn2751(m, l, ag, ah, ai)
	a = m.M
	if j == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if s != 0 {
		goto E
	}
	e = 28
a:
	as = m.G1
	Fn2738(m, as+53744, e, as+2209)
	a = m.M
	f = 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		o = f
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = f
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
G:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto G
	}
	E = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
H:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		n = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto I
	}
	n = g + 1
	goto b
t:
	aJ = m.G1
	aK = Fn2828(m, l3, K, b+56, b+72, l2, p, aJ+53815)
	a = m.M
	if aK < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aE = m.G1
	aF = Fn2828(m, l3, K, b+56, b+72, l2, p, aE+53815)
	a = m.M
	if aF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto x
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto H
	}
	goto f
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, X, aT)
	a = m.M
	if aU != 0 {
		goto N
	}
	e = 28
	goto a
q:
	Y = Fn2759(m, F)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	e = 28
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
z:
	aY = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aY
	goto A
B:
	I = 28
	if 1073741823 < r {
		e = I
		goto a
	}
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = I
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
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
	l = G
	ag = b + 56
	j = H
	ah = 2
	goto D
E:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = m.G20
	if a3 != a4 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	f = i
	goto i
Q:
	aq = m.Env.PyObject_Str(m, i)
	a = m.M
	if aq != 0 {
		f = aq
		goto i
	}
	e = 32
	goto a
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aC, b, aD, y, z, G, aE, aF, g, u, aG, aH, aI, v, H int32
	var e, I, aJ, A, aK, p, J, w, aL, aM, aN, K, L, N, aO, aP int32
	var aQ, O, P, c, Q, aR, B, aS, q, R, S, aT, aU, aV, T, f int32
	var U, C, aW, aX, j, V, W, aY, aZ, D, E, X, Y, Z, aa, k int32
	var ab, d, ac, ad, a0, h, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, r, n, o, at, au, av, aw, ax, ay, i int32
	var az, s, x, aA, aB, t int32
	var a1 int64
	_, _ = aI, aN
	F = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, w+94797, b)
	a = m.M
b:
	P = m.G1
	Fn3473(m, P+33588, 87, P+2666)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		t = s
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		t = s
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	az = m.G1
	Fn3473(m, az+33588, i, az+2666)
	a = m.M
	s = 0
	goto k
d:
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if q == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	f = q
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), C)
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
	if j != 0 {
		goto A
	}
	l = f
	r = c
	n = 91
	o = C
n:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if l == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if o == 0 {
		i = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		i = n
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		i = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = n
	goto a
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto p
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, N, aP)
	a = m.M
	if aQ != 0 {
		goto C
	}
	i = 88
	goto a
D:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, A, aK)
	a = m.M
	if p == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	c = p
	goto d
i:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = v
	goto f
j:
	aE = m.G1
	aF = Fn3578(m, l3, l1+l2<<2, b+64, b+60, l2, y, aE+33679)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto D
	}
	if l2 != 0 {
		e = g
		goto f
	}
	if g != 0 {
		e = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+94797, b+32)
	a = m.M
	goto b
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
p:
	O = Fn3476(m, A)
	a = m.M
	if O != 0 {
		c = O
		goto d
	}
	i = 88
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	as = 0
	l = as
	r = c
	n = 89
	o = as
	goto n
y:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn3476(m, B)
	a = m.M
	if T == 0 {
		goto q
	}
	f = T
	goto l
A:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G21
	if aY == aZ {
		goto H
	}
	k = c
	ab = b + 64 | 4
	d = 0
	ac = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ad = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	if h == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
K:
	af = m.Env.PyObject_Vectorcall(m, k, ab, ac, h)
	a = m.M
	if d == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if af != 0 {
		s = af
		goto k
	}
	i = 88
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	k = D
	ab = b + 64
	d = E
	ac = 1
	goto I
J:
	if d == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	l = f
	r = k
	n = 88
	o = j
	goto n
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, A, B, I, C, J, aG, aH, K, aI, L, aJ, N int32
	var D, aK, q, aL, aM, aN, r, O, P, s, Q, E, F, R, aO, S int32
	var aP, T, aQ, k, aR, U, V, W, aS, aT, aU, t, X, Y, Z, d int32
	var aa, u, G, aV, aW, ab, n, c, g, ac, f, o, e, aX, ad, aY int32
	var ae, aZ, a0, af, ag, ah, a1, ai, a2, aj, a3, a4, j, a5, a6, h int32
	var ak, al, a7, am, a8, an, a9, ba, ao, v, ap, aq, ar, as, at, au int32
	var w, x, av, aw, ax, ay, i, az, l, y, aA, aB, z, aC, aD, p int32
	var bb int64
	_, _, _ = aN, aR, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74495
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	U = k + 7248
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto v
	}
	V = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto x
	}
	W = k + 24961
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	Z = m.G1
	Fn3629(m, Z+70659, 666, Z+4345)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = l
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = l
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto e
a:
	az = m.G1
	Fn3629(m, az+70659, i, az+4345)
	a = m.M
	l = 0
	goto h
b:
	if n == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	e = g
c:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[54])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto A
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aZ
B:
	if 0 <= af {
		goto C
	}
	w = 677
	x = e
D:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		i = w
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		i = w
		goto a
	}
	ax = w
	ay = x
E:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	i = ax
	goto a
j:
	aa = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = base.B2i32(d == aa)
	if d == aa {
		n = G
		c = u
		g = d
		goto b
	}
	aV = m.G11
	if d == aV {
		n = G
		c = u
		g = d
		goto b
	}
	aW = m.G5
	if d == aW {
		n = G
		c = u
		g = d
		goto b
	}
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ab {
		n = ab
		c = u
		g = d
		goto b
	}
	i = 684
	goto a
k:
	switch l2 + -1 {
	case 0:
		E = 0
		goto n
	case 1:
		goto F
	default:
		goto s
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
l:
	aG = m.G1
	aH = Fn3734(m, l3, l1+l2<<2, b+56, b+72, l2, A, aG+74495)
	a = m.M
	if aH < 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		D = K
		goto G
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto H
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	D = N
G:
	if l2 != 0 {
		d = D
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+94797, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		d = E
		goto j
	}
	aO = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto L
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = aQ
	g = T
	goto b
F:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	E = s
	goto n
t:
	U = k + 7675
	goto u
v:
	V = 1
	goto w
x:
	W = k + 95378
	goto y
z:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		i = 684
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	if o == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto c
A:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = a0
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[54])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aj == 0 {
		goto N
	}
	a3 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = a3
O:
	if j != 0 {
		goto P
	}
	i = 693
	goto a
N:
	a4 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = a4
	goto O
P:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
	h = m.Env.PyUnicode_Join(m, a6, j)
	a = m.M
	if h == 0 {
		w = 693
		x = j
		goto D
	}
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
	a7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if an == 0 {
		goto Q
	}
	a9 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, h)
	a = m.M
	ao = a9
R:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao < 0 {
		goto S
	}
	if 1073741823 < v {
		goto q
	}
	ap = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
	goto h
Q:
	ba = m.Env.PyObject_SetAttr(m, c, am, h)
	a = m.M
	ao = ba
	goto R
S:
	if !(v <= 1073741823) {
		i = 685
		goto a
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 685
	if at != 0 {
		i = au
		goto a
	}
	ax = au
	ay = h
	goto E
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, n, K, A, L, B, N, aF, aG, C, O, D, P int32
	var o, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, f, g int32
	var aN, aO, aP, aQ, U, V, p, H, I, W, aR, X, Y, h, aS, aT int32
	var Z, aa, ab, ac, d, ad, ae, i, q, r, s, t, aU, c, aV, af int32
	var u, ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, e, v int32
	var as, at, w, au, av, k, x, aW, aX, aY, y, aw, ax, z, ay, az int32
	var aA, l int32
	var aZ, aB, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+94797, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aA = m.G1
	Fn3773(m, aA+81447, 87, aA+2865)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 20 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[60]))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(X+844564+Y<<2)+432))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aS = m.Env.PyObject_Init(m, h, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
z:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		j = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 2012
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
A:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = c
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = c
		goto q
	}
	e = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = e
	goto d
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
C:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		k = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto C
	}
	G = S
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = G
	g = b + 72 + G<<2
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN == 0 {
		k = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aO != 0 {
		goto E
	}
	k = f + 1
	goto a
s:
	aK = m.G1
	aL = Fn3860(m, l3, K, b+56, b+72, l2, n, aK+82336)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto r
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn3860(m, l3, K, b+56, b+72, l2, n, aF+82336)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aQ == 0 {
		goto w
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto D
	}
	goto e
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
h:
	am = m.G1
	Fn3773(m, am+81447, 87, am+2865)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = j
	ar = ap
	goto q
l:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto x
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		j = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	j = ac
	goto h
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, j, bc, p, bd, V, be, bf, bg, bh, W, C, bi, X, bj, bk int32
	var h, Y, Z, aa, bl, bm, o, ab, D, ac, ad, ae, bn, bo, bp, bq int32
	var af, ag, br, ah, E, bs, ai, bt, bu, b, y, bv, bw, bx, by, aj int32
	var ak, al, am, z, an, F, bz, bA, s, A, ao, ap, aq, ar, as, at int32
	var G, au, bB, av, aw, c, bC, t, H, bD, d, bE, e, bF, bG, bH int32
	var bI, ax, bJ, ay, I, az, J, K, aA, aB, L, aC, bK, u, aD, N int32
	var O, aE, bL, aF, P, q, bM, bN, bO, B, Q, aG, R, aH, bP, aI int32
	var S, aJ, bQ, aK, v, T, bR, U, bS, f, aL, aM, bT, aN, g, aO int32
	var i, aP, aQ, aR, aS, w, aT, aU, aV, aW, k, l, n, aX, aY, aZ int32
	var a0, a1, a2, a3, bU, bV, r, a4, a5, bW, bX, a6, a7, a8, a9, x int32
	var ba int32
	bb = m.G0
	j = bb - 16
	m.G0 = j
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = 0
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = m.G5
	if l2 == bd {
		goto w
	}
	V = 87
	if l2 == 0 {
		c = V
		goto a
	}
	be = m.G1
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+56311)
	a = m.M
	c = V
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bC == 0 {
		goto x
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if H != 0 {
		goto y
	}
	d = 0
z:
	bE = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(bE)))
	if d == e {
		f = H
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bH&64 == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	if -1 < ax {
		goto m
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bJ&64 == 0 {
		goto m
	}
	ay = 1
	if d == e {
		u = ay
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= az {
		goto C
	}
	aD = 0
D:
	U = aD
n:
	if U == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)+88))
	f = bS
A:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aL
	if f != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	k = bT
	l = aL
	n = aN
d:
	if k == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 42710
	bU = m.G6
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	r = m.Env.PyObject_CallFunction(m, bV, a3+24961, j)
	a = m.M
	if r != 0 {
		goto F
	}
	if f == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 == 0 {
		a8 = f
		goto o
	}
b:
	a9 = m.G1
	Fn3773(m, a9+82336, c, a9+2865)
	a = m.M
x:
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3784(m, l0)
	a = m.M
	ba = x
v:
	m.G0 = j + 16
	return ba
w:
	bh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if X == 0 {
		goto G
	}
	bj = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	h = bj
H:
	Y = 88
	if h == 0 {
		c = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
I:
	aa = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	o = m.Env.PyObject_VectorcallMethod(m, bm, j+8, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		ad = D
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if o == 0 {
		c = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	bn = m.G12
	if o == bn {
		goto p
	}
	bo = m.G11
	if o == bo {
		goto p
	}
	bp = m.G5
	if o != bp {
		goto K
	}
p:
	bq = m.G12
	ag = base.B2i32(o == bq)
L:
	if ag != 0 {
		goto M
	}
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto N
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, E, ah)
	a = m.M
	b = bt
O:
	y = 90
	if b == 0 {
		c = y
		goto a
	}
	bv = m.G12
	if b == bv {
		goto q
	}
	bw = m.G11
	if b == bw {
		goto q
	}
	bx = m.G5
	if b != bx {
		goto P
	}
q:
	by = m.G12
	ak = base.B2i32(b == by)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if ak == 0 {
		goto R
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
S:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[70])))
	s = m.Env.PyObject_VectorcallMethod(m, bA, j+8, int32(-2147483647), F)
	a = m.M
	Fn3758(m, z)
	a = m.M
	A = 91
	if s == F {
		c = A
		goto a
	}
	ao = 0
	Fn3804(m, s, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		c = A
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = A
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	h = bk
	goto H
K:
	af = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= af {
		ag = af
		goto L
	}
	c = 89
	goto a
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = y
	goto a
M:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		x = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = bB
	goto g
N:
	bu = m.Env.PyObject_GetAttr(m, E, ah)
	a = m.M
	b = bu
	goto O
P:
	aj = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aj < 0 {
		goto T
	}
	ak = aj
	goto Q
R:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto g
y:
	bD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = bD
	goto z
h:
	bR = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bR
	goto n
m:
	if ax&67108864 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto U
	}
	T = 0
s:
	U = T
	goto n
c:
	aD = u
	goto D
B:
	L = d
V:
	if L == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aC != e {
		L = aC
		goto V
	}
	u = ay
	goto c
C:
	J = I + 16
	K = az + -1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = base.B2i32(aA == e)
	if aA == e {
		u = aB
		goto c
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto X
	}
	u = aB
	goto c
W:
	bK = m.G18
	u = base.B2i32(e == bK)
	goto c
U:
	O = e + 16
	aE = N
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bL {
		goto Z
	}
	aF = aE + -1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto Y
	}
	P = 0
aa:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	if -1 < bN {
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bO&64 == 0 {
		goto e
	}
	B = 1
	if d == q {
		v = B
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG < 1 {
		goto e
	}
	R = Q + 16
	aH = aG
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if bP == q {
		v = B
		goto f
	}
	aI = aH + -1
	if aI == 0 {
		goto e
	}
	R = R + 4
	aH = aI
	goto ac
Z:
	T = 1
	goto s
f:
	T = v
	goto s
ad:
	v = 0
	goto f
e:
	aK = P + 1
	if aK != N {
		P = aK
		goto aa
	}
	goto ad
ab:
	S = d
ae:
	if S == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aJ != q {
		S = aJ
		goto ae
	}
	v = B
	goto f
af:
	bQ = m.G18
	if q == bQ {
		v = B
		goto f
	}
	goto e
E:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
ag:
	i = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if i == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = f
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		k = w
		l = g
		n = 0
		goto d
	}
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		k = w
		l = g
		n = i
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		k = w
		l = g
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = w
	l = g
	n = i
	goto d
u:
	if i != 0 {
		goto aj
	}
	k = w
	l = g
	n = 0
	goto d
o:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto b
F:
	m.Env.PyException_SetCause(m, r, f)
	a = m.M
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetObject(m, bX, r)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto b
	}
	a8 = r
	goto o
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, C, aA, q, D, v, E, w, F, aB, aC, x, G, y, H int32
	var r, aD, aE, aF, aG, aH, I, z, A, J, aI, K, L, B, h, i int32
	var aJ, aK, aL, aM, N, aN, O, j, c, aO, P, aP, aQ, Q, R, e int32
	var aR, S, aS, T, aT, aU, U, V, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aa, ab, g, aZ, ac, a0, ad, a1, a2, ae, af, ag, a3, ah, a4 int32
	var ai, a5, a6, a7, a8, aj, ak, al, am, l, n, an, ao, d, ap, k int32
	var aq, ar, as, at, o, s, a9, ba, bb, t, au, av, u, aw, ax, ay int32
	var p int32
	var bc int64
	_, _ = aF, bb
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+94797, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ay = m.G1
	Fn4470(m, ay+71012, 104, ay+1187)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+94797, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if P == 0 {
		goto v
	}
	aP = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, j)
	a = m.M
	Q = aP
w:
	R = 0
	if R <= Q {
		goto x
	}
	d = 105
a:
	ap = m.G1
	Fn4470(m, ap+71012, d, ap+1187)
	a = m.M
	k = R
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		p = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		p = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = k
	goto e
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
z:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		o = z
		goto b
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto z
	}
	B = K
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		o = h
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	aG = m.G1
	aH = Fn4623(m, l3, D, b+56, b+72, l2, q, aG+74495)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aB = m.G1
	aC = Fn4623(m, l3, D, b+56, b+72, l2, q, aB+74495)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto u
	}
	N = h + 4
	if N != 2 {
		h = N
		i = i + 16
		goto A
	}
	goto f
v:
	aQ = m.Env.PyObject_SetAttr(m, c, O, j)
	a = m.M
	Q = aQ
	goto w
x:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		d = 106
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[74])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto G
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, e)
	a = m.M
	U = aT
H:
	if 0 <= U {
		goto I
	}
	l = e
	n = 106
m:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		d = n
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
G:
	aU = m.Env.PyObject_SetAttr(m, c, S, e)
	a = m.M
	U = aU
	goto H
I:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 107
		goto a
	}
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if Y == 0 {
		goto J
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, f)
	a = m.M
	Z = aX
K:
	if 0 <= Z {
		goto L
	}
	l = f
	n = 107
	goto m
J:
	aY = m.Env.PyObject_SetAttr(m, c, X, f)
	a = m.M
	Z = aY
	goto K
L:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 108
		goto a
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ad == 0 {
		goto M
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, g)
	a = m.M
	ae = a1
N:
	if 0 <= ae {
		goto O
	}
	l = g
	n = 108
	goto m
M:
	a2 = m.Env.PyObject_SetAttr(m, c, ac, g)
	a = m.M
	ae = a2
	goto N
O:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[77])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ai == 0 {
		goto P
	}
	a5 = m.G5
	a6 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, a5)
	a = m.M
	aj = a6
Q:
	if 0 <= aj {
		goto R
	}
	d = 109
	goto a
P:
	a7 = m.G5
	a8 = m.Env.PyObject_SetAttr(m, c, ah, a7)
	a = m.M
	aj = a8
	goto Q
R:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	goto j
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, aE, g, aF, A, aG, aH, aI, t, B, aJ, aK, C, aL, aM int32
	var aN, h, D, E, aO, aP, e, F, G, n, aQ, aR, aS, aT, H, I int32
	var J, K, aU, L, u, aV, N, aW, aX, f, j, aY, O, aZ, P, a0 int32
	var a1, Q, a2, a3, a4, a5, R, S, b, T, U, a6, a7, a8, a9, V int32
	var W, k, X, v, Y, ba, l, Z, o, aa, ab, bb, p, bc, bd, ac int32
	var q, w, ad, be, bf, bg, ae, bh, af, x, ag, bi, bj, bk, ah, bl int32
	var ai, aj, i, ak, al, bm, bn, r, am, y, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, c, z, bo, aB, s, aC int32
	_, _ = bg, bk
	aD = m.G0
	d = aD - 32
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = m.G5
	if l2 == aF {
		goto q
	}
	A = 197
	if l2 == 0 {
		c = A
		goto a
	}
	aG = m.G1
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+56311)
	a = m.M
	c = A
a:
	z = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == z {
		s = z
		goto d
	}
	aB = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, aB+62405, c, aB+1187)
	a = m.M
	s = z
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	aC = s
p:
	m.G0 = d + 32
	return aC
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = m.G9
	aK = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[78])))
	if B == aJ {
		goto r
	}
	aL = m.G32
	if B != aL {
		goto s
	}
r:
	aM = Fn4655(m, t, C)
	a = m.M
	h = aM
t:
	if h != 0 {
		goto u
	}
	c = 199
	goto a
s:
	aN = m.Env.PyObject_GetItem(m, t, C)
	a = m.M
	h = aN
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
v:
	E = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aP, d+24, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	n = 200
	if e == 0 {
		c = n
		goto a
	}
	aQ = m.G12
	if e == aQ {
		goto h
	}
	aR = m.G11
	if e == aR {
		goto h
	}
	aS = m.G5
	if e != aS {
		goto w
	}
h:
	aT = m.G12
	I = base.B2i32(e == aT)
x:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if I == 0 {
		goto b
	}
	aU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[81])))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if N == 0 {
		goto y
	}
	aW = m.T0[N].(func(*base.Module, int32, int32) int32)(m, u, L)
	a = m.M
	f = aW
z:
	j = 201
	if f == 0 {
		c = j
		goto a
	}
	aY = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[82])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if P == 0 {
		goto A
	}
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+12646)
	a = m.M
	if a1 != 0 {
		goto e
	}
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Q != 0 {
		b = Q
		goto j
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 != 0 {
		goto e
	}
	a3 = m.G1
	a4 = m.G14
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+45831)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		c = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	goto a
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		c = j
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = j
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		c = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = n
	goto a
w:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		goto C
	}
	I = H
	goto x
b:
	bb = m.G1
	p = 202
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	ac = m.Env.PySequence_Contains(m, bc, bd)
	a = m.M
	if ac < 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac != 1 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if w != 0 {
		goto E
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 5178
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ad+55760, d)
	a = m.M
	c = p
	goto a
y:
	aX = m.Env.PyObject_GetAttr(m, u, L)
	a = m.M
	f = aX
	goto z
j:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a6 = m.G12
	if b == a6 {
		goto l
	}
	a7 = m.G11
	if b == a7 {
		goto l
	}
	a8 = m.G5
	if b != a8 {
		goto F
	}
l:
	a9 = m.G12
	W = base.B2i32(b == a9)
G:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 0 {
		goto H
	}
	if 1073741823 < k {
		goto m
	}
	X = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		l = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = ba
c:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = l
	if o == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
A:
	R = 0
	S = m.Env.PyObject_Call(m, f, O, R)
	a = m.M
	if S == R {
		goto e
	}
	b = S
	goto j
F:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if V < 0 {
		goto B
	}
	W = V
	goto G
H:
	if 1073741823 < k {
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	if k == 1073741823 {
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		l = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = b
	goto c
n:
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
I:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	r = m.Env.PyObject_VectorcallMethod(m, bn, d+24, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto f
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		ao = y
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto f
	}
	ao = an
J:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if r == 0 {
		c = p
		goto a
	}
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
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		s = as
		goto d
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	s = au
	goto d
D:
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if x != 0 {
		goto K
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag + 65511
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, ag+55760, d+16)
	a = m.M
	c = p
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		af = q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = bh
L:
	aj = af + 24
	goto n
K:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		ai = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = bl
M:
	aj = ai + 8
	goto n
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, B, C, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var c, aO, O, aP, P, aQ, u, aR, aS, aT, Q, R, aU, f, D, S int32
	var v, aV, T, aW, U, aX, aY, i, V, W, X, aZ, w, a0, a1, a2 int32
	var Y, d, Z, aa, a3, ab, a4, ac, a5, a6, j, ad, a7, x, a8, a9 int32
	var ba, ae, e, af, ag, bb, ah, bc, ai, bd, be, k, aj, ak, bf, y int32
	var bg, bh, bi, al, g, am, an, E, bj, bk, bl, ao, ap, bm, bn, bo int32
	var F, G, H, I, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var J, l, n, o, p, q, aC, aD, z, A, aE, aF, aG, r int32
	var bp int64
	_, _ = aN, aT
	K = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aI = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == K {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+94797, b)
	a = m.M
a:
	aG = m.G1
	Fn4859(m, aG+77481, 449, aG+1878)
	a = m.M
	r = 0
c:
	m.G0 = b + 96
	return r
g:
	D = 451
	S = 0
	if f != 0 {
		goto t
	}
	v = 0
	l = v
	n = v
	o = v
	p = v
	q = D
b:
	Fn4830(m, l)
	a = m.M
	Fn4830(m, n)
	a = m.M
	Fn4830(m, o)
	a = m.M
	Fn4830(m, p)
	a = m.M
	aC = m.G1
	Fn4859(m, aC+77481, q, aC+1878)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		r = S
		goto c
	}
	z = aD
	A = S
u:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		r = A
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		r = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = A
	goto c
v:
	aU = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = aU
	goto g
w:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[86])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto v
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = aQ
	goto g
e:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto d
f:
	aJ = m.G1
	aK = Fn4959(m, l3, l1+l2<<2, b+64, b+60, l2, B, aJ+77959)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < 0 {
		goto w
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+94797, b+32)
	a = m.M
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
t:
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto z
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	i = aX
A:
	if i != 0 {
		goto B
	}
	V = 0
	as = f
	at = V
	au = V
C:
	l = as
	n = 0
	o = at
	p = au
	q = D
	goto b
z:
	aY = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	i = aY
	goto A
h:
	J = 0
	l = J
	n = i
	o = J
	p = J
	q = D
	goto b
i:
	aB = 0
	l = d
	n = j
	o = aB
	p = aB
	q = 452
	goto b
j:
	l = d
	n = k
	o = e
	p = 0
	q = 452
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	z = c
	A = ar
	goto u
B:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aZ = m.G1
	w = m.Env.PyObject_Str(m, i)
	a = m.M
	if w == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = m.G20
	if a1 == a2 {
		d = w
		goto E
	}
	Y = Fn4995(m, w, a0)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = Y
E:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a3 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[89])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ac == 0 {
		goto F
	}
	a5 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	j = a5
G:
	if j != 0 {
		goto H
	}
	ad = 0
	aj = ad
	ak = ad
I:
	l = d
	n = 0
	o = aj
	p = ak
	q = 452
	goto b
F:
	a6 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	j = a6
	goto G
J:
	bf = m.G1
	y = m.Env.PyObject_Str(m, k)
	a = m.M
	if y == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[88])))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = m.G20
	if bh == bi {
		g = y
		goto K
	}
	al = Fn4995(m, y, bg)
	a = m.M
	if al == 0 {
		goto j
	}
	g = al
K:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	E = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = 25
	G = 31
	H = 2
	I = 7
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = Fn4996(m, b+64, 6, bm+bn+bo+4, ap<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ap)>>(uint(H)%32))&I|(ao<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ao)>>(uint(H)%32))&I)|(aq<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aq)>>(uint(H)%32))&I))
	a = m.M
	if ar != 0 {
		goto D
	}
	as = d
	at = e
	au = g
	goto C
H:
	a7 = m.G1
	x = m.Env.PyObject_Str(m, j)
	a = m.M
	if x == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G20
	if a9 == ba {
		e = x
		goto L
	}
	ae = Fn4995(m, x, a8)
	a = m.M
	if ae == 0 {
		goto i
	}
	e = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto M
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	k = bd
N:
	if k != 0 {
		goto J
	}
	aj = e
	ak = 0
	goto I
M:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	k = be
	goto N
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aH, b, aI, D, E, O, aJ, aK, k, u, aL, aM, aN, v, P int32
	var c, aO, Q, aP, R, aQ, w, aR, aS, aT, S, T, aU, d, U, F int32
	var aV, V, W, aW, aX, aY, X, aZ, Y, a0, s, Z, aa, a1, x, a2 int32
	var y, a3, a4, e, ab, a5, a6, ac, ad, ae, af, a7, G, z, ag, a8 int32
	var a9, l, n, ba, A, bb, bc, bd, ah, f, ai, aj, be, ak, bf, al int32
	var bg, bh, i, bi, B, bj, bk, bl, am, j, an, ao, bm, bn, ap, bo int32
	var bp, aq, ar, as, at, au, C, H, I, J, av, aw, ax, ay, az, aA int32
	var aB, K, L, o, p, q, r, aC, aD, g, h, aE, aF, aG, t int32
	var bq int64
	var br float64
	_, _ = aN, aT
	N = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aI = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == N {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+94797, b)
	a = m.M
a:
	aG = m.G1
	Fn4859(m, aG+76987, 454, aG+1878)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
k:
	U = 456
	F = 0
	if d == F {
		K = U
		goto f
	}
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	if d != V {
		goto v
	}
	s = 1
e:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	a1 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if s == 0 {
		goto w
	}
	if y == 0 {
		goto x
	}
	a3 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = a3
y:
	ab = 457
	if e == 0 {
		K = ab
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G20
	if a5 != a6 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto A
	}
	g = c
	h = e
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		t = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = h
	goto d
B:
	aU = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	d = aU
	goto k
C:
	if k == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
g:
	aO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if R == 0 {
		goto B
	}
	aQ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	d = aQ
	goto k
i:
	if l2 != 1 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto g
j:
	aJ = m.G1
	aK = Fn4959(m, l3, l1+l2<<2, b+64, b+60, l2, D, aJ+77101)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+94797, b+32)
	a = m.M
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto j
c:
	Fn4830(m, o)
	a = m.M
	Fn4830(m, p)
	a = m.M
	Fn4830(m, r)
	a = m.M
	aC = m.G1
	Fn4859(m, aC+76987, q, aC+1878)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		t = F
		goto d
	}
	g = aD
	h = F
	goto b
f:
	L = 0
	o = L
	p = L
	q = K
	r = L
	goto c
m:
	aB = 0
	o = aB
	p = l
	q = n
	r = aB
	goto c
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	g = c
	h = aA
	goto b
F:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 1073741823 {
		goto G
	}
	g = c
	h = C
	goto b
h:
	o = H
	p = 0
	q = I
	r = J
	goto c
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G34
	if W != aW {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX&-6 != 8 {
		s = 0
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = base.B2i32(a0 == 1)
	goto e
H:
	aY = m.G33
	if W == aY {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		s = base.F64_eq(br, float64(1))
		goto e
	}
	X = 0
	aZ = m.Env.PyObject_RichCompare(m, d, V, int32(2))
	a = m.M
	Y = Fn4966(m, aZ)
	a = m.M
	if X <= Y {
		s = Y
		goto e
	}
	H = d
	I = U
	J = X
	goto h
w:
	if y == 0 {
		goto I
	}
	a8 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	l = a8
J:
	n = 459
	if l == 0 {
		K = n
		goto f
	}
	ba = m.G1
	A = m.Env.PyObject_Str(m, l)
	a = m.M
	if A == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[88])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = m.G20
	if bc == bd {
		f = A
		goto K
	}
	ah = Fn4995(m, A, bb)
	a = m.M
	if ah == 0 {
		goto m
	}
	f = ah
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	be = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if al == 0 {
		goto L
	}
	bg = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	i = bg
M:
	if i != 0 {
		goto N
	}
	H = f
	I = n
	J = 0
	goto h
x:
	a4 = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = a4
	goto y
q:
	if 1073741823 < G {
		g = c
		h = z
		goto b
	}
	ag = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		az = e
		aA = z
		goto n
	}
	g = c
	h = z
	goto b
z:
	ae = m.Env.PyObject_Str(m, e)
	a = m.M
	if ae != 0 {
		goto O
	}
	af = 0
	o = e
	p = af
	q = ab
	r = af
	goto c
A:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	G = ad
	z = e
	goto q
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	G = a7
	z = ae
	goto q
I:
	a9 = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	l = a9
	goto J
L:
	bh = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	i = bh
	goto M
N:
	bi = m.G1
	B = m.Env.PyObject_Str(m, i)
	a = m.M
	if B == 0 {
		o = f
		p = i
		q = n
		r = 0
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[88])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G20
	if bk == bl {
		j = B
		goto r
	}
	am = Fn4995(m, B, bj)
	a = m.M
	if am != 0 {
		j = am
		goto r
	}
	o = f
	p = i
	q = n
	r = 0
	goto c
r:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = 25
	as = 31
	at = 2
	au = 7
	C = Fn4996(m, b+64, 3, bo+bp+1, aq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(aq)>>(uint(at)%32))&au|(ap<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(ap)>>(uint(at)%32))&au))
	a = m.M
	if C != 0 {
		goto F
	}
	H = f
	I = n
	J = j
	goto h
G:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		g = c
		h = C
		goto b
	}
	az = j
	aA = C
	goto n
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, N, aJ, v, O, D, P, E, Q, aK, aL, F, R, G, S int32
	var w, aM, aN, aO, aP, aQ, T, H, I, U, aR, V, W, J, k, l int32
	var aS, aT, aU, aV, X, aW, Y, n, e, aX, Z, aY, aZ, c, f, a0 int32
	var aa, a1, ab, a2, a3, g, K, ac, h, ad, ae, af, ag, a4, ah, a5 int32
	var ai, a6, a7, d, L, a8, aj, a9, ak, ba, bb, i, o, al, am, an int32
	var ao, ap, aq, ar, as, p, q, r, s, at, au, av, aw, ax, ay, x int32
	var y, az, aA, j, z, aB, aC, t, A, bc, bd, be, B, aD, aE, C int32
	var aF, aG, aH, u int32
	var bf int64
	_, _ = aO, be
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bf = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto j
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 5941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, w+94797, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aH = m.G1
	Fn4859(m, aH+5922, 864, aH+1878)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 5941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, A+94797, b+32)
	a = m.M
	goto b
x:
	t = k + 2
	goto a
y:
	t = k + 3
	goto a
e:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto z
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	c = aY
A:
	f = 0
	if c == f {
		p = f
		q = f
		r = f
		s = f
		goto f
	}
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto B
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	g = a2
C:
	if g != 0 {
		goto D
	}
	K = 0
	p = K
	q = c
	r = K
	s = K
f:
	Fn4830(m, q)
	a = m.M
	Fn4830(m, r)
	a = m.M
	Fn4830(m, s)
	a = m.M
	Fn4830(m, p)
	a = m.M
	at = m.G1
	Fn4859(m, at+5922, 866, at+1878)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		x = au
		y = f
		goto k
	}
	j = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = j
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		u = j
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = j
	goto d
l:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto E
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
F:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		t = H
		goto a
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto F
	}
	J = V
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = J
	l = b + 72 + J<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		t = k
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto H
	}
	t = k + 1
	goto a
u:
	aP = m.G1
	aQ = Fn4959(m, l3, O, b+56, b+72, l2, v, aP+5941)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aK = m.G1
	aL = Fn4959(m, l3, O, b+56, b+72, l2, v, aK+5941)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto j
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto y
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto G
	}
	goto e
z:
	aZ = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	c = aZ
	goto A
k:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		j = y
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		j = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
	goto h
M:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	x = e
	y = ap
	goto k
B:
	a3 = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	g = a3
	goto C
D:
	ac = 0
	h = Fn4975(m, c, g, ac)
	a = m.M
	if h == 0 {
		p = ac
		q = c
		r = g
		s = 0
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ai == 0 {
		goto N
	}
	a6 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	d = a6
O:
	L = 0
	if d == L {
		aq = L
		goto q
	}
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[98])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto P
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, n, aj)
	a = m.M
	i = ba
Q:
	if i == 0 {
		ar = L
		as = d
		goto r
	}
	o = Fn4975(m, d, i, 0)
	a = m.M
	if o != 0 {
		goto R
	}
	p = 0
	q = i
	r = d
	s = h
	goto f
N:
	a7 = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	d = a7
	goto O
r:
	p = ar
	q = 0
	r = as
	s = h
	goto f
q:
	ar = aq
	as = 0
	goto r
P:
	bb = m.Env.PyObject_GetAttr(m, n, aj)
	a = m.M
	i = bb
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ap = m.Env.PyNumber_FloorDivide(m, h, o)
	a = m.M
	if ap != 0 {
		goto M
	}
	aq = o
	goto q
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, aF, G, H, e, j, s, I, J, t, aG, aH, K, L, N int32
	var u, v, w, O, P, x, Q, y, aI, R, S, aJ, aK, z, T, A int32
	var U, V, aL, aM, g, W, X, Y, Z, aa, ab, ac, ad, k, ae, l int32
	var aN, aO, aP, f, aQ, af, aR, ag, aS, aT, c, B, aU, ah, ai, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, n, C, D, aj, ak, d int32
	var al, a6, a7, a8, am, h, o, an, a9, ba, i, ao, ap, E, aq, ar int32
	var as, at, F, au, p, av, aw, ax, ay, q, bb, bc, bd, r, az, aA int32
	var aB, aC, aD int32
	var be int64
	_, _ = aP, bd
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = m.G1
	G = 1
	if G < l2 {
		goto p
	}
	H = G
q:
	e = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	if l2 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
r:
	J = 1
	if l2 < J {
		goto t
	}
	t = J
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&4 == 0 {
		goto v
	}
	K = 2
	L = l1 + l2<<(uint(K)%32)
	N = t << (uint(K) % 32)
	u = b + 64 + N
	v = 0
w:
	w = v << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+w)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto x
	}
	x = u + 4
	Q = P
	y = b + 52 + N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aI == O {
		goto z
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != 0 {
		x = x + R
		Q = S
		y = y + R
		goto y
	}
x:
	aJ = m.G1
	aK = Fn5295(m, O, b+64, u, b+56, aJ+76025)
	a = m.M
	switch aK + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto A
	}
i:
	V = v + 1
	if V != j {
		v = V
		goto w
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		f = g
		goto d
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto C
	}
	X = l2
	Y = W
D:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto D
	}
	ab = Z
C:
	if uint32(l2+6) < 7 {
		f = g
		goto d
	}
	ac = ab + -1
E:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto E
	}
	f = g
d:
	aQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[101])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ag == 0 {
		goto F
	}
	aS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	c = aS
G:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G20
	if B != aU {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto I
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = ai
	aj = c
J:
	if 1073741823 < D {
		goto k
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	d = aj
I:
	al = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn5348(m, b+64, 3, a8+38, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto K
	}
	if 1073741823 < o {
		goto l
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = Fn5122(m, ba, b+60, -2147483647)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	E = 0
	Fn5167(m, i, E, E, E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar == 0 {
		F = i
		goto e
	}
a:
	au = m.G1
	Fn5134(m, au+75934, 282, au+2003)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	m.G0 = b + 80
	return 0
p:
	H = l2
	goto q
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aD = m.G1
	Fn5134(m, aD+75934, 281, aD+2003)
	a = m.M
	goto g
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, q+94797, b+32)
	a = m.M
	goto c
h:
	if l2 < 1 {
		goto L
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	f = k
	goto d
t:
	t = l2
	goto u
v:
	aL = m.G1
	aM = Fn5297(m, l3, b+64, b+52, t, j, aL+76025, 1)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto B
A:
	A = *(*int32)(unsafe.Add(a, uint32(L+w)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	z = *(*int32)(unsafe.Add(a, uint32(L+w)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, l+94797, b)
	a = m.M
	goto b
F:
	aT = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	c = aT
	goto G
e:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
K:
	if 1073741823 < o {
		goto a
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	F = d
	goto e
P:
	if 1073741823 < C {
		goto a
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		F = c
		goto e
	}
	goto a
H:
	aV = m.G34
	if B != aV {
		goto Q
	}
	aW = m.G34
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = aY
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto P
	}
	D = C
	aj = n
	goto J
Q:
	aZ = m.G33
	if B == aZ {
		a0 = m.G33
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		n = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	a5 = m.Env.PyObject_Format(m, c, a4)
	a = m.M
	n = a5
	goto o
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, aJ, G, H, Q, I, aK, aL, h, y, aM, aN, aO, z int32
	var R, c, aP, S, aQ, T, aR, A, aS, aT, aU, U, V, aV, B, J int32
	var W, f, aW, X, aX, Y, aY, aZ, i, Z, C, a0, aa, a1, ab, a2 int32
	var a3, o, ac, ad, D, a4, ae, a5, af, a6, a7, d, ag, a8, a9, ba int32
	var bb, ah, ai, aj, j, ak, al, am, an, g, bc, ao, bd, ap, be, bf int32
	var e, bg, bh, bi, bj, aq, ar, k, as, at, au, av, l, n, p, K int32
	var L, aw, bk, ax, N, O, ay, az, aA, aB, aC, q, r, s, t, u int32
	var v, w, aD, aE, E, F, aF, aG, aH, x int32
	var bl int64
	_, _ = aO, aU
	P = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aJ = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 95378
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, A+94797, b)
	a = m.M
a:
	aH = m.G1
	Fn5134(m, aH+83576, 400, aH+2003)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
i:
	J = 401
	W = 0
	if B != 0 {
		goto r
	}
	Z = 0
s:
	C = 0
	ay = C
	az = C
	aA = Z
	aB = C
	aC = C
t:
	q = ay
	r = az
	s = 0
	t = J
	u = aA
	v = aB
	w = aC
e:
	Fn5093(m, s)
	a = m.M
	Fn5093(m, u)
	a = m.M
	Fn5093(m, v)
	a = m.M
	Fn5093(m, w)
	a = m.M
	Fn5093(m, r)
	a = m.M
	Fn5093(m, q)
	a = m.M
	aD = m.G1
	Fn5134(m, aD+83576, t, aD+2003)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		x = W
		goto d
	}
	E = aE
	F = W
u:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		x = F
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		x = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = F
	goto d
v:
	aV = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	B = aV
	goto i
w:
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
f:
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[106])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if T == 0 {
		goto v
	}
	aR = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	B = aR
	goto i
g:
	if l2 != 1 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	c = z
	goto f
h:
	I = 0
	aK = m.G1
	aL = Fn5294(m, l3, l1+l2<<2, b+64, I, b+76, l2, G, aK+83668, I)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < I {
		goto w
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, y+94797, b+32)
	a = m.M
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
z:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[108])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto A
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a6
B:
	if d != 0 {
		goto C
	}
	ag = 0
	N = ag
	O = ag
j:
	q = 0
	r = N
	s = i
	t = 402
	u = f
	v = o
	w = O
	goto e
k:
	D = 0
	q = D
	r = D
	s = ac
	t = J
	u = ad
	v = D
	w = D
	goto e
D:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[107])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto E
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	o = a2
F:
	if o != 0 {
		goto z
	}
	ac = i
	ad = f
	goto k
r:
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if f == 0 {
		ac = B
		ad = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[106])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto G
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	i = aY
H:
	if i != 0 {
		goto D
	}
	Z = f
	goto s
G:
	aZ = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	i = aZ
	goto H
E:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	o = a3
	goto F
A:
	a7 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a7
	goto B
C:
	a8 = m.G12
	if d == a8 {
		goto l
	}
	a9 = m.G11
	if d == a9 {
		goto l
	}
	ba = m.G5
	if d != ba {
		goto I
	}
l:
	bb = m.G12
	aj = base.B2i32(d == bb)
J:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto K
	}
	if 1073741823 < j {
		goto m
	}
	ak = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		g = al
		goto b
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	g = an
b:
	bc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ap == 0 {
		goto L
	}
	be = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = be
M:
	if e != 0 {
		goto N
	}
	N = 0
	O = g
	goto j
I:
	ah = 0
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < ah {
		N = d
		O = ah
		goto j
	}
	aj = ai
	goto J
K:
	if 1073741823 < j {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = d
	goto b
L:
	bf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bf
	goto M
N:
	bg = m.G12
	if e == bg {
		goto n
	}
	bh = m.G11
	if e == bh {
		goto n
	}
	bi = m.G5
	if e != bi {
		goto O
	}
n:
	bj = m.G12
	ar = base.B2i32(e == bj)
P:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar != 0 {
		goto Q
	}
	if 1073741823 < k {
		goto o
	}
	as = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
c:
	n = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if n != 0 {
		goto R
	}
	q = 0
	r = l
	s = i
	t = J
	u = f
	v = o
	w = g
	goto e
O:
	aq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto P
	}
	q = e
	r = 0
	s = i
	t = 402
	u = f
	v = o
	w = g
	goto e
Q:
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = e
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == 0 {
		K = 0
		ay = n
		az = K
		aA = f
		aB = K
		aC = K
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		ax = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = bk
S:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ax
	E = c
	F = p
	goto u
}
func Fn5424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, d, j, N, O, P, t, u, v, Q, R, w, k int32
	var x, y, z, A, S, T, U, V, B, f, C, D, g int32
	var W int64
	_, _, _ = K, P, V
	p = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	F = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 84962
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 95378
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+94797, b+16)
	a = m.M
a:
	z = m.G1
	Fn5134(m, z+84928, 952, z+2003)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
c:
	if c == 0 {
		g = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = f
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn5093(m, d)
	a = m.M
	B = m.G1
	Fn5134(m, B+84928, 952, B+2003)
	a = m.M
	f = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	S = m.G1
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+55760, b)
	a = m.M
	goto g
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
l:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(s)+8))
	w = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if w != 0 {
		goto m
	}
	A = Q + 34505
	goto h
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d != 0 {
		goto k
	}
	A = L + 19213
	goto h
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
f:
	o = 0
	G = m.G1
	H = Fn5294(m, l3, l1+l2<<2, b+80, o, b+92, l2, l, G+84962, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h + 84962
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+48)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	goto f
m:
	k = Fn5423(m, w, d, c)
	a = m.M
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = k
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto c
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, H, aE, p, I, x, J, y, K, z, aF, aG, A, L, B int32
	var N, q, aH, aI, aJ, C, aK, aL, O, D, E, P, aM, Q, R, F int32
	var i, j, aN, aO, aP, aQ, S, aR, T, d, c, aS, U, aT, aU, V int32
	var G, aV, W, aW, X, aX, aY, aZ, a0, Y, a1, Z, a2, aa, a3, a4 int32
	var e, a5, ab, a6, ac, a7, a8, ad, ae, af, a9, ag, ba, ah, bb, bc int32
	var f, bd, ai, be, aj, bf, bg, ak, al, am, an, ao, ap, r, s, aq int32
	var ar, g, as, at, k, l, au, av, h, t, aw, ax, n, u, bh, bi int32
	var bj, v, ay, az, w, aA, aB, aC, o int32
	var bk int64
	_, _ = aJ, bj
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bk = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+94797, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aC = m.G1
	Fn5134(m, aC+69425, 1138, aC+2003)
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
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+94797, b+32)
	a = m.M
	goto c
r:
	n = i + 2
	goto b
s:
	n = i + 3
	goto b
f:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[106])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if U == 0 {
		goto t
	}
	aT = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aT
u:
	G = 0
	if G <= V {
		goto v
	}
	g = 1139
a:
	as = m.G1
	Fn5134(m, as+69425, g, as+2003)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		h = G
		goto h
	}
	k = G
	l = at
k:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		h = k
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		h = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		o = h
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
l:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto w
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
x:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto x
	}
	F = Q
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
y:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		n = i
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto z
	}
	n = i + 1
	goto b
o:
	C = 0
	aK = m.G1
	aL = Fn5294(m, l3, I, b+56, C, b+72, l2, p, aK+74495, C)
	a = m.M
	if aL < C {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aF = m.G1
	aG = Fn5294(m, l3, I, b+56, z, b+72, l2, p, aF+74495, z)
	a = m.M
	if aG < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
z:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto s
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto y
	}
	goto f
t:
	aU = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aU
	goto u
v:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if X == 0 {
		goto E
	}
	aX = m.G5
	aY = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aX)
	a = m.M
	Y = aY
F:
	if 0 <= Y {
		goto G
	}
	g = 1140
	goto a
E:
	aZ = m.G5
	a0 = m.Env.PyObject_SetAttr(m, c, W, aZ)
	a = m.M
	Y = a0
	goto F
G:
	a1 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[114])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aa == 0 {
		goto H
	}
	a3 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a3
I:
	if e != 0 {
		goto J
	}
	g = 1141
	goto a
H:
	a4 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a4
	goto I
J:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[114])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ac == 0 {
		goto K
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, e)
	a = m.M
	ad = a7
L:
	if 0 <= ad {
		goto M
	}
	r = 1141
	s = e
N:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		g = r
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto a
K:
	a8 = m.Env.PyObject_SetAttr(m, c, ab, e)
	a = m.M
	ad = a8
	goto L
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a9 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[115])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ah == 0 {
		goto O
	}
	bb = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	f = bb
P:
	if f != 0 {
		goto Q
	}
	g = 1142
	goto a
O:
	bc = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	f = bc
	goto P
Q:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if aj == 0 {
		goto R
	}
	bf = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, f)
	a = m.M
	ak = bf
S:
	if 0 <= ak {
		goto T
	}
	r = 1142
	s = f
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ai, f)
	a = m.M
	ak = bg
	goto S
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		l = c
		goto k
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
	l = c
	goto k
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, au, c, av, A, B, N, aw, ax, h, u, ay, az, aA, v, O int32
	var g, aB, P, aC, aD, aE, aF, Q, w, aG, aH, aI, R, S, aJ, x int32
	var b, aK, T, aL, aM, aN, aO, k, C, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, X, aV, Y, aW, l, aX, D, d, aY, aZ, Z, a0, E, aa int32
	var a1, ab, f, a2, a3, a4, a5, a6, y, ac, ad, a7, z, F, ae, af int32
	var ag, ah, ai, n, aj, G, H, I, a8, a9, J, ak, ba, bb, o, p int32
	var q, al, bc, bd, K, e, am, an, i, ao, ap, be, bf, r, aq, j int32
	var ar, as, at, s int32
	var bg int64
	var t float64
	_, _ = aA, aI
	L = 0
	au = m.G0
	c = au - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bg
	if l3 == L {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 43948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+94797, c)
	a = m.M
b:
	at = m.G1
	Fn5477(m, at+43943, 252, at+3391)
	a = m.M
	s = 0
f:
	m.G0 = c + 80
	return s
j:
	if g == 0 {
		s = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		s = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		s = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto f
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	be = m.G11
	bf = m.G12
	if i != 0 {
		goto u
	}
	r = be
v:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		j = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	j = r
	goto j
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto c
d:
	e = 0
	goto a
k:
	e = base.B2i32(K == 0)
	goto a
w:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = bc - bd
	goto k
e:
	Fn5445(m, p)
	a = m.M
	Fn5445(m, q)
	a = m.M
	al = m.G1
	Fn5477(m, al+43943, 253, al+3391)
	a = m.M
	j = 0
	goto j
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	x = 0
	b = Fn5667(m, g, x, x)
	a = m.M
	if b != 0 {
		goto y
	}
	p = 0
	q = x
	goto e
z:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[117])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aC != 0 {
		goto x
	}
	aD = m.G1
	aE = m.G29
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+59561)
	a = m.M
	Q = 0
	p = Q
	q = Q
	goto e
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		g = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	g = v
	goto g
n:
	aw = m.G1
	ax = Fn5627(m, l3, l1+l2<<2, c+64, c+76, l2, A, aw+43948)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 43948
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+94797, c+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	goto n
y:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[118])))
	if b == T {
		i = 1
		goto c
	}
	aL = m.G5
	if b == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G20
	if aM != aN {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = k & 32
	U = int32(uint32(k)>>2) & 7
	if U == 1 {
		goto C
	}
	if U != 2 {
		goto D
	}
	if C == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	V = 28
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b+V))))
	l = aP
h:
	if l == 46 {
		i = 1
		goto c
	}
l:
	d = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	if d == 0 {
		p = b
		q = x
		goto e
	}
	aY = m.G5
	if d != aY {
		goto H
	}
	aZ = m.G5
	if b != aZ {
		goto p
	}
	e = 1
	goto a
B:
	aX = m.Env.PyObject_RichCompare(m, b, T, int32(2))
	a = m.M
	D = Fn5651(m, aX)
	a = m.M
	if 0 <= D {
		goto I
	}
	p = b
	q = 0
	goto e
D:
	if C == 0 {
		goto J
	}
	if k&64 != 0 {
		goto K
	}
	X = 28
L:
	Y = b + X
M:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = aW
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	l = aU
	goto h
C:
	if C == 0 {
		goto N
	}
	if k&64 != 0 {
		goto O
	}
	W = 28
P:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+W))))
	l = aQ
	goto h
F:
	V = 20
	goto G
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	l = aS
	goto h
O:
	W = 20
	goto P
J:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = aV
	goto M
K:
	X = 20
	goto L
I:
	if D != 0 {
		i = D
		goto c
	}
	goto l
q:
	p = b
	q = d
	goto e
i:
	if 0 <= o {
		e = o
		goto a
	}
	goto q
p:
	ba = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	bb = Fn5651(m, ba)
	a = m.M
	o = bb
	goto i
H:
	if b == d {
		e = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G33
	if Z != a0 {
		goto Q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(E) {
		goto R
	}
	aa = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(t, base.F64_convert_i32_s(a1*(aa-E&3))) != 0 {
		e = aa
		goto a
	}
	goto d
Q:
	a7 = m.G34
	if Z != a7 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != F {
		goto S
	}
	n = int32(uint32(z) >> 3)
T:
	if n == 0 {
		e = 1
		goto a
	}
	if n == 1 {
		goto w
	}
	aj = n<<2 + 8
	G = n
	H = b + aj
	I = d + aj
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a8 - a9
	if uint32(G) < 2 {
		K = J
		goto k
	}
	ak = -4
	if J == 0 {
		G = G + -1
		H = H + ak
		I = I + ak
		goto U
	}
	K = J
	goto k
R:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto d
	}
	ab = E & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(ab) {
		goto d
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
W:
	f = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	if f == 0 {
		goto q
	}
	a2 = m.G12
	if f == a2 {
		goto r
	}
	a3 = m.G11
	if f == a3 {
		goto r
	}
	a4 = m.G5
	if f != a4 {
		goto X
	}
r:
	a5 = m.G12
	y = base.B2i32(f == a5)
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		o = y
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		o = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = y
	goto i
V:
	if ab == 0 {
		goto d
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto W
X:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	y = a6
	goto Y
S:
	ae = 3
	af = z & ae
	if af != F&ae {
		e = 0
		goto a
	}
	ag = 0
	ah = 3
	ai = int32(uint32(z) >> (uint(ah) % 32))
	if base.B2i32(ai-int32(uint32(F)>>(uint(ah)%32)) != ag)&base.B2i32(af != 1) != 0 {
		e = ag
		goto a
	}
	n = ai
	goto T
u:
	r = bf
	goto v
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn5816(m, aA+61113, 148, aA+2650)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 61119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn5902(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn5903(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 160
h:
	aq = m.G1
	Fn5816(m, aq+61113, r, aq+2650)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn5894(m, l3, L, b+64, b+56, l2, n, aI+61119)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn5894(m, l3, L, b+64, b+56, l2, n, aD+61119)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G21
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn5815(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 161
	goto h
x:
	ab = m.G1
	Fn5816(m, ab+61113, 159, ab+2650)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 161
	goto h
p:
	aa = Fn5825(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 161
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn5816(m, aA+5718, 192, aA+2650)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn5902(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn5903(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 195
h:
	aq = m.G1
	Fn5816(m, aq+5718, r, aq+2650)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn5894(m, l3, L, b+64, b+56, l2, n, aI+5724)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn5894(m, l3, L, b+64, b+56, l2, n, aD+5724)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G21
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn5815(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 196
	goto h
x:
	ab = m.G1
	Fn5816(m, ab+5718, 194, ab+2650)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[124])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 196
	goto h
p:
	aa = Fn5825(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 196
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, aI, A, B, N, aJ, aK, f, p, aL, aM, aN, q, O int32
	var c, C, aO, P, Q, r, aP, aQ, aR, R, S, s, aS, aT, D, E int32
	var T, U, V, W, X, g, k, Y, Z, aa, ab, ac, ad, ae, F, aU int32
	var aV, af, ag, ah, h, aW, aX, aY, aZ, G, a0, ai, aj, a1, H, a2 int32
	var i, d, t, a3, a4, a5, a6, a7, ak, al, am, I, an, u, a8, ao int32
	var ap, aq, ar, as, at, au, av, J, v, K, e, w, aw, a9, ba, ax int32
	var ay, az, aA, x, j, y, aB, aC, l, n, aD, aE, z, aF, aG, o int32
	var bb int64
	_, _ = aN, aR
	L = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aI = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == L {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 32228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+94797, b)
	a = m.M
a:
	av = m.G1
	Fn5971(m, av+32223, 29, av+3376)
	a = m.M
	o = 0
b:
	m.G0 = b + 64
	return o
l:
	if l == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		o = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		o = n
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = n
	goto b
c:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	l = y
	n = x
	goto l
e:
	aw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ax = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ax != 0 {
		x = ax
		j = e
		y = w
		goto c
	}
	aA = m.G1
	Fn5971(m, aA+32223, 36, aA+3376)
	a = m.M
	x = 0
	j = e
	y = w
	goto c
o:
	if 1073741823 < J {
		e = v
		w = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	e = v
	w = K
	goto e
v:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if aS == 0 {
		goto w
	}
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
x:
	aT = m.G21
	if C == aT {
		goto y
	}
	X = b + 60
	g = 0
	k = c
	Y = -2147483648
z:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aa = Fn5976(m, k, X, Y)
	a = m.M
	if g == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aa != 0 {
		h = aa
		goto q
	}
	ar = 0
A:
	as = ar
	at = 33
B:
	au = m.G1
	Fn5971(m, au+32223, at, au+3376)
	a = m.M
	l = as
	n = 0
	goto l
C:
	if f == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if aO&16 == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = c
		w = 0
		goto e
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	J = Q
	v = c
	K = 0
	goto o
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	aJ = m.G1
	aK = Fn6072(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+32228)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 32228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+94797, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
q:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[127])))
	aY = m.Env.PyObject_GetOptionalAttr(m, h, aX, b+56)
	a = m.M
	if aY != 0 {
		goto F
	}
	aZ = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < G {
		aj = G
		goto G
	}
	a0 = m.G5
	ai = G + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai
	aj = ai
G:
	a1 = m.G5
	i = aj
	d = a1
H:
	if 1073741823 < i {
		goto h
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if i == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 2
	if 1073741821 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	am = t
	I = a4
J:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		u = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = I
i:
	if u&268435456 == 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a8
	v = d
	K = h
	goto o
w:
	if 1073741823 < s {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
L:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), F)
	a = m.M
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
	if af == 0 {
		ar = F
		goto A
	}
	h = af
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	X = b + 56
	g = E
	k = D
	Y = 1
	goto z
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		as = h
		at = 34
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	i = a2
	d = H
	goto H
I:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		u = ak
		goto i
	}
	am = al
	I = ak
	goto J
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	u = a6
	goto i
K:
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		x = ao
		j = d
		y = h
		goto c
	}
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	x = aq
	j = d
	y = h
	goto c
}
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aI, b, L, y, z, N, A, O, B, P, aJ, aK, Q, aL, R int32
	var aM, S, C, T, aN, k, U, D, aO, l, aP, aQ, aR, n, V, W int32
	var o, X, Y, p, Z, E, F, G, aa, aS, ab, aT, ac, H, aU, q int32
	var ad, r, s, ae, aV, aW, I, aX, f, af, d, aY, ag, ah, ai, aZ int32
	var a0, a1, t, aj, ak, u, al, am, an, ao, a2, a3, a4, ap, c, a5 int32
	var a6, J, K, aq, ar, as, at, e, g, au, av, aw, ax, ay, az, aA int32
	var aB, h, v, aC, aD, w, aE, aF, x, aG, aH, i int32
	var a7, a8 int64
	_, _, _ = aR, aY, a1
	j = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	if l3 == j {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5868
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ag = d + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto y
	}
	ah = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto A
	}
	ai = d + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, d+94797, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	an = m.G1
	Fn5971(m, an+5863, 220, an+3376)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		i = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		i = h
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = h
	goto b
i:
	aB = m.G1
	Fn5971(m, aB+5863, 237, aB+3376)
	a = m.M
	h = 0
	goto p
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G21
	if a5 == a6 {
		goto C
	}
	e = 0
	g = c
	au = b + 80 | 4
	av = -2147483645
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aw = Fn5976(m, g, au, av)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if aw != 0 {
		h = aw
		goto p
	}
	goto i
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto F
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ao, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ap = Fn5983(m, I)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[133])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[134])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if f == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	c = f
	goto j
l:
	switch l2 + -1 {
	case 0:
		E = 0
		F = j
		goto r
	case 1:
		Y = j
		goto s
	case 2:
		goto G
	default:
		goto v
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	aJ = m.G1
	aK = Fn6072(m, l3, l1+l2<<2, b+80, b+64, l2, y, aJ+5868)
	a = m.M
	if aK < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		C = Q
		goto H
	}
	aL = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < R {
		goto I
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	C = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		D = T
		goto J
	}
	aN = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[132])))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	D = k
J:
	if l2 != 0 {
		r = C
		s = D
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO != 0 {
		r = C
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, l+94797, b+32)
	a = m.M
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto n
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto o
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		H = E
		goto P
	}
	aS = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ab {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	H = ac
P:
	if F != 0 {
		r = H
		s = F
		goto c
	}
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[132])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = H
	s = q
	goto c
s:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	E = p
	F = Y
	goto r
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Y = o
	goto s
w:
	ag = d + 7675
	goto x
y:
	ah = 1
	goto z
A:
	ai = d + 95378
	goto B
C:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	e = K
	g = J
	au = b + 80
	av = 4
	goto D
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, F, l, G, t, H, u, I, v, J, aw, ax, w, K int32
	var x, L, y, N, n, ay, az, aA, aB, aC, O, P, z, A, aD, B int32
	var C, f, g, aE, aF, aG, aH, Q, aI, h, e, i, R, aJ, aK, aL int32
	var S, c, T, aM, U, aN, aO, V, aP, W, aQ, aR, X, Y, aS, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, ag, aW, o, D, ah, d, ai int32
	var aj, ak, al, am, an, j, p, aX, aY, aZ, q, ao, ap, r, aq, ar int32
	var s, as, at, au, k int32
	var a0, a1 int64
	_, _ = aA, aZ
	E = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == E {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	au = m.G1
	Fn6207(m, au+68514, 196, au+3786)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24961
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, p+94797, b+32)
	a = m.M
	goto b
s:
	j = g + 2
	goto a
t:
	j = g + 3
	goto a
u:
	j = l2 + A
	goto a
e:
	aI = m.G20
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < R {
		goto v
	}
	aJ = m.G20
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[137])))
	S = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto n
	}
	aM = m.G20
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	if U != 0 {
		goto n
	}
	aN = m.G20
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if c == 0 {
		goto w
	}
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if W == 0 {
		goto x
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aQ
y:
	Y = 0
	if Y <= X {
		goto z
	}
	af = 198
A:
	ag = m.G1
	Fn6207(m, ag+68514, af, ag+3786)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Y
	D = aW
B:
	if 1073741823 < D {
		d = o
		goto f
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
f:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	if h == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = d
	goto d
o:
	O = 3
	P = l2 & O
	if P == O {
		C = l2
		goto C
	}
	z = b + 80 + l2<<2
	A = 0
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		goto u
	}
	B = A + 1
	if P^B != 3 {
		z = z + 4
		A = B
		goto D
	}
	C = l2 + B
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + C<<2
	g = C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	j = g + 1
	goto a
p:
	aB = m.G1
	aC = Fn6247(m, l3, G, b+64, b+80, l2, l, aB+68530)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	aw = m.G1
	ax = Fn6247(m, l3, G, b+64, b+80, l2, l, aw+68530)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto t
	}
	Q = g + 4
	if Q != 3 {
		f = f + 16
		g = Q
		goto E
	}
	goto e
M:
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	o = c
	D = ae
	goto B
w:
	ad = m.G1
	Fn6207(m, ad+68514, 197, ad+3786)
	a = m.M
	d = 0
	goto f
x:
	aR = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aR
	goto y
z:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[139])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto N
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, h)
	a = m.M
	ab = aU
O:
	if 0 <= ab {
		goto P
	}
	af = 199
	goto A
N:
	aV = m.Env.PyObject_SetAttr(m, c, Z, h)
	a = m.M
	ab = aV
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto M
	}
	d = c
	goto f
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, C, D, I, aK, aL, i, v, aM, aN, aO, w, J int32
	var d, aP, K, aQ, L, aR, x, aS, aT, aU, N, O, aV, e, p, aW int32
	var P, aX, Q, aY, aZ, j, R, S, T, a0, y, a1, a2, a3, U, c int32
	var V, W, a4, X, a5, Y, a6, a7, g, Z, a8, z, a9, ba, bb, aa int32
	var h, ab, ac, A, bc, bd, be, ad, bf, bg, ae, af, ag, ah, ai, aj int32
	var ak, al, E, bh, f, B, am, an, bi, ao, ap, aq, o, F, q, r int32
	var G, ar, bj, as, at, au, bk, av, aw, ax, ay, az, aA, bl, bm, bn int32
	var aB, aC, aD, k, l, n, aE, bo, s, t, aF, aG, aH, u int32
	var bp int64
	_, _ = aO, aU
	H = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aJ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == H {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+94797, b)
	a = m.M
a:
	aH = m.G1
	Fn6207(m, aH+77907, 202, aH+3786)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
i:
	p = 0
	if e == p {
		k = p
		l = p
		n = p
		goto b
	}
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[141])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto u
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	j = aY
v:
	if j != 0 {
		goto w
	}
	R = 0
	k = R
	l = R
	n = e
b:
	Fn6192(m, n)
	a = m.M
	Fn6192(m, k)
	a = m.M
	Fn6192(m, l)
	a = m.M
	aE = m.G1
	Fn6207(m, aE+77907, 203, aE+3786)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = bo
	t = p
x:
	if s == 0 {
		u = t
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		u = t
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = t
	goto c
y:
	aV = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	e = aV
	goto i
z:
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[142])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if L == 0 {
		goto y
	}
	aR = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	e = aR
	goto i
g:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto e
h:
	aK = m.G1
	aL = Fn6247(m, l3, l1+l2<<2, b+64, b+60, l2, C, aK+77959)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aL < 0 {
		goto z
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+94797, b+32)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto h
u:
	aZ = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	j = aZ
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = m.G1
	y = m.Env.PyObject_Str(m, j)
	a = m.M
	if y == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[143])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a3 = m.G20
	if a2 == a3 {
		c = y
		goto C
	}
	U = Fn6262(m, y, a1)
	a = m.M
	if U == 0 {
		goto k
	}
	c = U
C:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[144])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto D
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a6
E:
	if g != 0 {
		goto F
	}
	Z = 0
	k = Z
	l = Z
	n = c
	goto b
k:
	aD = 0
	k = j
	l = aD
	n = aD
	goto b
D:
	a7 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a7
	goto E
F:
	a8 = m.G1
	z = m.Env.PyObject_Str(m, g)
	a = m.M
	if z == 0 {
		k = g
		l = 0
		n = c
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = m.G20
	if ba == bb {
		h = z
		goto m
	}
	aa = Fn6262(m, z, a9)
	a = m.M
	if aa != 0 {
		h = aa
		goto m
	}
	k = g
	l = 0
	n = c
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	A = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = bf + bg + 3
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = 25
	ah = 31
	ai = 2
	aj = 7
	ak = af<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(af)>>(uint(ai)%32))&aj | (ad<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(ad)>>(uint(ai)%32))&aj)
	al = 4
	if ak < al {
		goto G
	}
	E = al
H:
	bh = *(*int32)(unsafe.Add(a, uint32(A+337120+E<<2)))
	f = m.Env.PyUnicode_New(m, ae, bh)
	a = m.M
	if f == 0 {
		goto d
	}
	B = E >> 1
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am&32 == 0 {
		goto I
	}
	if am&64 != 0 {
		goto J
	}
	an = 28
K:
	ao = f + an
L:
	ap = int32(base.Ui32(int32(2147483647)) >> (uint(B) % 32))
	if ap < ae {
		goto o
	}
	aq = 0
	o = aq
	F = aq
M:
	q = *(*int32)(unsafe.Add(a, uint32(b+64+F)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		av = o
		goto N
	}
	if ap-r < o {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G&32 == 0 {
		goto O
	}
	if G&64 != 0 {
		goto P
	}
	ar = 28
Q:
	as = q + ar
R:
	if int32(uint32(G)>>2)&7 != int32(1)<<(uint(B)%32) {
		goto S
	}
	at = r << (uint(B) % 32)
	if at == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(ao)+int64(o<<(uint(B)%32))), as, at)
f:
	av = r + o
N:
	aw = F + 4
	if aw != 20 {
		o = av
		F = aw
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	s = d
	t = f
	goto x
d:
	k = 0
	l = h
	n = c
	goto b
G:
	E = ak
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = bi
	goto L
J:
	an = 20
	goto K
r:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
o:
	bl = m.G1
	bm = m.G28
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+50295)
	a = m.M
	goto r
O:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	as = bj
	goto R
P:
	ar = 20
	goto Q
S:
	au = 0
	bk = m.Env.PyUnicode_CopyCharacters(m, f, o, q, au, r)
	a = m.M
	if bk < au {
		goto r
	}
	goto f
	goto f
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aw, b, ax, t, u, B, v, ay, az, g, l, aA, aB, aC, n int32
	var C, c, h, aD, aE, aF, o, aG, aH, aI, D, E, F, G, H, p int32
	var w, aJ, aK, aL, I, J, aM, aN, e, K, L, N, O, aO, aP, q int32
	var P, x, Q, R, S, T, U, aQ, V, aR, W, aS, aT, d, r, aU int32
	var aV, aW, aX, X, Y, Z, aa, aY, ab, aZ, ac, a0, a1, f, ad, ae int32
	var af, a2, a3, s, ag, y, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var i, ar, as, at, z, j, au, av, k int32
	var a4 int64
	_, _ = aC, aI
	A = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == A {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+94797, b)
	a = m.M
a:
	as = m.G1
	Fn6298(m, as+48966, 466, as+1266)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		k = j
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
f:
	at = m.G1
	Fn6298(m, at+48966, 467, at+1266)
	a = m.M
	z = 0
	if c == z {
		k = z
		goto c
	}
	j = z
	goto d
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = b + 68
	H = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	if w != aJ {
		goto u
	}
	I = 24
v:
	J = *(*int32)(unsafe.Add(a, uint32(p+I)))
	if J == 0 {
		goto l
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, G, -2147483646, 0)
	a = m.M
	e = aM
w:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
x:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		R = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[152])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aS
A:
	r = 468
	if d == 0 {
		i = r
		goto b
	}
	aU = m.G12
	if d == aU {
		goto o
	}
	aV = m.G11
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto B
	}
o:
	aX = m.G12
	Y = base.B2i32(d == aX)
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Y == 0 {
		goto h
	}
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto D
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a0
E:
	ad = 469
	if f == 0 {
		i = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	s = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto i
	}
	y = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ai = y
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
G:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if s == 0 {
		i = ad
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		j = am
		goto d
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	j = ao
	goto d
H:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	aD = m.G1
	aE = m.G6
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+45664)
	a = m.M
	goto f
j:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	c = n
	goto e
k:
	v = 0
	ay = m.G1
	az = Fn6398(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ay+48991, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az < v {
		goto H
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+94797, b+32)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
l:
	aN = m.Env.PyObject_VectorcallDict(m, p, G, int32(-2147483646), int32(0))
	a = m.M
	e = aN
	goto w
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	I = aL
	goto v
z:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aT
	goto A
b:
	ar = m.G1
	Fn6298(m, ar+48966, i, ar+1266)
	a = m.M
	j = 0
	goto d
J:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = r
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto b
B:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto J
	}
	Y = X
	goto C
D:
	a1 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a1
	goto E
}
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, p, J, y, K, z, L, aD, aE, A, N, B, O int32
	var q, aF, aG, aH, aI, aJ, P, C, D, Q, aK, R, S, E, f, g int32
	var aL, aM, aN, aO, T, h, aP, aQ, U, V, c, W, aR, F, aS, j int32
	var X, Y, aT, aU, aV, Z, d, aW, aX, G, H, aa, ab, ac, ad, k int32
	var ae, i, af, l, ag, ah, ai, aj, r, ak, al, am, an, ao, ap, s int32
	var aq, ar, e, t, as, at, u, au, av, n, v, aY, aZ, a0, w, aw int32
	var ax, x, ay, az, aA, o int32
	var a1 int64
	_, _ = aH, a0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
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
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aA = m.G1
	Fn6578(m, aA+60054, 650, aA+2443)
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
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 60080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+94797, b+32)
	a = m.M
	goto b
w:
	n = f + 2
	goto a
x:
	n = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = m.G20
	if aP != aQ {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
m:
	W = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, F, aS)
	a = m.M
	if j == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	d = j
n:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto A
	}
	k = d
	ae = b + 60
	i = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	l = Fn6570(m, k, ae, af)
	a = m.M
	if i == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto h
	}
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
D:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	s = r
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		e = s
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		o = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = e
	goto d
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
G:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		n = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto G
	}
	E = R
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
H:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		n = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto I
	}
	n = f + 1
	goto a
t:
	aI = m.G1
	aJ = Fn6669(m, l3, J, b+56, b+72, l2, p, aI+60080)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aD = m.G1
	aE = Fn6669(m, l3, J, b+56, b+72, l2, p, aD+60080)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
I:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto x
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto H
	}
	goto e
q:
	s = 0
	goto E
h:
	ap = m.G1
	Fn6578(m, ap+60054, 652, ap+2443)
	a = m.M
	goto q
N:
	ao = m.G1
	Fn6578(m, ao+60054, 651, ao+2443)
	a = m.M
	e = 0
	goto i
y:
	V = m.Env.PyObject_Str(m, h)
	a = m.M
	if V == 0 {
		goto N
	}
	c = V
	goto m
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Y, aU)
	a = m.M
	if aV == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn6571(m, F)
	a = m.M
	if Z == 0 {
		goto h
	}
	d = Z
	goto n
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = G
	ae = b + 56
	i = H
	af = 2
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	an = m.G1
	Fn6578(m, an+60054, 652, an+2443)
	a = m.M
	goto q
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, v, w, E, x, aA, aB, g, q, aC, aD, aE, r int32
	var F, y, z, aF, aG, G, aH, f, aI, aJ, c, j, H, I, J, K int32
	var aK, A, aL, k, L, s, aM, aN, aO, N, O, P, aP, aQ, aR, Q int32
	var d, aS, R, aT, S, aU, aV, e, T, U, aW, aX, B, C, V, W int32
	var X, Y, l, i, Z, aa, ab, n, ac, ad, ae, af, aY, aZ, ag, ah int32
	var ai, aj, ak, al, am, an, o, ao, ap, aq, ar, as, t, at, au, h int32
	var u, av, aw, ax, p int32
	var a0 int64
	_, _ = aE, aO
	D = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	az = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+94797, b)
	a = m.M
a:
	ax = m.G1
	Fn7008(m, ax+59587, 545, ax+4278)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = h
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		p = h
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = h
	goto c
m:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		h = t
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = t
	goto d
b:
	as = m.G1
	Fn7008(m, as+59587, 550, as+4278)
	a = m.M
	t = 0
	goto m
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	o = 0
	goto n
e:
	an = m.G1
	Fn7008(m, an+59587, 548, an+4278)
	a = m.M
	h = 0
	goto d
x:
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
g:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[161])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto y
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	e = aU
z:
	if e == 0 {
		o = d
		goto n
	}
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
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G21
	if aW == aX {
		goto A
	}
	l = e
	i = 0
	Z = b + 60
	aa = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ab = 0
	n = Fn7000(m, l, Z, aa, ab)
	a = m.M
	if i == ab {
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
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ag != 0 {
		t = ag
		goto m
	}
	goto b
C:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7015(m, A)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
E:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	z = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	f = Fn6993(m, aG, b+56, G, aH, G)
	a = m.M
	if f == 0 {
		goto e
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	c = Fn6994(m, f, aJ)
	a = m.M
	if c == 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto t
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
F:
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[163])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aK, A, aL)
	a = m.M
	if k == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
	goto g
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	y = r
	goto i
l:
	x = 0
	aA = m.G1
	aB = Fn7196(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aA+59619, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < x {
		goto E
	}
	if l2 != 0 {
		y = g
		goto i
	}
	if g != 0 {
		y = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+94797, b+32)
	a = m.M
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto l
y:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	e = aV
	goto z
A:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = B
	i = C
	Z = b + 56
	aa = 2
	goto B
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, u, v, D, aC, E, aD, e, p, aE, aF, aG, q int32
	var F, w, f, aH, aI, aJ, r, aK, aL, aM, G, H, I, J, K, s int32
	var x, aN, aO, aP, L, N, aQ, aR, c, O, P, Q, R, aS, y, aT int32
	var j, S, T, aU, aV, aW, U, d, aX, aY, z, A, V, W, X, Y int32
	var h, Z, k, aa, ab, i, ac, ad, ae, af, aZ, g, ag, a0, a1, ah int32
	var ai, aj, ak, al, am, an, ao, ap, l, aq, B, ar, as, at, au, av int32
	var aw, n, t, ax, ay, az, o int32
	var a2 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aB = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == C {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+94797, b)
	a = m.M
b:
	az = m.G1
	Fn7375(m, az+49940, 119, az+1612)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = n
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = n
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
a:
	aw = m.G1
	Fn7375(m, aw+49940, 120, aw+1612)
	a = m.M
	n = 0
	goto j
w:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	J = b + 68
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[166])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[167])))
	if x != aN {
		goto y
	}
	L = 24
z:
	N = *(*int32)(unsafe.Add(a, uint32(s+L)))
	if N == 0 {
		goto k
	}
	aQ = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, J, -2147483646, 0)
	a = m.M
	c = aQ
A:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
B:
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aS, y, aT)
	a = m.M
	if j == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	d = j
m:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G21
	if aX == aY {
		goto D
	}
	h = 0
	Z = b + 68
	k = d
	aa = -2147483648
E:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = Fn7372(m, k, Z, aa)
	a = m.M
	if h == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[170])))
	if g == 0 {
		l = i
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
F:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[171])))
	ah = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), g)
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
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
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
	if ah != 0 {
		n = ah
		goto j
	}
	goto a
G:
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto w
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+45664)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	w = q
	goto f
i:
	aC = m.G1
	E = 0
	aD = Fn7421(m, l3, l1+l2<<2, b+64, b+60, l2, u, aC+49977, E)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD < E {
		goto G
	}
	if l2 != 0 {
		w = e
		goto f
	}
	if e != 0 {
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 49977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+94797, b+32)
	a = m.M
	goto b
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
k:
	aR = m.Env.PyObject_VectorcallDict(m, s, J, int32(-2147483646), int32(0))
	a = m.M
	c = aR
	goto A
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aO&8 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	L = aP
	goto z
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto g
	}
	B = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		as = B
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
J:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if l == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
e:
	l = 0
	goto o
C:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, T, aV)
	a = m.M
	if aW == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn7377(m, y)
	a = m.M
	if U == 0 {
		goto e
	}
	d = U
	goto m
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
M:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = A
	Z = b + 64
	k = z
	aa = 1
	goto E
}
func Fn7615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, p, H, x, I, y, J, aD, aE, z, K, A, L int32
	var q, aF, aG, aH, aI, aJ, N, B, C, O, aK, P, Q, D, h, i int32
	var aL, aM, aN, aO, R, c, S, aP, T, aQ, E, aR, j, U, V, aS int32
	var aT, aU, W, d, aV, X, aW, Y, aX, aY, e, Z, aa, aZ, f, ab int32
	var a0, a1, ac, ad, ae, af, ag, ah, ai, aj, k, l, ak, al, am, an int32
	var ao, ap, aq, F, ar, r, s, as, at, g, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 21248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+94797, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn7540(m, aA+21206, 99, aA+1033)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 21248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+94797, b+32)
	a = m.M
	goto c
x:
	n = h + 2
	goto a
y:
	n = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[174])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
	a = m.M
	if j == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[176])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if Y == 0 {
		goto B
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = aX
C:
	if e != 0 {
		goto D
	}
	k = d
	l = 0
E:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	aq = m.G1
	Fn7540(m, aq+21206, 118, aq+1033)
	a = m.M
	F = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == F {
		g = F
		goto i
	}
	r = ar
	s = F
F:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		g = s
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = g
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = g
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto G
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
H:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto H
	}
	D = P
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 56 + D<<2
I:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		n = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto J
	}
	n = h + 1
	goto a
u:
	aI = m.G1
	aJ = Fn7595(m, l3, H, b+64, b+56, l2, p, aI+21248)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aD = m.G1
	aE = Fn7595(m, l3, H, b+64, b+56, l2, p, aD+21248)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
J:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto y
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto I
	}
	goto f
o:
	k = 0
	l = aj
	goto E
p:
	aj = 0
	goto o
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, V, aT)
	a = m.M
	if aU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn7549(m, E)
	a = m.M
	if W == 0 {
		goto p
	}
	d = W
	goto l
B:
	aY = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = aY
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[177])))
	if f == 0 {
		aj = e
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
P:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[178])))
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), f)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ac != 0 {
		r = c
		s = ac
		goto F
	}
	goto b
	goto b
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, v, G, w, H, ax, ay, x, I, y, J int32
	var o, az, aA, aB, aC, aD, K, z, A, L, aE, N, O, B, h, i int32
	var aF, aG, aH, aI, P, f, aJ, aK, aL, p, Q, d, C, R, D, aM int32
	var aN, S, c, aO, aP, aQ, T, U, aR, V, W, aS, aT, aU, X, aV int32
	var Y, Z, aW, aX, aY, aZ, e, aa, ab, a0, a1, ac, ad, ae, af, ag int32
	var j, ah, ai, aj, ak, al, g, q, am, an, r, ao, ap, k, s, a2 int32
	var a3, a4, t, aq, ar, u, as, at, au, l int32
	var a5 int64
	_, _ = aB, a4
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+94797, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	au = m.G1
	Fn8063(m, au+84208, 593, au+1558)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 84231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+94797, b+32)
	a = m.M
	goto c
y:
	k = h + 2
	goto b
z:
	k = h + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if aK&1 != 0 {
		goto A
	}
	aL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[181])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		g = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	g = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		l = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		l = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = g
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE == 0 {
		k = z
		goto b
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto C
	}
	B = N
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		k = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	k = h + 1
	goto b
v:
	aC = m.G1
	aD = Fn8248(m, l3, F, b+56, b+72, l2, n, aC+84231)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	ax = m.G1
	ay = Fn8248(m, l3, F, b+56, b+72, l2, n, ax+84231)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto z
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto D
	}
	goto f
A:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		D = C
		goto J
	}
	R = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	D = R
J:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G34
	if aM != aN {
		goto K
	}
	if 1073741823 < D {
		c = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	c = d
o:
	aO = m.G5
	if c == aO {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G34
	if aP != aQ {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(T) {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(U) {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = aR * (1 - U&3)
	if V != 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	e = c
a:
	if e == 0 {
		j = c
		goto q
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ac != 0 {
		g = ac
		goto i
	}
g:
	al = m.G1
	Fn8063(m, al+84208, 596, al+1558)
	a = m.M
	g = 0
	goto i
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if j == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
K:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		c = S
		goto o
	}
	j = 0
	goto q
L:
	aY = m.G5
	aZ = m.Env.PyNumber_Subtract(m, aY, f)
	a = m.M
	e = aZ
	goto a
k:
	aX = Fn8307(m, c, f)
	a = m.M
	e = aX
	goto a
p:
	aV = m.G34
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 0 {
		goto k
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	e = aW
	goto a
M:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aU&1 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	e = c
	goto a
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = m.Env.PyLong_FromSsize_t(m, aS*(1-T&3)-V)
	a = m.M
	e = aT
	goto a
}
func Fn8984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aI, b, J, w, x, K, y, L, z, N, aJ, aK, O, aL, P int32
	var aM, Q, A, R, aN, S, aO, T, B, aP, k, aQ, aR, aS, l, U int32
	var V, n, W, X, o, Y, C, D, E, Z, aT, aa, aU, ab, F, aV int32
	var ac, aW, ad, p, q, ae, aX, aY, G, aZ, f, af, d, a0, ag, ah int32
	var ai, a1, a2, a3, r, aj, ak, s, al, am, an, ao, a4, a5, a6, ap int32
	var c, a7, a8, H, I, aq, ar, as, at, e, g, au, av, aw, ax, ay int32
	var az, aA, aB, h, t, aC, aD, u, aE, aF, v, aG, aH, i int32
	var a9, ba int64
	_, _, _ = aS, a0, a3
	j = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == j {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 51458
	a0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ag = d + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto y
	}
	ah = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto A
	}
	ai = d + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, d+94797, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	an = m.G1
	Fn8838(m, an+51451, 322, an+3178)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		i = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		i = h
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
i:
	aB = m.G1
	Fn8838(m, aB+51451, 324, aB+3178)
	a = m.M
	h = 0
	goto p
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G21
	if a7 == a8 {
		goto C
	}
	e = 0
	g = c
	au = b + 80 | 4
	av = -2147483645
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aw = Fn8842(m, g, au, av)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if aw != 0 {
		h = aw
		goto p
	}
	goto i
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto F
	}
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, ao, a5)
	a = m.M
	if a6 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ap = Fn8858(m, G)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[185])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[186])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if f == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	c = f
	goto j
l:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto r
	case 1:
		X = j
		goto s
	case 2:
		goto G
	default:
		goto v
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	aJ = m.G1
	aK = Fn8934(m, l3, l1+l2<<2, b+80, b+64, l2, w, aJ+51458)
	a = m.M
	if aK < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		A = O
		goto H
	}
	aL = m.G11
	P = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < P {
		goto I
	}
	aM = m.G11
	*(*int32)(unsafe.Add(a, uint32(aM))) = P + 1
I:
	Q = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	A = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R != 0 {
		B = R
		goto J
	}
	aN = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < S {
		goto K
	}
	aO = m.G11
	*(*int32)(unsafe.Add(a, uint32(aO))) = S + 1
K:
	T = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	B = T
J:
	if l2 != 0 {
		p = A
		q = B
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 0 {
		p = A
		q = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 51458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, k+94797, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto o
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if C != 0 {
		F = C
		goto P
	}
	aT = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aa {
		goto Q
	}
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(aU))) = aa + 1
Q:
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	F = ab
P:
	if D != 0 {
		p = F
		q = D
		goto c
	}
	aV = m.G11
	ac = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ac {
		goto R
	}
	aW = m.G11
	*(*int32)(unsafe.Add(a, uint32(aW))) = ac + 1
R:
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	p = F
	q = ad
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	C = o
	D = X
	goto r
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	X = n
	goto s
w:
	ag = d + 7675
	goto x
y:
	ah = 1
	goto z
A:
	ai = d + 95378
	goto B
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	e = I
	g = H
	au = b + 80
	av = 4
	goto D
}
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, G, aE, w, x, H, y, I, aF, aG, J, aH, K, aI, L int32
	var z, aJ, o, aK, aL, aM, p, N, O, q, P, A, B, Q, aN, R int32
	var aO, aP, aQ, h, aR, S, T, U, aS, aT, aU, r, V, W, X, d int32
	var aV, Y, Z, aW, aX, aa, ab, ac, ad, ae, af, aY, C, aZ, j, ag int32
	var ah, a0, a1, a2, ai, e, a3, a4, k, l, aj, ak, D, E, al, am int32
	var g, f, s, t, an, c, ao, ap, aq, ar, as, a5, a6, at, au, F int32
	var av, aw, ax, ay, i, u, az, aA, v, aB, aC, n int32
	var a7 int64
	_, _, _ = aM, aR, aU
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 52044
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = h + 7248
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
	U = h + 24961
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, h+94797, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	X = m.G1
	Fn9738(m, X+52022, 59, X+3532)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		n = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		n = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = i
	goto c
a:
	ay = m.G1
	Fn9738(m, ay+52022, 71, ay+3532)
	a = m.M
	i = 0
	goto f
o:
	af = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[190])))
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[191])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if j == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G21
	if a3 == a4 {
		goto C
	}
	g = e
	f = 0
	s = ae
	t = -2147483648
h:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn9735(m, g, s, t)
	a = m.M
	if f == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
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
	if c == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	at = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aw = F
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto j
	}
	aw = av
E:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if at != 0 {
		i = at
		goto f
	}
	goto a
k:
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != aV {
		goto F
	}
	ad = Y
	ae = b + 60
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto G
	default:
		goto u
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	aF = m.G1
	aG = Fn9784(m, l3, l1+l2<<2, b+56, b+72, l2, w, aF+52044)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		z = J
		goto H
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto I
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
I:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	z = L
H:
	if l2 != 0 {
		d = z
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 0 {
		d = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 52044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+94797, b+32)
	a = m.M
	goto d
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		d = A
		goto k
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto M
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
M:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = aQ
	ae = b + 60
	goto o
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
v:
	S = h + 7675
	goto w
x:
	T = 1
	goto y
z:
	U = h + 95378
	goto A
F:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if aa == 0 {
		goto a
	}
	i = aa
	goto f
B:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ah, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn9740(m, C)
	a = m.M
	if ai == 0 {
		goto a
	}
	e = ai
	goto p
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
R:
	D = 1
	E = b + 56
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	f = l
	s = E
	t = D
	goto h
}
func Fn10297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aP, b, aQ, y, z, K, aR, aS, j, A, L, B, N, k, aT int32
	var O, P, aU, aV, aW, Q, R, C, S, D, v, n, T, U, aX, E int32
	var aY, o, V, W, aZ, a0, a1, X, c, Y, a2, F, a3, p, Z, aa int32
	var a4, a5, a6, ab, d, a7, a8, G, H, ac, ad, ae, af, q, l, ag int32
	var ah, ai, e, aj, ak, al, am, a9, ba, w, g, an, ao, ap, aq, bb int32
	var ar, I, bc, as, at, h, r, s, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, i, f, aH, aI, aJ, aK, aL, t, x, aM, aN int32
	var aO, u int32
	var bd int64
	_ = aW
	J = 0
	aP = m.G0
	b = aP - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aQ = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	if l3 == J {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 345
	aT = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if -1 < l2 {
		goto y
	}
	O = k + 7675
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if -1 < l2 {
		goto A
	}
	P = k + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+94797, b)
	a = m.M
b:
	aO = m.G1
	Fn10200(m, aO+302, 82, aO+1213)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
k:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if o == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
	c = o
l:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[193])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[195])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if p == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		d = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	d = p
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G21
	if a7 == a8 {
		goto E
	}
	q = d
	l = 0
	ag = b + 28
	ah = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ai = 0
	e = Fn10190(m, q, ag, ah, ai)
	a = m.M
	if l == ai {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if e != 0 {
		goto G
	}
	i = c
	f = 0
d:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	aL = m.G1
	Fn10200(m, aL+302, 87, aL+1213)
	a = m.M
	t = 0
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		u = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		u = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	T = n
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
	n = v
	goto e
I:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= S {
		n = C
		goto e
	}
	D = S
	v = C
	goto g
J:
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
i:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto I
	default:
		goto x
	}
j:
	aR = m.G1
	aS = Fn10285(m, l3, l1+l2<<2, b+24, b+20, l2, y, aR+345)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS < 0 {
		goto J
	}
	if j != 0 {
		T = j
		goto k
	}
	A = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		D = L
		v = A
		goto g
	}
	n = A
	goto e
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto j
K:
	B = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if N < 1073741824 {
		D = N
		v = B
		goto g
	}
	n = B
	goto e
y:
	O = k + 7248
	goto z
A:
	P = k + 95378
	goto B
C:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto M
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	X = Fn10203(m, E)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto p
	}
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, aa, a5)
	a = m.M
	if a6 != 0 {
		goto N
	}
	i = c
	f = 0
	goto d
p:
	ab = Fn10203(m, F)
	a = m.M
	if ab != 0 {
		d = ab
		goto m
	}
	i = c
	f = 0
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	q = G
	l = H
	ag = b + 24
	ah = 2
	goto F
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G21
	if a9 != ba {
		goto Q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[196])))
	if ar == 0 {
		goto T
	}
	at = b + 24
	h = ar
	r = w
	s = g
	au = 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
V:
	aw = m.Env.PyObject_Vectorcall(m, r, at, au, h)
	a = m.M
	if s == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aw == 0 {
		goto a
	}
	t = aw
	goto H
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	i = w
	f = e
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	bc = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[196])))
	if as == I {
		i = c
		f = e
		goto d
	}
	at = b + 28
	h = as
	r = c
	s = I
	au = -2147483648
	goto U
}
func Fn11548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, aA, z, A, H, aB, aC, f, o, aD, aE, aF, p, I int32
	var c, q, aG, J, aH, K, aI, r, aJ, aK, aL, L, N, aM, O, B int32
	var aN, P, aO, Q, aP, aQ, R, aR, S, aS, T, aT, aU, U, k, aV int32
	var C, g, aW, V, D, W, E, X, aX, s, h, i, aY, Y, aZ, Z int32
	var a0, a1, d, aa, ab, l, ac, ad, ae, t, af, ag, ah, ai, aj, ak int32
	var a2, a3, a4, a5, a6, a7, a8, a9, F, al, ba, bb, bc, n, am, bd int32
	var an, ao, u, v, ap, aq, e, w, ar, as, x, at, au, av, j, aw int32
	var ax, ay, y int32
	var be int64
	_, _, _ = aF, aL, a6
	G = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aA = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	if l3 == G {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 78340
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+94797, b+16)
	a = m.M
b:
	ay = m.G1
	Fn11441(m, ay+78194, 37, ay+2497)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
m:
	B = 42
	if O < 0 {
		e = B
		goto a
	}
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[198])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Q == 0 {
		goto r
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, 0)
	a = m.M
	R = aP
s:
	if R < 0 {
		e = B
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[199])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto t
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, 0)
	a = m.M
	U = aT
u:
	if U < 0 {
		e = B
		goto a
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aV
v:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
		goto w
	}
	aW = m.G5
	if g != aW {
		goto x
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if V != 0 {
		C = V
		goto v
	}
	D = 0
	s = D
	h = D
	i = D
y:
	aY = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Z == 0 {
		goto z
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a0
A:
	if d == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	if ab == 0 {
		goto B
	}
	l = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto C
	}
	Fn11550(m)
	a = m.M
n:
	Fn11421(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn11551(m, k, a8)
	a = m.M
	if a9 != 0 {
		goto D
	}
	Fn11552(m, k, h, s, i)
	a = m.M
	e = 44
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	Fn11441(m, av+78194, e, av+2497)
	a = m.M
	j = 0
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		y = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = j
	goto e
E:
	aM = m.Env.PyObject_SetAttr(m, c, J, int32(0))
	a = m.M
	O = aM
	goto m
F:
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
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[201])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if K == q {
		goto E
	}
	aI = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	O = aI
	goto m
k:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	c = p
	goto d
l:
	aB = m.G1
	aC = Fn11549(m, l3, l1+l2<<2, b+72, b+68, l2, z, aB+78340)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < 0 {
		goto F
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 78340
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 95378
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+94797, b+48)
	a = m.M
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
r:
	aQ = m.Env.PyObject_SetAttr(m, c, P, int32(0))
	a = m.M
	R = aQ
	goto s
t:
	aU = m.Env.PyObject_SetAttr(m, c, S, int32(0))
	a = m.M
	U = aU
	goto u
x:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
H:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	aX = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	s = g
	h = E
	i = aX
	goto y
z:
	a1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a1
	goto A
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+32630, b)
	a = m.M
	goto n
C:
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
	ae = *(*int32)(unsafe.Add(a, uint32(k)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		j = l
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		j = l
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		j = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = l
	goto c
D:
	F = m.G1
	Fn11441(m, F+78194, 44, F+2497)
	a = m.M
	Fn11553(m, k, b+88, b+92, b+84)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = Fn11433(m, bc, b+76, -2147483647)
	a = m.M
	if n == al {
		goto j
	}
	am = 0
	bd = m.G5
	Fn11475(m, n, am, am, bd)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11552(m, k, h, s, i)
	a = m.M
	v = 46
	if u == 0 {
		e = v
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = v
	goto a
}
