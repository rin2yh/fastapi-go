//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p119"
	"unsafe"
)

func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn780(m, aS+82944, 138, aS+2244)
	a = m.M
	p = l
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107070
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+106450, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = aN
	goto c
y:
	aU = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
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
	aW = Fn927(m, l3, l1+l2<<2, b+64, d, b+60, L, B, aV+86927, 1)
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
	m.Env.PyErr_SetString(m, a2, a0+52889)
	a = m.M
	f = 139
a:
	aF = m.G1
	Fn780(m, aF+82944, f, aF+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+106450, b)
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
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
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
	be = m.Env.Py_EnterRecursiveCall(m, bd+14230)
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
	bh = m.G24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+53042)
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
	at = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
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
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 97261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+106450, b)
	a = m.M
a:
	aF = m.G1
	Fn1773(m, aF+97246, 25, aF+1457)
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
	Fn1773(m, ay+97246, r, ay+1457)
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
	Fn1773(m, ax+97246, 30, ax+1457)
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
	a0 = m.G32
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
	p = Fn1793(m, o, aa, ab)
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
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn1814(m, C)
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
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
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
	aJ = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+97261)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 97261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+106450, b+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	ai = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	a3 = m.G33
	F = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a2 != F {
		goto K
	}
	aj = 24
L:
	a6 = m.G33
	ak = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	if ak == 0 {
		goto r
	}
	a7 = m.G33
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
	a9 = m.G33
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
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
func Fn3358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+106450, b)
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
	Fn3230(m, aR+94274, 65, aR+1058)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106450, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+932420+ak<<2)+636))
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	q = Fn3235(m, bb, ba+1659, bc, c, bd, be, bf)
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
	a1 = Fn3343(m, l3, R, b+64, b+96, l2, n, a0+94558)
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
	aW = Fn3343(m, l3, R, b+64, b+96, l2, n, aV+94558)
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
	Fn3230(m, av+94274, 65, av+1058)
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
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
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
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106450, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn3230(m, aQ+94222, 78, aQ+1058)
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
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106450, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[26]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+932420+aj<<2)+672))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	p = Fn3235(m, ba, a9+1660, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn3343(m, l3, Q, b+64, b+96, l2, k, aZ+94558)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn3343(m, l3, Q, b+64, b+96, l2, k, aU+94558)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn3230(m, au+94222, 78, au+1058)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn4484(m *base.Module) int32 {
	a := m.M
	var Z, b, z, c, p, aa, ab, ac, ad, ae, A, f, af, ag, ah, ai int32
	var aj, ak, B, q, al, am, an, ao, ap, C, g, aq, ar, as, at, au int32
	var av, D, r, aw, ax, ay, az, aA, E, h, aB, aC, aD, aE, aF, aG int32
	var F, i, aH, aI, aJ, aK, aL, G, e, aM, aN, aO, aP, aQ, aR, aS int32
	var H, d, aT, aU, aV, I, aW, aX, aY, aZ, J, j, a0, a1, a2, a3 int32
	var a4, a5, K, k, a6, a7, a8, a9, ba, bb, L, l, bc, bd, be, bf int32
	var N, s, bg, bh, bi, bj, bk, O, n, bl, bm, bn, bo, P, t, bp int32
	var bq, br, bs, bt, Q, o, bu, bv, bw, bx, R, u, by, bz, bA, bB int32
	var bC, S, v, bD, bE, bF, bG, bH, T, U, V, x, W, y, X, Y int32
	var w int32
	var bI, bJ, bK, bL, bM, bN, bO, bP int64
	Z = m.G0
	b = Z - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	p = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	A = Fn4498(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	B = Fn4498(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	C = Fn4498(m, b+68, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	D = Fn4498(m, b+64, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	E = Fn4498(m, b+60, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))) = E
	if E == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	F = Fn4498(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	bI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(bI, int64(32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	G = Fn4498(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	H = Fn4498(m, b+48, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	J = Fn4498(m, b+44, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	K = Fn4498(m, b+40, b+80, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	L = Fn4498(m, b+36, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bL, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	N = Fn4498(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	O = Fn4498(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bN, int64(32))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	P = Fn4498(m, b+24, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	Q = Fn4498(m, b+20, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bP, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	R = Fn4498(m, b+16, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	S = Fn4498(m, b+12, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	T = Fn4498(m, b+8, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114]))) = T
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		w = 0
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = 0
	if V == x {
		Y = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = Y
	goto b
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = z
		goto b
	}
	y = -1
	X = W + y
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		w = y
		goto b
	}
	Y = y
	goto c
}
func Fn5894(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, aZ, y, z, c, A, B, a0, C, D, d, E, F, a1 int32
	var G, H, e, I, J, a2, K, L, f, N, O, a3, P, Q, g, R int32
	var S, a4, T, U, h, V, W, a5, X, Y, i, Z, aa, a6, ab, ac int32
	var j, ad, ae, a7, af, ag, k, ah, ai, a8, aj, ak, l, al, am, a9 int32
	var an, ao, n, ap, aq, ba, ar, as, o, at, au, bb, av, aw, p, ax int32
	var ay, bc, az, aA, q, aB, aC, bd, aD, aE, r, aF, aG, be, aH, aI int32
	var s, aJ, aK, bf, aL, aM, t, aN, aO, bg, aP, aQ, u, aR, aS, bh int32
	var aT, aU, v, aV, aW, bi, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aZ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aZ))) = x + 1
	}
	if b == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		a0 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a0))) = B + 1
	}
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		a1 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a1))) = F + 1
	}
	if d == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		a2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a2))) = J + 1
	}
	if e == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		a3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a3))) = O + 1
	}
	if f == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = S + 1
	}
	if g == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
	}
	if h == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = aa + 1
	}
	if i == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = ae + 1
	}
	if j == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	}
	if k == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = am + 1
	}
	if l == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = aq + 1
	}
	if n == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = au + 1
	}
	if o == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = ay + 1
	}
	if p == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aC + 1
	}
	if q == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = aG + 1
	}
	if r == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = aK + 1
	}
	if s == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = aO + 1
	}
	if t == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = aS + 1
	}
	if u == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aW + 1
	}
	if v == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6003(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, aZ, y, z, c, A, B, a0, C, D, d, E, F, a1 int32
	var G, H, e, I, J, a2, K, L, f, N, O, a3, P, Q, g, R int32
	var S, a4, T, U, h, V, W, a5, X, Y, i, Z, aa, a6, ab, ac int32
	var j, ad, ae, a7, af, ag, k, ah, ai, a8, aj, ak, l, al, am, a9 int32
	var an, ao, n, ap, aq, ba, ar, as, o, at, au, bb, av, aw, p, ax int32
	var ay, bc, az, aA, q, aB, aC, bd, aD, aE, r, aF, aG, be, aH, aI int32
	var s, aJ, aK, bf, aL, aM, t, aN, aO, bg, aP, aQ, u, aR, aS, bh int32
	var aT, aU, v, aV, aW, bi, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aZ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aZ))) = x + 1
	}
	if b == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		a0 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a0))) = B + 1
	}
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		a1 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a1))) = F + 1
	}
	if d == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		a2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a2))) = J + 1
	}
	if e == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		a3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a3))) = O + 1
	}
	if f == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = S + 1
	}
	if g == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
	}
	if h == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = aa + 1
	}
	if i == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = ae + 1
	}
	if j == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	}
	if k == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = am + 1
	}
	if l == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = aq + 1
	}
	if n == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = au + 1
	}
	if o == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = ay + 1
	}
	if p == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aC + 1
	}
	if q == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = aG + 1
	}
	if r == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = aK + 1
	}
	if s == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = aO + 1
	}
	if t == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = aS + 1
	}
	if u == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aW + 1
	}
	if v == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aI = m.G1
	Fn6255(m, aI+45864, c, aI+2714)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 217
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G32
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[117])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 217
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 227
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 216
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+68036)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[116])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 217
	goto a
l:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 217
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 219
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[124])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	x = Fn6233(m, n+816296, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 227
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[129])))
	i = Fn6228(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G32
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn6235(m, p, aj, ak, 0)
	a = m.M
	Fn6160(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G32
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn6235(m, q, ar, as, 0)
	a = m.M
	Fn6160(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn6701(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106450, b)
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
	Fn6255(m, aT+82191, 249, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+958836+am<<2)+uint32(_consts[135])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	p = Fn6695(m, bd, bc+3513, be, c, bf, bg, bh)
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+82275, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+82275, E)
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
	Fn6255(m, ax+82191, 249, ax+2714)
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
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aT, b, R, E, F, S, G, T, H, U, I, aU, aV, V, aW int32
	var W, aX, X, J, Y, aY, Z, aZ, aa, K, a0, t, a1, a2, a3, u int32
	var ab, ac, v, ad, ae, w, af, L, N, O, ag, a4, ah, a5, ai, P int32
	var a6, aj, a7, ak, h, i, al, x, Q, am, a8, an, ao, j, a9, k int32
	var ba, ap, aq, ar, bb, bc, bd, y, as, at, z, au, av, aw, be, ax int32
	var ay, az, aA, aB, c, aC, aD, aE, A, d, aF, bf, bg, bh, aG, bi int32
	var bj, bk, o, bl, bm, bn, bo, e, p, q, aH, aI, l, n, aJ, g int32
	var f, aK, aL, B, aM, aN, C, aO, aP, D, aQ, aR, r int32
	var bp, bq, aS int64
	_, _, _, _ = a3, a9, ba, bd
	s = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == s {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45294
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	ap = k + 7868
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto z
	}
	aq = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto B
	}
	ar = k + 29262
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, k+106450, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aw = m.G1
	Fn6255(m, aw+45278, 853, aw+2714)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		r = f
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		r = f
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = f
	goto d
a:
	aJ = m.G1
	Fn6255(m, aJ+45278, l, aJ+2714)
	a = m.M
	g = n
	f = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
F:
	A = 858
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = A
		n = c
		goto a
	}
	aF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[144])))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[116])))
	bh = m.Env.PyDict_SetItem(m, d, bf, bg)
	a = m.M
	if bh < 0 {
		goto k
	}
	aG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[124])))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	bk = m.Env.PyDict_SetItem(m, d, bi, bj)
	a = m.M
	if bk < 0 {
		goto k
	}
	o = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	e = Fn6233(m, o+816848, 8, bl, c, bm, bn, bo)
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		g = c
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		g = c
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		g = c
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
	goto b
s:
	be = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ax = m.T0[be].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 853
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		l = ay
		n = az
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	l = ay
	n = aB
	goto a
