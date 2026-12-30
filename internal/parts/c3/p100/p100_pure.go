//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p99"
	"unsafe"
)

func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aQ, b, f, H, aR, B, C, I, aS, aT, J, aU, K, aV, L int32
	var D, aW, r, aX, aY, aZ, s, N, O, E, P, a0, Q, a1, R, t int32
	var S, T, a2, F, a3, n, U, u, a4, a5, a6, V, a7, a8, a9, W int32
	var d, ba, bb, v, h, X, Y, Z, aa, bc, ab, G, bd, ac, o, ad int32
	var i, p, ae, af, g, ag, ah, ai, aj, ak, al, be, am, bf, an, bg int32
	var bh, c, ao, ap, e, bi, aq, bj, ar, bk, bl, as, bm, bn, bo, bp int32
	var at, w, au, av, aw, ax, ay, az, j, aA, aB, k, aC, aD, aE, l int32
	var x, aF, aG, y, aH, aI, aJ, aK, z, aL, aM, aN, aO, aP, q int32
	var bq int64
	_, _ = aZ, a6
	A = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == A {
		q = A
		goto b
	}
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 40313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+88888, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = m.G1
	Fn250(m, aP+40295, 85, aP+1423)
	a = m.M
	q = A
b:
	m.G0 = b + 80
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aJ {
		q = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = l
	goto b
a:
	aE = m.G1
	Fn250(m, aE+40295, 87, aE+1423)
	a = m.M
	l = 0
	goto d
j:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba != bb {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
B:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
C:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	if ab == 0 {
		goto D
	}
	o = v
	ad = b + 64
	i = ab
	p = h
	ae = 2
E:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
F:
	g = m.Env.PyObject_Vectorcall(m, o, ad, ae, i)
	a = m.M
	if p == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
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
	if g == 0 {
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if an == 0 {
		goto G
	}
	bg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	c = bg
H:
	if c == 0 {
		j = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	e = m.Env.PyDict_Copy(m, f)
	a = m.M
	if e == 0 {
		k = c
		goto l
	}
	bi = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if ar == 0 {
		goto I
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+9520)
	a = m.M
	if bl != 0 {
		j = e
		goto e
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		w = as
		goto u
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		j = e
		goto e
	}
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+36487)
	a = m.M
	j = e
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	k = c
l:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
J:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, V, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn252(m, F)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto j
m:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if n == 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	d = n
	goto j
n:
	if l2 != 1 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a0 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Q {
		goto M
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	t = R
	goto m
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	aS = m.G1
	aT = Fn301(m, l3, l1+l2<<2, b+64, f, b+56, l2, B, aS+40313, 1)
	a = m.M
	if aT < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		D = J
		goto N
	}
	aU = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < K {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = K + 1
O:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	D = L
N:
	if l2 != 0 {
		t = D
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW != 0 {
		t = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b+32)
	a = m.M
	goto f
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	goto o
D:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	k = v
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if ac == G {
		k = d
		goto l
	}
	o = d
	ad = b + 68
	i = ac
	p = G
	ae = -2147483647
	goto E
G:
	bh = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	c = bh
	goto H
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		l = w
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		l = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = w
	goto d
I:
	at = m.Env.PyObject_Call(m, c, aq, e)
	a = m.M
	if at == 0 {
		j = e
		goto e
	}
	w = at
	goto u
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aQ, b, f, H, aR, B, C, I, aS, aT, J, aU, K, aV, L int32
	var D, aW, r, aX, aY, aZ, s, N, O, E, P, a0, Q, a1, R, t int32
	var S, T, a2, F, a3, n, U, u, a4, a5, a6, V, a7, a8, a9, W int32
	var d, ba, bb, v, h, X, Y, Z, aa, bc, ab, G, bd, ac, o, ad int32
	var i, p, ae, af, g, ag, ah, ai, aj, ak, al, be, am, bf, an, bg int32
	var bh, c, ao, ap, e, bi, aq, bj, ar, bk, bl, as, bm, bn, bo, bp int32
	var at, w, au, av, aw, ax, ay, az, j, aA, aB, k, aC, aD, aE, l int32
	var x, aF, aG, y, aH, aI, aJ, aK, z, aL, aM, aN, aO, aP, q int32
	var bq int64
	_, _ = aZ, a6
	A = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == A {
		q = A
		goto b
	}
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 40280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+88888, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = m.G1
	Fn250(m, aP+40262, 90, aP+1423)
	a = m.M
	q = A
b:
	m.G0 = b + 80
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aJ {
		q = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = l
	goto b
a:
	aE = m.G1
	Fn250(m, aE+40262, 92, aE+1423)
	a = m.M
	l = 0
	goto d
j:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba != bb {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
B:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
C:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	if ab == 0 {
		goto D
	}
	o = v
	ad = b + 64
	i = ab
	p = h
	ae = 2
E:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
F:
	g = m.Env.PyObject_Vectorcall(m, o, ad, ae, i)
	a = m.M
	if p == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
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
	if g == 0 {
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if an == 0 {
		goto G
	}
	bg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	c = bg
H:
	if c == 0 {
		j = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	e = m.Env.PyDict_Copy(m, f)
	a = m.M
	if e == 0 {
		k = c
		goto l
	}
	bi = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if ar == 0 {
		goto I
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+9520)
	a = m.M
	if bl != 0 {
		j = e
		goto e
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		w = as
		goto u
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		j = e
		goto e
	}
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+36487)
	a = m.M
	j = e
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	k = c
l:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
J:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, V, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn252(m, F)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto j
m:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if n == 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		d = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	d = n
	goto j
n:
	if l2 != 1 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a0 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Q {
		goto M
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	t = R
	goto m
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	aS = m.G1
	aT = Fn301(m, l3, l1+l2<<2, b+64, f, b+56, l2, B, aS+40280, 1)
	a = m.M
	if aT < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		D = J
		goto N
	}
	aU = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < K {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = K + 1
O:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	D = L
N:
	if l2 != 0 {
		t = D
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW != 0 {
		t = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b+32)
	a = m.M
	goto f
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	goto o
D:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	k = v
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if ac == G {
		k = d
		goto l
	}
	o = d
	ad = b + 68
	i = ac
	p = G
	ae = -2147483647
	goto E
G:
	bh = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	c = bh
	goto H
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		l = w
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		l = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = w
	goto d
I:
	at = m.Env.PyObject_Call(m, c, aq, e)
	a = m.M
	if at == 0 {
		j = e
		goto e
	}
	w = at
	goto u
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, s, S, B, T, C, U, aX, aY, D, V, E, W int32
	var t, aZ, a0, a1, a2, a3, X, F, G, Y, a4, Z, aa, H, g, h int32
	var a5, a6, a7, a8, ab, d, c, ac, a9, ad, ae, af, ba, I, bb, k int32
	var ag, ah, bc, bd, be, ai, e, bf, bg, J, K, aj, ak, al, am, i int32
	var l, an, ao, ap, u, aq, ar, as, at, au, av, aw, bh, bi, L, N int32
	var ax, ay, az, aA, n, aB, j, aC, aD, aE, aF, aG, aH, aI, o, p int32
	var aJ, O, aK, bj, P, Q, v, aL, f, w, aM, aN, x, aO, aP, q int32
	var y, bk, bl, bm, z, aQ, aR, A, aS, aT, aU, r int32
	var bn int64
	_, _ = a1, bm
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+88888, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aU = m.G1
	Fn363(m, aU+44259, 903, aU+1587)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+88888, b+32)
	a = m.M
	goto c
A:
	q = g + 2
	goto a
B:
	q = g + 3
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	a9 = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch a9 + 1 {
	case 0:
		o = c
		p = 905
		goto b
	case 1:
		goto D
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 1073741823 {
		goto E
	}
	f = c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		r = f
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		q = F
		goto a
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto G
	}
	H = Z
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		q = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto I
	}
	q = g + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn574(m, l3, S, b+56, b+72, l2, s, a2+44600)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aX = m.G1
	aY = Fn574(m, l3, S, b+56, b+72, l2, s, aX+44600)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto H
	}
	goto f
o:
	if 1073741823 < P {
		f = v
		goto h
	}
	aL = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		f = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = v
	goto h
p:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bj
	Q = O
	v = aK
	goto o
b:
	aJ = m.G1
	Fn363(m, aJ+44259, p, aJ+1587)
	a = m.M
	O = o
	aK = 0
	goto p
D:
	af = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		e = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	e = k
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G28
	if bf == bg {
		goto O
	}
	i = 0
	l = e
	an = b + 60
	ao = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ap = 0
	u = Fn352(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto Q
	}
	o = c
	p = 907
	goto b
E:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	P = ae
	Q = c
	v = c
	goto o
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto s
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ah, bd)
	a = m.M
	if be != 0 {
		goto R
	}
	o = c
	p = 907
	goto b
s:
	ai = Fn366(m, I)
	a = m.M
	if ai != 0 {
		e = ai
		goto q
	}
	o = c
	p = 907
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
O:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	i = K
	l = J
	an = b + 56
	ao = 2
	goto P
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G28
	if bh == bi {
		goto V
	}
	n = d
	aB = -2147483647
	j = 0
	aC = b + 60
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aD = 0
	aE = Fn352(m, n, aC, aB, aD)
	a = m.M
	if j == aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aE == 0 {
		goto X
	}
	O = u
	aK = aE
	goto p
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = L
	aB = 2
	j = N
	aC = b + 56
	goto W
X:
	o = u
	p = 908
	goto b
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, s, S, B, T, C, U, aX, aY, D, V, E, W int32
	var t, aZ, a0, a1, a2, a3, X, F, G, Y, a4, Z, aa, H, g, h int32
	var a5, a6, a7, a8, ab, d, c, ac, a9, ad, ae, af, ba, I, bb, k int32
	var ag, ah, bc, bd, be, ai, e, bf, bg, J, K, aj, ak, al, am, i int32
	var l, an, ao, ap, u, aq, ar, as, at, au, av, aw, bh, bi, L, N int32
	var ax, ay, az, aA, n, aB, j, aC, aD, aE, aF, aG, aH, aI, o, p int32
	var aJ, O, aK, bj, P, Q, v, aL, f, w, aM, aN, x, aO, aP, q int32
	var y, bk, bl, bm, z, aQ, aR, A, aS, aT, aU, r int32
	var bn int64
	_, _ = a1, bm
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+88888, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aU = m.G1
	Fn363(m, aU+44220, 947, aU+1587)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+88888, b+32)
	a = m.M
	goto c
A:
	q = g + 2
	goto a
B:
	q = g + 3
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	a9 = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch a9 + 1 {
	case 0:
		o = c
		p = 949
		goto b
	case 1:
		goto D
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 1073741823 {
		goto E
	}
	f = c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		r = f
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		q = F
		goto a
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto G
	}
	H = Z
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		q = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto I
	}
	q = g + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn574(m, l3, S, b+56, b+72, l2, s, a2+44600)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aX = m.G1
	aY = Fn574(m, l3, S, b+56, b+72, l2, s, aX+44600)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto H
	}
	goto f
o:
	if 1073741823 < P {
		f = v
		goto h
	}
	aL = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		f = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = v
	goto h
p:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bj
	Q = O
	v = aK
	goto o
b:
	aJ = m.G1
	Fn363(m, aJ+44220, p, aJ+1587)
	a = m.M
	O = o
	aK = 0
	goto p
D:
	af = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		e = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	e = k
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G28
	if bf == bg {
		goto O
	}
	i = 0
	l = e
	an = b + 60
	ao = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ap = 0
	u = Fn352(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto Q
	}
	o = c
	p = 951
	goto b
E:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	P = ae
	Q = c
	v = c
	goto o
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto s
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ah, bd)
	a = m.M
	if be != 0 {
		goto R
	}
	o = c
	p = 951
	goto b
s:
	ai = Fn366(m, I)
	a = m.M
	if ai != 0 {
		e = ai
		goto q
	}
	o = c
	p = 951
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
O:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	i = K
	l = J
	an = b + 56
	ao = 2
	goto P
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G28
	if bh == bi {
		goto V
	}
	n = d
	aB = -2147483647
	j = 0
	aC = b + 60
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aD = 0
	aE = Fn352(m, n, aC, aB, aD)
	a = m.M
	if j == aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aE == 0 {
		goto X
	}
	O = u
	aK = aE
	goto p
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = L
	aB = 2
	j = N
	aC = b + 56
	goto W
X:
	o = u
	p = 952
	goto b
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, Q, o, R, z, S, A, T, B, U, C, aP, aQ, D int32
	var V, E, W, F, X, p, aR, aS, aT, G, aU, aV, Y, Z, H, I int32
	var aW, J, K, g, h, aX, aY, aZ, a0, aa, c, e, ab, ac, ad, a1 int32
	var a2, f, ae, af, ag, ah, a3, a4, ai, aj, j, a5, a6, q, ak, al int32
	var am, an, ao, ap, d, a7, aq, a8, ar, a9, ba, as, at, au, av, L int32
	var aw, ax, r, N, O, ay, i, k, az, aA, s, aB, aC, t, aD, aE int32
	var u, aF, aG, l, v, bb, bc, bd, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, n int32
	var be, bf int64
	_, _ = aT, bd
	P = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == P {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+88888, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn956(m, aN+64051, 490, aN+1451)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+88888, b+32)
	a = m.M
	goto b
A:
	l = h + 2
	goto a
B:
	l = h + 3
	goto a
C:
	l = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f != 0 {
		goto F
	}
	N = e
	O = 491
p:
	ay = m.G1
	Fn956(m, ay+64051, O, ay+1451)
	a = m.M
	i = 0
	k = N
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		n = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		n = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto G
	}
	H = b + 80 + l2<<2
	I = 0
H:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto C
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + K<<2
	h = K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		l = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto J
	}
	l = h + 1
	goto a
