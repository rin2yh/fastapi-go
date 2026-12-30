//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p111"
	"math"
	"unsafe"
)

func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1009(m, aS+74229, 138, aS+2354)
	a = m.M
	p = l
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+98397, b+32)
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
	aW = Fn1155(m, l3, l1+l2<<2, b+64, d, b+60, L, B, aV+77850, 1)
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
	m.Env.PyErr_SetString(m, a2, a0+46945)
	a = m.M
	f = 139
a:
	aF = m.G1
	Fn1009(m, aF+74229, f, aF+2354)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 99017
	aX = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+98397, b)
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
	be = m.Env.Py_EnterRecursiveCall(m, bd+12836)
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
	bh = m.G28
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+47128)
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
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 88808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 99017
	aT = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98397, b)
	a = m.M
a:
	aF = m.G1
	Fn2000(m, aF+88793, 25, aF+1538)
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
	Fn2000(m, ay+88793, r, ay+1538)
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
	Fn2000(m, ax+88793, 30, ax+1538)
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
	p = Fn2020(m, o, aa, ab)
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
	aW = m.G8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn2041(m, C)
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
	aN = m.G33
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
	aJ = Fn2040(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+88808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 88808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+98397, b+32)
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
	a3 = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a2 != F {
		goto K
	}
	aj = 24
L:
	a6 = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	if ak == 0 {
		goto r
	}
	a7 = m.G15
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
	a9 = m.G15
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
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, f, c, bv, bw, ah, bx, by, bz, bA, ai, R, bB, aj, bC, bD int32
	var d, ak, bE, bF, al, am, an, G, bG, ao, bH, H, I, J, S, ap int32
	var aq, T, bI, bJ, w, o, g, p, i, bK, bL, ar, bM, U, as, V int32
	var at, W, au, X, av, aw, bN, bO, bP, q, ax, ay, az, aA, aB, aC int32
	var b, aD, h, aE, bQ, bR, aF, aG, K, aH, bS, aI, Y, aJ, aK, x int32
	var bT, bU, bV, bW, aL, aM, bX, bY, bZ, L, aN, Z, aO, aP, aQ, aa int32
	var y, z, aR, aS, e, aT, aU, b0, ab, j, A, b1, b2, aV, aW, aX int32
	var aY, aZ, B, C, N, a0, a1, O, a2, a3, ac, a4, b3, a5, P, a6 int32
	var a7, a8, a9, ba, bb, bc, b4, bd, be, b5, b6, b7, k, l, ad, ae int32
	var bf, bg, D, E, F, bh, bi, bj, bk, r, s, t, u, v, bl, bm int32
	var bn, bo, bp, bq, br, bs, n, af, b8, bt, Q, ag int32
	_, _, _ = bW, bZ, b7
	bu = m.G0
	f = bu - 48
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bv {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ag = 0
	}
o:
	m.G0 = f + 48
	return ag
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2825(m, l0)
	a = m.M
	ag = Q
	goto o
a:
	af = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == af {
		Q = af
		goto d
	}
	bt = m.G1
	Fn2983(m)
	a = m.M
	Fn2814(m, bt+82293, n, bt+3024)
	a = m.M
	Q = af
	goto d
h:
	if s == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if v == 0 {
		n = r
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		n = r
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		n = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = r
	goto a
p:
	r = bh
	s = bi
	t = bj
	u = bk
	v = 0
	goto h
c:
	bh = D
	bi = E
	bj = F
	bk = 0
	goto p
b:
	ad = 471
	ae = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		D = ad
		E = l
		F = ae
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		D = ad
		E = l
		F = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	D = ad
	E = l
	F = ae
	goto c
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = m.G16
	if aE == bQ {
		goto F
	}
	bR = m.G22
	if aE != bR {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		x = aF
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		aI = aG
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bS
H:
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aJ <= 1073741823 {
		aP = aJ
		aQ = K
		aa = Y
		goto s
	}
	y = K
	z = Y
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		B = y
		C = z
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aX = b
		aY = y
		aZ = z
		goto u
	}
	B = y
	C = z
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if N == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if O == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		a5 = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = b3
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = a5
	goto o
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		Q = az
		goto d
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	Q = aB
	goto d
J:
	av = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if av != 0 {
		aC = w
		b = av
		aD = o
		h = g
		goto q
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = g
		goto f
	}
	bN = m.G37
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn2838(m, aw, bO)
	a = m.M
	if bP != 0 {
		goto K
	}
	D = 471
	E = g
	F = 0
	goto c
w:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G22
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != bL {
		goto L
	}
	if ar <= p {
		q = i
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+p<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto x
	}
	X = U
y:
	aC = p + 1
	b = X
	aD = 0
	h = i
	goto q
g:
	if o != 0 {
		goto J
	}
	p = w
	i = g
	goto w
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	if l2 == T {
		goto M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = bJ
	o = bI
	g = aq
	goto g
D:
	bw = m.G5
	if l2 == bw {
		goto N
	}
	ah = 470
	if l2 == 0 {
		n = ah
		goto a
	}
	bx = m.G1
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+35711)
	a = m.M
	n = ah
	goto a
N:
	bA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aj == 0 {
		goto O
	}
	bC = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	d = bC
P:
	if d != 0 {
		goto Q
	}
	n = 471
	goto a
O:
	bD = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	d = bD
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G22
	if ak == bE {
		goto R
	}
	bF = m.G16
	if ak != bF {
		goto S
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto T
	}
	p = 0
	i = d
	goto w
z:
	if 1073741823 < S {
		w = H
		o = I
		g = J
		goto g
	}
	ap = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		w = H
		o = I
		g = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = H
	o = I
	g = J
	goto g
S:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto U
	}
	k = d
	l = 0
	goto b
T:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = 0
	H = an
	I = an
	J = d
	S = am
	goto z
U:
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if ao == 0 {
		k = d
		l = G
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	I = ao
	J = G
	S = bH
	goto z
M:
	D = 472
	E = aq
	F = T
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto y
L:
	if ar <= p {
		q = i
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+p<<2+16)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto y
	}
	W = V
	au = at
	goto x
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = g
	goto f
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bb = 471
	bc = 0
	b4 = Fn2951(m)
	a = m.M
	if b4 != 0 {
		bh = bb
		bi = h
		bj = j
		bk = bc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	bd = m.G1
	if j != 0 {
		goto V
	}
	be = 26280
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bd + be
	b5 = m.G39
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, bd+49410, f+32)
	a = m.M
	r = bb
	s = h
	t = j
	u = bc
	v = 0
	goto h
u:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	B = aY
	C = aZ
	goto e
G:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e == 0 {
		k = b
		l = h
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	j = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto X
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
	y = aQ
	z = aa
	goto t
Y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= aO {
		y = L
		z = Z
		goto t
	}
	aP = aO
	aQ = L
	aa = Z
	goto s
r:
	if x < 3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	bT = m.G1
	bU = m.G39
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+98481, f)
	a = m.M
	k = b
	l = h
	goto b
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto Y
	}
	x = aK
	goto r
aa:
	if x < 0 {
		k = b
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	aL = m.G1
	if x == 1 {
		goto ab
	}
	aM = 26280
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL + aM
	bX = m.G39
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aL+49410, f+16)
	a = m.M
	k = b
	l = h
	goto b
ab:
	aM = 99017
	goto ac
X:
	A = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		a8 = 1
		goto A
	}
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b2 = Fn2950(m, b1, 2)
	a = m.M
	if !(0 <= b2) {
		r = 471
		s = h
		t = j
		u = A
		v = e
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		B = j
		C = A
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		B = j
		C = A
		goto e
	}
	aX = e
	aY = j
	aZ = A
	goto u