e:
	al = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[142])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[143])))
	if am < 1 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a8 != 20 {
		goto s
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143]))) = ao
	j = *(*int32)(unsafe.Add(a, uint32(an+958836+ao<<2)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	a9 = m.Env.PyObject_Init(m, j, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
	goto r
m:
	switch l2 + -1 {
	case 0:
		L = 0
		N = s
		goto t
	case 1:
		ae = s
		goto u
	case 2:
		goto G
	default:
		goto w
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	I = 0
	aU = m.G1
	aV = Fn6687(m, l3, l1+l2<<2, b+64, I, b+80, l2, E, aU+45294, I)
	a = m.M
	if aV < I {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		J = V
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
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	J = X
H:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		K = Y
		goto J
	}
	aY = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto K
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z + 1
K:
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	K = aa
J:
	if l2 != 0 {
		h = J
		i = K
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 != 0 {
		h = J
		i = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+106450, b+32)
	a = m.M
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if L != 0 {
		P = L
		goto P
	}
	a4 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ah {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	P = ai
P:
	if N != 0 {
		h = P
		i = N
		goto e
	}
	a6 = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aj {
		goto R
	}
	a7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a7))) = aj + 1
R:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	h = P
	i = ak
	goto e
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	L = w
	N = ae
	goto t
G:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	ae = v
	goto u
x:
	ap = k + 8549
	goto y
z:
	aq = 1
	goto A
B:
	ar = k + 107070
	goto C
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		l = A
		n = c
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		l = A
		n = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = A
	n = c
	goto a
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, n, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, o, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, p, P, Q, R, S, ak, a9, al, am, d, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, i, bd, be, bf, bg, bh, q, av int32
	var aw, j, ax, ay, az, aA, aB, aC, e, r, aD, aE, s, aF, aG, t int32
	var aH, aI, u, aJ, aK, k, v, bi, bj, bk, w, aL, aM, x, aN, aO int32
	var y, aP, aQ, z, aR, aS, aT, l int32
	var aU, bl, bm, h int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+106450, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aT = m.G1
	Fn6255(m, aT+70948, 1399, aT+2714)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+106450, b+32)
	a = m.M
	goto b
x:
	k = g + 2
	goto a
y:
	k = g + 3
	goto a
e:
	aj = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 48 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[152]))) = am
	d = *(*int32)(unsafe.Add(a, uint32(al+958836+am<<2)+uint32(_consts[153])))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	ba = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	q = Fn6695(m, bd, bc+3528, be, c, bf, bg, bh)
	a = m.M
	if q == 0 {
		j = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		e = q
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		l = e
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		l = e
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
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
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		k = N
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
	f = b + 96 + O<<2
	g = O
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 0 {
		k = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 != 0 {
		goto H
	}
	k = g + 1
	goto a
u:
	K = 0
	a2 = m.G1
	a3 = Fn6687(m, l3, T, b+64, K, b+96, l2, n, a2+70973, K)
	a = m.M
	if a3 < K {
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
	aX = m.G1
	aY = Fn6687(m, l3, T, b+64, F, b+96, l2, n, aX+70973, F)
	a = m.M
	if aY < F {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = g + ah
	if ai != ah {
		f = f + 16
		g = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto f
j:
	ax = m.G1
	Fn6255(m, ax+70948, 1399, ax+2714)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		e = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	aA = 0
	if az != 0 {
		e = aA
		goto f
	}
	aB = j
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto j
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106450, b)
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
	Fn6255(m, aT+70795, 2091, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+958836+am<<2)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	p = Fn6695(m, bd, bc+3529, be, c, bf, bg, bh)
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70973, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70973, E)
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
	Fn6255(m, ax+70795, 2091, ax+2714)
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
func Fn6916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, e, ba, bb, an, ao int32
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106450, b)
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
	Fn6255(m, aT+70910, 2471, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106450, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[162])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[163])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+958836+am<<2)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	p = Fn6695(m, bd, bc+3542, be, c, bf, bg, bh)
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
	f = b + 96 + N<<2
	g = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 0 {
		j = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70973, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70973, E)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = g + ah
	if ai != ah {
		f = f + 16
		g = ai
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
	Fn6255(m, ax+70910, 2471, ax+2714)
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
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+106450, b)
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
	Fn6255(m, aS+70867, 2547, aS+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106450, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[167])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[168])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 96 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+958836+al<<2)+uint32(_consts[169])))
	base.MemoryFill(m, o, int32(0), int32(96))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	p = Fn6695(m, bc, bb+3543, bd, c, be, bf, bg)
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
	a2 = Fn6687(m, l3, S, b+64, J, b+96, l2, k, a1+70973, J)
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
	aX = Fn6687(m, l3, S, b+64, E, b+96, l2, k, aW+70973, E)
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
	Fn6255(m, aw+70867, 2547, aw+2714)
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
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+106450, b)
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
	Fn6255(m, aS+45602, 3178, aS+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106450, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[172])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 112 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[173]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+958836+al<<2)+uint32(_consts[174])))
	base.MemoryFill(m, o, int32(0), int32(112))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	p = Fn6695(m, bc, bb+3547, bd, c, be, bf, bg)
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
	a2 = Fn6687(m, l3, S, b+64, J, b+96, l2, k, a1+45864, J)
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
	aX = Fn6687(m, l3, S, b+64, E, b+96, l2, k, aW+45864, E)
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
	Fn6255(m, aw+45602, 3178, aw+2714)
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
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, e, ba, bb, an, ao int32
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106450, b)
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
	Fn6255(m, aT+70834, 3295, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106450, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[178])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[179])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[179]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+958836+am<<2)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	p = Fn6695(m, bd, bc+3548, be, c, bf, bg, bh)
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
	f = b + 96 + N<<2
	g = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 0 {
		j = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70973, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70973, E)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = g + ah
	if ai != ah {
		f = f + 16
		g = ai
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
	Fn6255(m, ax+70834, 3295, ax+2714)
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
func Fn7987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+106450, b)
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
	Fn7830(m, aR+94160, 162, aR+2662)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106450, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[186])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[187])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+974116+ak<<2)+1840))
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	q = Fn7975(m, bb, ba+4485, bc, c, bd, be, bf)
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
	a1 = Fn7962(m, l3, R, b+64, b+96, l2, n, a0+94558)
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
	aW = Fn7962(m, l3, R, b+64, b+96, l2, n, aV+94558)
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
	Fn7830(m, av+94160, 162, av+2662)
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
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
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
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106450, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn8160(m, aQ+70765, 141, aQ+1010)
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
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106450, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 72 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+977188+aj<<2)+2140))
	base.MemoryFill(m, o, int32(0), int32(72))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	p = Fn8352(m, ba, a9+4668, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn8329(m, l3, Q, b+64, b+96, l2, k, aZ+70973)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn8329(m, l3, Q, b+64, b+96, l2, k, aU+70973)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn8160(m, au+70765, 141, au+1010)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, Q, aP, u, R, D, S, E, T, aQ, aR, F, U, G, V int32
	var v, aS, aT, aU, aV, aW, W, H, I, X, aX, Y, Z, J, h, i int32
	var aY, aZ, a0, a1, aa, ab, a2, a3, a4, K, a5, k, ac, ad, a6, a7 int32
	var a8, ae, d, a9, ba, L, N, af, ag, ah, ai, aj, l, j, ak, c int32
	var al, am, an, ao, ap, bb, bc, n, o, aq, ar, O, P, as, at, w int32
	var e, f, x, p, au, av, aw, ax, ay, az, bd, be, bf, q, aA, aB int32
	var aC, r, aD, aE, g, y, aF, aG, z, aH, aI, s, A, bg, bh, bi int32
	var B, aJ, aK, C, aL, aM, aN, t int32
	var bj int64
	_, _ = aU, bi
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 65676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29262
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+106450, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aN = m.G1
	Fn8440(m, aN+65668, 85, aN+2696)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 65676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29262
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106450, b+32)
	a = m.M
	goto b
y:
	s = h + 2
	goto a
z:
	s = h + 3
	goto a
e:
	ab = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[205])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[206])))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, K, a5)
	a = m.M
	if k == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	d = k
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G32
	if a9 == ba {
		goto B
	}
	aj = b + 60
	l = d
	j = 0
	ak = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn8439(m, l, aj, ak)
	a = m.M
	if j == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if c == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G32
	if bb == bc {
		goto E
	}
	w = b + 60
	e = 0
	f = c
	x = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = Fn8439(m, f, w, x)
	a = m.M
	if e == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if p == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bd = m.G5
	be = m.G26
	bf = m.G14
	if p == bd {
		goto G
	}
	q = be
H:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		r = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	r = q
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		g = r
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		g = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		t = g
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		t = g
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = g
	goto d
t:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
J:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		s = H
		goto a
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto J
	}
	J = Y
I:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = J
	i = b + 72 + J<<2
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == 0 {
		s = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ != 0 {
		goto L
	}
	s = h + 1
	goto a
v:
	aV = m.G1
	aW = Fn8516(m, l3, R, b+56, b+72, l2, u, aV+65676)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aQ = m.G1
	aR = Fn8516(m, l3, R, b+56, b+72, l2, u, aQ+65676)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto n
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a1 == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto K
	}
	goto e
F:
	aC = m.G1
	Fn8440(m, aC+65668, 92, aC+2696)
	a = m.M
	r = 0
	goto s
h:
	aB = m.G1
	Fn8440(m, aB+65668, 91, aB+2696)
	a = m.M
	g = 0
	goto k
A:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto Q
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ae = Fn8446(m, K)
	a = m.M
	if ae == 0 {
		goto h
	}
	d = ae
	goto o
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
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
	aj = b + 56
	l = L
	j = N
	ak = 2
	goto C
E:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
U:
	O = 2
	P = b + 56
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		w = P
		e = o
		f = n
		x = O
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		w = P
		e = o
		f = n
		x = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = P
	e = o
	f = n
	x = O
	goto i
G:
	q = bf
	goto H
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, A, B, Q, C, R, D, S, E, T, aU, aV, U int32
	var aW, V, aX, W, h, aY, F, aZ, G, a0, l, X, H, I, Y, J int32
	var Z, K, aa, a1, ab, a2, ac, i, a3, ad, ae, a4, a5, a6, e, af int32
	var n, L, N, O, ag, a7, ah, ai, c, a8, a9, aj, ak, al, am, d int32
	var an, ao, ap, aq, ba, o, bb, bc, ar, bd, p, as, at, j, au, av int32
	var aw, ax, ay, az, f, q, aA, aB, r, aC, aD, s, aE, aF, t, aG int32
	var aH, P, u, be, bf, bg, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, k int32
	var aR, bh, bi, g int64
	_, _, _, _ = a3, a6, a8, bg
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 40071
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29262
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = i + 7868
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+106450, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aQ = m.G1
	Fn9199(m, aQ+40066, 203, aQ+3054)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 40071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106450, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[210])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[211])))
	if ag < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 64 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[211]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+985924+ai<<2)+1664))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	a8 = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
F:
	ba = m.G2
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	p = Fn9362(m, bb, ba+5272, bc, d, ar, ar, bd)
	a = m.M
	if p == 0 {
		j = d
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = p
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		ay = d
		az = p
		goto t
	}
	f = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		k = f
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = f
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
	aU = m.G1
	aV = Fn9350(m, l3, l1+l2<<2, b+64, b+96, l2, A, aU+40071)
	a = m.M
	if aV < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto H
	}
	aW = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G14
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	h = W
H:
	if 2 < uint32(l2) {
		e = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aY != 0 {
		goto J
	}
	P = l2
	goto i
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto r
J:
	F = l2 + 1
	if F == 3 {
		e = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aZ == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		e = h
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a0 == 0 {
		P = G
		goto i
	}
	e = h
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
		e = H
		goto a
	}
	a1 = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto R
	}
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
R:
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	e = ac
	goto a
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
	goto u
x:
	ad = i + 8549
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto d
j:
	au = m.G1
	Fn9199(m, au+40066, 203, au+3054)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = 0
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		f = ax
		goto d
	}
	ay = j
	az = ax
	goto t
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aj = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aj != 0 {
		d = aj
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
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aK, b, aL, A, B, J, aM, aN, h, u, aO, aP, aQ, v, K int32
	var n, aR, aS, aT, L, aU, C, aV, o, N, w, aW, aX, aY, O, P int32
	var Q, aZ, a0, a1, R, a2, D, a3, p, S, T, a4, a5, a6, U, d int32
	var a7, V, a8, W, a9, ba, f, x, X, bb, bc, E, F, Y, Z, aa int32
	var ab, q, ac, j, ad, ae, af, ag, ah, ai, aj, ak, al, e, bd, am int32
	var be, an, bf, bg, g, y, ao, bh, bi, G, H, ap, aq, ar, as, r int32
	var at, k, au, av, aw, ax, ay, az, s, bj, bk, bl, l, aA, aB, aC int32
	var aD, aE, aF, aG, c, aH, i, z, aI, aJ, t int32
	var bm int64
	_, _ = aQ, aY
	I = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aL = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == I {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 79464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+106450, b)
	a = m.M
b:
	al = m.G1
	Fn9199(m, al+79459, 245, al+3054)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = i
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		t = i
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = i
	goto c
a:
	aH = m.G1
	Fn9199(m, aH+79459, c, aH+3054)
	a = m.M
	i = 0
	goto d
k:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aF
	goto a
x:
	if y <= 1073741823 {
		goto y
	}
	c = 247
	goto a
l:
	bj = m.G5
	bk = m.G26
	bl = m.G14
	if s == bj {
		goto z
	}
	l = bk
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
B:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		i = l
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		i = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = l
	goto d
e:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[219])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto C
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	g = bf
D:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto x
	}
	if 1073741823 < y {
		goto m
	}
	ao = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto E
	}
	r = g
	at = b + 60
	k = 0
	au = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn9192(m, r, at, au)
	a = m.M
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if av != 0 {
		s = av
		goto l
	}
	c = 247
	goto a
G:
	a2 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[218])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, L, D, a3)
	a = m.M
	if p == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	d = p
o:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[219])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto I
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	f = a9
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto K
	}
	if 1073741823 < x {
		goto p
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G32
	if bb == bc {
		goto L
	}
	q = f
	ac = b + 60
	j = 0
	ad = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ae = Fn9192(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if ae != 0 {
		s = ae
		goto l
	}
	c = 249
	goto a
N:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto r
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, Q, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 247
	goto a
P:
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
h:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	aT = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[217])))
	if aS&8 == 0 {
		goto G
	}
	aU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[220])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, L, C, aV)
	a = m.M
	if o == 0 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	n = v
	goto h