x:
	G = 0
	aU = m.G1
	aV = Fn1094(m, l3, R, b+64, G, b+80, l2, o, aU+68419, G)
	a = m.M
	if aV < G {
		goto b
	}
	goto s
l:
	if l2 != 3 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	aP = m.G1
	aQ = Fn1094(m, l3, R, b+64, C, b+80, l2, o, aP+68419, C)
	a = m.M
	if aQ < C {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto B
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto I
	}
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&6 != 0 {
		goto Q
	}
	d = f
k:
	a7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ar == 0 {
		goto R
	}
	a9 = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, d)
	a = m.M
	as = a9
S:
	if 0 <= as {
		goto T
	}
	N = d
	O = 496
	goto p
f:
	N = f
	O = r
	goto p
u:
	L = 494
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		r = L
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = L
	goto f
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
U:
	aj = m.Env.PyObject_Size(m, ad)
	a = m.M
	if aj == -1 {
		goto u
	}
	j = m.Env.PyLong_FromSsize_t(m, aj)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if q == 0 {
		r = 494
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		d = q
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		d = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	goto k
R:
	ba = m.Env.PyObject_SetAttr(m, c, aq, d)
	a = m.M
	as = ba
	goto S
T:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		k = d
		goto q
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	k = d
	goto q
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bl, b, bm, i, X, d, c, Y, bn, bo, bp, Z, aa, ab, bq, br int32
	var G, ac, bs, ad, H, ae, bt, af, z, ag, ah, A, ai, aj, bu, h int32
	var ak, bv, B, bw, bx, j, l, by, bz, al, am, k, an, bA, bB, r int32
	var ao, ap, bC, bD, e, aq, ar, as, at, au, av, I, aw, bE, bF, bG int32
	var J, ax, bH, bI, ay, az, bJ, aA, aB, aC, bK, bL, bM, bN, bO, bP int32
	var bQ, aD, n, o, aE, aF, aG, s, t, u, v, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, bR, aT, aU, bS, f, bT, g, bU, bV int32
	var bW, bX, aV, bY, aW, K, aX, L, N, aY, aZ, O, a0, bZ, w, a1 int32
	var P, Q, a2, b0, a3, R, p, b1, b2, b3, C, S, a4, T, a5, b4 int32
	var a6, U, a7, b5, a8, x, V, b6, W, D, a9, ba, E, bb, bc, bd int32
	var b7, b8, q, y, be, bf, b9, ca, bg, bh, bi, bj, F, bk int32
	_, _ = bp, bN
	bl = m.G0
	b = bl - 64
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bm != 0 {
		bk = 0
		goto C
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto D
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 82728
	bn = m.G42
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, Y+6390, b+16)
	a = m.M
	Z = 0
	n = Z
	o = Z
c:
	aE = n
	aF = o
	aG = 0
E:
	s = aE
	t = aF
	u = 0
	v = aG
F:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if c == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == 0 {
		goto G
	}
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if aU != 0 {
		goto H
	}
	f = 0
I:
	bT = m.G37
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f == g {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if -1 < bV {
		goto k
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bW&64 == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < aV {
		goto r
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bY&64 == 0 {
		goto r
	}
	aW = 1
	if f == g {
		w = aW
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if K == 0 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 1 <= aX {
		goto L
	}
	a1 = 0
M:
	W = a1
s:
	if W == 0 {
		goto a
	}
J:
	Fn1482(m, aT, b+40, b+60, b+56)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 33445
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	q = m.Env.PyObject_CallFunction(m, b8, bd+18628, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto N
	}
	if y == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf == 0 {
		bi = y
		goto t
	}
a:
	bj = m.G1
	Fn1481(m, bj+22065, 38, bj+1902)
	a = m.M
G:
	F = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1495(m, l0)
	a = m.M
	bk = F
C:
	m.G0 = b + 64
	return bk
D:
	aa = m.Env.PyDict_Size(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
O:
	bq = m.Env.PyDict_Size(m, c)
	a = m.M
	if aa != bq {
		goto u
	}
P:
	br = m.Env.PyDict_Next(m, c, b+52, b+40, b+60)
	a = m.M
	if br == 0 {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		ad = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = bs
R:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		af = H
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = bt
S:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	if z == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	if A == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	bu = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[18])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	bv = m.G1
	B = 0
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[19])))
	j = m.Env.PyNumber_Add(m, bw, bx)
	a = m.M
	if j == B {
		n = B
		o = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = m.G10
	if by != bz {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		k = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	k = l
v:
	an = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	bB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	r = m.Env.PyUnicode_Replace(m, k, bA, bB, int32(-1))
	a = m.M
	if r == 0 {
		s = B
		t = h
		u = k
		v = j
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	e = m.Env.PyObject_VectorcallMethod(m, bD, b+40, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	I = 0
	if e != 0 {
		goto V
	}
	n = 0
	o = I
	goto c
u:
	bO = m.G1
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+33398)
	a = m.M
	aD = 0
	n = aD
	o = aD
	goto c
W:
	aC = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aC+18399, b+32)
	a = m.M
	n = e
	o = I
	goto c
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		F = d
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		F = d
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = d
	goto n
U:
	am = m.Env.PyObject_Str(m, l)
	a = m.M
	if am == 0 {
		aE = B
		aF = h
		aG = j
		goto E
	}
	k = am
	goto v
V:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G10
	if aw == bE {
		goto X
	}
	bF = m.G5
	if e != bF {
		goto W
	}
X:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG <= J {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = e
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bJ = m.Env.PyDict_Size(m, c)
	a = m.M
	if aa == bJ {
		goto P
	}
	goto u
Y:
	bI = m.Env.PyList_Append(m, d, e)
	a = m.M
	if bI != 0 {
		n = e
		o = I
		goto c
	}
	goto aa
H:
	bS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	f = bS
	goto I
k:
	b6 = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	W = b6
	goto s
r:
	if aV&67108864 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= P {
		goto ab
	}
	V = 0
B:
	W = V
	goto s
d:
	a1 = w
	goto M
K:
	O = f
ac:
	if O == 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if a0 != g {
		O = a0
		goto ac
	}
	w = aW
	goto d
L:
	L = K + 16
	N = aX + -1
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	aZ = base.B2i32(aY == g)
	if aY == g {
		w = aZ
		goto d
	}
	if N != 0 {
		L = L + 4
		N = N + -1
		goto ae
	}
	w = aZ
	goto d
ad:
	bZ = m.G18
	w = base.B2i32(g == bZ)
	goto d
ab:
	Q = g + 16
	a2 = P
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f == b0 {
		goto ag
	}
	a3 = a2 + -1
	if a3 != 0 {
		Q = Q + 4
		a2 = a3
		goto af
	}
	R = 0
ah:
	p = *(*int32)(unsafe.Add(a, uint32(g+16+R<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if -1 < b2 {
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if b3&64 == 0 {
		goto e
	}
	C = 1
	if f == p {
		x = C
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if S == 0 {
		goto ai
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if a4 < 1 {
		goto e
	}
	T = S + 16
	a5 = a4
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b4 == p {
		x = C
		goto f
	}
	a6 = a5 + -1
	if a6 == 0 {
		goto e
	}
	T = T + 4
	a5 = a6
	goto aj
ag:
	V = 1
	goto B
f:
	V = x
	goto B
ak:
	x = 0
	goto f
e:
	a8 = R + 1
	if a8 != P {
		R = a8
		goto ah
	}
	goto ak
ai:
	U = f
al:
	if U == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a7 != p {
		U = a7
		goto al
	}
	x = C
	goto f
am:
	b5 = m.G18
	if p == b5 {
		x = C
		goto f
	}
	goto e
t:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto a
N:
	m.Env.PyException_SetCause(m, q, y)
	a = m.M
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetObject(m, ca, q)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto a
	}
	bi = q
	goto t
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aF, b, f, x, y, I, z, J, A, aG, aH, K, aI, L, aJ int32
	var N, g, aK, aL, O, aM, aN, aO, aP, P, aQ, aR, aS, aT, Q, aU int32
	var aV, aW, aX, R, aY, aZ, a0, B, a1, C, S, D, T, a2, c, a3 int32
	var U, V, a4, W, a5, a6, X, E, a7, a8, Y, h, a9, ba, bb, bc int32
	var bd, F, be, bf, Z, d, bg, aa, bh, i, ab, ac, j, ad, ae, af int32
	var ag, k, ah, ai, l, aj, ak, n, al, am, bi, o, an, bj, ao, bk int32
	var bl, ap, p, bm, bn, bo, q, aq, ar, r, as, at, s, au, av, t int32
	var aw, ax, u, ay, az, v, aA, aB, w, aC, aD, aE, e int32
	var G, bp, bq, br, bs int64
	_, _ = bb, bo
	H = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	f = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == H {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, h+88888, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aE = m.G1
	Fn1783(m, aE+61075, 1418, aE+2303)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 18628
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, p+88888, b+32)
	a = m.M
	goto d
c:
	bg = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < aa {
		goto y
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bi = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		e = bi
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	bj = m.G5
	if 1073741823 < an {
		e = bj
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	bk = m.G5
	if ao != 0 {
		e = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bl = m.G5
	e = bl
	goto b
u:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if 1073741823 < F {
		goto z
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = F + 1
z:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	d = Z
	goto c
v:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	F = bd
	goto u
p:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	a2 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	if c < 1073741824 {
		goto C
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
D:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	E = a4
E:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	if 1073741823 < E {
		goto v
	}
	a8 = m.G5
	Y = E + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Y
	F = Y
	goto u
q:
	A = 0
	aG = m.G1
	aH = Fn1888(m, l3, l1+l2<<2, b+64, A, b+96, l2, x, aG+61101, A)
	a = m.M
	if aH < A {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K != 0 {
		g = K
		goto F
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto G
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
G:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	g = N
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK != 0 {
		goto H
	}
	aL = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < O {
		goto I
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = O + 1
I:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		goto J
	}
	aP = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < P {
		goto K
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P + 1
K:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != 0 {
		goto L
	}
	aT = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
M:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW != 0 {
		goto N
	}
	aX = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < R {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = R + 1
O:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
N:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a0 == 0 {
		ap = l2
		goto s
	}
	B = l2 + 1
	if B == 2 {
		d = g
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if a1 == 0 {
		ap = B
		goto s
	}
	d = g
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto r
R:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if c < 1073741822 {
		goto S
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	goto v
C:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if c != 1073741823 {
		goto R
	}
	goto D
S:
	a6 = m.G5
	X = c + 3
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	E = X
	goto E
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, v, a2, w, x, P, y, a3, a4, g, a5, Q, a6, R, z int32
	var S, a7, T, a8, U, A, V, a9, W, ba, X, B, Y, bb, Z, bc int32
	var aa, C, ab, bd, be, bf, ac, D, ad, ae, E, l, bg, af, bh, bi int32
	var F, bj, bk, ag, h, bl, ah, ai, bm, bn, bo, aj, ak, n, al, am int32
	var o, an, ao, p, ap, aq, ar, as, bp, bq, G, at, br, bs, q, H int32
	var I, J, K, au, bt, L, bu, i, av, aw, bv, bw, bx, ax, d, by int32
	var bz, N, O, ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, r, aS, aT, s int32
	var aU, aV, t, aW, aX, u, aY, aZ, k int32
	var a0, bB, bC int64
	_ = bo
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	v = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto b
	}
	if w == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 60849
	bl = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	if -1 < l2 {
		goto x
	}
	ah = h + 5029
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if -1 < l2 {
		goto z
	}
	ai = h + 18628
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, h+88888, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ar = m.G1
	Fn1783(m, ar+60823, 4501, ar+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[30])))
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bt, L, bu)
	a = m.M
	if i == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		d = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	d = i
o:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto C
	}
	c = 0
	e = d
	aC = b + 48 | 4
	aD = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	if f == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
F:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if aG == 0 {
		goto a
	}
	j = aG
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = j
	goto c
r:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	if 1073741823 < G {
		goto H
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = G + 1
H:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	H = q
	I = at
	J = q
	K = q
	goto g
s:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = bq
	at = as
	goto r
I:
	if g == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto w
	}
n:
	y = 0
	a3 = m.G1
	a4 = Fn1888(m, l3, l1+l2<<2, b+48, y, b+32, l2, w, a3+60849, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a4 < y {
		goto I
	}
	if g != 0 {
		z = g
		goto L
	}
	a5 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto M
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	z = R
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S != 0 {
		A = S
		goto N
	}
	a7 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T {
		goto O
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	A = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		B = V
		goto P
	}
	a9 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < W {
		goto Q
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	B = X
P:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != 0 {
		H = Y
		I = z
		J = A
		K = B
		goto g
	}
	bb = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Z {
		goto R
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z + 1
R:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	H = aa
	I = z
	J = A
	K = B
	goto g
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if 1073741823 < E {
		goto T
	}
	bg = m.G5
	af = E + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = af
	F = af
U:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	if 1073741823 < F {
		as = l
		goto s
	}
	bk = m.G5
	ag = F + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	G = ag
	at = l
	goto r
J:
	bf = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ac < 1073741824 {
		goto V
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	as = D
	goto s
K:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
W:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	E = be
	l = C
	goto t
V:
	ad = m.G5
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	E = ae
	l = ad
	goto t
T:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	F = bi
	goto U
x:
	ah = h + 4318
	goto y
z:
	ai = h + 89434
	goto A
a:
	aR = m.G1
	Fn1783(m, aR+60823, 4544, aR+2303)
	a = m.M
	j = 0
	goto G
B:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto X
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ax = Fn1799(m, L)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto o
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	c = O
	e = N
	aC = b + 48
	aD = 1
	goto D
E:
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aV, b, aW, z, A, L, aX, aY, g, t, aZ, a0, a1, u, N int32
	var c, a2, O, a3, P, a4, v, a5, a6, a7, Q, R, a8, h, S, T int32
	var U, B, a9, ba, e, bb, V, bc, W, bd, be, i, C, X, Y, Z int32
	var l, bf, bg, n, aa, ab, bh, bi, D, E, ac, ad, ae, af, o, ag int32
	var F, ah, p, ai, aj, ak, al, am, an, ao, bj, ap, bk, aq, bl, bm int32
	var j, bn, bo, ar, as, at, bp, au, bq, av, br, bs, f, aw, ax, ay int32
	var bt, bu, w, az, G, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ int32
	var aK, aL, aM, aN, x, y, aO, aP, H, I, d, aQ, J, aR, q, r int32
	var aS, aT, aU, s int32
	var bv int64
	_, _ = a1, a7
	K = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aW = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == K {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+88888, b)
	a = m.M
b:
	aU = m.G1
	Fn2054(m, aU+41025, 97, aU+1208)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
j:
	if h != 0 {
		goto w
	}
	d = 106
a:
	aQ = m.G1
	Fn2054(m, aQ+41025, d, aQ+1208)
	a = m.M
	J = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == J {
		s = J
		goto c
	}
	q = J
	r = aR
k:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		s = q
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		s = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = q
	goto c
x:
	a8 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = a8
	goto j
y:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	a2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if P == 0 {
		goto x
	}
	a4 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = a4
	goto j
h:
	if l2 != 1 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto d
i:
	aX = m.G1
	aY = Fn2100(m, l3, l1+l2<<2, b+56, b+52, l2, z, aX+41148)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY < 0 {
		goto y
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 41148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+88888, b+32)
	a = m.M
	goto b
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
w:
	S = m.Env.PyObject_Size(m, h)
	a = m.M
	if S != -1 {
		goto B
	}
	x = h
	y = 106
C:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		d = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		d = y
		goto a
	}
	H = x
	I = y
l:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = I
	goto a
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if S < 1 {
		goto D
	}
	B = 107
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[38])))
	e = Fn2047(m, ba)
	a = m.M
	if e == 0 {
		d = B
		goto a
	}
	bb = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if W == 0 {
		goto E
	}
	bd = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	i = bd
F:
	C = 0
	if i == C {
		k = C
		goto e
	}
	X = m.Env.PyObject_Size(m, i)
	a = m.M
	if X != -1 {
		goto G
	}
	k = i
e:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aK = 108
	if k == 0 {
		d = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		d = aK
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = 108
	if aM == 0 {
		H = k
		I = aN
		goto l
	}
	d = aN
	goto a
D:
	bj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aq == 0 {
		goto H
	}
	bl = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	j = bl
I:
	if j != 0 {
		goto J
	}
	d = 111
	goto a
E:
	be = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	i = be
	goto F
G:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	l = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if l == 0 {
		k = C
		goto e
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	n = m.Env.PyUnicode_Format(m, bg, l)
	a = m.M
	if n == 0 {
		k = l
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto K
	}
	o = e
	ag = b + 60
	F = 0
	ah = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	p = Fn2059(m, o, ag, ah)
	a = m.M
	Fn2039(m, F)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		d = B
		goto a
	}
	Fn2109(m, p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		d = B
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	ao = 107
	if an != 0 {
		d = ao
		goto a
	}
	H = p
	I = ao
	goto l
K:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = D
	ag = b + 56
	F = E
	ah = 2
	goto L
H:
	bm = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	j = bm
	goto I
J:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	ar = m.Env.PyObject_HasAttrWithError(m, j, bo)
	a = m.M
	if ar == -1 {
		x = j
		y = 111
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if ar == 0 {
		goto f
	}
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[36])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if av == 0 {
		goto O
	}
	br = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	f = br
P:
	aw = 112
	if f == 0 {
		d = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	w = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto g
	}
	G = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		aB = G
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA
R:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if w == 0 {
		d = aw
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		q = aF
		r = c
		goto k
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	q = aH
	r = c
	goto k
O:
	bs = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	f = bs
	goto P
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aR, b, aS, A, B, J, aT, aU, h, t, aV, aW, aX, u, K int32
	var g, L, aY, C, aZ, o, N, v, a0, a1, a2, O, P, Q, a3, a4 int32
	var a5, R, S, e, a6, a7, D, E, T, U, V, W, p, X, k, Y int32
	var Z, i, aa, ab, ac, ad, a8, ae, a9, af, ba, bb, ag, ah, ai, aj int32
	var bc, F, bd, q, ak, al, be, bf, bg, am, d, bh, an, bi, ao, bj int32
	var bk, f, w, ap, bl, bm, G, H, aq, ar, as, at, r, au, l, av int32
	var bn, bo, j, aw, ax, ay, az, bp, aA, bq, aB, br, bs, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, x, y, aK, aL, aM, aN, c, aO, n, z, aP int32
	var aQ, s int32
	var bt int64
	_, _ = aX, a2
	I = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aS = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+88888, b)
	a = m.M
b:
	S = m.G1
	Fn2503(m, S+66381, 325, S+2152)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = n
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		s = n
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = n
	goto c
a:
	aO = m.G1
	Fn2503(m, aO+66381, c, aO+2152)
	a = m.M
	n = 0
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G28
	if a6 == a7 {
		goto w
	}
	p = e
	X = b + 60
	k = 0
	Y = -2147483648
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = Fn2517(m, p, X, Y)
	a = m.M
	if k == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if i != 0 {
		goto y
	}
	c = 326
	goto a
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto l
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Q, a4)
	a = m.M
	if a5 != 0 {
		goto A
	}
	c = 326
	goto a
B:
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
	aY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	C = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto z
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
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	g = u
	goto g
j:
	aT = m.G1
	aU = Fn2558(m, l3, l1+l2<<2, b+56, b+52, l2, A, aT+68419)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto B
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+88888, b+32)
	a = m.M
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
l:
	R = Fn2522(m, C)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	c = 326
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
w:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
F:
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
	p = D
	X = b + 56
	k = E
	Y = 1
	goto x
y:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if af == 0 {
		goto G
	}
	ba = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, g, ae, i)
	a = m.M
	ag = ba
H:
	if 0 <= ag {
		goto I
	}
	x = 326
	y = i
J:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		c = x
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		c = x
		goto a
	}
	aM = x
	aN = y
K:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	c = aM
	goto a
G:
	bb = m.Env.PyObject_SetAttr(m, g, ae, i)
	a = m.M
	ag = bb
	goto H
I:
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
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[41])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bc, F, bd)
	a = m.M
	if q == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
o:
	bh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ao == 0 {
		goto M
	}
	bj = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	f = bj
N:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto O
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
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G28
	if bl == bm {
		goto P
	}
	r = f
	au = b + 60
	l = 0
	av = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	j = Fn2517(m, r, au, av)
	a = m.M
	if l == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if j != 0 {
		goto R
	}
	c = 327
	goto a
L:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto r
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, al, bf)
	a = m.M
	if bg != 0 {
		goto S
	}
	c = 327
	goto a
r:
	am = Fn2522(m, F)
	a = m.M
	if am != 0 {
		d = am
		goto o
	}
	c = 327
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bk = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	f = bk
	goto N
O:
	if w <= 1073741823 {
		goto T
	}
	c = 327
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	r = G
	au = b + 56
	l = H
	av = 2
	goto Q
R:
	bp = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[47])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if aB == 0 {
		goto W
	}
	br = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, g, aA, j)
	a = m.M
	aC = br
X:
	if 0 <= aC {
		goto Y
	}
	x = 327
	y = j
	goto J
W:
	bs = m.Env.PyObject_SetAttr(m, g, aA, j)
	a = m.M
	aC = bs
	goto X
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		n = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	n = aH
	goto d
T:
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = 327
	if aI != 0 {
		c = aJ
		goto a
	}
	aM = aJ
	aN = d
	goto K
}
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, t, af, n, o, u, p, v, ag, w, ah, x, ai, y, aj int32
	var z, q, ak, g, al, am, an, h, A, B, i, C, r, s, D, ao int32
	var E, ap, F, d, c, G, aq, ar, j, H, I, e, as, J, K, L int32
	var at, au, av, k, N, O, P, Q, R, aw, S, ax, T, ay, az, aA int32
	var aB, U, V, W, X, Y, Z, f, aa, ab, ac, ad, l int32
	var aC int64
	_, _, _ = an, as, av
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	t = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 68419
	as = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	J = e + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto s
	}
	K = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto u
	}
	L = e + 18628
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, e+88888, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	P = m.G1
	Fn2755(m, P+65954, 119, P+1948)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		l = f
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto e
k:
	Z = m.G1
	Fn2755(m, Z+65954, Y, Z+1948)
	a = m.M
	f = 0
	goto f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	aw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if T == 0 {
		goto x
	}
	ay = m.G5
	az = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, ay)
	a = m.M
	U = az
y:
	if 0 <= U {
		goto z
	}
	Y = 126
	goto k
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j != 0 {
		goto w
	}
	Y = 125
	goto k
g:
	switch l2 + -1 {
	case 0:
		r = 0
		goto n
	case 1:
		goto B
	default:
		goto p
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	ag = m.G1
	w = 0
	ah = Fn2840(m, l3, l1+l2<<2, b+56, b+72, l2, n, ag+68419, w)
	a = m.M
	if ah < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		q = x
		goto C
	}
	ai = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < y {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = y + 1
D:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	q = z
C:
	if l2 != 0 {
		d = q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, g+88888, b+32)
	a = m.M
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if r != 0 {
		d = r
		goto b
	}
	ao = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < E {
		goto H
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = E + 1
H:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	d = F
	goto b
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	r = i
	goto n
q:
	J = e + 5029
	goto r
s:
	K = 1
	goto t
u:
	L = e + 89434
	goto v
x:
	aA = m.G5
	aB = m.Env.PyObject_SetAttr(m, c, S, aA)
	a = m.M
	U = aB
	goto y
z:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto f
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto f
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aX, b, aY, y, z, O, aZ, a0, i, A, P, B, Q, j, a1 int32
	var R, S, a2, a3, a4, T, U, C, V, D, u, n, W, X, a5, E int32
	var a6, o, Y, Z, a7, a8, a9, aa, f, ba, bb, F, G, ab, ac, ad int32
	var ae, k, p, af, ag, q, ah, ai, aj, ak, al, bc, H, bd, r, am int32
	var an, be, bf, bg, ao, c, bh, ap, bi, aq, bj, bk, g, v, ar, bl int32
	var bm, I, J, as, at, au, av, s, aw, l, ax, d, ay, az, aA, aB int32
	var aC, aD, bn, bo, e, aE, K, aF, aG, aH, aI, aJ, bp, bq, aK, aL int32
	var L, aM, aN, aO, aP, aQ, w, aR, aS, aT, h, x, aU, aV, aW, t int32
	var br int64
	_ = a4
	N = 0
	aX = m.G0
	b = aX - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	aY = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	if l3 == N {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52631
	a1 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if -1 < l2 {
		goto x
	}
	R = j + 5029
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if -1 < l2 {
		goto z
	}
	S = j + 18628
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, j+88888, b)
	a = m.M
b:
	aW = m.G1
	Fn3115(m, aW+52623, 60, aW+926)
	a = m.M
	t = 0
c:
	m.G0 = b + 32
	return t
n:
	X = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[53])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, E, a6)
	a = m.M
	if o == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
	f = o
o:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = m.G28
	if ba == bb {
		goto C
	}
	k = 0
	p = f
	af = b + 28
	ag = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	q = Fn3113(m, p, af, ag)
	a = m.M
	if k == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if q == 0 {
		goto f
	}
	al = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[55])))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bc, H, bd)
	a = m.M
	if r == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		c = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	c = r
q:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto F
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	g = bj
G:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto H
	}
	if 1073741823 < v {
		goto r
	}
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G28
	if bl == bm {
		goto I
	}
	s = g
	aw = b + 28
	l = 0
	ax = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn3113(m, s, aw, ax)
	a = m.M
	if l == 0 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
K:
	aD = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bo, b+24, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto h
	}
	K = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		aG = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
L:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
M:
	aJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bq, b+24, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	L = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		aN = L
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM
N:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aK == 0 {
		goto a
	}
	w = aK
O:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		h = w
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		h = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		t = h
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		t = h
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		t = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	W = n
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
	n = u
	goto d
P:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= V {
		n = C
		goto d
	}
	D = V
	u = C
	goto k
Q:
	if i == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto R
	case 1:
		goto P
	default:
		goto w
	}
m:
	aZ = m.G1
	a0 = Fn3155(m, l3, l1+l2<<2, b+24, b+20, l2, y, aZ+52631)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 < 0 {
		goto Q
	}
	if i != 0 {
		W = i
		goto n
	}
	A = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P < 1073741824 {
		D = P
		u = A
		goto k
	}
	n = A
	goto d
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto m
R:
	B = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q < 1073741824 {
		D = Q
		u = B
		goto k
	}
	n = B
	goto d
x:
	R = j + 4318
	goto y
z:
	S = j + 89434
	goto A
f:
	aT = m.G1
	Fn3115(m, aT+52623, 70, aT+926)
	a = m.M
	h = 0
	goto j
B:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto T
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aa = Fn3117(m, E)
	a = m.M
	if aa == 0 {
		goto f
	}
	f = aa
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
V:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	k = G
	p = F
	af = b + 24
	ag = 2
	goto D