V:
	be = 99017
	goto W
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 26280
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7019
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+98397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn3063(m, aL+56811, 123, aL+2391)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98397, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G32
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn3110(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+57265, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G33
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G33
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G33
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G33
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 7679
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn3063(m, ax+56811, 124, ax+2391)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G8
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn3069(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22126
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 26280
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7019
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+98397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn3063(m, aL+22095, 126, aL+2391)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 22126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98397, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G32
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn3110(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+22126, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G33
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G33
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G33
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G33
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 7679
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn3063(m, ax+22095, 127, ax+2391)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G8
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn3069(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aX = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+98397, b)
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
	Fn3450(m, aR+85624, 65, aR+1139)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+98397, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[29])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+906260+ak<<2)+636))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	q = Fn3455(m, bb, ba+1749, bc, c, bd, be, bf)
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
	a1 = Fn3562(m, l3, R, b+64, b+96, l2, n, a0+85870)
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
	aW = Fn3562(m, l3, R, b+64, b+96, l2, n, aV+85870)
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
	Fn3450(m, av+85624, 65, av+1139)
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
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+98397, b)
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
	Fn3450(m, aQ+85572, 78, aQ+1139)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+98397, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+906260+aj<<2)+672))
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
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	p = Fn3455(m, ba, a9+1750, bb, c, bc, bd, be)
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
	a0 = Fn3562(m, l3, Q, b+64, b+96, l2, k, aZ+85870)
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
	aV = Fn3562(m, l3, Q, b+64, b+96, l2, k, aU+85870)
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
	Fn3450(m, au+85572, 78, au+1139)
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
func Fn4433(m *base.Module) int32 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	A = Fn4447(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	B = Fn4447(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	C = Fn4447(m, b+68, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	D = Fn4447(m, b+64, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	E = Fn4447(m, b+60, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64]))) = E
	if E == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	F = Fn4447(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	bI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(bI, int64(32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	G = Fn4447(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	H = Fn4447(m, b+48, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	J = Fn4447(m, b+44, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	K = Fn4447(m, b+40, b+80, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	L = Fn4447(m, b+36, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bL, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	N = Fn4447(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	O = Fn4447(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bN, int64(32))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	P = Fn4447(m, b+24, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	Q = Fn4447(m, b+20, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bP, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	R = Fn4447(m, b+16, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	S = Fn4447(m, b+12, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	T = Fn4447(m, b+8, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = T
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
func Fn5078(m *base.Module, l0 int32) float64 {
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
	bb = m.G69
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
	bh = m.G69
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
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aM, b, Q, p, R, A, S, B, T, C, U, aN, aO, D, V int32
	var E, W, F, X, q, aP, aQ, aR, aS, aT, Y, Z, G, H, aU, I int32
	var J, g, h, aV, aW, aX, aY, aa, ab, i, aZ, K, a0, k, ac, ad int32
	var a1, a2, a3, ae, c, a4, af, a5, ag, a6, a7, d, r, ah, a8, a9 int32
	var L, N, ai, aj, ak, al, j, l, am, an, ba, bb, ao, s, ap, aq int32
	var ar, as, at, au, bc, bd, av, aw, O, ax, e, ay, f, t, az, aA int32
	var u, aB, aC, v, aD, aE, n, w, be, bf, bg, x, aF, aG, y, aH int32
	var aI, z, aJ, aK, aL, o int32
	var bh, bi int64
	_, _ = aR, bg
	P = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == P {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 56063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+98397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aL = m.G1
	Fn5539(m, aL+55987, 34, aL+2066)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 56063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 26280
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+98397, b+32)
	a = m.M
	goto c
z:
	n = h + 2
	goto b
A:
	n = h + 3
	goto b
B:
	n = l2 + H
	goto b
f:
	ab = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[127])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[128])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, K, a0)
	a = m.M
	if k == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
p:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto D
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < r {
		goto q
	}
	ah = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G32
	if a8 == a9 {
		goto G
	}
	j = 0
	l = d
	am = b + 68
	an = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	ao = 0
	s = Fn5552(m, l, am, an, ao)
	a = m.M
	if j == ao {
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
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if s != 0 {
		goto I
	}
	e = 36
a:
	ay = m.G1
	Fn5539(m, ay+55987, e, ay+2066)
	a = m.M
	f = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		goto B
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + J<<2
	h = J
L:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aW != 0 {
		goto M
	}
	n = h + 1
	goto b
w:
	aS = m.G1
	aT = Fn5629(m, l3, R, b+64, b+80, l2, p, aS+56063)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto s
m:
	if l2 != 3 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aN = m.G1
	aO = Fn5629(m, l3, R, b+64, b+80, l2, p, aN+56063)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aX == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aY == 0 {
		goto A
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto L
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a1 = m.G8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ad, a2)
	a = m.M
	if a3 != 0 {
		goto T
	}
	e = 36
	goto a
t:
	ae = Fn5560(m, K)
	a = m.M
	if ae != 0 {
		c = ae
		goto p
	}
	e = 36
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto E
F:
	O = 36
	if 1073741823 < r {
		e = O
		goto a
	}
	ax = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = O
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
V:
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
	j = N
	l = L
	am = b + 64
	an = 2
	goto H
I:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = m.G15
	if bc != bd {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	f = i
	goto j
W:
	aw = m.Env.PyObject_Str(m, i)
	a = m.M
	if aw != 0 {
		f = aw
		goto j
	}
	e = 40
	goto a
}
func Fn5837(m *base.Module, l0 int32) int32 {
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
func Fn5946(m *base.Module, l0 int32) int32 {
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
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aX = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+98397, b)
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
	Fn6945(m, aR+85510, 162, aR+2772)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+98397, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[135])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[135]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+935732+ak<<2)+1840))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	q = Fn7089(m, bb, ba+3757, bc, c, bd, be, bf)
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
	a1 = Fn7076(m, l3, R, b+64, b+96, l2, n, a0+85870)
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
	aW = Fn7076(m, l3, R, b+64, b+96, l2, n, aV+85870)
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
	Fn6945(m, av+85510, 162, av+2772)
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
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+98397, b)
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
	Fn7271(m, aQ+62472, 135, aQ+1091)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 62495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+98397, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 72 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+938804+aj<<2)+1940))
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
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	p = Fn7447(m, ba, a9+3933, bb, c, bc, bd, be)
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
	a0 = Fn7424(m, l3, Q, b+64, b+96, l2, k, aZ+62495)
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
	aV = Fn7424(m, l3, Q, b+64, b+96, l2, k, aU+62495)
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
	Fn7271(m, au+62472, 135, au+1091)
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
func Fn7605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 57805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+98397, b)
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
	Fn7522(m, aN+57797, 85, aN+2806)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 57805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98397, b+32)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154])))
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
	c = Fn7521(m, l, aj, ak)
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
	p = Fn7521(m, f, w, x)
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
	be = m.G33
	bf = m.G34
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
	aW = Fn7597(m, l3, R, b+56, b+72, l2, u, aV+57805)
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
	aR = Fn7597(m, l3, R, b+56, b+72, l2, u, aQ+57805)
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
	Fn7522(m, aC+57797, 92, aC+2806)
	a = m.M
	r = 0
	goto s
h:
	aB = m.G1
	Fn7522(m, aB+57797, 91, aB+2806)
	a = m.M
	g = 0
	goto k
A:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto Q
	}
	a6 = m.G8
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ae = Fn7528(m, K)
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
func Fn7802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, H, b, I, p, q, t, J, K, d, f, L, N, O, g, u int32
	var c, P, v, Q, w, R, h, S, T, U, x, y, V, i, j, W int32
	var z, X, A, Y, Z, k, B, l, r, C, D, n, o, E, F, G int32
	var e int32
	var aa int64
	_, _ = O, U
	s = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	I = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == s {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41894
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 99017
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98397, b)
	a = m.M