j:
	aM = m.G1
	aN = Fn9350(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+79464)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto P
	}
	if l2 != 0 {
		n = h
		goto h
	}
	if h != 0 {
		n = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106450, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
r:
	R = Fn9206(m, C)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	c = 247
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
H:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto s
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 != 0 {
		goto S
	}
	c = 249
	goto a
s:
	U = Fn9206(m, D)
	a = m.M
	if U != 0 {
		d = U
		goto o
	}
	c = 249
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	ba = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	f = ba
	goto J
K:
	if x <= 1073741823 {
		goto T
	}
	c = 249
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	q = E
	ac = b + 56
	j = F
	ad = 2
	goto M
T:
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = 249
	if aj == 0 {
		aF = ak
		aG = d
		goto k
	}
	c = ak
	goto a
C:
	bg = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	g = bg
	goto D
E:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	r = G
	at = b + 56
	k = H
	au = 2
	goto F
z:
	l = bl
	goto A
y:
	aD = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 247
	if aD != 0 {
		c = aE
		goto a
	}
	aF = aE
	aG = e
	goto k
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, f, w, n, x, o, y, T, U, p, z, q, A int32
	var g, V, W, X, Y, Z, B, r, s, C, aa, D, E, t, c, d int32
	var ab, ac, ad, ae, F, af, ag, u, G, h, H, I, i, J, K, e int32
	var j, ah, ai, aj, k, L, N, l, O, P, Q int32
	var ak int64
	_, _ = X, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+106450, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Q = m.G1
	Fn9199(m, Q+56266, 367, Q+3054)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 56284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29262
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+106450, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G55
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = 0
	Fn9234(m, ag, u, u)
	a = m.M
	G = m.G1
	Fn9199(m, G+56266, 371, G+3054)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == u {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	C = B
q:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa == 0 {
		e = r
		goto a
	}
	D = r + 1
	E = C + -1
	if E != 0 {
		r = D
		s = s + 4
		C = E
		goto q
	}
	t = D
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn9350(m, l3, w, b+56, b+72, l2, f, Y+56284)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	T = m.G1
	U = Fn9350(m, l3, w, b+56, b+72, l2, f, T+56284)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 56868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+106450, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn9539(m, aI+56862, 133, aI+2456)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 56868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29262
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106450, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[225])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn9538(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 136
a:
	az = m.G1
	Fn9539(m, az+56862, e, az+2456)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn9618(m, l3, N, b+64, b+56, l2, q, aQ+56868)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn9618(m, l3, N, b+64, b+56, l2, q, aL+56868)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 135
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 135
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 136
	goto a
t:
	ae = Fn9548(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 136
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 136
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 5283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+106450, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn9539(m, aI+5277, 199, aI+2456)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29262
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106450, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[225])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[229])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn9538(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 202
a:
	az = m.G1
	Fn9539(m, az+5277, e, az+2456)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn9618(m, l3, N, b+64, b+56, l2, q, aQ+5283)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn9618(m, l3, N, b+64, b+56, l2, q, aL+5283)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 201
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 201
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 202
	goto a
t:
	ae = Fn9548(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 202
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 202
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn10975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aS, b, d, aT, F, G, K, aU, aV, g, v, aW, aX, aY, w int32
	var L, l, N, x, O, aZ, P, Q, n, a0, y, a1, a2, a3, R, S int32
	var a4, T, U, V, W, X, Y, Z, aa, e, ab, ac, a5, H, a6, o int32
	var ad, ae, a7, a8, a9, af, c, ag, z, ah, ba, ai, aj, h, bb, bc int32
	var ak, al, am, an, f, ao, ap, bd, p, be, bf, bg, bh, bi, q, aq int32
	var ar, bj, bk, r, A, as, at, au, av, aw, I, J, ax, ay, az, aA int32
	var i, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, j, k, aL, B int32
	var C, aM, aN, D, aO, aP, aQ, aR, t int32
	var bl, E int64
	_, _, _, _ = aY, a0, a3, bb
	u = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == u {
		t = u
		goto c
	}
	aT = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 14100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+106450, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aa = m.G1
	Fn10735(m, aa+14032, 340, aa+3421)
	a = m.M
	t = u
c:
	m.G0 = b + 64
	return t
k:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		t = C
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		t = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = C
	goto c
b:
	aL = m.G1
	Fn10735(m, aL+14032, j, aL+3421)
	a = m.M
	B = k
	C = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
y:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[233])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[234])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if o == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	c = o
n:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[235])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[236])))
	if ah < 1 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ba != 32 {
		goto o
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[236]))) = aj
	h = *(*int32)(unsafe.Add(a, uint32(ai+1016228+aj<<2)+3580))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	bb = m.Env.PyObject_Init(m, h, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	f = h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
C:
	bd = m.G2
	p = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	q = Fn10935(m, be, bd+6091, bf, f, bg, bh, bi)
	a = m.M
	if q == 0 {
		r = f
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G32
	if bj == bk {
		goto D
	}
	i = 0
	s = c
	aB = b + 60
	aC = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aD = 0
	aE = Fn10727(m, s, aB, aC, aD)
	a = m.M
	if i == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if aE != 0 {
		B = e
		C = aE
		goto k
	}
s:
	j = 345
	k = e
	goto b
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	T = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if T != 0 {
		e = T
		goto m
	}
	U = 340
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = U
		k = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = U
	k = X
	goto b
F:
	if g == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	N = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[231])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[232])))
	if O < 1 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aZ != 12 {
		goto t
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[232]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+1016228+Q<<2)+3544))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	a0 = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	e = n
	goto m
h:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
i:
	aU = m.G1
	aV = Fn10924(m, l3, l1+l2<<2, b+56, d, b+52, l2, F, aU+14100, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto F
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107070
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+106450, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto i
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto I
	}
	a7 = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	af = Fn10742(m, H)
	a = m.M
	if af == 0 {
		goto s
	}
	c = af
	goto n
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
K:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	i = J
	s = I
	aB = b + 56
	aC = 2
	goto E
e:
	A = 345
	as = m.G1
	Fn10735(m, as+34094, A, as+3421)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		j = A
		k = e
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		j = A
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	k = e
	goto b
o:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ak = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ak != 0 {
		f = ak
		goto A
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		r = al
		goto e
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	r = an
	goto e
}
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, ay, z, A, G, B, az, aA, i, q, aB, aC, aD, r int32
	var H, c, I, J, aE, aF, d, K, L, s, aG, aH, aI, N, O, aJ int32
	var aK, aL, aM, P, Q, R, j, S, T, U, aN, aO, e, V, W, aP int32
	var aQ, aR, aS, X, Y, Z, k, aa, ab, ac, aT, aU, g, ad, ae, l int32
	var t, f, u, aV, aW, n, af, ag, aX, aY, ah, ai, aj, ak, al, am int32
	var an, C, o, v, ao, ap, aq, D, w, x, ar, as, at, E, au, h int32
	var y, av, aw, p int32
	var aZ int64
	_, _ = aD, aI
	F = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	ay = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == F {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 80407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+106450, b)
	a = m.M
b:
	at = m.G1
	Fn10735(m, at+80323, 521, at+3421)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		p = h
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		p = h
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = h
	goto d
e:
	au = m.G1
	Fn10735(m, au+80323, E, au+3421)
	a = m.M
	h = 0
	goto c
z:
	aJ = m.G26
	if d == aJ {
		goto k
	}
	aK = m.G14
	if d == aK {
		goto k
	}
	aL = m.G5
	if d != aL {
		goto A
	}
k:
	aM = m.G26
	R = base.B2i32(d == aM)
B:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto C
	}
	if 1073741823 < j {
		goto l
	}
	S = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e != 0 {
		goto E
	}
	E = 537
	goto e
F:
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
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
G:
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d != 0 {
		goto z
	}
	E = 536
	goto e
i:
	if l2 != 1 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto f