a:
	aQ = m.G1
	Fn3115(m, aQ+52623, 71, aQ+926)
	a = m.M
	w = 0
	goto O
E:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto W
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, an, bf)
	a = m.M
	if bg == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ao = Fn3117(m, H)
	a = m.M
	if ao == 0 {
		goto a
	}
	c = ao
	goto q
F:
	bk = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	g = bk
	goto G
H:
	if 1073741823 < v {
		goto a
	}
	aP = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
I:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	s = I
	aw = b + 24
	l = J
	ax = 2
	goto J
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aN, b, aO, z, A, J, aP, aQ, i, q, aR, aS, aT, r, K int32
	var f, j, aU, aV, aW, s, aX, aY, aZ, L, N, O, P, Q, t, B int32
	var a0, a1, a2, R, S, a3, a4, d, T, U, V, W, X, a5, a6, u int32
	var Y, C, Z, aa, ab, ac, ad, ae, a7, D, a8, n, af, ag, a9, ba int32
	var bb, ah, e, bc, ai, bd, aj, be, bf, g, v, ak, bg, bh, E, F int32
	var al, am, an, ao, ap, k, o, aq, G, h, ar, as, at, au, w, bi int32
	var av, bj, aw, bk, bl, ax, x, ay, az, aA, aB, bm, aC, bn, bo, aD int32
	var aE, aF, aG, aH, H, aI, c, aJ, l, y, aK, aL, aM, p int32
	var bp int64
	_, _ = aT, aZ
	I = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aO = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == I {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+88888, b)
	a = m.M
b:
	aM = m.G1
	Fn3185(m, aM+64412, 491, aM+1049)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		p = l
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		p = l
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto c
a:
	aJ = m.G1
	Fn3185(m, aJ+64412, c, aJ+1049)
	a = m.M
	l = 0
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[63])))
	if B != a0 {
		goto w
	}
	R = 24
x:
	S = *(*int32)(unsafe.Add(a, uint32(t+R)))
	if S == 0 {
		goto j
	}
	a3 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, P, -2147483646, 0)
	a = m.M
	d = a3
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	V = 492
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	C = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		aa = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if u == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	ae = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, D, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
m:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[67])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto C
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = be
D:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < v {
		goto n
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = m.G28
	if bg == bh {
		goto F
	}
	ap = b + 68
	k = 0
	o = g
	aq = -2147483648
G:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn3178(m, o, ap, aq, G)
	a = m.M
	if k == G {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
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
	w = 493
	if h == 0 {
		c = w
		goto a
	}
	bi = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if aw == 0 {
		goto H
	}
	bk = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, f, av, h)
	a = m.M
	ax = bk
I:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto J
	}
	if 1073741823 < x {
		goto p
	}
	ay = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if aC == 0 {
		goto K
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, f, aB, aA)
	a = m.M
	aD = bn
L:
	if 0 <= aD {
		goto M
	}
	c = 494
	goto a
N:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto u
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+36336)
	a = m.M
	c = 492
	goto a
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto g
i:
	aP = m.G1
	aQ = Fn3225(m, l3, l1+l2<<2, b+64, b+60, l2, z, aP+68419)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < 0 {
		goto N
	}
	if l2 != 0 {
		f = i
		goto g
	}
	if i != 0 {
		f = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+88888, b+32)
	a = m.M
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
j:
	a4 = m.Env.PyObject_VectorcallDict(m, t, P, int32(-2147483646), int32(0))
	a = m.M
	d = a4
	goto y
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a1&8 == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	R = a2
	goto x
B:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto q
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ag, ba)
	a = m.M
	if bb != 0 {
		goto Q
	}
	c = 493
	goto a
q:
	ah = Fn3191(m, D)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	c = 493
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bf = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = bf
	goto D
E:
	H = 493
	if 1073741823 < v {
		c = H
		goto a
	}
	aI = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto a
F:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
R:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ap = b + 64
	k = F
	o = E
	aq = 1
	goto G
H:
	bl = m.Env.PyObject_SetAttr(m, f, av, h)
	a = m.M
	ax = bl
	goto I
J:
	if 1073741823 < x {
		c = w
		goto a
	}
	aH = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = w
	goto a
K:
	bo = m.Env.PyObject_SetAttr(m, f, aB, aA)
	a = m.M
	aD = bo
	goto L
M:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		l = aE
		goto d
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	l = aG
	goto d
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, s, aM, t, u, J, v, K, w, L, x, N, aN, aO, aP int32
	var aQ, y, O, aR, aS, P, aT, aU, aV, z, aW, A, B, Q, R, C int32
	var S, T, U, D, V, E, W, aX, F, X, aY, Y, aZ, a0, e, a1 int32
	var Z, aa, a2, a3, a4, ab, a5, G, a6, f, ac, ad, a7, a8, a9, ae int32
	var c, ba, bb, H, I, af, ag, ah, ai, d, g, aj, ak, bc, bd, h int32
	var al, am, an, ao, ap, aq, ar, i, as, at, j, au, av, k, aw, ax int32
	var l, ay, az, aA, n, be, bf, bg, o, aB, aC, p, aD, aE, q, aF int32
	var aG, r, aH, aI, aJ int32
	var aK, bh, bi int64
	_, _, _ = a1, a4, bg
	aL = m.G0
	b = aL - 112
	m.G0 = b
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	s = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bh = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 50924
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 18628
	a1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	Z = e + 4318
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 2 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, e+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = m.G1
	Fn3895(m, aJ+50910, 430, aJ+820)
	a = m.M
d:
	m.G0 = b + 112
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+88888, b+32)
	a = m.M
	goto e
a:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[75])))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, a5, G, a6)
	a = m.M
	if f == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		c = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	c = f
s:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto E
	}
	d = 0
	g = c
	aj = -2147483647
	ak = b + 68
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	h = Fn3901(m, g, ak, aj)
	a = m.M
	if d == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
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
	if h == 0 {
		goto b
	}
	Fn3994(m, h, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	ar = m.G1
	Fn3895(m, ar+50910, 431, ar+820)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
m:
	A = 1
	switch l2 + -2 {
	case 0:
		T = A
		U = A
		goto u
	case 1:
		R = A
		goto v
	case 2:
		goto G
	default:
		goto y
	}
n:
	aN = m.G1
	aO = Fn3974(m, l3, l1+l2<<2, b+64, b+96, l2, t, aN+50924)
	a = m.M
	if aO < 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		goto H
	}
	aQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
H:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR != 0 {
		goto J
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto K
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
K:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
J:
	if 1 < uint32(l2) {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aV == 0 {
		aA = l2
		goto r
	}
	z = l2 + 1
	if z == 2 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aW == 0 {
		aA = z
		goto r
	}
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto o
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto p
x:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto q
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	if U == 0 {
		goto R
	}
	aX = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
R:
	if T == 0 {
		goto a
	}
	aY = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Y {
		goto T
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y + 1
T:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	goto a
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	T = R
	U = 0
	goto u
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	R = 0
	goto v
z:
	Z = e + 5029
	goto A
B:
	aa = 2
	goto C
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto W
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ae = Fn3919(m, G)
	a = m.M
	if ae == 0 {
		goto b
	}
	c = ae
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
Y:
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
	d = I
	g = H
	aj = 2
	ak = b + 64
	goto F
}
func Fn4862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aO, b, O, C, D, P, E, Q, F, R, G, aP, aQ, S, aR int32
	var T, aS, U, p, aT, H, aU, q, V, I, J, W, K, X, aV, Y int32
	var aW, Z, i, aX, aa, ab, aY, aZ, a0, f, ac, e, g, ad, a1, ae int32
	var a2, af, a3, a4, h, ag, a5, ah, ai, a6, aj, a7, ak, a8, a9, c int32
	var L, d, al, am, ba, bb, an, r, ao, bc, bd, be, bf, s, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, bg, bh, bi, bj, t, N, j, k int32
	var l, az, n, u, aA, aB, v, aC, aD, w, aE, aF, aG, x, bk, bl int32
	var bm, y, aH, aI, z, aJ, aK, A, aL, aM, aN, o int32
	var bn, bo int64
	_, _, _ = aX, a0, bm
	B = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto g
	}
	if C == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	aX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aa = i + 4318
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto C
	}
	ab = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+88888, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aN = m.G1
	Fn4649(m, aN+6888, 372, aN+1526)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+88888, b+32)
	a = m.M
	goto g
a:
	ac = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PySequence_Contains(m, e, g)
	a = m.M
	if ac <= ad {
		goto E
	}
	N = 373
q:
	j = 0
	k = ac
	l = N
d:
	Fn4624(m, j)
	a = m.M
	Fn4624(m, k)
	a = m.M
	az = m.G1
	Fn4649(m, az+6888, l, az+1526)
	a = m.M
	n = 0
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		o = n
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		o = n
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		I = B
		goto r
	case 1:
		goto G
	default:
		goto z
	}
m:
	G = 0
	aP = m.G1
	aQ = Fn4767(m, l3, l1+l2<<2, b+64, G, b+80, l2, C, aP+6974, G)
	a = m.M
	if aQ < G {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		p = S
		goto H
	}
	aR = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < T {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = T + 1
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	p = U
H:
	if 1 < uint32(l2) {
		f = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aT == 0 {
		aG = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		f = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if aU == 0 {
		aG = H
		goto p
	}
	f = p
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Y {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Y + 1
O:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	f = Z
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	I = q
	goto r
A:
	aa = i + 5029
	goto B
C:
	ab = 2
	goto D
E:
	if ad != 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto Q
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	h = a3
R:
	ag = 374
	if h == 0 {
		N = ag
		goto q
	}
	a5 = m.Env.PyObject_SetItem(m, h, g, f)
	a = m.M
	if 0 <= a5 {
		goto S
	}
	j = h
	k = 0
	l = ag
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto s
	}
	bg = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	t = bg
t:
	if t != 0 {
		n = t
		goto F
	}
	N = 377
	goto q
Q:
	a4 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	h = a4
	goto R
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a6 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ak == 0 {
		goto T
	}
	a8 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = a8
U:
	L = 375
	if c != 0 {
		goto V
	}
	j = 0
	k = 0
	l = L
	goto d
T:
	a9 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = a9
	goto U
V:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		j = c
		k = 0
		l = L
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G20
	if ba != bb {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an <= r {
		goto v
	}
	if r <= an>>1 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bc+r<<2))) = d
f:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
x:
	j = c
	k = d
	l = L
	goto d
Y:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	if s != 0 {
		goto aa
	}
	goto x
v:
	bd = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bd < 0 {
		goto x
	}
	goto f
s:
	if aw == 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bh != 0 {
		bi = Fn4657(m, e, g)
		a = m.M
		t = bi
		goto t
	}
ab:
	bj = Fn4658(m, e, g)
	a = m.M
	t = bj
	goto t
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, ac, a7, w, ad, L, ae, N, af, O, a8, a9, P, ag, Q int32
	var ah, x, ba, bb, bc, R, bd, be, ai, S, T, aj, bf, ak, al, U int32
	var k, l, bg, bh, bi, bj, am, bk, c, y, bl, an, bm, bn, bo, ao int32
	var bp, bq, ap, br, aq, ar, as, at, g, au, av, bs, bt, V, W, aw int32
	var ax, bu, z, A, q, X, Y, ay, d, az, aA, Z, e, f, bv, aa int32
	var aB, aC, aD, ab, aE, aF, aG, bw, B, C, D, aH, aI, h, i, j int32
	var E, aJ, aK, r, s, t, F, aL, aM, aN, aO, aP, aQ, aR, aS, n int32
	var o, p, aT, aU, aV, aW, G, aX, aY, H, aZ, a0, u, I, bx, by int32
	var bz, J, a1, a2, K, a3, a4, a5, v int32
	var bA int64
	_, _, _ = bc, bo, bz
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ac = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bA = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto p
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 44151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 18628
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+88888, b+16)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	a5 = m.G1
	Fn4649(m, a5+44111, 669, a5+1526)
	a = m.M
	v = 0
d:
	m.G0 = b + 112
	return v
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 44151
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 18628
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+88888, b+48)
	a = m.M
	goto b
A:
	u = k + 2
	goto a
B:
	u = k + 3
	goto a
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	bl = m.G5
	if c != bl {
		goto C
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 13808
	bm = m.G4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, an+89139, b)
	a = m.M
	h = y
	i = 0
	j = 670
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		r = h
		s = i
		t = j
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		r = h
		s = i
		t = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		r = h
		s = i
		t = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = h
	s = i
	t = j
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aN = m.G1
	Fn4649(m, aN+44111, t, aN+1526)
	a = m.M
	n = r
	o = 0
	p = s