a:
	G = m.G1
	Fn7660(m, G+41875, 377, G+1735)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		r = j
		goto g
	}
	W = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if A == 0 {
		goto j
	}
	Y = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = Y
k:
	B = 0
	if k == B {
		r = B
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	r = k
g:
	Fn7631(m, i)
	a = m.M
	Fn7631(m, r)
	a = m.M
	C = m.G1
	Fn7660(m, C+41875, 382, C+1735)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		e = j
		goto b
	}
	n = j
	o = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		e = n
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	V = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	i = V
	goto f
o:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if w == 0 {
		goto n
	}
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	i = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	J = m.G1
	K = Fn7760(m, l3, l1+l2<<2, b+64, b+76, l2, p, J+41894)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 41894
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98397, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	n = l
	o = c
	goto m
j:
	Z = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = Z
	goto k
}
func Fn7849(m *base.Module, l0 int32) float64 {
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
	bb = m.G69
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
	bh = m.G69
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
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 36762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 26280
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = i + 7019
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+98397, b)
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
	Fn8278(m, aQ+36757, 203, aQ+3209)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 36762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+98397, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	if ag < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 64 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+947236+ai<<2)+1664))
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
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	p = Fn8440(m, bb, ba+4513, bc, d, ar, ar, bd)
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
	aV = Fn8428(m, l3, l1+l2<<2, b+64, b+96, l2, A, aU+36762)
	a = m.M
	if aV < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto H
	}
	aW = m.G34
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G34
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G34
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
	a1 = m.G34
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto R
	}
	a2 = m.G34
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
R:
	ac = m.G34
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
	ad = i + 7679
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
	Fn8278(m, au+36757, 203, au+3209)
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
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 70740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 99017
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+98397, b)
	a = m.M
b:
	al = m.G1
	Fn8278(m, al+70735, 245, al+3209)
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
	Fn8278(m, aH+70735, c, aH+3209)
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
	bk = m.G33
	bl = m.G34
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
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[170])))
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
	av = Fn8271(m, r, at, au)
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
	D = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[169])))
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
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[170])))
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
	ae = Fn8271(m, q, ac, ad)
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
	aZ = m.G8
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
	L = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[168])))
	if aS&8 == 0 {
		goto G
	}
	aU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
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
	aN = Fn8428(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+70740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98397, b+32)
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
	R = Fn8285(m, C)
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
	a4 = m.G8
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 != 0 {
		goto S
	}
	c = 249
	goto a