j:
	B = 0
	az = m.G1
	aA = Fn10924(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, az+80407, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < B {
		goto F
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+106450, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
o:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		h = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aq = m.G1
	Fn10735(m, aq+80323, C, aq+3421)
	a = m.M
	D = 0
	if v == D {
		h = D
		goto c
	}
	w = D
	x = v
	goto o
A:
	P = 0
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P <= Q {
		R = Q
		goto B
	}
	C = 536
	o = d
	v = P
	goto g
a:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if n != 0 {
		goto J
	}
	C = 543
	o = c
	v = f
	goto g
h:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = t
	goto a
E:
	aP = m.G26
	if e == aP {
		goto s
	}
	aQ = m.G14
	if e == aQ {
		goto s
	}
	aR = m.G5
	if e != aR {
		goto K
	}
s:
	aS = m.G26
	Z = base.B2i32(e == aS)
L:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 0 {
		goto M
	}
	if 1073741823 < k {
		goto t
	}
	aa = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
N:
	ac = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto O
	}
	E = 541
	goto e
C:
	if 1073741823 < j {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		t = d
		goto h
	}
	f = d
	goto a
K:
	X = 0
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if X <= Y {
		Z = Y
		goto L
	}
	C = 537
	o = e
	v = X
	goto g
O:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		f = g
		goto a
	}
	t = g
	goto h
M:
	if 1073741823 < k {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		t = e
		goto h
	}
	f = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if ah != 0 {
		an = ah
		goto P
	}
	am = m.G1
	Fn10735(m, am+80323, 543, am+3421)
	a = m.M
	an = 0
P:
	w = an
	x = f
	goto o
}
func Fn11241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, o, L, x, N, y, O, aK, aL, z, P, A, Q int32
	var p, aM, aN, aO, aP, aQ, R, B, C, S, aR, T, U, D, g, h int32
	var aS, aT, aU, aV, V, f, aW, aX, aY, W, X, aZ, Y, Z, q, E int32
	var a0, a1, a2, aa, ab, a3, a4, c, ac, ad, a5, ae, a6, af, a7, a8 int32
	var d, r, ag, a9, ba, bb, F, ah, ai, G, aj, e, H, ak, bc, bd int32
	var I, J, al, am, an, ao, j, ap, aq, i, ar, as, at, au, av, aw int32
	var ax, ay, k, s, az, aA, t, aB, aC, l, u, be, bf, bg, v, aD int32
	var aE, w, aF, aG, aH, n int32
	var bh int64
	_, _ = aO, bg
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+106450, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn11195(m, aH+95029, 21, aH+1572)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 95125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106450, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+52889)
	a = m.M
a:
	ay = m.G1
	Fn11195(m, ay+95029, 22, ay+1572)
	a = m.M
	k = 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		n = k
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		n = k
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	S = R
A:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR == 0 {
		l = B
		goto b
	}
	T = B + 1
	U = S + -1
	if U != 0 {
		B = T
		C = C + 4
		S = U
		goto A
	}
	D = T
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn11242(m, l3, L, b+64, b+56, l2, o, aP+95125)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aK = m.G1
	aL = Fn11242(m, l3, L, b+64, b+56, l2, o, aK+95125)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
C:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto B
	}
	goto f
x:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[250])))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[251])))
	if E != a0 {
		goto I
	}
	aa = 24
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q+aa)))
	if ab == 0 {
		goto m
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Y, -2147483646, 0)
	a = m.M
	c = a3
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
	if c == 0 {
		goto a
	}
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[252])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto L
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a7
M:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto N
	}
	if 1073741823 < r {
		goto o
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[253])))
	bb = m.Env.PyObject_GetOptionalAttr(m, W, ba, b+64)
	a = m.M
	if bb != 0 {
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		ai = F
		goto P
	}
	ah = F + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
P:
	e = d
	H = ai
Q:
	if 1073741823 < H {
		goto p
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G32
	if bc == bd {
		goto R
	}
	j = e
	ap = -2147483647
	aq = b + 68
	i = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = Fn11198(m, j, aq, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ar == 0 {
		goto a
	}
	k = ar
	goto y
m:
	a4 = m.Env.PyObject_VectorcallDict(m, q, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto K
I:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto J
L:
	a8 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a8
	goto M
T:
	if 1073741823 < G {
		goto a
	}
	ax = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
N:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
O:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto T
	}
	e = aj
	H = G
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
V:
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
	j = I
	ap = 2
	aq = b + 64
	i = J
	goto S
}
func Fn11428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, aR, F, G, Q, H, aS, aT, k, z, aU, aV, aW, A int32
	var R, p, S, B, T, aX, U, V, q, aY, C, aZ, a0, a1, W, X int32
	var a2, Y, Z, aa, ab, ac, ad, c, ae, af, a3, I, a4, r, ag, ah int32
	var a5, a6, a7, ai, g, a8, aj, a9, ak, ba, bb, h, D, al, bc, bd int32
	var J, K, am, an, ao, ap, aq, s, n, ar, be, f, as, at, au, av int32
	var t, u, bf, bg, bh, bi, v, bj, bk, L, N, aw, ax, ay, az, w int32
	var aA, o, aB, i, aC, aD, aE, aF, aG, aH, x, aI, aJ, O, aK, d int32
	var e, aL, j, l, aM, aN, E, aO, aP, y int32
	var bl int64
	_, _, _ = aW, aY, a1
	P = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aR = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == P {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 67681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107070
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, C+106450, b)
	a = m.M
b:
	ad = m.G1
	Fn11359(m, ad+67651, 91, ad+1730)
	a = m.M
	y = 0
d:
	m.G0 = b + 64
	return y
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		y = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		y = j
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = j
	goto d
a:
	aL = m.G1
	Fn11359(m, aL+67651, e, aL+1730)
	a = m.M
	j = 0
	l = d
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
w:
	af = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[257])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[258])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a3, I, a4)
	a = m.M
	if r == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		g = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	g = r
l:
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[259])))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto y
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = ba
z:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto A
	}
	if 1073741823 < D {
		goto m
	}
	al = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = m.G32
	if bc == bd {
		goto B
	}
	aq = b + 60
	s = h
	n = 0
	ar = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	f = Fn11358(m, s, aq, ar)
	a = m.M
	if n == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = 101
	if f == 0 {
		d = c
		e = t
		goto a
	}
	u = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	v = Fn11356(m, u+888368, bf, c, bg, bh, bi)
	a = m.M
	if v == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = m.G32
	if bj == bk {
		goto E
	}
	w = f
	aA = b + 60
	o = 0
	aB = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	i = Fn11358(m, w, aA, aB)
	a = m.M
	if o == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if i == 0 {
		d = c
		e = t
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= x {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	if x == 1073741823 {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		j = i
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	l = c
	goto c
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+152))
	Y = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto k
	}
	Z = 91
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = aa
		e = Z
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = ac
	e = Z
	goto a