r:
	if n == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		v = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		v = o
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = o
	goto d
s:
	ai = (2 - l2) & 3
	if ai == 0 {
		U = l2
		goto D
	}
	S = l2
	T = b + 88 + l2<<2
	aj = ai
E:
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if bf == 0 {
		u = S
		goto a
	}
	ak = S + 1
	al = aj + -1
	if al != 0 {
		S = ak
		T = T + 4
		aj = al
		goto E
	}
	U = ak
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = U
	l = b + 88 + U<<2
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg == 0 {
		u = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bh != 0 {
		goto G
	}
	u = k + 1
	goto a
x:
	R = 0
	bd = m.G1
	be = Fn4767(m, l3, ad, b+72, R, b+88, l2, w, bd+44151, R)
	a = m.M
	if be < R {
		goto b
	}
	goto s
p:
	if l2 != 2 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = 0
	a8 = m.G1
	a9 = Fn4767(m, l3, ad, b+72, O, b+88, l2, w, a8+44151, O)
	a = m.M
	if a9 < O {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	goto q
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bi == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bj == 0 {
		goto B
	}
	am = k + 4
	if am != 2 {
		k = am
		l = l + 16
		goto F
	}
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		n = f
		o = aQ
		p = e
		goto r
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	n = f
	o = aS
	p = e
	goto r
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G9
	bq = m.G1
	if ao == bp {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	br = m.G22
	if ao != br {
		goto N
	}
M:
	aq = m.Env.PyDict_Size(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = c
		X = 1
		Y = aq
		goto u
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + as
	q = c
	X = as
	Y = aq
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		d = q
		az = X
		aA = Y
		goto v
	}
	ay = 0
O:
	r = 0
	s = ay
	t = 670
	goto f
v:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	e = Z
	f = Z
P:
	bv = Fn4806(m, d, aA, b+108, b+104, b+100, az)
	a = m.M
	switch bv + 1 {
	case 0:
		B = f
		C = e
		D = 670
		goto Q
	case 1:
		goto L
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	bw = m.Env.PyObject_SetItem(m, bk, aa, ab)
	a = m.M
	if aG <= bw {
		e = ab
		f = aa
		goto P
	}
	B = aa
	C = ab
	D = 671
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		h = B
		i = C
		j = D
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		h = B
		i = C
		j = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = B
	i = C
	j = D
	goto i
w:
	d = g
	az = at
	aA = 0
	goto v
N:
	if ap == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	at = 0
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+72, int32(-2147483647), at)
	a = m.M
	if g != 0 {
		goto S
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	ay = au
	goto O
g:
	q = z
	X = 0
	Y = A
	goto u
R:
	bu = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = bu
	A = 0
	goto g
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G21
	if av == bs {
		goto w
	}
	bt = m.G20
	if av == bt {
		goto w
	}
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	W = 0
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		z = V
		A = W
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		z = V
		A = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = V
	A = W
	goto g
}
func Fn7405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aU, b, aV, D, E, R, aW, aX, j, t, aY, aZ, a0, u, S int32
	var f, h, a1, F, k, a2, T, G, v, a3, a4, a5, U, V, W, H int32
	var X, a6, w, c, d, Y, a7, I, a8, o, Z, aa, a9, ba, bb, ab int32
	var g, bc, bd, J, K, ac, ad, ae, af, n, p, ag, ah, q, ai, aj int32
	var ak, al, am, x, an, ao, ap, aq, ar, as, r, be, l, i, bf, at int32
	var bg, bh, bi, bj, bk, L, au, av, N, bl, aw, O, ax, bm, bn, P int32
	var bo, y, ay, z, az, aA, aB, aC, A, aD, aE, aF, aG, aH, aI, aJ int32
	var B, aK, aL, aM, aN, aO, aP, aQ, e, C, aR, aS, aT, s int32
	var bp int64
	_, _ = a0, a5
	Q = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aV = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == Q {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 38563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+88888, b)
	a = m.M
b:
	aT = m.G1
	Fn7350(m, aT+38553, 188, aT+2462)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
s:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if o == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		g = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	g = o
t:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = m.G28
	if bc == bd {
		goto B
	}
	n = 0
	p = g
	ag = b + 60
	ah = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	q = Fn7342(m, p, ag, ah)
	a = m.M
	if n == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+92))
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	if x == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		e = q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = q
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = e
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = e
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = e
	goto c
D:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
E:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
F:
	a6 = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	w = k
	c = H
	d = a6
	goto s
G:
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
j:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	F = a1
H:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if k == 0 {
		goto I
	}
	a2 = m.G5
	if k != a2 {
		goto D
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto H
	}
	G = 0
	w = G
	c = G
	d = G
	goto s
q:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto j
r:
	aW = m.G1
	aX = Fn7406(m, l3, l1+l2<<2, b+56, b+52, l2, D, aW+38563)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < 0 {
		goto G
	}
	if l2 != 0 {
		f = j
		goto j
	}
	if j != 0 {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 38563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+88888, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto r
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	be = m.G54
	if r == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	if l != i {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	z = r
M:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
N:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	if A == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d != 0 {
		goto O
	}
	e = f
	goto a
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn7352(m, I)
	a = m.M
	if ab == 0 {
		goto g
	}
	g = ab
	goto t
B:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = K
	p = J
	ag = b + 56
	ah = 2
	goto C
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = w
	if B == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aQ = m.G1
	Fn7350(m, aQ+38553, 190, aQ+2462)
	a = m.M
	e = 0
	goto a
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	if at&67108864 == 0 {
		goto S
	}
	bg = Fn7407(m, l, i)
	a = m.M
	P = bg
w:
	if P == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+88))
	y = bo
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ay
	if y == ay {
		goto k
	}
	z = y
	goto M
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if -1 < bi {
		goto e
	}
	if -1 < at {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bj&1073741824 == 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bk&64 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if L == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if au < 1 {
		goto d
	}
	av = au
	N = L + 16
U:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == i {
		y = r
		goto x
	}
	aw = av + -1
	if aw == 0 {
		goto d
	}
	av = aw
	N = N + 4
	goto U
e:
	bn = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	P = bn
	goto w
T:
	O = l
V:
	if O == 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if ax != i {
		O = ax
		goto V
	}
	y = r
	goto x
W:
	bm = m.G18
	P = base.B2i32(i == bm)
	goto w
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aH <= 1073741823) {
		e = f
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = f
	goto a
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, B, C, O, aW, aX, h, u, aY, aZ, a0, v, P int32
	var D, k, a1, E, i, a2, Q, F, w, a3, a4, a5, R, S, T, G int32
	var U, a6, j, c, d, V, a7, H, a8, q, W, X, a9, ba, bb, Y int32
	var e, bc, Z, bd, aa, be, bf, g, ab, ac, ad, bg, I, bh, r, ae int32
	var af, bi, bj, bk, ag, f, bl, bm, J, K, ah, ai, aj, ak, s, l int32
	var al, am, bn, bo, x, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, bp, bq, br, aA, aB, aC, y, aD, aE, aF, aG, aH, aI, aJ int32
	var z, L, aK, aL, n, aM, aN, aO, o, p, aP, aQ, A, aR, aS, aT int32
	var t int32
	var bs int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == N {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 15066
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 89434
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+88888, b)
	a = m.M
a:
	aT = m.G1
	Fn7499(m, aT+15057, 277, aT+2191)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
p:
	V = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if q == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		e = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	e = q
q:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[92])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto D
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	g = be
E:
	if g == 0 {
		az = e
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bg, I, bh)
	a = m.M
	if r == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
	f = r
t:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G28
	if bl == bm {
		goto G
	}
	s = f
	l = 0
	al = b + 64 | 4
	am = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	x = Fn7493(m, s, al, am)
	a = m.M
	if l == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if x == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		n = g
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		n = g
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
c:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		o = n
		p = aM
		goto w
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	o = n
	p = aO
w:
	if o == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		t = p
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		t = p
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		t = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = p
	goto b
I:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
J:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	a6 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	c = G
	d = a6
	goto p
L:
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
i:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	E = a1
M:
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto N
	}
	a2 = m.G5
	if i != a2 {
		goto I
	}
N:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Q != 0 {
		E = Q
		goto M
	}
	F = 0
	j = F
	c = F
	d = F
	goto p
n:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	D = v
	goto i
o:
	aW = m.G1
	aX = Fn7624(m, l3, l1+l2<<2, b+64, b+60, l2, B, aW+15066)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < 0 {
		goto L
	}
	if l2 != 0 {
		D = h
		goto i
	}
	if h != 0 {
		D = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 15066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+88888, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto o
Q:
	z = *(*int32)(unsafe.Add(a, uint32(k)+88))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = L
	if z == L {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	Fn7501(m, k, c, j, d)
	a = m.M
	n = L
	goto c
x:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = j
	if y == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		goto m
	}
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
	Fn7499(m, aJ+15057, aB, aJ+2191)
	a = m.M
	o = aA
	p = 0
	goto w
r:
	Fn7474(m, az)
	a = m.M
	bp = m.G4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = Fn7498(m, k, bq)
	a = m.M
	if br != 0 {
		goto Q
	}
	aA = 0
	aB = 279
	goto x
y:
	az = 0
	goto r
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto R
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, X, ba)
	a = m.M
	if bb == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	Y = Fn7512(m, H)
	a = m.M
	if Y == 0 {
		goto y
	}
	e = Y
	goto q
D:
	bf = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	g = bf
	goto E
e:
	aA = g
	aB = 283
	goto x
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, af, bj)
	a = m.M
	if bk == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn7512(m, I)
	a = m.M
	if ag == 0 {
		goto e
	}
	f = ag
	goto t
G:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	s = J
	l = K
	al = b + 64
	am = 4
	goto H
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, B, C, L, aT, aU, g, t, aV, aW, aX, u, N int32
	var v, O, aY, D, aZ, l, P, w, a0, a1, a2, Q, R, S, a3, a4 int32
	var a5, T, U, e, a6, a7, E, F, V, W, X, Y, h, n, Z, aa int32
	var x, ab, ac, ad, ae, af, ag, ah, a8, G, a9, o, ai, aj, ba, bb int32
	var bc, ak, c, al, bd, H, be, p, am, an, bf, bg, bh, ao, f, bi int32
	var ap, bj, aq, bk, bl, i, ar, as, bm, bn, I, J, at, au, av, aw int32
	var j, q, ax, ay, bo, bp, y, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, r, aK, aL, z, aM, aN, d, aO, k, A, aP, aQ, s int32
	var bq int64
	_, _ = aX, a2
	K = 0
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aS = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == K {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 13398
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 89434
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+88888, b)
	a = m.M
b:
	U = m.G1
	Fn7499(m, U+13389, 285, U+2191)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		s = k
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = k
	goto c
a:
	aO = m.G1
	Fn7499(m, aO+13389, d, aO+2191)
	a = m.M
	k = 0
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G28
	if a6 == a7 {
		goto B
	}
	h = 0
	n = e
	Z = b + 68
	aa = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn7493(m, n, Z, aa)
	a = m.M
	if h == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if x != 0 {
		goto D
	}
	d = 286
	goto a
E:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto l
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto F
	}
	d = 286
	goto a
G:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[90])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if l == 0 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto e
i:
	if l2 != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto g
j:
	aT = m.G1
	aU = Fn7624(m, l3, l1+l2<<2, b+64, b+60, l2, B, aT+13398)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU < 0 {
		goto G
	}
	if l2 != 0 {
		v = g
		goto g
	}
	if g != 0 {
		v = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13398
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+88888, b+32)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto j
l:
	T = Fn7512(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 286
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
B:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	h = F
	n = E
	Z = b + 64
	aa = 2
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ah = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, G, a9)
	a = m.M
	if o == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		c = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	c = o
o:
	al = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91])))
	be = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bd, H, be)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	f = p
p:
	bi = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aq == 0 {
		goto N
	}
	bk = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	i = bk
O:
	if i == 0 {
		r = f
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G28
	if bm == bn {
		goto P
	}
	j = 0
	q = c
	ax = b + 64 | 4
	ay = -2147483645
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	y = Fn7493(m, q, ax, ay)
	a = m.M
	if j == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if y != 0 {
		goto R
	}
	d = 287
	goto a
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aj, bb)
	a = m.M
	if bc != 0 {
		goto S
	}
	d = 287
	goto a
u:
	ak = Fn7512(m, G)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	d = 287
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	z = 287
	if r == 0 {
		d = z
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = z
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = z
	goto a
w:
	r = 0
	goto q
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, an, bg)
	a = m.M
	if bh == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn7512(m, H)
	a = m.M
	if ao == 0 {
		goto w
	}
	f = ao
	goto p
N:
	bl = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	i = bl
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
U:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	j = J
	q = I
	ax = b + 64
	ay = 4
	goto Q
R:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		k = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	k = aJ
	goto d
}
func Fn7692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, J, aO, r, K, C, L, D, N, aP, aQ, E, O, F, P int32
	var s, aR, aS, aT, aU, aV, Q, G, H, R, aW, S, T, I, i, j int32
	var aX, aY, aZ, a0, U, a1, V, k, d, a2, W, a3, a4, e, a5, a6 int32
	var a7, a8, X, Y, Z, aa, ab, ac, ad, ae, a9, af, ba, ag, bb, bc int32
	var c, bd, be, bf, bg, ah, ai, aj, ak, bh, bi, l, al, am, an, ao int32
	var ap, aq, ar, bj, bk, t, as, at, au, av, aw, ax, ay, u, v, w int32
	var az, aA, g, h, aB, n, o, aC, aD, f, x, aE, aF, y, aG, aH int32
	var p, z, bl, bm, bn, A, aI, aJ, B, aK, aL, aM, q int32
	var bo int64
	_, _ = aT, bn
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 37891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+88888, b)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aM = m.G1
	Fn7499(m, aM+37861, 786, aM+2191)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 37891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, z+88888, b+32)
	a = m.M
	goto e
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
h:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[100])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto A
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	e = a3
B:
	if e != 0 {
		goto C
	}
	g = 787
	h = 0
a:
	aB = m.G1
	Fn7499(m, aB+37861, g, aB+2191)
	a = m.M
	n = 0
	o = h
m:
	if o == 0 {
		f = n
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		f = n
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = f
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		q = f
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		q = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	goto g
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 72 + l2<<2
	R = Q
E:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		p = G
		goto b
	}
	S = G + 1
	T = R + -1
	if T != 0 {
		G = S
		H = H + 4
		R = T
		goto E
	}
	I = S
D:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = I
	j = b + 72 + I<<2
F:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if aX == 0 {
		p = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aY != 0 {
		goto G
	}
	p = i + 1
	goto b
v:
	aU = m.G1
	aV = Fn7624(m, l3, K, b+56, b+72, l2, r, aU+37891)
	a = m.M
	if aV < 0 {
		goto e
	}
	goto n
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aP = m.G1
	aQ = Fn7624(m, l3, K, b+56, b+72, l2, r, aP+37891)
	a = m.M
	if aQ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto l
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a0 == 0 {
		goto z
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto F
	}
	goto h
A:
	a4 = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	e = a4
	goto B
C:
	a5 = m.G11
	if e == a5 {
		goto o
	}
	a6 = m.G12
	if e == a6 {
		goto o
	}
	a7 = m.G5
	if e != a7 {
		goto L
	}
o:
	a8 = m.G11
	Z = base.B2i32(e == a8)
M:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if Z == 0 {
		goto N
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	f = ae
	goto c
q:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		g = u
		h = w
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		g = u
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = u
	h = w
	goto a
L:
	X = 0
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if X <= Y {
		Z = Y
		goto M
	}
	u = 787
	v = e
	w = X
	goto q
N:
	a9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[101])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ag == 0 {
		goto O
	}
	bb = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	c = bb
P:
	if c != 0 {
		goto Q
	}
	g = 788
	h = 0
	goto a
O:
	bc = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	c = bc
	goto P
Q:
	bd = m.G11
	if c == bd {
		goto r
	}
	be = m.G12
	if c == be {
		goto r
	}
	bf = m.G5
	if c != bf {
		goto R
	}
r:
	bg = m.G11
	ai = base.B2i32(c == bg)
S:
	if ai == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	l = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l != 0 {
		goto U
	}
	g = 789
	h = c
	goto a
R:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto S
	}
	g = 789
	h = c
	goto a
d:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		o = c
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	o = c
	goto m
U:
	an = Fn7693(m, l, c)
	a = m.M
	if !(0 <= an) {
		u = 789
		v = l
		w = c
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if an == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
V:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if t == 0 {
		g = 790
		h = c
		goto a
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
}
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aJ, b, c, G, aK, y, z, H, A, I, aL, aM, J, aN, n int32
	var K, B, aO, o, aP, aQ, aR, p, L, N, q, O, C, D, P, aS int32
	var r, Q, s, R, aT, aU, E, aV, k, S, g, aW, T, U, V, aX int32
	var aY, aZ, W, a0, a1, a2, X, d, e, Y, Z, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, aa, ab, bc, ac, bd, ad, be, bf, ae, bg, bh int32
	var bi, bj, af, f, ag, ah, ai, aj, ak, bk, bl, t, al, am, an, ao int32
	var ap, aq, h, i, ar, as, at, au, av, aw, ax, j, u, ay, az, v int32
	var aA, aB, aC, aD, w, aE, aF, aG, aH, aI, l int32
	var bm int64
	_, _, _ = aR, aW, aZ
	x = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		l = x
		goto b
	}
	G = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 30094
	aW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	T = g + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto E
	}
	U = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto G
	}
	V = g + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aI = m.G1
	Fn7766(m, aI+30085, 373, aI+1722)
	a = m.M
	l = x
b:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		l = j
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto b
r:
	j = 0
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = m.G1
	Fn7766(m, ax+30085, 383, ax+1722)
	a = m.M
	goto r
a:
	h = e
	i = ab
	goto j
t:
	aq = m.G1
	Fn7766(m, aq+30085, 383, aq+1722)
	a = m.M
	goto r
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	Y = 0
	h = Y
	i = Y
	goto j
J:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto K
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, W, a1)
	a = m.M
	if a2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn7760(m, E)
	a = m.M
	if X == 0 {
		goto t
	}
	d = X
	goto m
e:
	R = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if k == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	d = k
	goto m
n:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto L
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
o:
	aL = m.G1
	aM = Fn7840(m, l3, l1+l2<<2, b+56, c, b+72, l2, y, aL+30094, 1)
	a = m.M
	if aM < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		B = J
		goto M
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = n
M:
	if l2 != 0 {
		s = B
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		s = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 30094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, o+88888, b+32)
	a = m.M
	goto f
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto o
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto p
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if C != 0 {
		s = C
		goto e
	}
	aS = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = r
	goto e
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = q
	goto u
C:
	T = g + 5029
	goto D
E:
	U = 1
	goto F
G:
	V = g + 89434
	goto H
I:
	Z = 0
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	a5 = m.Env.PyDict_SetItem(m, e, a4, s)
	a = m.M
	if !(Z <= a5) {
		h = Z
		i = e
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	a7 = m.G22
	if F == a7 {
		goto v
	}
	if a6&536870912 != 0 {
		goto v
	}
	a8 = m.G22
	a9 = m.Env.PyType_IsSubtype(m, F, a8)
	a = m.M
	if a9 == 0 {
		goto T
	}
v:
	ba = Fn7896(m, e, c)
	a = m.M
	aa = ba
U:
	ab = 0
	if aa < ab {
		goto a
	}
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	if ad == 0 {
		goto V
	}
	be = m.G1
	bf = m.Env.Py_EnterRecursiveCall(m, be+9520)
	a = m.M
	if bf != 0 {
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		f = ae
		goto w
	}
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg != 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+36487)
	a = m.M
	goto a
T:
	bb = Fn7897(m, e, c)
	a = m.M
	aa = bb
	goto U
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto x
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto z
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if t != 0 {
		goto X
	}
	an = m.G1
	Fn7766(m, an+30085, 384, an+1722)
	a = m.M
X:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		j = t
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		j = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	goto d
V:
	af = m.Env.PyObject_Call(m, d, ac, e)
	a = m.M
	if af == 0 {
		goto a
	}
	f = af
	goto w
}
func Fn7901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aJ, b, c, G, aK, y, z, H, A, I, aL, aM, J, aN, n int32
	var K, B, aO, o, aP, aQ, aR, p, L, N, q, O, C, D, P, aS int32
	var r, Q, s, R, aT, aU, E, aV, k, S, g, aW, T, U, V, aX int32
	var aY, aZ, W, a0, a1, a2, X, d, e, Y, Z, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, aa, ab, bc, ac, bd, ad, be, bf, ae, bg, bh int32
	var bi, bj, af, f, ag, ah, ai, aj, ak, bk, bl, t, al, am, an, ao int32
	var ap, aq, h, i, ar, as, at, au, av, aw, ax, j, u, ay, az, v int32
	var aA, aB, aC, aD, w, aE, aF, aG, aH, aI, l int32
	var bm int64
	_, _, _ = aR, aW, aZ
	x = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		l = x
		goto b
	}
	G = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36224
	aW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	T = g + 4318
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto E
	}
	U = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto G
	}
	V = g + 18628
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aI = m.G1
	Fn7766(m, aI+36215, 386, aI+1722)
	a = m.M
	l = x
b:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		l = j
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto b
r:
	j = 0
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = m.G1
	Fn7766(m, ax+36215, 395, ax+1722)
	a = m.M
	goto r
a:
	h = e
	i = ab
	goto j
t:
	aq = m.G1
	Fn7766(m, aq+36215, 395, aq+1722)
	a = m.M
	goto r
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	Y = 0
	h = Y
	i = Y
	goto j
J:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto K
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, W, a1)
	a = m.M
	if a2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn7760(m, E)
	a = m.M
	if X == 0 {
		goto t
	}
	d = X
	goto m
e:
	R = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if k == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	d = k
	goto m
n:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto L
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
o:
	aL = m.G1
	aM = Fn7840(m, l3, l1+l2<<2, b+56, c, b+72, l2, y, aL+36224, 1)
	a = m.M
	if aM < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		B = J
		goto M
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = n
M:
	if l2 != 0 {
		s = B
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		s = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 36224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, o+88888, b+32)
	a = m.M
	goto f
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto o
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto p
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if C != 0 {
		s = C
		goto e
	}
	aS = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = r
	goto e
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = q
	goto u
C:
	T = g + 5029
	goto D
E:
	U = 1
	goto F
G:
	V = g + 89434
	goto H
I:
	Z = 0
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	a5 = m.Env.PyDict_SetItem(m, e, a4, s)
	a = m.M
	if !(Z <= a5) {
		h = Z
		i = e
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	a7 = m.G22
	if F == a7 {
		goto v
	}
	if a6&536870912 != 0 {
		goto v
	}
	a8 = m.G22
	a9 = m.Env.PyType_IsSubtype(m, F, a8)
	a = m.M
	if a9 == 0 {
		goto T
	}
v:
	ba = Fn7896(m, e, c)
	a = m.M
	aa = ba
U:
	ab = 0
	if aa < ab {
		goto a
	}
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	if ad == 0 {
		goto V
	}
	be = m.G1
	bf = m.Env.Py_EnterRecursiveCall(m, be+9520)
	a = m.M
	if bf != 0 {
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		f = ae
		goto w
	}
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg != 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+36487)
	a = m.M
	goto a
T:
	bb = Fn7897(m, e, c)
	a = m.M
	aa = bb
	goto U
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto x
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto z
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if t != 0 {
		goto X
	}
	an = m.G1
	Fn7766(m, an+36215, 396, an+1722)
	a = m.M
X:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		j = t
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		j = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	goto d
V:
	af = m.Env.PyObject_Call(m, d, ac, e)
	a = m.M
	if af == 0 {
		goto a
	}
	f = af
	goto w
}
func Fn9076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, d, I, a5, y, a6, q, J, K, a7, a8, a9, L, b, ba, bb int32
	var bc, bd, N, O, P, Q, R, S, be, z, bf, r, T, U, bg, bh int32
	var bi, V, c, bj, bk, bl, bm, W, X, Y, Z, aa, ab, bn, A, bo int32
	var s, ac, ad, bp, bq, br, ae, f, bs, bt, B, C, af, ag, ah, ai int32
	var t, p, aj, ak, al, j, am, an, ao, ap, aq, bu, D, bv, u, ar int32
	var as, bw, bx, by, at, g, bz, bA, E, F, au, av, aw, ax, ay, h int32
	var e, az, bB, k, aA, i, aB, aC, aD, aE, aF, aG, aH, bC, aI, bD int32
	var aJ, bE, bF, v, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, w, aU int32
	var G, aV, aW, aX, H, l, n, aY, aZ, x, a0, a1, a2, a3, o int32
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	I = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, y, a6)
	a = m.M
	if q == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		b = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	b = q
h:
	ba = m.G11
	if b == ba {
		goto i
	}
	bb = m.G12
	if b == bb {
		goto i
	}
	bc = m.G5
	if b != bc {
		goto D
	}
i:
	bd = m.G11
	P = base.B2i32(b == bd)
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	S = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, z, bf)
	a = m.M
	if r == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
	c = r
l:
	bj = m.G11
	if c == bj {
		goto m
	}
	bk = m.G12
	if c == bk {
		goto m
	}
	bl = m.G5
	if c != bl {
		goto G
	}
m:
	bm = m.G11
	Y = base.B2i32(c == bm)
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if Y == 0 {
		goto k
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	A = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, A, bo)
	a = m.M
	if s == 0 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		f = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	f = s
o:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G28
	if bs == bt {
		goto J
	}
	t = f
	p = 0
	aj = d + 12
	ak = -2147483648
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	j = Fn8850(m, t, aj, ak)
	a = m.M
	if p == al {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if j != 0 {
		goto L
	}
	x = 654
e:
	a0 = m.G1
	Fn8860(m, a0+53049, x, a0+2241)
	a = m.M
	o = 0
a:
	m.G0 = d + 16
	return o
k:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		o = a1
		goto a
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	o = a3
	goto a
c:
	x = 653
	goto e
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto M
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, K, a8)
	a = m.M
	if a9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	L = Fn8866(m, y)
	a = m.M
	if L == 0 {
		goto c
	}
	b = L
	goto h
b:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		o = l
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
q:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aX = m.G1
	Fn8860(m, aX+53049, aU, aX+2241)
	a = m.M
	H = 0
	if G == H {
		o = H
		goto a
	}
	l = H
	n = G
	goto b
s:
	w = aS
	aU = 653
	G = aT
	goto q
D:
	N = 0
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if O < N {
		aS = b
		aT = N
		goto s
	}
	P = O
	goto E
F:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto N
	}
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, U, bh)
	a = m.M
	if bi == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	V = Fn8866(m, z)
	a = m.M
	if V == 0 {
		goto c
	}
	c = V
	goto l
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		aS = c
		aT = W
		goto s
	}
	Y = X
	goto H
I:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ad, bq)
	a = m.M
	if br != 0 {
		goto O
	}
	x = 654
	goto e
t:
	ae = Fn8866(m, A)
	a = m.M
	if ae != 0 {
		f = ae
		goto o
	}
	x = 654
	goto e
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
J:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	t = B
	p = C
	aj = d + 8
	ak = 1
	goto K
L:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[113])))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, D, bv)
	a = m.M
	if u == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	g = u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G28
	if bz == bA {
		goto S
	}
	ay = d + 12
	h = g
	e = 0
	az = -2147483648
T:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	bB = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	if k == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
V:
	i = m.Env.PyObject_Vectorcall(m, h, ay, az, k)
	a = m.M
	if e == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i != 0 {
		goto W
	}
	aH = m.G1
	Fn8860(m, aH+53049, 655, aH+2241)
	a = m.M
y:
	l = 0
	n = j
	goto b
z:
	aR = m.G1
	Fn8860(m, aR+53049, 655, aR+2241)
	a = m.M
	goto y
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto X
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	at = Fn8866(m, D)
	a = m.M
	if at == 0 {
		goto z
	}
	g = at
	goto v
S:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	ay = d + 8
	h = E
	e = F
	az = 1
	goto T
U:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if e == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aQ = m.G1
	Fn8860(m, aQ+53049, 655, aQ+2241)
	a = m.M
	goto y
W:
	bC = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[118])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aJ == 0 {
		goto aa
	}
	bE = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	v = bE
ab:
	if v != 0 {
		goto ac
	}
	w = i
	aU = 655
	G = j
	goto q
aa:
	bF = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	v = bF
	goto ab
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		l = v
		n = j
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		l = v
		n = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = v
	n = j
	goto b
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aL, b, aM, p, I, y, J, z, aN, aO, A, aP, aQ, aR, q int32
	var aS, aT, aU, B, K, r, s, L, aV, aW, aX, t, aY, aZ, a0, N int32
	var a1, e, a2, a3, C, D, O, P, Q, R, S, h, T, j, E, d int32
	var U, V, W, X, a4, Y, a5, Z, a6, a7, c, a8, a9, ba, bb, aa int32
	var ab, ac, ad, bc, ae, bd, af, be, bf, bg, bh, ag, k, ah, bi, bj int32
	var bk, bl, ai, bm, f, bn, bo, F, G, aj, ak, al, am, an, i, l int32
	var ao, ap, u, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, v int32
	var aC, n, aD, aE, aF, g, w, aG, aH, x, aI, aJ, aK, o int32
	var bp int64
	_, _, _, _ = aU, aX, a0, bk
	H = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aM = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	if l3 == H {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 58721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+88888, b+32)
	a = m.M
a:
	aK = m.G1
	Fn9206(m, aK+58694, 53, aK+2134)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		o = g
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		o = g
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = g
	goto c
k:
	aF = m.G1
	Fn9206(m, aF+58694, 56, aF+2134)
	a = m.M
	g = 0
	goto d
w:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		e = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a1
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G28
	if a2 == a3 {
		goto y
	}
	S = -2147483648
	h = 0
	T = b + 92
	j = e
z:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn9204(m, j, T, S, E)
	a = m.M
	if h == E {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d == 0 {
		goto k
	}
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto A
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
B:
	if c != 0 {
		goto C
	}
	v = 57
f:
	aC = m.G1
	Fn9206(m, aC+58694, v, aC+2134)
	a = m.M
D:
	n = 0
m:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = n
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = n
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto w
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 18630
	aV = m.G19
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, L+48262, b)
	a = m.M
	goto k
i:
	if l2 != 1 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto g
t:
	A = 0
	aP = m.G1
	aQ = Fn9333(m, l3, I, b+88, A, b+84, l2, p, aP+58721, A)
	a = m.M
	if aQ < A {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 58721
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 89434
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+88888, b+64)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = 0
	aN = m.G1
	aO = Fn9333(m, l3, I, b+88, z, b+84, l2, p, aN+58721, z)
	a = m.M
	if z <= aO {
		goto g
	}
	goto j
y:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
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
	S = 1
	h = D
	T = b + 88
	j = C
	goto z
A:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto B
C:
	a8 = m.G11
	if c == a8 {
		goto o
	}
	a9 = m.G12
	if c == a9 {
		goto o
	}
	ba = m.G5
	if c != ba {
		goto I
	}
o:
	bb = m.G11
	ab = base.B2i32(c == bb)
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ab == 0 {
		goto b
	}
	bc = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[120])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if af == 0 {
		goto K
	}
	be = m.G12
	bf = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, be)
	a = m.M
	ag = bf
L:
	if 0 <= ag {
		goto M
	}
	v = 58
	goto f
N:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aB = m.G1
	Fn9206(m, aB+58694, 57, aB+2134)
	a = m.M
	goto D
I:
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < 0 {
		goto N
	}
	ab = aa
	goto J
b:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	goto m
K:
	bg = m.G12
	bh = m.Env.PyObject_SetAttr(m, d, ae, bg)
	a = m.M
	ag = bh
	goto L
M:
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah + 38193
		bi = m.G19
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, ah+48262, b+16)
		a = m.M
		v = 59
		goto f
	}
	bl = m.G5
	if k == bl {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		f = k
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f = bm
O:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G28
	if bn == bo {
		goto P
	}
	an = b + 92
	i = 0
	l = f
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ap = 0
	u = Fn9204(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto R
	}
	v = 60
	goto f
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
T:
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
	an = b + 88
	i = G
	l = F
	ao = 2
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9217(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn9382(m)
	a = m.M
	Fn9206(m, a7+13808, f, a7+2134)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 177
	l = a0
	goto f
g:
	bx = Fn9372(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 174
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G28
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn9204(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 175
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 173
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+22475)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 174
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 13808
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+89139, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G9
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	bq = m.G22
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G21
	if am == br {
		goto r
	}
	bs = m.G20
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn9396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, q, P, B, Q, C, R, D, aP, aQ, E, S, F int32
	var T, r, aR, aS, aT, G, aU, aV, U, H, I, V, aW, W, X, J int32
	var j, k, aX, aY, aZ, a0, Y, Z, aa, c, a1, K, a2, n, ab, ac int32
	var a3, a4, a5, ad, e, a6, ae, a7, af, a8, a9, i, s, ag, ah, t int32
	var ai, aj, ak, ba, bb, d, al, am, an, bc, bd, u, ao, ap, aq, ar int32
	var as, at, be, v, au, av, aw, ax, bf, l, ay, az, aA, bg, L, w int32
	var aB, aC, aD, N, f, g, aE, aF, h, x, aG, aH, o, y, bh, bi int32
	var bj, z, aI, aJ, A, aK, aL, aM, p int32
	var bk int64
	_, _ = aT, bj
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+88888, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn9206(m, aM+74899, 261, aM+2134)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+88888, b+32)
	a = m.M
	goto e
y:
	o = j + 2
	goto b
z:
	o = j + 3
	goto b
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[127])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
l:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto B
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	i = a8
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = m.Env.PyObject_IsInstance(m, aa, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah == -1 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ah == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
G:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ak)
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
	if d != 0 {
		goto H
	}
	aC = 263
I:
	aD = m.G1
	Fn9206(m, aD+74899, aC, aD+2134)
	a = m.M
	N = 0
	if c == N {
		h = N
		goto c
	}
	f = c
	g = N
a:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		h = g
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = h
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 72 + l2<<2
	V = U
K:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if aW == 0 {
		o = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto K
	}
	J = W
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = J
	k = b + 72 + J<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		o = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto b
v:
	G = 0
	aU = m.G1
	aV = Fn9333(m, l3, P, b+56, G, b+72, l2, q, aU+74974, G)
	a = m.M
	if aV < G {
		goto e
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aP = m.G1
	aQ = Fn9333(m, l3, P, b+56, D, b+72, l2, q, aP+74974, D)
	a = m.M
	if aQ < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a0 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto L
	}
	goto h
q:
	aC = 262
	goto I
A:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto R
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ad = Fn9209(m, K)
	a = m.M
	if ad == 0 {
		goto q
	}
	e = ad
	goto l
B:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	i = a9
	goto C
r:
	if 1073741823 < L {
		f = c
		g = w
		goto a
	}
	aB = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		f = c
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = w
	goto a
S:
	aA = m.G1
	Fn9206(m, aA+74899, 264, aA+2134)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bg
	w = 0
	goto r
d:
	ay = m.G1
	Fn9206(m, ay+74899, 262, ay+2134)
	a = m.M
	az = 0
	if l != 0 {
		f = l
		g = az
		goto a
	}
	h = az
	goto c
s:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bf
	goto d
E:
	if 1073741823 < t {
		l = c
		goto d
	}
	aw = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		l = c
		goto d
	}
	ax = i
	goto s
D:
	if 1073741823 < s {
		l = c
		goto d
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ax = e
		goto s
	}
	l = c
	goto d
F:
	be = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
T:
	if c != 0 {
		f = c
		g = v
		goto a
	}
	h = v
	goto c
H:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(as <= 1073741823) {
		f = c
		g = d
		goto a
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = at
	w = d
	goto r
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, x, aP, n, O, y, P, z, Q, A, R, B, S, C, aQ int32
	var aR, D, T, E, U, F, V, G, W, o, aS, aT, aU, H, aV, aW int32
	var X, Y, I, Z, J, aX, aa, ab, K, e, f, aY, aZ, a0, a1, ac int32
	var ad, h, i, j, d, a2, a3, a4, ae, af, ag, p, L, a5, a6, a7 int32
	var ah, ai, a8, a9, c, aj, ak, al, ba, bb, q, am, N, an, ao, ap int32
	var aq, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, r, aC, aD int32
	var k, s, bc, bd, be, t, aE, aF, u, aG, aH, v, aI, aJ, w, aK int32
	var aL, aM, l int32
	var aN, bf, bg int64
	_, _ = aU, be
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	x = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bf = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+88888, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aM = m.G1
	Fn9206(m, aM+66329, 294, aM+2134)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+88888, b+32)
	a = m.M
	goto b
z:
	k = f + 2
	goto a
A:
	k = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto B
	}
	a2 = m.G1
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+36336)
	a = m.M
q:
	av = m.G1
	Fn9206(m, av+66329, 295, av+2134)
	a = m.M
	g = 0
r:
	if j == 0 {
		goto i
	}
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
	if i == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		l = g
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		l = g
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = g
	goto d
s:
	X = 0
	Y = (X - l2) & 3
	if Y == X {
		K = l2
		goto C
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
D:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		k = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto D
	}
	K = aa
C:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
E:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY == 0 {
		k = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aZ != 0 {
		goto F
	}
	k = f + 1
	goto a
w:
	H = 0
	aV = m.G1
	aW = Fn9333(m, l3, O, b+64, H, b+96, l2, n, aV+68419, H)
	a = m.M
	if aW < H {
		goto b
	}
	goto s
m:
	if l2 != 4 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 0
	aQ = m.G1
	aR = Fn9333(m, l3, O, b+64, C, b+96, l2, n, aQ+68419, C)
	a = m.M
	if aR < C {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto o
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto p
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a1 == 0 {
		goto A
	}
	ac = 4
	ad = f + ac
	if ad != ac {
		e = e + 16
		f = ad
		goto E
	}
	goto e
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[135])))
	if L != a5 {
		goto P
	}
	ah = 24
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(p+ah)))
	if ai == 0 {
		goto t
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, af, -2147483646, 0)
	a = m.M
	c = a8
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if c == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto l
	}
	N = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		ao = N
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an
T:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if q == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		g = as
		goto r
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	g = au
	goto r
t:
	a9 = m.Env.PyObject_VectorcallDict(m, p, af, int32(-2147483646), int32(0))
	a = m.M
	c = a9
	goto R
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if a6&8 == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ah = a7
	goto Q
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aS, b, L, x, y, N, z, O, A, P, B, aT, aU, Q, aV int32
	var R, aW, S, n, aX, C, aY, o, T, D, E, U, F, V, aZ, W int32
	var a0, X, f, a1, Y, Z, a2, a3, a4, g, a5, aa, a6, G, a7, ab int32
	var a8, a9, c, ac, ad, ba, H, bb, h, ae, af, bc, bd, be, ag, d int32
	var bf, bg, I, J, ah, ai, aj, ak, i, e, al, am, an, j, ao, ap int32
	var aq, ar, bh, bi, as, at, au, av, aw, ax, ay, az, K, aA, aB, aC int32
	var aD, k, p, aE, aF, q, aG, aH, r, aI, aJ, aK, s, bj, bk, bl int32
	var t, aL, aM, u, aN, aO, v, aP, aQ, aR, l int32
	var bm, bn int64
	_, _, _ = a1, a4, bl
	w = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == w {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 18628
	a1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	Y = f + 4318
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto B
	}
	Z = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, f+88888, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aR = m.G1
	Fn9206(m, aR+8736, 356, aR+2134)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+88888, b+32)
	a = m.M
	goto e
b:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto D
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, G, aa)
	a = m.M
	c = a8
E:
	if c == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