s:
	U = Fn8285(m, D)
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
func Fn8694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+98397, b)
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
	Fn8617(m, aI+50420, 133, aI+2566)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 50426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+98397, b+32)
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
	aY = m.G22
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn8616(m, n, ak, al)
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
	Fn8617(m, az+50420, e, az+2566)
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
	aR = Fn8695(m, l3, N, b+64, b+56, l2, q, aQ+50426)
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
	aM = Fn8695(m, l3, N, b+64, b+56, l2, q, aL+50426)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[177])))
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
	a5 = m.G8
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 136
	goto a
t:
	ae = Fn8626(m, H)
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
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+98397, b)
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
	Fn8617(m, aI+5376, 199, aI+2566)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+98397, b+32)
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
	aY = m.G22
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn8616(m, n, ak, al)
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
	Fn8617(m, az+5376, e, az+2566)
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
	aR = Fn8695(m, l3, N, b+64, b+56, l2, q, aQ+5382)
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
	aM = Fn8695(m, l3, N, b+64, b+56, l2, q, aL+5382)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[177])))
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
	a5 = m.G8
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 202
	goto a
t:
	ae = Fn8626(m, H)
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
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aT, b, R, E, F, S, G, T, H, U, aU, aV, V, aW, W int32
	var aX, X, I, Y, aY, p, Z, J, aZ, q, a0, a1, a2, r, aa, ab int32
	var s, ac, ad, t, ae, K, L, N, af, a3, ag, a4, ah, O, a5, u int32
	var ai, v, w, a6, P, k, x, a7, a8, a9, Q, aj, f, ba, ak, al int32
	var am, bb, bc, bd, y, an, ao, z, ap, aq, ar, c, be, as, bf, at int32
	var bg, bh, e, au, av, g, aw, ax, bi, A, bj, bk, bl, ay, d, az int32
	var aA, bm, bn, aB, bo, bp, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var h, i, j, aM, l, B, aN, aO, C, aP, aQ, D, aR, aS, n int32
	var bq, br int64
	_, _, _ = a2, ba, bd
	o = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == o {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6936
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ak = f + 7019
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto A
	}
	al = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto C
	}
	am = f + 26280
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, f+98397, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ar = m.G1
	Fn9379(m, ar+6885, 386, ar+2242)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
a:
	Fn9353(m, j)
	a = m.M
	Fn9353(m, h)
	a = m.M
	Fn9353(m, i)
	a = m.M
	aM = m.G1
	Fn9379(m, aM+6885, 387, aM+2242)
	a = m.M
	l = k
	goto n
o:
	be = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[183])))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if at == 0 {
		goto E
	}
	bg = m.T0[at].(func(*base.Module, int32, int32) int32)(m, P, as)
	a = m.M
	e = bg
F:
	if e != 0 {
		goto G
	}
	au = 0
	h = au
	i = au
	j = c
	goto a
d:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 0
	x = m.Env.PyObject_Str(m, w)
	a = m.M
	if x == k {
		h = k
		i = k
		j = k
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[182])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = m.G15
	if a8 == a9 {
		c = x
		goto o
	}
	Q = 0
	aj = Fn9488(m, x, a7)
	a = m.M
	if aj != 0 {
		c = aj
		goto o
	}
	h = Q
	i = Q
	j = Q
	goto a
j:
	switch l2 + -1 {
	case 0:
		K = 0
		L = o
		goto p
	case 1:
		ad = o
		goto q
	case 2:
		goto H
	default:
		goto x
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
k:
	aU = m.G1
	aV = Fn9470(m, l3, l1+l2<<2, b+64, b+80, l2, E, aU+6936)
	a = m.M
	if aV < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		I = V
		goto I
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto J
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	I = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		J = Y
		goto K
	}
	aY = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[181])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	J = p
K:
	if l2 != 0 {
		v = I
		w = J
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		v = I
		w = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+98397, b+32)
	a = m.M
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto l
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if K != 0 {
		O = K
		goto Q
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	O = ah
Q:
	if L != 0 {
		v = O
		w = L
		goto d
	}
	a5 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[181])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = O
	w = u
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
	L = ad
	goto p
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ad = s
	goto q
y:
	ak = f + 7679
	goto z
A:
	al = 1
	goto B
C:
	am = f + 99017
	goto D
E:
	bh = m.Env.PyObject_GetAttr(m, P, as)
	a = m.M
	e = bh
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	g = Fn9371(m, e, b+68, -2147483647)
	a = m.M
	if g == 0 {
		h = e
		i = av
		j = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bi = m.G1
	A = m.Env.PyObject_Str(m, g)
	a = m.M
	if A == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[182])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = m.G15
	if bk == bl {
		d = A
		goto V
	}
	ay = Fn9488(m, A, bj)
	a = m.M
	if ay == 0 {
		goto s
	}
	d = ay
V:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	aH = Fn9489(m, b+64, 3, bo+bp+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if aH != 0 {
		goto W
	}
	h = d
	i = 0
	j = c
	goto a
s:
	h = 0
	i = g
	j = c
	goto a
W:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = aH
	goto n
}
func Fn10074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aG = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+98397, b)
	a = m.M
b:
	at = m.G1
	Fn9809(m, at+71540, 521, at+3661)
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
	Fn9809(m, au+71540, E, au+3661)
	a = m.M
	h = 0
	goto c
z:
	aJ = m.G33
	if d == aJ {
		goto k
	}
	aK = m.G34
	if d == aK {
		goto k
	}
	aL = m.G5
	if d != aL {
		goto A
	}
k:
	aM = m.G33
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
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[187])))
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
	aA = Fn9997(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, az+71624, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 71624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98397, b+32)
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
	Fn9809(m, aq+71540, C, aq+3661)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[188])))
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
	aP = m.G33
	if e == aP {
		goto s
	}
	aQ = m.G34
	if e == aQ {
		goto s
	}
	aR = m.G5
	if e != aR {
		goto K
	}
s:
	aS = m.G33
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
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[189])))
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
	Fn9809(m, am+71540, 543, am+3661)
	a = m.M
	an = 0
P:
	w = an
	x = f
	goto o
}
func Fn10314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 26280
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98397, b)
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
	Fn10268(m, aH+86382, 21, aH+1693)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+98397, b+32)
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
	m.Env.PyErr_SetString(m, aY, aW+46945)
	a = m.M
a:
	ay = m.G1
	Fn10268(m, ay+86382, 22, ay+1693)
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
	aQ = Fn10315(m, l3, L, b+64, b+56, l2, o, aP+86478)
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
	aL = Fn10315(m, l3, L, b+64, b+56, l2, o, aK+86478)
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
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[194])))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[195])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[196])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[197])))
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
	ar = Fn10271(m, j, aq, ap)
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
func Fn10501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bl = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 59692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, C+98397, b)
	a = m.M
b:
	ad = m.G1
	Fn10432(m, ad+59662, 91, ad+1820)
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
	Fn10432(m, aL+59662, e, aL+1820)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[201])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[202])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[203])))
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
	f = Fn10431(m, s, aq, ar)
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
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	v = Fn10429(m, u+850624, bf, c, bg, bh, bi)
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
	i = Fn10431(m, w, aA, aB)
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
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[199])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200])))
	if T < 1 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aX != 12 {
		goto q
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200]))) = V
	q = *(*int32)(unsafe.Add(a, uint32(U+983476+V<<2)+480))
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
	aT = Fn10493(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aS+59692, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 99017
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, z+98397, b+32)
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
	a5 = m.G8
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
	ai = Fn10439(m, I)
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
func Fn10807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 26280
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98397, b)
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
	Fn10742(m, aC+79430, 82, aC+1015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 79555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 26280
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+98397, b+32)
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
	m.Env.PyErr_SetString(m, aT, aR+46945)
	a = m.M
a:
	at = m.G1
	Fn10742(m, at+79430, 83, at+1015)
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
	aL = Fn10782(m, l3, F, b+64, b+56, l2, o, aK+79555)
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
	aG = Fn10782(m, l3, F, b+64, b+56, l2, o, aF+79555)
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
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[211])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[211])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[212])))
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
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 69355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b)
	a = m.M
b:
	aI = m.G1
	Fn10864(m, aI+69345, 117, aI+1359)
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
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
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
	aM = Fn11049(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+69355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 69355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+98397, b+32)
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
	a0 = m.G35
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1359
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
	Fn10864(m, bh+69345, g, h)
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
	v = aY + 1359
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
	a2 = Fn11061(m, l, f)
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
	Fn10864(m, N+69345, u, v)
	a = m.M
	Fn11062(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 134
	bc = m.G39
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn10857(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1359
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
	h = a7 + 1359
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
	a9 = m.G30
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn10898(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1359
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1359
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1359
	goto a
}
func Fn11064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 69328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b)
	a = m.M
b:
	aI = m.G1
	Fn10864(m, aI+69318, 137, aI+1359)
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
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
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
	aM = Fn11049(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+69328)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 69328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+98397, b+32)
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
	a0 = m.G35
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1359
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
	Fn10864(m, bh+69318, g, h)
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
	v = aY + 1359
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
	a2 = Fn11061(m, l, f)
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
	Fn10864(m, N+69318, u, v)
	a = m.M
	Fn11062(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 150
	bc = m.G39
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn10857(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1359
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
	h = a7 + 1359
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
	a9 = m.G30
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn10898(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1359
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1359
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1359
	goto a
}
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10875(m, l0)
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
	Fn11071(m)
	a = m.M
	Fn10864(m, aO+13957, j, aO+1359)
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
	by = m.G37
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn10887(m, av, bz)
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[222])))
	bp = m.G20
	K = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bo != K {
		goto z
	}
	ap = 24