G:
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	S = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[255])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[256])))
	if T < 1 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aX != 12 {
		goto q
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[256]))) = V
	q = *(*int32)(unsafe.Add(a, uint32(U+1022164+V<<2)+480))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	aY = m.Env.PyObject_Init(m, q, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto k
h:
	if l2 != 1 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	p = A
	goto g
i:
	H = 0
	aS = m.G1
	aT = Fn11420(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aS+67681, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < H {
		goto G
	}
	if l2 != 0 {
		p = k
		goto g
	}
	if k != 0 {
		p = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107070
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, z+106450, b+32)
	a = m.M
	goto b
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto i
x:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto r
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ah, a6)
	a = m.M
	if a7 != 0 {
		goto J
	}
	d = c
	e = 101
	goto a
r:
	ai = Fn11366(m, I)
	a = m.M
	if ai != 0 {
		g = ai
		goto l
	}
	d = c
	e = 101
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
y:
	bb = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = bb
	goto z
A:
	O = 101
	if 1073741823 < D {
		d = c
		e = O
		goto a
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		d = c
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = O
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aq = b + 56
	s = J
	n = K
	ar = 2
	goto C
D:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		d = c
		e = t
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		d = c
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = t
	goto a
E:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
M:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
N:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	w = L
	aA = b + 56
	o = N
	aB = 2
	goto F
}
func Fn11735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, o, F, u, G, v, H, aF, aG, w, I, x, J int32
	var p, aH, aI, aJ, aK, aL, K, y, z, L, aM, N, O, A, g, h int32
	var aN, aO, aP, aQ, P, e, i, f, aR, aS, aT, Q, R, S, q, B int32
	var aU, aV, aW, T, U, aX, aY, d, V, W, X, Y, aZ, a0, c, Z int32
	var C, aa, ab, ac, ad, ae, af, a1, a2, j, ag, ah, a3, a4, ai, aj int32
	var ak, al, am, an, ao, ap, D, aq, ar, as, at, k, au, av, aw, ax int32
	var l, r, a5, a6, a7, s, ay, az, t, aA, aB, aC, n int32
	var a8 int64
	_, _ = aJ, a7
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106450, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aC = m.G1
	Fn11670(m, aC+88317, 82, aC+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 88442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+106450, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+52889)
	a = m.M
a:
	at = m.G1
	Fn11670(m, at+88317, 83, at+934)
	a = m.M
	k = 0
y:
	if i == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if e == 0 {
		n = k
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		n = k
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
	goto e
l:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 56 + l2<<2
	L = K
A:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if aM == 0 {
		l = y
		goto b
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto A
	}
	A = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = A
	h = b + 56 + A<<2
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		l = g
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aK = m.G1
	aL = Fn11710(m, l3, F, b+64, b+56, l2, o, aK+88442)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aF = m.G1
	aG = Fn11710(m, l3, F, b+64, b+56, l2, o, aF+88442)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
C:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto w
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[265])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	if B != aU {
		goto I
	}
	T = 24
J:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto m
	}
	aX = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	d = aX
K:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ab = C
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
M:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
O:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483647), af)
	a = m.M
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
	if j == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ai == 0 {
		goto a
	}
	k = ai
	goto y
m:
	aY = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aV&8 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+28))
	T = aW
	goto J
P:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ar = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106450, b)
	a = m.M
b:
	aI = m.G1
	Fn11792(m, aI+77982, 117, aI+1278)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+77992)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106450, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 132
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G40
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1278
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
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
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn11792(m, bh+77982, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 132
H:
	if k != 0 {
		goto I
	}
	v = aY + 1278
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn11990(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn11792(m, N+77982, u, v)
	a = m.M
	Fn11991(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 134
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn11785(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1278
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1278
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G23
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn11826(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1278
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1278
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1278
	goto a
}
func Fn11993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106450, b)
	a = m.M
b:
	aI = m.G1
	Fn11792(m, aI+77955, 137, aI+1278)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+77965)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106450, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 148
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G40
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1278
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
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
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn11792(m, bh+77955, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 148
H:
	if k != 0 {
		goto I
	}
	v = aY + 1278
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn11990(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn11792(m, N+77955, u, v)
	a = m.M
	Fn11991(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 150
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn11785(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1278
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1278
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G23
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn11826(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1278
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1278
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1278
	goto a
}
func Fn12107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aR, b, c, aS, aT, S, B, aU, aV, aW, aX, T, C, aY, U int32
	var aZ, a0, g, a1, a2, V, W, X, a3, t, D, Y, u, Z, a4, aa int32
	var E, a5, ab, a6, a7, f, a8, a9, F, ac, ad, G, H, v, ae, i int32
	var af, ba, bb, l, I, ag, ah, ai, bc, bd, be, bf, bg, bh, bi, bj int32
	var aj, ak, bk, J, al, am, an, bl, n, o, bm, ao, bn, bo, bp, K int32
	var bq, br, ap, bs, aq, bt, bu, bv, bw, k, ar, as, L, p, bx, w int32
	var at, au, h, r, s, av, by, bz, bA, aw, bB, bC, bD, bE, N, x int32
	var ax, ay, q, az, bF, bG, bH, O, aA, aB, y, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, d, e, z, aK, aL, aM, aN, j, P, bI, aO, A, Q int32
	var bJ, bK, aP, aQ int64
	var bL float64
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		Q = R
	}
l:
	m.G0 = b + 16
	return Q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11803(m, l0)
	a = m.M
	Q = A
	goto l
b:
	P = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == P {
		A = P
		goto d
	}
	aO = m.G1
	Fn12000(m)
	a = m.M
	Fn11792(m, aO+15591, j, aO+1278)
	a = m.M
	A = P
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		j = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 687
	e = aJ
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto n
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn11815(m, av, bz)
	a = m.M
	if bA != 0 {
		goto y
	}
	d = 686
	e = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	ao = b + 4
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[278])))
	bp = m.G41
	K = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bo != K {
		goto z
	}
	ap = 24
A:
	bs = m.G41
	aq = *(*int32)(unsafe.Add(a, uint32(bs+ap)))
	if aq == 0 {
		goto o
	}
	bt = m.G41
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, ao, -2147483646, 0)
	a = m.M
	k = bu
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	L = 686
	if k != 0 {
		goto C
	}
	d = L
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 686
	e = 0
	goto a
D:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ah != 0 {
		goto E
	}
	an = am
F:
	bl = m.Env.PyLong_FromLong(m, an+1)
	a = m.M
	n = bl
	goto c
G:
	J = 685
	if 1073741823 < G {
		j = J
		goto b
	}
	al = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		j = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = J
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	if l2 == ak {
		aJ = aj
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = aj
	r = bk
	goto e
v:
	aT = m.G5
	if l2 == aT {
		goto H
	}
	S = 677
	B = 0
	if l2 == B {
		d = S
		e = B
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+38840)
	a = m.M
	d = S
	e = B
	goto a
H:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[275])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto I
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = aZ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 684
	goto b
I:
	a0 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a0
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = m.G27
	if a1 != a2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[276])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ab == Z {
		goto N
	}
	a6 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, E, aa)
	a = m.M
	f = a6