F:
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[126])))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if h == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	d = h
q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G28
	if bf == bg {
		goto H
	}
	i = d
	e = 0
	al = b + 68
	am = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	an = 0
	j = Fn9204(m, i, al, am, an)
	a = m.M
	if e == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	as = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483645), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if as == 0 {
		goto a
	}
	k = as
J:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		l = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		l = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto d
l:
	switch l2 + -2 {
	case 0:
		D = w
		goto v
	case 1:
		goto K
	default:
		goto y
	}
m:
	B = 0
	aT = m.G1
	aU = Fn9333(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aT+8899, B)
	a = m.M
	if aU < B {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		n = Q
		goto L
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto M
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
M:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	n = S
L:
	if 1 < uint32(l2) {
		g = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aX == 0 {
		aK = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		g = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aY == 0 {
		aK = C
		goto p
	}
	g = n
	goto b
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto n
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto o
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		g = D
		goto b
	}
	aZ = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < W {
		goto S
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	g = X
	goto b
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	D = o
	goto v
z:
	Y = f + 5029
	goto A
B:
	Z = 2
	goto C
D:
	a9 = m.Env.PyObject_GetAttr(m, G, aa)
	a = m.M
	c = a9
	goto E
a:
	aD = m.G1
	Fn9206(m, aD+8736, 357, aD+2134)
	a = m.M
	k = 0
	goto J
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aB = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA
U:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto V
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, af, bd)
	a = m.M
	if be == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ag = Fn9209(m, H)
	a = m.M
	if ag == 0 {
		goto i
	}
	d = ag
	goto q
H:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
W:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	i = I
	e = J
	al = b + 64
	am = 2
	goto I
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9217(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn9382(m)
	a = m.M
	Fn9206(m, a7+13808, f, a7+2134)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 370
	l = a0
	goto f
g:
	bx = Fn9372(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 367
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = by
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G28
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn9204(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 368
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 366
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+22475)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 367
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 13808
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+89139, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G9
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	bq = m.G22
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G21
	if am == br {
		goto r
	}
	bs = m.G20
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, q, P, B, Q, C, R, D, aP, aQ, E, S, F int32
	var T, r, aR, aS, aT, G, aU, aV, U, H, I, V, aW, W, X, J int32
	var j, k, aX, aY, aZ, a0, Y, Z, aa, c, a1, K, a2, n, ab, ac int32
	var a3, a4, a5, ad, e, a6, ae, a7, af, a8, a9, i, s, ag, ah, t int32
	var ai, aj, ak, ba, bb, d, al, am, an, bc, bd, u, ao, ap, aq, ar int32
	var as, at, be, v, au, av, aw, ax, bf, l, ay, az, aA, bg, L, w int32
	var aB, aC, aD, N, f, g, aE, aF, h, x, aG, aH, o, y, bh, bi int32
	var bj, z, aI, aJ, A, aK, aL, aM, p int32
	var bk int64
	_, _ = aT, bj
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+88888, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn9206(m, aM+74866, 426, aM+2134)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+88888, b+32)
	a = m.M
	goto e
y:
	o = j + 2
	goto b
z:
	o = j + 3
	goto b
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[127])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
l:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto B
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	i = a8
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = m.Env.PyObject_IsInstance(m, aa, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah == -1 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ah == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
G:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ak)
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
	if d != 0 {
		goto H
	}
	aC = 428
I:
	aD = m.G1
	Fn9206(m, aD+74866, aC, aD+2134)
	a = m.M
	N = 0
	if c == N {
		h = N
		goto c
	}
	f = c
	g = N
a:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		h = g
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = h
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 72 + l2<<2
	V = U
K:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if aW == 0 {
		o = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto K
	}
	J = W
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = J
	k = b + 72 + J<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		o = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto b
v:
	G = 0
	aU = m.G1
	aV = Fn9333(m, l3, P, b+56, G, b+72, l2, q, aU+74974, G)
	a = m.M
	if aV < G {
		goto e
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aP = m.G1
	aQ = Fn9333(m, l3, P, b+56, D, b+72, l2, q, aP+74974, D)
	a = m.M
	if aQ < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a0 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto L
	}
	goto h
q:
	aC = 427
	goto I
A:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto R
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ad = Fn9209(m, K)
	a = m.M
	if ad == 0 {
		goto q
	}
	e = ad
	goto l
B:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	i = a9
	goto C
r:
	if 1073741823 < L {
		f = c
		g = w
		goto a
	}
	aB = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		f = c
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = w
	goto a
S:
	aA = m.G1
	Fn9206(m, aA+74866, 429, aA+2134)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bg
	w = 0
	goto r
d:
	ay = m.G1
	Fn9206(m, ay+74866, 427, ay+2134)
	a = m.M
	az = 0
	if l != 0 {
		f = l
		g = az
		goto a
	}
	h = az
	goto c
s:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bf
	goto d
E:
	if 1073741823 < t {
		l = c
		goto d
	}
	aw = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		l = c
		goto d
	}
	ax = i
	goto s
D:
	if 1073741823 < s {
		l = c
		goto d
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ax = e
		goto s
	}
	l = c
	goto d
F:
	be = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
T:
	if c != 0 {
		f = c
		g = v
		goto a
	}
	h = v
	goto c
H:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(as <= 1073741823) {
		f = c
		g = d
		goto a
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = at
	w = d
	goto r
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, d, f, a8, a9, R, ba, bb, bc, bd, E, be, l, bf, bg, bh int32
	var bi, S, T, U, bj, F, bk, q, V, W, bl, bm, bn, X, Y, Z int32
	var aa, h, bo, ab, bp, ac, bq, br, i, ad, ae, bs, bt, G, H, af int32
	var ag, ah, ai, r, n, aj, ak, bu, b, al, am, an, ao, x, ap, bv int32
	var bw, aq, ar, y, as, bx, at, I, au, av, s, by, bz, bA, bB, aw int32
	var ax, bC, bD, bE, z, ay, J, az, aA, aB, K, t, u, aC, aD, e int32
	var aE, aF, bF, L, g, k, bG, bH, aG, aH, aI, aJ, aK, v, w, A int32
	var aL, aM, N, aN, aO, O, aP, bI, aQ, B, aR, aS, aT, aU, o, p int32
	var aV, aW, aX, aY, aZ, bJ, a0, a1, bK, bL, bM, j, C, a2, a3, a4 int32
	var a5, c, P, bN, a6, D, Q int32
	_, _, _ = bB, bE, bM
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		Q = 0
	}
j:
	m.G0 = d + 48
	return Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9496(m, l0)
	a = m.M
	Q = D
	goto j
a:
	P = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bN == P {
		D = P
		goto b
	}
	a6 = m.G1
	Fn9634(m)
	a = m.M
	Fn9467(m, a6+7920, c, a6+2593)
	a = m.M
	D = P
	goto b
k:
	bf = m.G11
	if l == bf {
		goto l
	}
	bg = m.G12
	if l == bg {
		goto l
	}
	bh = m.G5
	if l != bh {
		goto B
	}
l:
	bi = m.G11
	T = base.B2i32(l == bi)
C:
	if T == 0 {
		goto D
	}
	U = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, F, bk)
	a = m.M
	if q == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		h = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	h = q
m:
	bo = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[143])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ac == 0 {
		goto F
	}
	bq = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, ab)
	a = m.M
	i = bq
G:
	if i != 0 {
		goto H
	}
	o = 0
	p = h
f:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		j = o
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		j = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = o
c:
	C = 222
	if j == 0 {
		c = C
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		c = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = C
	goto a
A:
	if l2 != 0 {
		goto I
	}
	c = 223
	goto a
z:
	a9 = m.G5
	if l2 == a9 {
		goto J
	}
	R = 217
	if l2 == 0 {
		c = R
		goto a
	}
	ba = m.G1
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+22475)
	a = m.M
	c = R
	goto a
J:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = m.Env.PyMemoryView_FromObject(m, bd)
	a = m.M
	if E == 0 {
		c = 220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	l = E
	goto k
I:
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = be
	goto k
B:
	S = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= S {
		T = S
		goto C
	}
	c = 221
	goto a
D:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		D = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	D = aa
	goto b
E:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto n
	}
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, W, bm)
	a = m.M
	if bn != 0 {
		goto K
	}
	c = 222
	goto a
n:
	X = Fn9486(m, F)
	a = m.M
	if X != 0 {
		h = X
		goto m
	}
	c = 222
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	br = m.Env.PyObject_GetAttr(m, h, ab)
	a = m.M
	i = br
	goto G
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		c = x
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = x
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bJ = Fn9628(m)
	a = m.M
	if bJ != 0 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	a0 = m.G1
	if g != 0 {
		goto L
	}
	a1 = 18628
M:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a0 + a1
	bK = m.G38
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, a0+37992, d+32)
	a = m.M
	j = g
	goto c
H:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = m.G28
	if bs == bt {
		goto N
	}
	r = i
	n = 0
	aj = -2147483647
	ak = d + 44
O:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bu
	b = Fn9476(m, r, ak, aj)
	a = m.M
	if n == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	x = 222
	if b == 0 {
		c = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G21
	if ap == bv {
		goto P
	}
	bw = m.G20
	if ap != bw {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 2 {
		s = aq
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		at = ar
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = bx
R:
	I = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if au <= 1073741823 {
		aA = y
		aB = au
		K = I
		goto t
	}
	t = y
	u = I
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		v = t
		w = u
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD == 0 {
		aI = t
		aJ = u
		aK = b
		goto v
	}
	v = t
	w = u
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	if A == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		aQ = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = bI
S:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = aQ
	goto j
N:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	r = G
	n = H
	aj = 2
	ak = d + 40
	goto O
V:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		o = g
		p = e
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		o = g
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = g
	p = e
	goto f
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	v = aI
	w = aJ
	goto e
Q:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g != 0 {
		goto W
	}
	aX = 0
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	t = aA
	u = K
	goto u
X:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
Y:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= az {
		t = z
		u = J
		goto u
	}
	aA = z
	aB = az
	K = J
	goto t
s:
	if s < 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	by = m.G1
	bz = m.G38
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, by+88972, d)
	a = m.M
	goto d
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 2 {
		goto X
	}
	s = av
	goto s
Z:
	if s < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	aw = m.G1
	if s == 1 {
		goto aa
	}
	ax = 18628
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw + ax
	bC = m.G38
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aw+37992, d+16)
	a = m.M
	goto d
aa:
	ax = 89434
	goto ab
W:
	k = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		aX = 1
		goto o
	}
	bG = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bH = Fn9627(m, bG, 2)
	a = m.M
	if bH < 0 {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		v = g
		w = k
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		v = g
		w = k
		goto e
	}
	aI = g
	aJ = k
	aK = e
	goto v
L:
	a1 = 89434
	goto M
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, H, aL, s, I, y, J, z, K, aM, aN, A, L, B, N int32
	var t, aO, aP, aQ, aR, aS, O, C, D, P, aT, Q, R, E, i, j int32
	var aU, aV, aW, aX, S, aY, T, k, c, aZ, U, a0, a1, l, V, W int32
	var a2, X, Y, a3, a4, f, Z, aa, p, a5, ab, a6, ac, a7, a8, d int32
	var ad, a9, ba, ae, n, af, F, ag, ah, ai, u, aj, ak, al, am, bb int32
	var an, bc, ao, bd, be, e, ap, aq, bf, bg, ar, as, G, at, au, av int32
	var o, aw, ax, ay, az, g, aA, h, aB, aC, aD, aE, q, v, bh, bi int32
	var bj, w, aF, aG, x, aH, aI, aJ, r int32
	var bk int64
	_, _ = aQ, bj
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bk = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 11984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aJ = m.G1
	Fn9467(m, aJ+11961, 771, aJ+2593)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 11984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+88888, b+32)
	a = m.M
	goto c
w:
	q = i + 2
	goto b
x:
	q = i + 3
	goto b
f:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if U == 0 {
		goto y
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	l = a0
z:
	if l != 0 {
		goto A
	}
	g = 772
a:
	aA = m.G1
	Fn9467(m, aA+11961, g, aA+2593)
	a = m.M
	h = 0
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		r = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		r = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto B
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
C:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		q = C
		goto b
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto C
	}
	E = Q
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
D:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		q = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto E
	}
	q = i + 1
	goto b
t:
	aR = m.G1
	aS = Fn9620(m, l3, I, b+56, b+72, l2, s, aR+11984)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn9620(m, l3, I, b+56, b+72, l2, s, aM+11984)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
E:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto x
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto D
	}
	goto f
y:
	a1 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	l = a1
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	if l != a2 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
K:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	p = 773
	if f == 0 {
		g = p
		goto a
	}
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[146])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto L
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = a7
M:
	if d != 0 {
		goto N
	}
	o = 0
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if o == 0 {
		g = p
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		g = p
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		g = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto a
J:
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ao == 0 {
		goto O
	}
	bd = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bd
P:
	ap = 774
	if e == 0 {
		g = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		au = G
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto i
	}
	au = at
R:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ar != 0 {
		h = ar
		goto g
	}
	g = ap
	goto a
L:
	a8 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = a8
	goto M
N:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ae = 0
	n = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ah = F
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
T:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if n == 0 {
		o = ae
		goto q
	}
	u = Fn9667(m, f, n, 0)
	a = m.M
	if u == 0 {
		o = n
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		h = u
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		h = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = u
	goto g
O:
	be = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = be
	goto P
}