A:
	bs = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(bs+ap)))
	if aq == 0 {
		goto o
	}
	bt = m.G20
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
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+35711)
	a = m.M
	d = S
	e = B
	goto a
H:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[219])))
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
	a2 = m.G11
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
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[220])))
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
	a9 = m.G11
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
	ba = m.G11
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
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
	bh = m.G12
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
	bd = m.G11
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
	bv = m.G20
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
	bC = m.G11
	if bB == bC {
		N = s
		goto i
	}
	bD = Fn11179(m, b+12)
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[223])))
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
func Fn11435(m *base.Module, l0 int32) float64 {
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
	bb = m.G69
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
	bh = m.G69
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
func Fn11797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, Q, z, A, R, a1, a2, h, B, S, C, T, i int32
	var a3, U, V, a4, a5, a6, W, X, D, Y, E, v, n, F, Z, a7 int32
	var G, a8, o, aa, ab, a9, ba, bb, ac, d, bc, bd, H, I, ad, ae int32
	var af, ag, ah, j, p, ai, k, aj, ak, al, am, an, be, J, bf, q int32
	var ao, ap, bg, bh, bi, aq, ar, f, as, w, at, bj, bk, au, av, bl int32
	var bm, aw, bn, bo, r, K, ax, ay, az, aA, bp, L, bq, s, aB, aC int32
	var br, bs, bt, aD, aE, aF, aG, aH, e, bu, bv, N, O, aI, aJ, aK int32
	var aL, l, aM, t, aN, aO, aP, aQ, aR, aS, c, aT, x, aU, aV, g int32
	var y, aW, aX, aY, u int32
	var bw int64
	_ = a6
	P = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a0 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 63219
	a3 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if -1 < l2 {
		goto A
	}
	U = i + 7679
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = i + 26280
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+98397, b)
	a = m.M
b:
	aY = m.G1
	Fn11639(m, aY+63212, 591, aY+3007)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
m:
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[226])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if o == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	d = o
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G32
	if bc == bd {
		goto F
	}
	ah = b + 28
	j = 0
	p = d
	ai = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn11643(m, p, ah, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		goto f
	}
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[225])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[227])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if q == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
p:
	as = Fn11757(m, F, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto I
	}
	if 1073741823 < w {
		goto q
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[228])))
	au = m.Env.PySequence_Contains(m, k, bk)
	a = m.M
	if 0 <= au {
		goto J
	}
	c = 605
a:
	aT = m.G1
	Fn11639(m, aT+63212, c, aT+3007)
	a = m.M
	x = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		g = x
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		g = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		u = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		u = g
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	n = v
	goto d
L:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= Y {
		n = D
		goto d
	}
	E = Y
	v = D
	goto h
M:
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto z
	}
l:
	a1 = m.G1
	a2 = Fn11735(m, l3, l1+l2<<2, b+24, b+20, l2, z, a1+63219)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a2 < 0 {
		goto M
	}
	if h != 0 {
		F = h
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S < 1073741824 {
		E = S
		v = B
		goto h
	}
	n = B
	goto d
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	goto l
N:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		E = T
		v = C
		goto h
	}
	n = C
	goto d
A:
	U = i + 7019
	goto B
C:
	V = i + 99017
	goto D
f:
	ar = m.G1
	Fn11639(m, ar+63212, 604, ar+3007)
	a = m.M
	g = 0
	goto g
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	a9 = m.G8
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn11659(m, G)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto n
F:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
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
	ah = b + 24
	j = I
	p = H
	ai = 2
	goto G
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bg = m.G8
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi != 0 {
		goto S
	}
	c = 605
	goto a
t:
	aq = Fn11659(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto p
	}
	c = 605
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
i:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G32
	if bu == bv {
		goto T
	}
	l = 0
	aM = b + 28
	t = e
	aN = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aO = Fn11643(m, t, aM, aN)
	a = m.M
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if aO != 0 {
		x = aO
		goto K
	}
	c = 607
	goto a
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aH
	goto a