O:
	if f != 0 {
		goto P
	}
	d = 685
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	Y = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	X = m.Env.PyNumber_Long(m, g)
	a = m.M
	if X != 0 {
		goto Q
	}
	d = 684
	e = 0
	goto a
M:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	t = g
	D = W
	goto q
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = X
	D = a3
	goto q
N:
	a7 = m.Env.PyObject_GetAttr(m, E, aa)
	a = m.M
	f = a7
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G27
	if a8 != a9 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	H = f
	v = F
r:
	if 1073741823 < v {
		goto s
	}
	ae = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = m.G27
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[277])))
	if af != ba {
		goto T
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I&1 == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	o = l
	goto g
R:
	ad = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad == 0 {
		goto G
	}
	H = ad
	v = G
	goto r
S:
	ac = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	H = f
	v = ac
	goto r
T:
	bh = m.G25
	if af != bh {
		goto V
	}
	bL = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bL, float64(1)))
	a = m.M
	n = bi
	goto c
U:
	ah = I & 2
	ai = int32(uint32(I) >> 3)
	if ai == 1 {
		goto D
	}
	if ai != 2 {
		goto W
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	aP = bJ<<30 | bK
	if ah != 0 {
		goto X
	}
	aQ = aP
Y:
	bc = m.Env.PyLong_FromLongLong(m, aQ+1)
	a = m.M
	n = bc
	goto c
W:
	bd = m.G27
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, i, l)
	a = m.M
	n = bg
	goto c
X:
	aQ = 0 - aP
	goto Y
V:
	bj = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	n = bj
	goto c
E:
	an = 0 - am
	goto F
o:
	bv = m.G41
	bw = m.Env.PyObject_VectorcallDict(m, bv, ao, int32(-2147483646), int32(0))
	a = m.M
	k = bw
	goto B
z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bq&8 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ap = br
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = L
		e = 0
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if w == 0 {
		d = L
		e = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		h = p
		r = w
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		h = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
	r = w
	goto e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	aw = m.G5
	if s == aw {
		N = aw
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bC = m.G27
	if bB == bC {
		N = s
		goto i
	}
	bD = Fn12108(m, b+12)
	a = m.M
	if 0 <= bD {
		goto Z
	}
	d = 686
	e = h
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	if x == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	O = m.Env.PyObject_VectorcallMethod(m, bH, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if O == 0 {
		aJ = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = O
	goto l
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bE
	goto i
}
func Fn12227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aN, b, aO, z, A, I, aP, aQ, h, u, aR, aS, aT, v, J int32
	var f, aU, K, aV, L, aW, w, aX, aY, aZ, N, O, a0, g, B, a1 int32
	var a2, c, x, P, a3, Q, R, a4, a5, a6, a7, a8, S, p, T, U int32
	var V, W, X, Y, a9, C, ba, q, Z, aa, bb, bc, bd, ab, ac, ad int32
	var ae, af, ag, d, be, ah, bf, ai, bg, bh, i, aj, bi, bj, k, ak int32
	var al, bk, bl, r, am, an, bm, bn, D, E, ao, ap, aq, ar, l, as int32
	var s, at, au, av, aw, ax, ay, az, aA, n, o, aB, aC, aD, aE, aF int32
	var aG, aH, aI, F, G, e, aJ, j, y, aK, aL, aM, t int32
	var bo int64
	var bp float64
	_, _ = aT, aZ
	H = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aO = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == H {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 29286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+106450, b)
	a = m.M
b:
	aM = m.G1
	Fn11792(m, aM+29264, 2193, aM+1278)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
m:
	B = 2202
	if g == 0 {
		e = B
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[282])))
	c = m.Env.PyNumber_Rshift(m, g, a2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto z
	}
	if 1073741823 < x {
		goto n
	}
	P = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a3 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[283])))
	if c != Q {
		goto A
	}
	p = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto B
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = X
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = j
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = j
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = j
	goto c
C:
	a0 = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	g = a0
	goto m
D:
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
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[281])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if L == 0 {
		goto C
	}
	aW = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	g = aW
	goto m
k:
	if l2 != 1 {
		goto y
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
	aP = m.G1
	aQ = Fn11978(m, l3, l1+l2<<2, b+56, b+52, l2, z, aP+29286)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < 0 {
		goto D
	}
	if l2 != 0 {
		f = h
		goto f
	}
	if h != 0 {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 29286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+106450, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
a:
	aJ = m.G1
	Fn11792(m, aJ+29264, e, aJ+1278)
	a = m.M
	j = 0
	goto e
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = G
	goto a
h:
	be = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[281])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ai == 0 {
		goto G
	}
	bg = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	i = bg
H:
	aj = 0
	if i != 0 {
		goto I
	}
	n = aj
	o = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if o == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aF = 2204
	if n == 0 {
		e = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		e = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 2204
	if aH != 0 {
		e = aI
		goto a
	}
	F = n
	G = aI
	goto g
J:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = B
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = 2202
	if af != 0 {
		e = ag
		goto a
	}
	F = c
	G = ag
	goto g
z:
	if 1073741823 < x {
		e = B
		goto a
	}
	ac = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 2202
	if ac == 0 {
		F = g
		G = ad
		goto g
	}
	e = ad
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G27
	if R != a4 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5&-6 == 8 {
		goto L
	}
	p = 1
	goto d
K:
	a7 = m.G25
	if R != a7 {
		goto M
	}
	bp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = base.F64_ne(bp, float64(8194))
	goto d
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(a6 != 8194)
	goto d
M:
	a8 = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	S = Fn12007(m, a8)
	a = m.M
	if S < 0 {
		goto J
	}
	p = S
	goto d
B:
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[285])))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, C, ba)
	a = m.M
	if q == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		d = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	d = q
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto r
	}
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aa, bc)
	a = m.M
	if bd != 0 {
		goto O
	}
	e = 2204
	goto a
r:
	ab = Fn11799(m, C)
	a = m.M
	if ab != 0 {
		d = ab
		goto h
	}
	e = 2204
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bh = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	i = bh
	goto H
I:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[286])))
	k = m.Env.PyNumber_Rshift(m, i, bj)
	a = m.M
	if k == 0 {
		n = aj
		o = i
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[287])))
	r = Fn12225(m, k, bl)
	a = m.M
	if r == 0 {
		n = k
		o = 0
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm == bn {
		goto P
	}
	l = 0
	as = b + 60
	s = d
	at = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	au = Fn11785(m, s, as, at)
	a = m.M
	if l == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if au != 0 {
		j = au
		goto e
	}
	e = 2204
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
S:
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
	l = E
	as = b + 56
	s = D
	at = 2
	goto Q
}