I:
	if w <= 1073741823 {
		goto V
	}
	c = 605
	goto a
r:
	aA = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[225])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[229])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	e = s
	goto i
J:
	if au != 1 {
		goto r
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	aw = 606
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = Fn11643(m, bo, b+28, -2147483647)
	a = m.M
	if r == av {
		c = aw
		goto a
	}
	K = 0
	Fn11684(m, r, K, K, K)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		c = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 606
	if ay == 0 {
		aG = r
		aH = az
		goto v
	}
	c = az
	goto a
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	br = m.G8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aC, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	c = 607
	goto a
w:
	aD = Fn11659(m, L)
	a = m.M
	if aD != 0 {
		e = aD
		goto i
	}
	c = 607
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 605
	if aE != 0 {
		c = aF
		goto a
	}
	aG = f
	aH = aF
	goto v
T:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	l = O
	aM = b + 24
	t = N
	aN = 2
	goto U
}
func Fn12077(m *base.Module, l0 int32) float64 {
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
	bb = m.G69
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
	bh = m.G69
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
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aM, b, t, u, v, H, w, I, x, J, y, K, z, L, aN int32
	var aO, N, aP, O, aQ, P, A, aR, aS, Q, aT, aU, aV, aW, R, aX int32
	var aY, aZ, a0, S, a1, a2, a3, g, a4, a5, a6, h, T, U, c, B int32
	var V, W, C, X, Y, Z, D, aa, ab, ac, ad, i, ae, af, E, ag int32
	var ah, F, ai, a7, aj, a8, ak, G, a9, al, ba, bb, bc, am, bd, be int32
	var bf, an, bg, bh, d, bi, ao, bj, j, ap, aq, ar, as, k, at, au int32
	var l, av, aw, bk, n, ax, bl, ay, bm, bn, e, bo, az, aA, aB, bp int32
	var bq, br, o, aC, aD, p, aE, aF, q, aG, aH, r, aI, aJ, aK, f int32
	var aL, bs, bt, bu int64
	_, _, _ = a6, bo, br
	s = 0
	aM = m.G0
	b = aM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	t = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == s {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto p
	case 4:
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 77850
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	az = e + 7019
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto A
	}
	aA = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto C
	}
	aB = e + 26280
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, e+98397, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aK = m.G1
	Fn12152(m, aK+74921, 116, aK+3385)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bi = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ao {
		goto E
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bk = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = bk
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = m.G5
	if 1073741823 < ax {
		f = bl
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	bm = m.G5
	if ay != 0 {
		f = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bn = m.G5
	f = bn
	goto b
l:
	c = 1
	switch l2 + -1 {
	case 0:
		af = c
		E = s
		ag = c
		ah = c
		goto s
	case 1:
		ab = c
		ac = c
		ad = c
		goto t
	case 2:
		Y = c
		Z = c
		goto u
	case 3:
		W = c
		goto v
	case 4:
		goto F
	default:
		goto x
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	aN = m.G1
	aO = Fn12239(m, l3, l1+l2<<2, b+64, b+96, l2, u, aN+77850)
	a = m.M
	if aO < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 0 {
		A = N
		goto G
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto H
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
H:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR != 0 {
		goto I
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
J:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		goto K
	}
	aW = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < R {
		goto L
	}
	aX = m.G33
	*(*int32)(unsafe.Add(a, uint32(aX))) = R + 1
L:
	aY = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ != 0 {
		goto M
	}
	a0 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < S {
		goto N
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = S + 1
N:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
M:
	if l2 != 0 {
		d = A
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+98397, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	if E != 0 {
		G = E
		goto U
	}
	a7 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aj {
		goto V
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj + 1
V:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	G = ak
U:
	if af == 0 {
		goto W
	}
	a9 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < al {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = al + 1
X:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
W:
	if ag == 0 {
		goto Y
	}
	bc = m.G33
	am = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < am {
		goto Z
	}
	bd = m.G33
	*(*int32)(unsafe.Add(a, uint32(bd))) = am + 1
Z:
	be = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
Y:
	if ah == 0 {
		d = G
		goto c
	}
	bf = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < an {
		goto aa
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = an + 1
aa:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	d = G
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	af = ad
	E = i
	ag = ab
	ah = ac
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	ab = Z
	ac = Y
	ad = 0
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Y = W
	Z = 0
	goto u
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	W = 0
	goto v
y:
	az = e + 7679
	goto z
A:
	aA = 1
	goto B
C:
	aB = e + 99017
	goto D
}
