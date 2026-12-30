//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p109"
	"unsafe"
)

func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aI, b, aJ, y, z, H, A, aK, aL, i, u, aM, aN, aO, v int32
	var I, c, aP, aQ, aR, aS, w, aT, aU, aV, J, K, L, N, O, P int32
	var aW, Q, aX, R, aY, aZ, j, S, T, U, a0, a1, V, B, C, D int32
	var W, X, Y, Z, aa, a2, ab, a3, ac, a4, a5, e, r, E, ad, a6 int32
	var ae, a7, af, a8, a9, d, ag, ba, bb, k, F, ah, ai, aj, bc, bd int32
	var be, bf, bg, bh, bi, bj, ak, al, bk, l, f, am, an, ao, ap, aq int32
	var ar, bl, bm, bn, bo, g, as, at, au, av, bp, aw, ax, ay, az, aA int32
	var aB, bq, br, s, aC, n, o, p, q, aD, h, x, aE, aF, t int32
	var bs, bt, bu, aG, aH int64
	var bv float64
	_, _ = aO, aV
	G = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == G {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+98279, b)
	a = m.M
a:
	O = m.G1
	Fn393(m, O+43386, 2965, O+1936)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		t = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = h
	goto e
b:
	Fn373(m, o)
	a = m.M
	Fn373(m, n)
	a = m.M
	Fn373(m, q)
	a = m.M
	aD = m.G1
	Fn393(m, aD+43386, p, aD+1936)
	a = m.M
	h = 0
	goto c
w:
	a2 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ac == 0 {
		goto x
	}
	a4 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = a4
y:
	r = 2969
	E = 0
	if e != 0 {
		goto z
	}
	ad = 0
	n = ad
	o = ad
	p = r
	q = E
	goto b
j:
	Y = m.G31
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		h = Y
		goto c
	}
	aa = m.G31
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	h = aa
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if V == 0 {
		goto w
	}
	goto j
f:
	n = B
	o = C
	p = D
	q = 0
	goto b
l:
	if P == 0 {
		goto j
	}
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto B
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	j = aY
C:
	S = 2967
	if j != 0 {
		goto D
	}
	T = 0
	B = T
	C = T
	D = S
	goto f
E:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L <= N {
		P = N
		goto l
	}
	B = 0
	C = L
	D = 2967
	goto f
F:
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	aP = m.G31
	if c == aP {
		goto m
	}
	aQ = m.G30
	if c == aQ {
		goto m
	}
	aR = m.G5
	if c != aR {
		goto E
	}
m:
	aS = m.G31
	P = base.B2i32(c == aS)
	goto l
h:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
i:
	A = 0
	aK = m.G1
	aL = Fn529(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, aK+43405, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < A {
		goto F
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 43405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+98279, b+32)
	a = m.M
	goto a
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto i
B:
	aZ = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	j = aZ
	goto C
D:
	U = 0
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[2])))
	V = Fn407(m, j, a1)
	a = m.M
	if U <= V {
		goto A
	}
	B = U
	C = j
	D = S
	goto f
x:
	a5 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = a5
	goto y
z:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto I
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a8
J:
	if d != 0 {
		goto K
	}
	n = 0
	o = e
	p = r
	q = E
	goto b
I:
	a9 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a9
	goto J
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G36
	bb = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if ag != ba {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&1 == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		f = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	f = k
n:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = bl
q:
	if g != 0 {
		goto N
	}
	n = 0
	o = e
	p = r
	q = f
	goto b
d:
	if l == 0 {
		n = d
		o = e
		p = r
		q = E
		goto b
	}
	f = l
	goto n
O:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai != 0 {
		goto P
	}
	al = ak
Q:
	bk = m.Env.PyLong_FromLong(m, al+-1)
	a = m.M
	l = bk
	goto d
L:
	bh = m.G35
	if ag != bh {
		goto R
	}
	bv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bv, float64(-1)))
	a = m.M
	l = bi
	goto d
M:
	ai = F & 2
	aj = int32(uint32(F) >> 3)
	if aj == 1 {
		goto O
	}
	if aj != 2 {
		goto S
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aG = bt<<30 | bu
	if ai != 0 {
		goto T
	}
	aH = aG
U:
	bc = m.Env.PyLong_FromLongLong(m, aH+-1)
	a = m.M
	l = bc
	goto d
S:
	bd = m.G36
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	l = bg
	goto d
T:
	aH = 0 - aG
	goto U
R:
	bj = m.Env.PyNumber_Add(m, k, d)
	a = m.M
	l = bj
	goto d
P:
	al = 0 - ak
	goto Q
p:
	if ap == 0 {
		goto V
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bm != 0 {
		bn = Fn539(m, e, f)
		a = m.M
		g = bn
		goto q
	}
V:
	bo = Fn540(m, e, f)
	a = m.M
	g = bo
	goto q
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bp = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	if g != aw {
		goto W
	}
	az = 0
X:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bq = m.G31
	br = m.G30
	if az != 0 {
		goto Y
	}
	s = bq
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
	h = s
	goto c
W:
	ax = 0
	ay = m.Env.PyUnicode_Contains(m, aw, g)
	a = m.M
	if !(ax <= ay) {
		n = g
		o = 0
		p = r
		q = ax
		goto b
	}
	az = base.B2i32(ay != 1)
	goto X
Y:
	s = br
	goto Z
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, R, aO, s, S, E, T, F, U, aP, aQ, G, V, H, W int32
	var t, aR, aS, aT, aU, aV, X, I, J, Y, aW, Z, aa, K, f, g int32
	var aX, aY, aZ, a0, ab, h, l, ac, a1, a2, ad, ae, u, a3, af, ag int32
	var c, L, d, e, a4, a5, ah, a6, N, ai, O, aj, P, ak, Q, al int32
	var am, a7, a8, a9, an, ao, ap, aq, ar, i, v, as, at, au, ba, bb int32
	var w, av, aw, ax, ay, n, o, p, az, aA, x, y, aB, j, k, aC int32
	var aD, z, aE, aF, A, aG, aH, q, B, bc, bd, be, C, aI, aJ, D int32
	var aK, aL, aM, r int32
	var bf int64
	_, _ = aT, be
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bf = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	S = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+98279, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aM = m.G1
	Fn941(m, aM+59687, 70, aM+825)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 59707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+98279, b+32)
	a = m.M
	goto b
y:
	q = f + 2
	goto a
z:
	q = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = m.G20
	if ac == a1 {
		goto A
	}
	a2 = m.G21
	if ac != a2 {
		goto B
	}
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		ae = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	ae = 0
C:
	ag = 0
	c = l
	L = ae
D:
	d = 0
	e = ag
h:
	if L != 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G20
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != a5 {
		goto F
	}
	if ah <= e {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a6+e<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		P = N
		ak = ai
		goto o
	}
	Q = N
p:
	i = Q
	v = e + 1
G:
	if d == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if w != 0 {
		goto I
	}
	n = i
	o = 72
	p = c
r:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		x = n
		y = o
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		x = n
		y = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	x = n
	y = o
j:
	aB = m.G1
	Fn941(m, aB+59687, y, aB+825)
	a = m.M
	j = x
	k = 0
s:
	if j == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		r = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		r = k
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = k
	goto d
t:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 72 + l2<<2
	Y = X
K:
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if aW == 0 {
		q = I
		goto a
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = K
	g = b + 72 + K<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		q = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto M
	}
	q = f + 1
	goto a
v:
	aU = m.G1
	aV = Fn1073(m, l3, S, b+56, b+72, l2, s, aU+59707)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aP = m.G1
	aQ = Fn1073(m, l3, S, b+56, b+72, l2, s, aP+59707)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto n
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto z
	}
	ab = f + 4
	if ab != 2 {
		f = ab
		g = g + 16
		goto L
	}
	goto e
B:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		x = 0
		y = 71
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	if af != 0 {
		ag = -1
		c = u
		L = af
		goto D
	}
	n = 0
	o = 71
	p = u
	goto r
f:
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
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = d
		k = ap
		goto s
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = d
	k = ar
	goto s
E:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if al != 0 {
		i = al
		v = e
		goto G
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto f
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn963(m, am, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	n = d
	o = 71
	p = c
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto p
F:
	if ah <= e {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto p
	}
	P = O
	ak = aj
	goto o
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
I:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		d = i
		e = v
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		d = i
		e = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = i
	e = v
	goto h
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, o, K, y, L, z, N, aK, aL, A, O, B, P int32
	var p, aM, aN, aO, aP, aQ, Q, C, D, R, aR, S, T, E, g, h int32
	var aS, aT, aU, aV, U, aW, V, F, q, aX, W, aY, aZ, c, X, Y int32
	var r, Z, a0, aa, ab, d, a1, a2, ac, ad, ae, af, e, ag, a3, i int32
	var a4, a5, a6, a7, a8, j, ah, ai, a9, ba, aj, ak, al, am, an, ao int32
	var ap, k, aq, ar, as, at, G, au, av, aw, ax, H, ay, s, t, az int32
	var aA, f, u, aB, aC, l, v, bb, bc, bd, w, aD, aE, x, aF, aG int32
	var aH, n int32
	var be, I int64
	_, _, _ = aO, a1, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn941(m, aH+14129, 103, aH+825)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+98279, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto x
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	c = aY
y:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
z:
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	if Z < 1 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a0 != 28 {
		goto l
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+779428+ab<<2)+1180))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	a1 = m.Env.PyObject_Init(m, d, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
B:
	a3 = m.G2
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	j = Fn1082(m, a4, a3+429, a5, e, a6, a7, a8)
	a = m.M
	if j == 0 {
		k = e
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	s = q
	t = aj
C:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = t
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = f
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
E:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto E
	}
	E = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto G
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn1073(m, l3, K, b+56, b+72, l2, o, aP+14149)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn1073(m, l3, K, b+56, b+72, l2, o, aK+14149)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
G:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto F
	}
	goto f
x:
	aZ = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	c = aZ
	goto y
a:
	ax = m.G1
	Fn941(m, ax+14129, 104, ax+825)
	a = m.M
	H = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == H {
		f = H
		goto i
	}
	s = ay
	t = H
	goto C
h:
	aq = m.G1
	Fn941(m, aq+27737, 104, aq+825)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	G = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		av = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ac = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ac != 0 {
		e = ac
		goto A
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto h
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto h
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, o, K, y, L, z, N, aK, aL, A, O, B, P int32
	var p, aM, aN, aO, aP, aQ, Q, C, D, R, aR, S, T, E, g, h int32
	var aS, aT, aU, aV, U, aW, V, F, q, aX, W, aY, aZ, c, X, Y int32
	var r, Z, a0, aa, ab, d, a1, a2, ac, ad, ae, af, e, ag, a3, i int32
	var a4, a5, a6, a7, a8, j, ah, ai, a9, ba, aj, ak, al, am, an, ao int32
	var ap, k, aq, ar, as, at, G, au, av, aw, ax, H, ay, s, t, az int32
	var aA, f, u, aB, aC, l, v, bb, bc, bd, w, aD, aE, x, aF, aG int32
	var aH, n int32
	var be, I int64
	_, _, _ = aO, a1, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn941(m, aH+13690, 110, aH+825)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+98279, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto x
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	c = aY
y:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
z:
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	if Z < 1 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a0 != 28 {
		goto l
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+779428+ab<<2)+1216))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	a1 = m.Env.PyObject_Init(m, d, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
B:
	a3 = m.G2
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	j = Fn1082(m, a4, a3+430, a5, e, a6, a7, a8)
	a = m.M
	if j == 0 {
		k = e
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	s = q
	t = aj
C:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = t
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = f
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
E:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto E
	}
	E = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto G
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn1073(m, l3, K, b+56, b+72, l2, o, aP+13710)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn1073(m, l3, K, b+56, b+72, l2, o, aK+13710)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
G:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto F
	}
	goto f
x:
	aZ = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	c = aZ
	goto y
a:
	ax = m.G1
	Fn941(m, ax+13690, 111, ax+825)
	a = m.M
	H = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == H {
		f = H
		goto i
	}
	s = ay
	t = H
	goto C
h:
	aq = m.G1
	Fn941(m, aq+27698, 111, aq+825)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	G = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		av = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ac = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ac != 0 {
		e = ac
		goto A
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto h
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto h
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, aI, C, D, N, E, aJ, aK, j, q, aL, aM, aN, r int32
	var O, e, aO, P, aP, Q, aQ, s, aR, aS, aT, R, S, aU, c, T int32
	var F, aV, U, V, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, t int32
	var a7, u, G, W, g, X, a8, a9, ba, Y, f, Z, aa, bb, ab, bc int32
	var ac, bd, be, d, ad, ae, bf, bg, k, H, af, ag, ah, bh, bi, bj int32
	var bk, bl, bm, bn, bo, ai, aj, bp, l, i, ak, al, bq, am, br, an int32
	var bs, bt, ao, ap, aq, ar, as, v, w, at, au, x, y, z, av, aw int32
	var ax, ay, az, o, n, aA, I, bu, J, A, K, aB, h, B, aC, aD int32
	var aE, p int32
	var bv, bw, bx, aF, aG int64
	var by float64
	_, _ = aN, aT
	L = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aI = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == L {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+98279, b)
	a = m.M
a:
	aE = m.G1
	Fn1375(m, aE+65935, 719, aE+2201)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
j:
	if c != 0 {
		goto w
	}
	T = m.G1
	Fn1375(m, T+65935, 720, T+2201)
	a = m.M
	h = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		p = h
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		p = h
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = h
	goto d
x:
	aU = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aU
	goto j
y:
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	aO = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if Q == 0 {
		goto x
	}
	aQ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aQ
	goto j
h:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto f
i:
	E = 0
	aJ = m.G1
	aK = Fn1500(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aJ+65966, E)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < E {
		goto y
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 65966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+98279, b+32)
	a = m.M
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto i
w:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G17
	if F != aV {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto C
	}
	g = c
g:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = Fn1549(m, b+64, 3, ba+23, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if f != 0 {
		goto D
	}
	v = 720
	w = g
E:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		o = v
		n = f
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au == 0 {
		ax = v
		ay = w
		az = f
		goto k
	}
	o = v
	n = f
e:
	aA = m.G1
	Fn1375(m, aA+65935, o, aA+2201)
	a = m.M
	if n != 0 {
		I = n
		goto l
	}
	h = 0
	goto b
m:
	if 1073741823 < J {
		h = A
		goto b
	}
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	if aB != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = A
	goto b
l:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	J = bu
	A = 0
	K = I
	goto m
k:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = ax
	n = az
	goto e
n:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		o = x
		n = z
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		o = x
		n = z
		goto e
	}
	ax = x
	ay = y
	az = z
	goto k
o:
	if 1073741823 < G {
		g = u
		goto g
	}
	W = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		g = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto g
B:
	aW = m.G36
	if F != aW {
		goto F
	}
	aX = m.G36
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aZ
p:
	if t != 0 {
		goto G
	}
	x = 720
	y = c
	z = 0
	goto n
C:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	u = c
	G = V
	goto o
F:
	a0 = m.G35
	if F == a0 {
		a1 = m.G35
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = a3
		goto p
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[25])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	t = a6
	goto p
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	G = a7
	goto o
D:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bb = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ac == 0 {
		goto H
	}
	bd = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	d = bd
I:
	if d != 0 {
		goto J
	}
	ad = m.G1
	Fn1375(m, ad+65935, 721, ad+2201)
	a = m.M
	I = f
	goto l
H:
	be = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	d = be
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G36
	bg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	if ae != bf {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&1 == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		i = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	i = k
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bq = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if an == 0 {
		goto M
	}
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, e, am, i)
	a = m.M
	ao = bs
N:
	if 0 <= ao {
		goto O
	}
	v = 721
	w = i
	goto E
c:
	if l != 0 {
		i = l
		goto r
	}
	x = 721
	y = d
	z = f
	goto n
P:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		goto Q
	}
	aj = ai
R:
	bp = m.Env.PyLong_FromLong(m, aj+1)
	a = m.M
	l = bp
	goto c
K:
	bm = m.G35
	if ae != bm {
		goto S
	}
	by = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = m.Env.PyFloat_FromDouble(m, base.F64_add(by, float64(1)))
	a = m.M
	l = bn
	goto c
L:
	ag = H & 2
	ah = int32(uint32(H) >> 3)
	if ah == 1 {
		goto P
	}
	if ah != 2 {
		goto T
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aF = bw<<30 | bx
	if ag != 0 {
		goto U
	}
	aG = aF
V:
	bh = m.Env.PyLong_FromLongLong(m, aG+1)
	a = m.M
	l = bh
	goto c
T:
	bi = m.G36
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	l = bl
	goto c
U:
	aG = 0 - aF
	goto V
S:
	bo = m.Env.PyNumber_InPlaceAdd(m, d, k)
	a = m.M
	l = bo
	goto c
Q:
	aj = 0 - ai
	goto R
M:
	bt = m.Env.PyObject_SetAttr(m, e, am, i)
	a = m.M
	ao = bt
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ar <= 1073741823) {
		h = f
		goto b
	}
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	J = as
	A = f
	K = f
	goto m
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+98279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn1958(m, W+69179, 232, W+1003)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+98279, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn1968(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn2007(m, e, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn1958(m, N+69179, 233, N+1003)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn2256(m, l3, A, b+56, t, b+72, l2, g, ae+69317, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn2256(m, l3, A, b+56, q, b+72, l2, g, Z+69317, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aL, b, aM, y, z, K, A, aN, aO, h, r, aP, aQ, aR, s int32
	var L, g, N, O, aS, aT, d, P, Q, R, aU, aV, aW, aX, t, aY int32
	var aZ, a0, S, T, U, V, W, X, B, a1, a2, Y, a3, a4, k, C int32
	var Z, aa, ab, ac, a5, D, a6, l, ad, ae, a7, a8, a9, af, ag, ah int32
	var ai, e, ba, aj, bb, ak, bc, bd, f, u, al, be, bf, E, F, am int32
	var an, ao, ap, n, aq, i, ar, G, o, as, at, au, av, aw, ax, bg int32
	var H, bh, bi, ay, bj, bk, p, I, az, aA, aB, aC, aD, aE, aF, aG int32
	var v, w, c, aH, j, x, aI, aJ, aK, q int32
	var bl int64
	_, _ = aR, a0
	J = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aM = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == J {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 53278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+98279, b)
	a = m.M
b:
	aK = m.G1
	Fn1958(m, aK+53244, 634, aK+1003)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = j
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		q = j
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = j
	goto c
a:
	aH = m.G1
	Fn1958(m, aH+53244, c, aH+1003)
	a = m.M
	j = 0
	goto e
d:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
f:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ak == 0 {
		goto v
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	f = bc
w:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto x
	}
	if 1073741823 < u {
		goto k
	}
	al = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G43
	if be == bf {
		goto y
	}
	n = f
	aq = b + 60
	i = 0
	ar = -2147483648
z:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn1968(m, n, aq, ar, G)
	a = m.M
	if i == G {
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
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	c = 637
	goto a
B:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		c = R
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = 635
	if ah == 0 {
		v = ai
		w = d
		goto d
	}
	c = ai
	goto a
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if V == 0 {
		goto C
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Y = 636
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = Fn1968(m, a4, b+60, -2147483647, B)
	a = m.M
	if k == B {
		c = Y
		goto a
	}
	C = 0
	Fn2007(m, k, C, C, C)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		c = Y
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	ab = 636
	if aa == 0 {
		v = ab
		w = k
		goto d
	}
	c = ab
	goto a
D:
	U = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if U < 0 {
		goto B
	}
	V = U
	goto m
E:
	if h == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
F:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	R = 635
	if d == 0 {
		c = R
		goto a
	}
	aU = m.G31
	if d == aU {
		goto p
	}
	aV = m.G30
	if d == aV {
		goto p
	}
	aW = m.G5
	if d != aW {
		goto D
	}
p:
	aX = m.G31
	V = base.B2i32(d == aX)
	goto m
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	g = s
	goto h
j:
	A = 0
	aN = m.G1
	aO = Fn2256(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+53278, A)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < A {
		goto E
	}
	if l2 != 0 {
		g = h
		goto h
	}
	if h != 0 {
		g = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 53278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+98279, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
C:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, D, a6)
	a = m.M
	if l == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
	goto f
I:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 != 0 {
		goto J
	}
	c = 637
	goto a
q:
	af = Fn1978(m, D)
	a = m.M
	if af != 0 {
		e = af
		goto f
	}
	c = 637
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
v:
	bd = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	f = bd
	goto w
x:
	if u <= 1073741823 {
		goto K
	}
	c = 637
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
L:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = E
	aq = b + 56
	i = F
	ar = 1
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bg = m.G5
	if o == bg {
		goto N
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	ay = 638
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = Fn1968(m, bk, b+60, -2147483647, H)
	a = m.M
	if p == H {
		c = ay
		goto a
	}
	I = 0
	Fn2007(m, p, I, I, I)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ay
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 638
	if aA == 0 {
		v = aB
		w = p
		goto d
	}
	c = aB
	goto a
N:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		j = aC
		goto e
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	j = aE
	goto e
K:
	aF = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	aG = 637
	if aF != 0 {
		c = aG
		goto a
	}
	v = aG
	w = e
	goto d
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aK, b, d, aL, aM, F, aN, aO, aP, f, G, y, H, e, z int32
	var I, aQ, J, A, K, aR, L, N, aS, B, aT, n, O, P, aU, aV int32
	var aW, Q, g, aX, R, aY, S, aZ, a0, j, T, U, a1, a2, a3, a4 int32
	var k, V, a5, a6, o, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, a7, t, ai, aj, ak, h, a8, a9, ba, bb, al, am, bc, an, bd int32
	var u, be, bf, bg, ao, i, ap, bh, bi, bj, aq, p, ar, as, at, bk int32
	var bl, q, au, av, v, C, aw, ax, D, ay, bm, az, l, r, s, aA int32
	var aB, aC, aD, aE, aF, w, x, aG, aH, c, bn, aI, bo, aJ int32
	E = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aJ = E
	}
y:
	m.G0 = b + 48
	return aJ
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = bo
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto h
a:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bn == 0 {
		goto c
	}
	aI = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, aI+39477, c, aI+1003)
	a = m.M
	goto c
i:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		c = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = w
	goto a
b:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if l == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if s == 0 {
		c = r
		goto a
	}
	w = r
	x = s
	goto i
k:
	l = 0
	r = 1534
	s = y
	goto b
l:
	if am != 0 {
		goto z
	}
	bc = m.G1
	an = 1537
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = m.Env.PyObject_Repr(m, bd)
	a = m.M
	if u == 0 {
		c = an
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[42])))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = m.G17
	if bf == bg {
		i = u
		goto A
	}
	ao = Fn2310(m, u, be)
	a = m.M
	if ao == 0 {
		c = an
		goto a
	}
	i = ao
A:
	ap = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = Fn2311(m, b+16, 3, bj+33, aq<<25>>31+int32(uint32(aq)>>2)&7)
	a = m.M
	if p != 0 {
		goto B
	}
	w = 1537
	x = i
	goto i
C:
	l = 0
	r = H
	s = j
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	a8 = m.G31
	if h == a8 {
		goto m
	}
	a9 = m.G30
	if h == a9 {
		goto m
	}
	ba = m.G5
	if h != ba {
		goto D
	}
m:
	bb = m.G31
	am = base.B2i32(h == bb)
	goto l
x:
	if l2 != 0 {
		goto E
	}
	c = 1533
	goto a
w:
	aM = m.G5
	if l2 == aM {
		goto F
	}
	F = 1532
	if l2 == 0 {
		c = F
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+64609)
	a = m.M
	c = F
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
G:
	y = 0
	H = 1533
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		l = 0
		r = H
		s = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		J = z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = aQ
H:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		L = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = aR
I:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	N = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if n == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		g = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	g = n
n:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto K
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	j = aZ
L:
	if j != 0 {
		goto M
	}
	l = g
	r = 1534
	s = y
	goto b
J:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto N
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, P, aV)
	a = m.M
	if aW == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Q = Fn1978(m, B)
	a = m.M
	if Q == 0 {
		goto k
	}
	g = Q
	goto n
K:
	a0 = m.Env.PyObject_GetAttr(m, g, R)
	a = m.M
	j = a0
	goto L
M:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
	if k == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
O:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[45])))
	o = m.Env.PyObject_VectorcallMethod(m, a6, b+16, int32(-2147483646), k)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ae = 1533
	if o == 0 {
		c = ae
		goto a
	}
	af = Fn2298(m, l0, o, b+44)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if af == 1 {
		goto P
	}
	if af != 0 {
		c = ae
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = a7
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ak {
		h = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
	h = l2
	goto f
D:
	al = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= al {
		am = al
		goto l
	}
	c = 1536
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		az = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = bm
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	goto c
B:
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
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	bk = m.G63
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = Fn1968(m, bl, b+12, -2147483647, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	v = 1537
	if q == 0 {
		c = v
		goto a
	}
	C = 0
	Fn2007(m, q, C, C, C)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		c = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = v
	goto a
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, C, aG, n, D, t, E, u, F, v, aH, aI, w, G, x int32
	var H, o, aJ, aK, aL, y, aM, aN, I, z, A, J, aO, K, L, B int32
	var g, h, aP, aQ, aR, aS, N, aT, O, f, c, aU, P, aV, aW, Q int32
	var R, S, T, aX, aY, d, U, V, W, aZ, a0, a1, a2, X, Y, Z int32
	var aa, ab, a3, ac, a4, ad, a5, a6, i, a7, a8, p, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, e, av, j int32
	var aw, ax, ay, az, k, q, a9, ba, bb, r, aA, aB, s, aC, aD, aE int32
	var l int32
	var bc int64
	_, _ = aL, bb
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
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
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98279, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aE = m.G1
	Fn1958(m, aE+50915, 2094, aE+1003)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, q+98279, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
f:
	aT = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[48])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if P == 0 {
		goto y
	}
	aV = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = aV
z:
	R = 0
	if R <= Q {
		goto A
	}
	e = 2095
a:
	av = m.G1
	Fn1958(m, av+50915, e, av+1003)
	a = m.M
	j = R
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if f == 0 {
		l = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		l = j
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto e
m:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 56 + l2<<2
	J = I
C:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO == 0 {
		k = z
		goto b
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto C
	}
	B = K
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = B
	h = b + 56 + B<<2
D:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP == 0 {
		k = g
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aQ != 0 {
		goto E
	}
	k = g + 1
	goto b
t:
	y = 0
	aM = m.G1
	aN = Fn2256(m, l3, D, b+64, y, b+56, l2, n, aM+50949, y)
	a = m.M
	if aN < y {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	aH = m.G1
	aI = Fn2256(m, l3, D, b+64, v, b+56, l2, n, aH+50949, v)
	a = m.M
	if aI < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
E:
	aR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aR == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aS == 0 {
		goto x
	}
	N = g + 4
	if N != 2 {
		g = N
		h = h + 16
		goto D
	}
	goto f
y:
	aW = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = aW
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
J:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	W = 2097
	if d == 0 {
		e = W
		goto a
	}
	aZ = m.G31
	if d == aZ {
		goto o
	}
	a0 = m.G30
	if d == a0 {
		goto o
	}
	a1 = m.G5
	if d != a1 {
		goto K
	}
o:
	a2 = m.G31
	Y = base.B2i32(d == a2)
L:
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
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
M:
	a3 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ad == 0 {
		goto N
	}
	a5 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	i = a5
O:
	if i == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto Q
	}
	e = 2098
	goto a
s:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	goto a
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq <= 1073741823 {
		goto R
	}
	e = 2098
	goto a
S:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		e = W
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 2097
	if ao == 0 {
		at = d
		au = ap
		goto s
	}
	e = ap
	goto a
K:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto S
	}
	Y = X
	goto L
g:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto k
N:
	a6 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	i = a6
	goto O
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
R:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 2098
	if ar != 0 {
		e = as
		goto a
	}
	at = c
	au = as
	goto s
}
func Fn2758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aB, b, H, n, I, u, J, v, K, w, L, x, aC, aD, y int32
	var N, z, O, A, P, o, aE, aF, aG, B, aH, aI, Q, R, C, D int32
	var aJ, E, F, e, f, aK, aL, aM, aN, S, c, T, i, j, aO, U int32
	var aP, V, aQ, aR, d, aS, W, aT, X, aU, aV, g, Y, Z, aW, aX int32
	var p, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h int32
	var ao, ap, aq, ar, as, at, k, q, aY, aZ, a0, r, au, av, s, aw int32
	var ax, t, ay, az, aA, l int32
	var a1, a2 int64
	_, _ = aG, a0
	G = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	if l3 == G {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71890
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	Fn2586(m, aA+71842, 238, aA+1061)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 71890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+98279, b+32)
	a = m.M
	goto c
y:
	k = f + 2
	goto a
z:
	k = f + 3
	goto a
A:
	k = l2 + D
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
B:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if V == 0 {
		goto C
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aQ
D:
	if d == 0 {
		goto m
	}
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto E
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	g = aU
F:
	if g == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aX, b+80, int32(-2147483644), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if p == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto r
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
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
	if j == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
t:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto G
	}
	C = b + 64 + l2<<2
	D = 0
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		goto A
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto H
	}
	F = l2 + E
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 64 + F<<2
	f = F
I:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK == 0 {
		k = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aL != 0 {
		goto J
	}
	k = f + 1
	goto a
v:
	B = 0
	aH = m.G1
	aI = Fn2696(m, l3, I, b+80, B, b+64, l2, n, aH+71890, B)
	a = m.M
	if aI < B {
		goto c
	}
	goto t
j:
	if l2 != 3 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = 0
	aC = m.G1
	aD = Fn2696(m, l3, I, b+80, x, b+64, l2, n, aC+71890, x)
	a = m.M
	if aD < x {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto k
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto l
J:
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aN == 0 {
		goto z
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto I
	}
	goto f
C:
	aR = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aR
	goto D
b:
	an = m.G1
	Fn2586(m, an+71842, 239, an+1061)
	a = m.M
	h = 0
	goto r
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
E:
	aV = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	g = aV
	goto F
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, o, J, x, K, y, L, aI, aJ, z, N, A, O int32
	var p, aK, aL, aM, aN, aO, P, B, C, Q, aP, R, S, D, f, g int32
	var aQ, aR, aS, aT, T, U, E, aU, F, aV, j, V, W, aW, aX, aY int32
	var X, c, aZ, Y, a0, Z, a1, a2, d, q, aa, a3, a4, G, H, ab int32
	var ac, ad, ae, k, af, h, ag, ah, e, ai, aj, ak, al, a5, am, a6 int32
	var an, a7, a8, ao, r, ap, aq, ar, as, at, au, av, aw, i, s, ax int32
	var ay, t, az, aA, l, u, a9, ba, bb, v, aB, aC, w, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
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
	J = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+98279, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn3470(m, aF+12144, 60, aF+1529)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+98279, b+32)
	a = m.M
	goto c
w:
	l = f + 2
	goto b
x:
	l = f + 3
	goto b
f:
	U = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if j == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	c = j
l:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Z == 0 {
		goto z
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a1
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < q {
		goto m
	}
	aa = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G43
	if a3 == a4 {
		goto C
	}
	k = d
	af = b + 60
	h = 0
	ag = -2147483648
D:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn3467(m, k, af, ag)
	a = m.M
	if h == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if e == 0 {
		goto a
	}
	a5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[61])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if an == 0 {
		goto E
	}
	a7 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, E, am, e)
	a = m.M
	ao = a7
F:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao < 0 {
		goto G
	}
	if 1073741823 < r {
		goto o
	}
	ap = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		n = i
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == 0 {
		l = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto I
	}
	D = R
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 72 + D<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		l = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto K
	}
	l = f + 1
	goto b
t:
	aN = m.G1
	aO = Fn3576(m, l3, J, b+56, b+72, l2, o, aN+12165)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aI = m.G1
	aJ = Fn3576(m, l3, J, b+56, b+72, l2, o, aI+12165)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto x
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto J
	}
	goto f
a:
	aw = m.G1
	Fn3470(m, aw+12144, 61, aw+1529)
	a = m.M
	i = 0
	goto p
y:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto P
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, W, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	X = Fn3473(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
z:
	a2 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a2
	goto A
r:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
B:
	if 1073741823 < q {
		goto a
	}
	au = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	av = c
	goto r
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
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
	k = G
	af = b + 56
	h = H
	ag = 1
	goto D
E:
	a8 = m.Env.PyObject_SetAttr(m, E, am, e)
	a = m.M
	ao = a8
	goto F
G:
	if 1073741823 < r {
		goto a
	}
	at = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at == 0 {
		av = e
		goto r
	}
	goto a
	goto a
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, az, b, aA, E, F, R, aB, aC, l, u, aD, aE, aF, v, S int32
	var n, aG, T, G, aH, U, aI, w, aJ, aK, aL, V, W, aM, d, p int32
	var H, aN, X, Y, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, x int32
	var I, aZ, J, y, Z, c, a0, a1, z, q, aa, a2, a3, f, ab, ac int32
	var ad, a4, ae, a5, af, a6, a7, o, e, ag, ah, K, a8, ai, aj, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, A, bk, B, L, ak, g int32
	var C, bl, bm, bn, bo, al, r, bp, bq, br, N, O, P, am, an, ao int32
	var ap, aq, ar, as, at, au, h, i, j, k, av, s, D, aw, ax, ay int32
	var t int32
	var bs int64
	_, _ = aF, aL
	Q = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aA = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == Q {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+98279, b)
	a = m.M
b:
	ay = m.G1
	Fn3470(m, ay+85385, 79, ay+1529)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
i:
	p = 0
	if d == p {
		h = p
		i = p
		j = p
		k = p
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G17
	if H != aN {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto v
	}
	c = d
d:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	q = Fn3467(m, a1, b+68, -2147483647)
	a = m.M
	if q != 0 {
		goto w
	}
	aa = 0
	h = aa
	i = c
	j = aa
	k = z
a:
	Fn3447(m, k)
	a = m.M
	Fn3447(m, i)
	a = m.M
	Fn3447(m, h)
	a = m.M
	Fn3447(m, j)
	a = m.M
	av = m.G1
	Fn3470(m, av+85385, 80, av+1529)
	a = m.M
	s = p
x:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		t = s
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		t = s
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	if ax != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = s
	goto c
y:
	aM = m.Env.PyObject_GetAttr(m, G, T)
	a = m.M
	d = aM
	goto i
z:
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
e:
	aG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[63])))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if U == 0 {
		goto y
	}
	aI = m.T0[U].(func(*base.Module, int32, int32) int32)(m, G, T)
	a = m.M
	d = aI
	goto i
g:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	n = v
	goto e
h:
	aB = m.G1
	aC = Fn3576(m, l3, l1+l2<<2, b+64, b+60, l2, E, aB+85637)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < 0 {
		goto z
	}
	if l2 != 0 {
		n = l
		goto e
	}
	if l != 0 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, u+98279, b+32)
	a = m.M
	goto b
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto h
j:
	if 1073741823 < J {
		c = y
		goto d
	}
	Z = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		c = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = y
	goto d
u:
	aO = m.G36
	if H != aO {
		goto C
	}
	aP = m.G36
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = aR
k:
	if x != 0 {
		goto D
	}
	I = 0
	h = I
	i = I
	j = I
	k = d
	goto a
v:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	J = Y
	y = d
	goto j
C:
	aS = m.G35
	if H == aS {
		aT = m.G35
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		x = aV
		goto k
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	aY = m.Env.PyObject_Format(m, d, aX)
	a = m.M
	x = aY
	goto k
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aZ
	y = x
	goto j
w:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	f = m.Env.PyObject_Format(m, q, a3)
	a = m.M
	if f == 0 {
		ab = 0
		h = ab
		i = c
		j = ab
		k = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[67])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto E
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	o = a6
F:
	if o != 0 {
		goto G
	}
	h = f
	i = c
	j = 0
	k = z
	goto a
E:
	a7 = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	o = a7
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	e = Fn3467(m, o, b+64|4, -2147483648)
	a = m.M
	if e == 0 {
		h = f
		i = c
		j = 0
		k = o
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G17
	if K != a8 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto I
	}
	g = e
f:
	C = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	r = 7
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = 25
	O = 31
	P = 2
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = Fn3586(m, b+64, r, bp+bq+br+r, al<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(al)>>(uint(P)%32))&r|(am<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(am)>>(uint(P)%32))&r)|(an<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(an)>>(uint(P)%32))&r))
	a = m.M
	if ao != 0 {
		goto J
	}
	h = f
	i = c
	j = 0
	k = g
	goto a
n:
	if 1073741823 < L {
		g = B
		goto f
	}
	ak = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		g = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	goto f
H:
	a9 = m.G36
	if K != a9 {
		goto K
	}
	ba = m.G36
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = bc
o:
	if A == 0 {
		h = f
		i = c
		j = e
		k = z
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	B = A
	L = bk
	goto n
I:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	B = e
	L = aj
	goto n
K:
	bd = m.G35
	if K == bd {
		be = m.G35
		bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
		bg = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		A = bg
		goto o
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[64])))
	bj = m.Env.PyObject_Format(m, e, bi)
	a = m.M
	A = bj
	goto o
J:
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
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	s = ao
	goto x
}
func Fn4638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, at, c, au, p, q, t, r, av, aw, e, i, ax, ay, az, j int32
	var u, b, aA, v, aB, w, aC, aD, k, aE, aF, aG, x, y, aH, aI int32
	var z, A, aJ, B, aK, C, aL, aM, aN, aO, D, aP, E, aQ, F, aR int32
	var aS, aT, aU, G, aV, H, aW, I, aX, aY, aZ, a0, J, a1, K, a2 int32
	var L, a3, a4, a5, a6, N, a7, O, a8, P, a9, ba, bb, bc, Q, f int32
	var bd, R, be, S, bf, bg, T, U, V, g, bh, W, bi, X, bj, bk int32
	var Y, Z, aa, bl, ab, bm, ac, bn, bo, bp, bq, ad, br, ae, bs, af int32
	var bt, bu, bv, bw, ag, bx, ah, by, ai, bz, bA, bB, bC, aj, ak, al int32
	var am, l, n, an, ao, d, ap, h, aq, ar, as, o int32
	var bD int64
	_, _ = az, aG
	s = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	au = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bD
	if l3 == s {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+98279, c)
	a = m.M
b:
	as = m.G1
	Fn4538(m, as+80585, 29, as+1246)
	a = m.M
	o = 0
d:
	m.G0 = c + 80
	return o
g:
	A = 0
	if A <= z {
		goto m
	}
	d = 30
a:
	ap = m.G1
	Fn4538(m, ap+80585, d, ap+1246)
	a = m.M
	h = A
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		o = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = h
	goto d
n:
	aH = m.G30
	aI = m.Env.PyObject_SetAttr(m, b, v, aH)
	a = m.M
	z = aI
	goto g
o:
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	aA = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if w == 0 {
		goto n
	}
	aC = m.G30
	aD = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, v, aC)
	a = m.M
	z = aD
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	b = j
	goto c
f:
	r = 0
	av = m.G1
	aw = Fn4639(m, l3, l1+l2<<2, c+64, r, c+76, l2, p, av+81865, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aw < r {
		goto o
	}
	if l2 != 0 {
		b = e
		goto c
	}
	if e != 0 {
		b = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, i+98279, c+32)
	a = m.M
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	goto f
m:
	aJ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[74])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if C == 0 {
		goto q
	}
	aL = m.G30
	aM = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, B, aL)
	a = m.M
	D = aM
r:
	if 0 <= D {
		goto s
	}
	d = 31
	goto a
q:
	aN = m.G30
	aO = m.Env.PyObject_SetAttr(m, b, B, aN)
	a = m.M
	D = aO
	goto r
s:
	aP = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[75])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if F == 0 {
		goto t
	}
	aR = m.G30
	aS = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b, E, aR)
	a = m.M
	G = aS
u:
	if 0 <= G {
		goto v
	}
	d = 32
	goto a
t:
	aT = m.G30
	aU = m.Env.PyObject_SetAttr(m, b, E, aT)
	a = m.M
	G = aU
	goto u
v:
	aV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if I == 0 {
		goto w
	}
	aX = m.G5
	aY = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, b, H, aX)
	a = m.M
	J = aY
x:
	if 0 <= J {
		goto y
	}
	d = 33
	goto a
w:
	aZ = m.G5
	a0 = m.Env.PyObject_SetAttr(m, b, H, aZ)
	a = m.M
	J = a0
	goto x
y:
	a1 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[77])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if L == 0 {
		goto z
	}
	a3 = m.G5
	a4 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, K, a3)
	a = m.M
	N = a4
A:
	if 0 <= N {
		goto B
	}
	d = 34
	goto a
z:
	a5 = m.G5
	a6 = m.Env.PyObject_SetAttr(m, b, K, a5)
	a = m.M
	N = a6
	goto A
B:
	a7 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[78])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if P == 0 {
		goto C
	}
	a9 = m.G30
	ba = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, b, O, a9)
	a = m.M
	Q = ba
D:
	if 0 <= Q {
		goto E
	}
	d = 35
	goto a
C:
	bb = m.G30
	bc = m.Env.PyObject_SetAttr(m, b, O, bb)
	a = m.M
	Q = bc
	goto D
E:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 36
		goto a
	}
	bd = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if S == 0 {
		goto F
	}
	bf = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, b, R, f)
	a = m.M
	T = bf
G:
	if 0 <= T {
		goto H
	}
	l = f
	n = 36
I:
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
F:
	bg = m.Env.PyObject_SetAttr(m, b, R, f)
	a = m.M
	T = bg
	goto G
H:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 37
		goto a
	}
	bh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if X == 0 {
		goto J
	}
	bj = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, b, W, g)
	a = m.M
	Y = bj
K:
	if 0 <= Y {
		goto L
	}
	l = g
	n = 37
	goto I
J:
	bk = m.Env.PyObject_SetAttr(m, b, W, g)
	a = m.M
	Y = bk
	goto K
L:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bl = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[81])))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ac == 0 {
		goto M
	}
	bn = m.G5
	bo = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, ab, bn)
	a = m.M
	ad = bo
N:
	if 0 <= ad {
		goto O
	}
	d = 38
	goto a
M:
	bp = m.G5
	bq = m.Env.PyObject_SetAttr(m, b, ab, bp)
	a = m.M
	ad = bq
	goto N
O:
	br = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if af == 0 {
		goto P
	}
	bt = m.G5
	bu = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, bt)
	a = m.M
	ag = bu
Q:
	if 0 <= ag {
		goto R
	}
	d = 39
	goto a
P:
	bv = m.G5
	bw = m.Env.PyObject_SetAttr(m, b, ae, bv)
	a = m.M
	ag = bw
	goto Q
R:
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[83])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if ai == 0 {
		goto S
	}
	bz = m.G30
	bA = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, ah, bz)
	a = m.M
	aj = bA
T:
	if 0 <= aj {
		goto U
	}
	d = 40
	goto a
S:
	bB = m.G30
	bC = m.Env.PyObject_SetAttr(m, b, ah, bB)
	a = m.M
	aj = bC
	goto T
U:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	goto h
}
func Fn4908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aA, b, aB, v, w, C, x, aC, aD, h, k, aE, aF, aG, l int32
	var D, c, aH, E, aI, F, aJ, n, aK, aL, aM, G, H, aN, i, aO int32
	var aP, I, J, K, aQ, L, aR, N, aS, aT, d, O, aU, aV, P, y int32
	var aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, S, T, a5, e, U int32
	var V, a6, W, a7, X, a8, a9, Y, Z, aa, ba, ab, bb, ac, bc, bd int32
	var f, be, ad, ae, bf, bg, bh, bi, af, o, ag, ah, bj, ai, bk, aj int32
	var bl, bm, bn, bo, ak, bp, al, bq, am, br, bs, z, p, q, an, ao int32
	var r, s, ap, aq, ar, as, g, at, A, au, t, u, av, aw, ax, j int32
	var bt, bu, bv, ay, az int64
	var bw, bx float64
	_, _ = aG, aM
	B = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	aB = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == B {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+98279, b)
	a = m.M
b:
	ax = m.G1
	Fn4709(m, ax+46932, 242, ax+1425)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
j:
	if i != 0 {
		goto r
	}
	g = 250
a:
	at = m.G1
	Fn4709(m, at+46932, g, at+1425)
	a = m.M
	A = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == A {
		j = A
		goto d
	}
	t = au
	u = A
s:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		j = u
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = u
	goto d
t:
	aN = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	i = aN
	goto j
u:
	if h == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aH = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if F == 0 {
		goto t
	}
	aJ = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	i = aJ
	goto j
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
i:
	x = 0
	aC = m.G1
	aD = Fn4877(m, l3, l1+l2<<2, b+64, x, b+76, l2, v, aC+46951, x)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < x {
		goto u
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+98279, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto i
r:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[86])))
	I = Fn4909(m, i, aP)
	a = m.M
	if 0 <= I {
		goto x
	}
	r = 250
	s = i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		g = r
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		g = r
		goto a
	}
	ar = r
	as = s
z:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	g = ar
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if I == 0 {
		goto f
	}
	aQ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if N == 0 {
		goto A
	}
	aS = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aS
B:
	if d != 0 {
		goto C
	}
	g = 251
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		g = p
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		g = p
		goto a
	}
	ar = p
	as = q
	goto z
f:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[85])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto D
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	z = br
E:
	if z != 0 {
		t = c
		u = z
		goto s
	}
	g = 254
	goto a
A:
	aT = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aT
	goto B
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G36
	aV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	if O != aU {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&1 == 0 {
		goto G
	}
	aW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = aW
c:
	if e != 0 {
		goto H
	}
	r = 251
	s = d
	goto y
I:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 0 {
		goto J
	}
	T = S
K:
	a5 = m.Env.PyLong_FromLong(m, T+-1)
	a = m.M
	e = a5
	goto c
F:
	a2 = m.G35
	if O != a2 {
		goto L
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = m.Env.PyFloat_FromDouble(m, base.F64_add(bw, float64(-1)))
	a = m.M
	e = a3
	goto c
G:
	Q = y & 2
	R = int32(uint32(y) >> 3)
	if R == 1 {
		goto I
	}
	if R != 2 {
		goto M
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ay = bu<<30 | bv
	if Q != 0 {
		goto N
	}
	az = ay
O:
	aX = m.Env.PyLong_FromLongLong(m, az+-1)
	a = m.M
	e = aX
	goto c
M:
	aY = m.G36
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = a1
	goto c
N:
	az = 0 - ay
	goto O
L:
	a4 = m.Env.PyNumber_InPlaceSubtract(m, d, P)
	a = m.M
	e = a4
	goto c
J:
	T = 0 - S
	goto K
H:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a6 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[85])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if X == 0 {
		goto P
	}
	a8 = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = a8
Q:
	if 0 <= Y {
		goto R
	}
	p = 251
	q = e
	goto l
P:
	a9 = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = a9
	goto Q
R:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto S
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bc
T:
	if f != 0 {
		goto U
	}
	g = 252
	goto a
S:
	bd = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bd
	goto T
U:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	if f != ad {
		goto V
	}
	o = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if o == 0 {
		goto f
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto W
	}
	bl = m.G30
	bm = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, bl)
	a = m.M
	ak = bm
X:
	if 0 <= ak {
		goto f
	}
	g = 253
	goto a
V:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G36
	if ae == bf {
		bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
		o = bg & 1
		goto g
	}
	bh = m.G35
	if ae == bh {
		bx = *(*float64)(unsafe.Add(a, uint32(f)+8))
		o = base.F64_eq(bx, float64(0))
		goto g
	}
	bi = m.Env.PyObject_RichCompare(m, f, ad, int32(2))
	a = m.M
	af = Fn4896(m, bi)
	a = m.M
	if 0 <= af {
		o = af
		goto g
	}
	p = 252
	q = f
	goto l
W:
	bn = m.G30
	bo = m.Env.PyObject_SetAttr(m, c, ai, bn)
	a = m.M
	ak = bo
	goto X
D:
	bs = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	z = bs
	goto E
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aK, b, I, v, w, J, x, K, y, L, aL, aM, N, aN, O int32
	var aO, P, z, Q, aP, R, aQ, S, A, aR, k, aS, aT, aU, l, T int32
	var U, n, V, W, o, X, B, C, D, Y, aV, Z, aW, aa, E, aX int32
	var ab, aY, ac, d, p, c, F, ad, G, aZ, e, ae, a0, a1, q, af int32
	var ag, ah, ai, f, a2, aj, ak, al, a3, a4, a5, r, am, an, s, ao int32
	var ap, aq, ar, as, at, au, a6, a7, t, av, aw, ax, ay, az, aA, aB int32
	var H, aC, h, aD, g, aE, aF, aG, aH, u, aI, aJ, i int32
	var a8, a9 int64
	_, _, _ = aU, a2, a5
	j = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == j {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 18550
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	aj = f + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto z
	}
	ak = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto B
	}
	al = f + 24710
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, f+98279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aq = m.G1
	Fn5247(m, aq+18513, 332, aq+910)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
h:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		i = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		i = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = g
	goto c
a:
	aD = m.G1
	Fn5247(m, aD+18513, h, aD+910)
	a = m.M
	g = 0
	goto h
D:
	H = 333
	if 1073741823 < G {
		h = H
		goto a
	}
	aC = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = H
	goto a
E:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
F:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if t != 0 {
		goto G
	}
	h = 334
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto H
	}
	ad = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	G = ad
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[91])))
	if e == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
I:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	q = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), e)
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
	if q != 0 {
		goto E
	}
	h = 333
	goto a
i:
	switch l2 + -1 {
	case 0:
		B = 0
		C = j
		goto s
	case 1:
		W = j
		goto t
	case 2:
		goto J
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	aL = m.G1
	aM = Fn5288(m, l3, l1+l2<<2, b+64, b+80, l2, v, aL+18550)
	a = m.M
	if aM < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		z = N
		goto K
	}
	aN = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < O {
		goto L
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	z = P
K:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		A = Q
		goto M
	}
	aP = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < R {
		goto N
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	A = S
M:
	if l2 != 0 {
		d = z
		p = A
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		d = z
		p = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+98279, b+32)
	a = m.M
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto k
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto l
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		E = B
		goto S
	}
	aV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Z {
		goto T
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + 1
T:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	E = aa
S:
	if C != 0 {
		d = E
		p = C
		goto d
	}
	aX = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ab {
		goto U
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	d = E
	p = ac
	goto d
t:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	B = o
	C = W
	goto s
J:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto t
x:
	aj = f + 6863
	goto y
z:
	ak = 1
	goto A
B:
	al = f + 98896
	goto C
G:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		g = az
		goto h
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	g = aB
	goto h
}
func Fn5711(m *base.Module) int32 {
	a := m.M
	var an, b, w, ao, x, y, d, ap, aq, ar, as, z, i, at, au, av int32
	var A, c, aw, ax, ay, az, aA, B, e, aB, aC, aD, aE, C, D, aF int32
	var E, j, aG, aH, aI, F, p, aJ, aK, G, q, aL, aM, H, k, aN int32
	var aO, aP, I, l, aQ, aR, aS, J, f, aT, aU, aV, aW, K, r, aX int32
	var aY, L, N, aZ, O, P, a0, Q, g, a1, a2, a3, a4, R, h, a5 int32
	var a6, a7, a8, S, s, a9, ba, T, t, bb, bc, U, n, bd, be, bf int32
	var V, o, bg, bh, bi, W, X, bj, Y, Z, bk, aa, ab, u, bl, ac int32
	var bm, bn, ad, ae, af, ag, bo, ah, ai, aj, v, bp, bq, ak, br, bs int32
	var al, am int32
	var bt, bu, bv int64
	an = m.G0
	b = an - 32
	m.G0 = b
	w = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, ao, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	z = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	A = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	C = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	K = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120]))) = Q
	if Q == 0 {
		goto a
	}
	g = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	R = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	S = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))) = S
	if S == 0 {
		goto a
	}
	s = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[131])))
	aa = m.G5
	ab = m.Env.PySlice_New(m, bk, aa, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bt = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	ac = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135]))) = ac
	if ac == 0 {
		goto a
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = m.G1
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bu, int64(32))
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[138]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	aj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144]))) = ak
	if ak == 0 {
		goto a
	}
	br = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G1
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 32
	return am
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, L, A, B, N, aK, aL, O, aM, P, aN, Q, C, R int32
	var aO, n, S, D, aP, o, aQ, aR, aS, p, T, U, E, V, aT, W int32
	var aU, aV, aW, q, X, aX, F, G, Y, aY, aZ, H, a0, h, Z, r int32
	var a1, a2, a3, s, aa, ab, t, ac, ad, ae, af, a4, a5, a6, ag, d int32
	var a7, ah, a8, ai, a9, ba, f, u, aj, bb, bc, i, j, ak, al, I int32
	var J, am, an, c, e, v, w, bd, g, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, k, x, aD, aE, y, aF, aG, z int32
	var aH, aI, l int32
	var be, bf int64
	_, _ = aS, a3
	K = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	if l3 == K {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+98279, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ae = m.G1
	Fn5725(m, ae+68636, 231, ae+2436)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		l = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		l = k
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = k
	goto c
a:
	aC = m.G1
	Fn5725(m, aC+68636, 232, aC+2436)
	a = m.M
	k = 0
	goto p
i:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto w
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	f = a9
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto q
	}
	aj = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G43
	if bb == bc {
		goto z
	}
	c = 0
	e = f
	v = b + 80 | 4
	w = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bd = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[111])))
	if g == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
B:
	ap = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
	if c == 0 {
		goto k
	}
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
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ap == 0 {
		goto a
	}
	k = ap
	goto p
C:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto D
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, af, a5)
	a = m.M
	if a6 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ag = Fn5731(m, H)
	a = m.M
	if ag == 0 {
		goto a
	}
	d = ag
	goto i
l:
	Y = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, H, a0)
	a = m.M
	if h == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	d = h
	goto i
n:
	if l2 != 1 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aT = m.G31
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < W {
		goto F
	}
	aU = m.G31
	*(*int32)(unsafe.Add(a, uint32(aU))) = W + 1
F:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[148])))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aX = m.G31
	F = q
	G = aX
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	aK = m.G1
	aL = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, A, aK+68643)
	a = m.M
	if aL < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		C = O
		goto H
	}
	aM = m.G31
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < P {
		goto I
	}
	aN = m.G31
	*(*int32)(unsafe.Add(a, uint32(aN))) = P + 1
I:
	Q = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	C = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R != 0 {
		D = R
		goto J
	}
	aO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	D = n
J:
	if l2 != 0 {
		F = D
		G = C
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 0 {
		F = D
		G = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+98279, b+32)
	a = m.M
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto o
w:
	ba = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	f = ba
	goto x
t:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
y:
	if 1073741823 < u {
		goto a
	}
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	aB = d
	goto t
z:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
N:
	I = 2
	J = b + 80
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	v = J
	w = I
	goto j
A:
	if c == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az == 0 {
		aB = e
		goto t
	}
	goto a
	goto a
}
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, L, A, B, N, aL, aM, O, aN, n, P, C, Q, aO int32
	var R, aP, S, D, aQ, o, aR, aS, aT, p, T, U, E, V, aU, q int32
	var W, aV, X, aW, Y, F, G, Z, aX, aY, H, aZ, h, aa, r, a0 int32
	var a1, a2, s, ab, ac, t, ad, ae, af, ag, a3, a4, a5, ah, d, a6 int32
	var ai, a7, aj, a8, a9, f, u, ak, ba, bb, i, j, al, am, I, J int32
	var an, ao, c, e, v, w, bc, g, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, k, x, aE, aF, y, aG, aH, z, aI int32
	var aJ, l int32
	var bd, be int64
	_, _ = aT, a2
	K = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == K {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+98279, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	af = m.G1
	Fn5725(m, af+68776, 374, af+2436)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		l = k
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		l = k
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = k
	goto c
a:
	aD = m.G1
	Fn5725(m, aD+68776, 381, aD+2436)
	a = m.M
	k = 0
	goto p
i:
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[155])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aj == 0 {
		goto w
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	f = a8
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = m.G43
	if ba == bb {
		goto z
	}
	c = 0
	e = f
	v = b + 80 | 4
	w = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[127])))
	if g == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
B:
	aq = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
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
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if aq == 0 {
		goto a
	}
	k = aq
	goto p
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto D
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ag, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ah = Fn5731(m, H)
	a = m.M
	if ah == 0 {
		goto a
	}
	d = ah
	goto i
l:
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[149])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[150])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if h == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	d = h
	goto i
n:
	if l2 != 1 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[154])))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aV = m.G30
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < X {
		goto G
	}
	aW = m.G30
	*(*int32)(unsafe.Add(a, uint32(aW))) = X + 1
G:
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	F = q
	G = Y
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	aL = m.G1
	aM = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, A, aL+68783)
	a = m.M
	if aM < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		C = O
		goto H
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[154])))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	C = n
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		D = Q
		goto J
	}
	aO = m.G30
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto K
	}
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
K:
	S = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	D = S
J:
	if l2 != 0 {
		F = C
		G = D
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ != 0 {
		F = C
		G = D
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, o+98279, b+32)
	a = m.M
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto o
w:
	a9 = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	f = a9
	goto x
t:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
y:
	if 1073741823 < u {
		goto a
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto a
	}
	aC = d
	goto t
z:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
M:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
N:
	I = 2
	J = b + 80
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	v = J
	w = I
	goto j
A:
	if c == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA == 0 {
		aC = e
		goto t
	}
	goto a
	goto a
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, aL, A, B, L, aM, aN, j, t, aO, aP, aQ, u, N int32
	var c, O, P, aR, C, aS, l, Q, v, aT, aU, aV, R, S, T, U int32
	var aW, aX, aY, D, aZ, E, n, V, W, a0, F, a1, o, X, Y, a2 int32
	var a3, a4, Z, g, a5, aa, a6, ab, a7, a8, G, w, ac, ad, ae, f int32
	var af, a9, H, ba, p, ag, ah, bb, bc, bd, ai, aj, ak, h, be, al int32
	var bf, am, bg, bh, i, x, an, bi, bj, I, J, ao, ap, aq, ar, q int32
	var k, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, d, e, aE int32
	var y, r, aF, aG, z, aH, aI, aJ, s int32
	var bk int64
	_, _ = aQ, aV
	K = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aL = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == K {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b)
	a = m.M
b:
	aJ = m.G1
	Fn6668(m, aJ+70138, 52, aJ+1487)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
k:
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		s = r
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto c
a:
	aE = m.G1
	Fn6668(m, aE+70138, d, aE+1487)
	a = m.M
	y = e
	r = 0
	goto k
m:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	e = aD
	goto a
e:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[160])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if am == 0 {
		goto A
	}
	bg = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	i = bg
B:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto C
	}
	if 1073741823 < x {
		goto n
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G43
	if bi == bj {
		goto D
	}
	q = i
	k = 0
	as = b + 60
	at = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn6663(m, q, as, at)
	a = m.M
	if k == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if au != 0 {
		y = f
		r = au
		goto k
	}
	d = 55
	e = f
	goto a
F:
	if w <= 1073741823 {
		goto G
	}
	d = 54
	e = c
	goto a
d:
	af = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[157])))
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[159])))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a9, H, ba)
	a = m.M
	if p == 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	h = p
	goto e
g:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[159])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if o == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		g = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	g = o
p:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == 0 {
		goto J
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, g, aa)
	a = m.M
	G = a7
K:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto F
	}
	if 1073741823 < w {
		goto q
	}
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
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
	f = G
	goto d
s:
	if 1073741823 < E {
		goto t
	}
	V = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto g
	}
	f = c
	goto d
L:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto u
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	d = 53
	e = c
	goto a
N:
	T = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	E = T
	n = l
	goto s
O:
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
P:
	P = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if l == 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q < 1073741824 {
		goto N
	}
	if c == l {
		goto g
	}
	f = c
	goto d
i:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto h
j:
	aM = m.G1
	aN = Fn6714(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+70170)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto O
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 70170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+98279, b+32)
	a = m.M
	goto b
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
u:
	D = Fn6670(m, C)
	a = m.M
	if D != 0 {
		goto S
	}
	d = 53
	e = c
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aZ
	n = D
	goto s
t:
	if c != n {
		f = c
		goto d
	}
	goto g
I:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto v
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Y, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	d = 54
	e = c
	goto a
v:
	Z = Fn6670(m, F)
	a = m.M
	if Z != 0 {
		g = Z
		goto p
	}
	d = 54
	e = c
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
J:
	a8 = m.Env.PyObject_GetAttr(m, g, aa)
	a = m.M
	G = a8
	goto K
H:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto w
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ah, bc)
	a = m.M
	if bd != 0 {
		goto U
	}
	d = 55
	e = f
	goto a
w:
	ai = Fn6670(m, H)
	a = m.M
	if ai != 0 {
		h = ai
		goto e
	}
	d = 55
	e = f
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
G:
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 54
	if aj == 0 {
		aB = ak
		aC = g
		aD = c
		goto m
	}
	d = ak
	e = c
	goto a
A:
	bh = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	i = bh
	goto B
C:
	if x <= 1073741823 {
		goto V
	}
	d = 55
	e = f
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	q = I
	k = J
	as = b + 56
	at = 2
	goto E
V:
	az = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 55
	if az != 0 {
		d = aA
		e = f
		goto a
	}
	aB = aA
	aC = h
	aD = f
	goto m
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, h, t, aN, aO, aP, u, R int32
	var i, aQ, S, E, aR, T, aS, v, aT, aU, aV, U, V, aW, c, k int32
	var F, aX, W, X, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, w int32
	var Y, a9, G, x, Z, e, ba, aa, bb, ab, bc, bd, d, ac, H, be int32
	var ad, ae, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, y, bq, I int32
	var z, af, f, J, br, bs, ag, bt, bu, K, ah, ai, aj, ak, al, am int32
	var an, L, bv, g, A, ao, ap, bw, aq, ar, as, j, N, l, n, O int32
	var at, bx, au, av, aw, by, ax, ay, az, aA, aB, aC, bz, bA, bB, aD int32
	var aE, o, p, q, aF, r, B, aG, aH, aI, s int32
	var bC int64
	_, _ = aP, aV
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aK = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == P {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b)
	a = m.M
a:
	aI = m.G1
	Fn6668(m, aI+85338, 125, aI+1487)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
k:
	k = 0
	if c == k {
		o = k
		p = k
		q = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G17
	if F != aX {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto w
	}
	e = c
e:
	ba = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[162])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ab == 0 {
		goto x
	}
	bc = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	d = bc
y:
	if d != 0 {
		goto z
	}
	ac = 0
	o = ac
	p = ac
	q = e
c:
	Fn6645(m, o)
	a = m.M
	Fn6645(m, q)
	a = m.M
	Fn6645(m, p)
	a = m.M
	aF = m.G1
	Fn6668(m, aF+85338, 126, aF+1487)
	a = m.M
	r = k
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = r
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		s = r
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		s = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = r
	goto b
B:
	aW = m.Env.PyObject_GetAttr(m, E, S)
	a = m.M
	c = aW
	goto k
C:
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
	aQ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[163])))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if T == 0 {
		goto B
	}
	aS = m.T0[T].(func(*base.Module, int32, int32) int32)(m, E, S)
	a = m.M
	c = aS
	goto k
i:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = u
	goto f
j:
	aL = m.G1
	aM = Fn6714(m, l3, l1+l2<<2, b+64, b+60, l2, C, aL+85637)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM < 0 {
		goto C
	}
	if l2 != 0 {
		i = h
		goto f
	}
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+98279, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto j
l:
	if 1073741823 < G {
		e = x
		goto e
	}
	Z = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = x
	goto e
v:
	aY = m.G36
	if F != aY {
		goto F
	}
	aZ = m.G36
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = a1
m:
	if w != 0 {
		goto G
	}
	Y = 0
	o = c
	p = Y
	q = Y
	goto c
w:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	G = X
	x = c
	goto l
F:
	a2 = m.G35
	if F == a2 {
		a3 = m.G35
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
		a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a5
		goto m
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[164])))
	a8 = m.Env.PyObject_Format(m, c, a7)
	a = m.M
	w = a8
	goto m
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a9
	x = w
	goto l
x:
	bd = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	d = bd
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G17
	if H != be {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto I
	}
	f = d
g:
	J = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = 2
	ah = bt + bu + K
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = 25
	ak = 31
	al = 7
	am = ai<<(uint(aj)%32)>>(uint(ak)%32) + int32(uint32(ai)>>(uint(K)%32))&al | (ag<<(uint(aj)%32)>>(uint(ak)%32) + int32(uint32(ag)>>(uint(K)%32))&al)
	an = 4
	if am < an {
		goto J
	}
	L = an
K:
	bv = *(*int32)(unsafe.Add(a, uint32(J+445872+L<<2)))
	g = m.Env.PyUnicode_New(m, ah, bv)
	a = m.M
	if g == 0 {
		goto d
	}
	A = L >> 1
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ao&32 == 0 {
		goto L
	}
	if ao&64 != 0 {
		goto M
	}
	ap = 28
N:
	aq = g + ap
O:
	ar = int32(base.Ui32(int32(2147483647)) >> (uint(A) % 32))
	if ar < ah {
		goto n
	}
	as = 0
	j = as
	N = as
P:
	l = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		ax = j
		goto Q
	}
	if ar-n < j {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if O&32 == 0 {
		goto R
	}
	if O&64 != 0 {
		goto S
	}
	at = 28
T:
	au = l + at
U:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(A)%32) {
		goto V
	}
	av = n << (uint(A) % 32)
	if av == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aq)+int64(j<<(uint(A)%32))), au, av)
h:
	ax = n + j
Q:
	ay = N + 4
	if ay != 16 {
		j = ax
		N = ay
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	r = g
	goto A
q:
	if 1073741823 < I {
		f = z
		goto g
	}
	af = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		f = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	goto g
H:
	bf = m.G36
	if H != bf {
		goto W
	}
	bg = m.G36
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = bi
r:
	if y != 0 {
		goto X
	}
	o = d
	p = 0
	q = e
	goto c
I:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	I = ae
	z = d
	goto q
W:
	bj = m.G35
	if H == bj {
		bk = m.G35
		bl = *(*int32)(unsafe.Add(a, uint32(bk)+44))
		bm = m.T0[bl].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		y = bm
		goto r
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[164])))
	bp = m.Env.PyObject_Format(m, d, bo)
	a = m.M
	y = bp
	goto r
X:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	I = bq
	z = y
	goto q
d:
	o = 0
	p = f
	q = e
	goto c
J:
	L = am
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aq = bw
	goto O
M:
	ap = 20
	goto N
s:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
n:
	bz = m.G1
	bA = m.G44
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+52967)
	a = m.M
	goto s
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+28))
	au = bx
	goto U
S:
	at = 20
	goto T
V:
	aw = 0
	by = m.Env.PyUnicode_CopyCharacters(m, g, j, l, aw, n)
	a = m.M
	if by < aw {
		goto s
	}
	goto h
	goto h
}
func Fn7128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 34786
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+98279, b)
	a = m.M
b:
	ab = m.G1
	Fn6817(m, ab+34775, 338, ab+2180)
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
	Fn6817(m, aF+34775, h, aF+2180)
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
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[171])))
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
	a3 = m.G43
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
	d = Fn6815(m, r, al, am)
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
	s = 365
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	u = Fn6814(m, t+727508, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G43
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
	f = Fn6815(m, v, av, aw)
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
	X = 338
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
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[169]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+825892+T<<2)+2392))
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
	aN = Fn7073(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+34786, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+98279, b+32)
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
	aZ = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 365
	goto a
q:
	ag = Fn6820(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 365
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
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	by = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, D+98279, b)
	a = m.M
b:
	aR = m.G1
	Fn7465(m, aR+37141, 215, aR+1473)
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
	Fn7424(m, q)
	a = m.M
	Fn7424(m, p)
	a = m.M
	Fn7424(m, r)
	a = m.M
	aM = m.G1
	Fn7465(m, aM+37141, s, aM+1473)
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
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, Y, a5)
	a = m.M
	if a6 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Z = Fn7466(m, I)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[176])))
	I = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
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
	aV = Fn7598(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aU+37145, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, B+98279, b+32)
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
		a9 = Fn7617(m, e, h)
		a = m.M
		c = a9
		goto n
	}
J:
	ba = Fn7618(m, e, h)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[176])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[178])))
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
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ai, be)
	a = m.M
	if bf == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn7466(m, J)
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
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[176])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[179])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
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
	bi = m.G11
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
	aq = Fn7466(m, K)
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
	bn = m.G11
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
	au = Fn7466(m, L)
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
		bs = Fn7617(m, f, c)
		a = m.M
		g = bs
		goto v
	}
T:
	bt = Fn7618(m, f, c)
	a = m.M
	g = bt
	goto v
x:
	if aD == 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bv != 0 {
		bw = Fn7617(m, d, g)
		a = m.M
		u = bw
		goto y
	}
U:
	bx = Fn7618(m, d, g)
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
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bn = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 37909
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 98896
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, x+98279, c)
	a = m.M
b:
	aq = m.G1
	Fn7465(m, aq+37905, 761, aq+1473)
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
	Fn7424(m, s)
	a = m.M
	Fn7424(m, t)
	a = m.M
	an = m.G1
	Fn7465(m, an+37905, 762, an+1473)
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
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, T, aE)
	a = m.M
	if aF == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	U = Fn7466(m, C)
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
	ay = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[176])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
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
	au = Fn7598(m, l3, l1+l2<<2, c+64, B, c+76, l2, z, at+37909, B)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 37909
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 98896
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, v+98279, c+32)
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
		aI = Fn7617(m, e, j)
		a = m.M
		b = aI
		goto p
	}
I:
	aJ = Fn7618(m, e, j)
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
	o = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[181])))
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
	bk = m.G30
	bl = m.G31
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
	p = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[182])))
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
	aQ = m.G31
	if f == aQ {
		goto t
	}
	aR = m.G30
	if f == aR {
		goto t
	}
	aS = m.G5
	if f != aS {
		goto O
	}
t:
	aT = m.G31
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
	aN = m.G35
	if D == aN {
		goto f
	}
	aO = m.G36
	if D != aO {
		goto Q
	}
	if b != o {
		goto f
	}
	d = 1
	goto a
Q:
	aP = m.G17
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
	q = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[183])))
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
	a2 = m.G31
	if g == a2 {
		goto w
	}
	a3 = m.G30
	if g == a3 {
		goto w
	}
	a4 = m.G5
	if g != a4 {
		goto T
	}
w:
	a5 = m.G31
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
	aZ = m.G35
	if G == aZ {
		goto g
	}
	a0 = m.G36
	if G != a0 {
		goto V
	}
	if b != p {
		goto g
	}
	d = 1
	goto a
V:
	a1 = m.G17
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
	be = m.G31
	if h == be {
		goto y
	}
	bf = m.G30
	if h == bf {
		goto y
	}
	bg = m.G5
	if h != bg {
		goto X
	}
y:
	bh = m.G31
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
	bb = m.G35
	if J == bb {
		goto h
	}
	bc = m.G36
	if J != bc {
		goto Z
	}
	if b != q {
		goto h
	}
	d = 1
	goto a
Z:
	bd = m.G17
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
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b)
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
	Fn7465(m, aJ+24795, 934, aJ+1473)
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
	Fn7465(m, aC+24795, 936, aC+1473)
	a = m.M
	q = 0
	goto d
f:
	Q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186])))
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
	a5 = m.G43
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	aa = 0
	h = Fn7449(m, l, Y, Z, aa)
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
	a9 = m.G43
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
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, O, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn7466(m, B)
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
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[176])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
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
	aN = Fn7598(m, l3, l1+l2<<2, b+64, d, b+60, l2, y, aM+24799, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 24799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+98279, b+32)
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
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, S, a2)
	a = m.M
	if a3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	T = Fn7466(m, C)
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
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, w+98279, b)
	a = m.M
b:
	aH = m.G1
	Fn7966(m, aH+83973, 277, aH+1698)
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
	Fn7966(m, aE+83973, 278, aE+1698)
	a = m.M
	s = 0
	goto l
e:
	S = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	if T < 1 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aY != 16 {
		goto m
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[192]))) = V
	n = *(*int32)(unsafe.Add(a, uint32(U+835812+V<<2)+uint32(_consts[198])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	d = Fn8124(m, a2, a1+4546, a3, f, a4, a5, a6)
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
	ba = m.G25
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+51657)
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
	aV = m.G11
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Q, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	R = Fn7969(m, D)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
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
	aM = Fn8112(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aL+84124, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+98279, b+32)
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
	bd = Fn7982(m, d, bc, b+56)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199])))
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
	Fn7966(m, ad+29129, 278, ad+1698)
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
	bh = m.G43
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
	ar = Fn7958(m, r, ap, aq)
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
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 23184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98279, b)
	a = m.M
a:
	aE = m.G1
	Fn7966(m, aE+23063, 315, aE+1698)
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
	Fn7966(m, aB+23063, 317, aB+1698)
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
	aT = m.G20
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[201])))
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
	aM = m.G20
	if S == aM {
		goto M
	}
	aN = m.G21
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
	aI = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+23184, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 23184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+98279, b+32)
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
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn7990(m, ae, aW)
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
	a5 = m.G35
	if L == a5 {
		goto h
	}
	a6 = m.G36
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G17
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G31
	if i == a8 {
		goto w
	}
	a9 = m.G30
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G31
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
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+98279, b)
	a = m.M
b:
	aw = m.G1
	Fn7966(m, aw+22644, 339, aw+1698)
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
	Fn7932(m, f)
	a = m.M
	Fn7932(m, e)
	a = m.M
	at = m.G1
	Fn7966(m, at+22644, g, at+1698)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = bi
	n = 0
	goto c
v:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[200])))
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
	o = Fn8133(m, i, A, A)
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
	aA = Fn8112(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, az+22722, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+98279, b+32)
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
	s = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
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
	h = Fn8133(m, i, r, r)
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
	aR = m.G31
	if j == aR {
		goto n
	}
	aS = m.G30
	if j == aS {
		goto n
	}
	aT = m.G5
	if j != aT {
		goto G
	}
n:
	aU = m.G31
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
	aO = m.G35
	if I == aO {
		goto e
	}
	aP = m.G36
	if I != aP {
		goto I
	}
	if c != s {
		goto e
	}
	t = 1
	goto f
I:
	aQ = m.G17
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
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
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
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[203])))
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
	a8 = m.G31
	if k == a8 {
		goto r
	}
	a9 = m.G30
	if k == a9 {
		goto r
	}
	ba = m.G5
	if k != ba {
		goto Q
	}
r:
	bb = m.G31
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
	a5 = m.G35
	if L == a5 {
		goto g
	}
	a6 = m.G36
	if L != a6 {
		goto S
	}
	if d != u {
		goto g
	}
	v = 1
	goto h
S:
	a7 = m.G17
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
	p = Fn8133(m, i, E, E)
	a = m.M
	if p == 0 {
		e = 0
		f = E
		g = ao
		goto a
	}
	be = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[204])))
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
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98279, b)
	a = m.M
a:
	aE = m.G1
	Fn7966(m, aE+22499, 359, aE+1698)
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
	Fn7966(m, aB+22499, 361, aB+1698)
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
	aT = m.G20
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[202])))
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
	aM = m.G20
	if S == aM {
		goto M
	}
	aN = m.G21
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
	aI = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+22722, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+98279, b+32)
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
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn7990(m, ae, aW)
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
	a5 = m.G35
	if L == a5 {
		goto h
	}
	a6 = m.G36
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G17
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G31
	if i == a8 {
		goto w
	}
	a9 = m.G30
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G31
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
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, z+98279, b)
	a = m.M
b:
	aA = m.G1
	Fn7966(m, aA+57433, 739, aA+1698)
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
	Fn7966(m, av+57433, L, av+1698)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[206])))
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
	Fn7966(m, an+57433, 741, an+1698)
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
	e = Fn8133(m, j, y, y)
	a = m.M
	if e == y {
		goto B
	}
	aI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[200])))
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
	aE = Fn8112(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, aD+57518, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 57518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[205])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[200])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[208])))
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
	a7 = m.G31
	if g == a7 {
		goto s
	}
	a8 = m.G30
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto N
	}
s:
	ba = m.G31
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
	aS = m.G35
	if F == aS {
		goto e
	}
	aT = m.G36
	if F != aT {
		goto Q
	}
	if d != o {
		goto e
	}
	p = 1
	goto f
Q:
	aU = m.G17
	if F != aU {
		goto e
	}
	if d != o {
		goto O
	}
	p = 1
	goto f
P:
	aV = m.G31
	if h == aV {
		goto t
	}
	aW = m.G30
	if h == aW {
		goto t
	}
	aX = m.G5
	if h != aX {
		goto R
	}
t:
	aY = m.G31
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
	A = Fn8133(m, j, 1, 0)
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
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[209])))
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
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98279, b)
	a = m.M
a:
	aE = m.G1
	Fn7966(m, aE+24278, 893, aE+1698)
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
	Fn7966(m, aB+24278, 895, aB+1698)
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
	aT = m.G20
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
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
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
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[210])))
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
	aM = m.G20
	if S == aM {
		goto M
	}
	aN = m.G21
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
	aI = Fn8112(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+24319, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+98279, b+32)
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
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn7990(m, ae, aW)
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
	a5 = m.G35
	if L == a5 {
		goto h
	}
	a6 = m.G36
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G17
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G31
	if i == a8 {
		goto w
	}
	a9 = m.G30
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G31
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
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+98279, b+16)
	a = m.M
a:
	az = m.G1
	Fn7966(m, az+85175, 917, az+1698)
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
	Fn7966(m, av+85175, 918, av+1698)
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
	d = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[211])))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	aI = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[212])))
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
	aD = Fn8112(m, l3, l1+l2<<2, b+80, x, b+76, l2, v, aC+85637, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+98279, b+48)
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
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[213])))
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
	m.Env.PyErr_SetString(m, aV, aT+46286)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[216])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[217])))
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
	a5 = m.G17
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
	u = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ak+24481, b)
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
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+98279, b)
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
	Fn8517(m, aI+60018, 322, aI+2022)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+98279, b+32)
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
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[220])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[221])))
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
	a2 = m.G43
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
	p = Fn8511(m, h, aj, ak, al)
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
	Fn8517(m, av+60018, au, av+2022)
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
	aQ = Fn8592(m, l3, R, b+64, F, b+80, l2, l, aP+60045, F)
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
	aL = Fn8592(m, l3, R, b+64, B, b+80, l2, l, aK+60045, B)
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
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ad, aZ)
	a = m.M
	if a0 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ae = Fn8519(m, L)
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
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98279, b)
	a = m.M
b:
	I = m.G1
	Fn8647(m, I+68923, 97, I+2104)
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
	Fn8647(m, ax+68923, e, ax+2104)
	a = m.M
	i = 0
	goto d
j:
	if J != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G37
	K = Fn8674(m, aO, b+60, -2147483648)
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
	aH = m.G31
	if c == aH {
		goto k
	}
	aI = m.G30
	if c == aI {
		goto k
	}
	aJ = m.G5
	if c != aJ {
		goto y
	}
k:
	aK = m.G31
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
	aD = Fn8694(m, l3, l1+l2<<2, b+56, b+52, l2, v, aC+68954)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+98279, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[223])))
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[224])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[226])))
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
	a4 = m.G43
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
	ao = Fn8674(m, o, am, an)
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
	a0 = m.G43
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
	Z = Fn8674(m, l, X, Y)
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
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV != 0 {
		goto L
	}
	e = 107
	goto a
r:
	P = Fn8653(m, t)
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
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	e = 109
	goto a
s:
	S = Fn8653(m, t)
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
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 53660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+98279, b)
	a = m.M
c:
	aG = m.G1
	Fn8725(m, aG+53638, 289, aG+801)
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
	Fn8710(m, e)
	a = m.M
	Fn8710(m, d)
	a = m.M
	aC = m.G1
	Fn8725(m, aC+53638, f, aC+801)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[229])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[232])))
	p = Fn8720(m, aY)
	a = m.M
	if p == 0 {
		d = F
		e = k
		f = x
		goto a
	}
	V = Fn8801(m, k, p)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[228])))
	if aP == 0 {
		goto i
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[229])))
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
	aK = Fn8772(m, l3, l1+l2<<2, b+64, b+76, l2, D, aJ+53660)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+98279, b+32)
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
	aZ = m.G23
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn8774(m, a0)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[230])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[231])))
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
	ag = Fn8773(m, i, n)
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
	a7 = m.G11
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
	af = Fn8727(m, H)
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
	I = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[233])))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		g = I
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[233])))
	g = bc
	h = c
	goto b
F:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[230])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[234])))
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
	as = Fn8773(m, j, o)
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
	bj = m.G11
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
	ar = Fn8727(m, J)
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
	K = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[235])))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		g = K
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[235])))
	g = bo
	h = c
	goto b
L:
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[236])))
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
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aA, bs)
	a = m.M
	if bt == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aB = Fn8727(m, L)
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
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9771(m, aI+10439, 1214, aI+2156)
	a = m.M
	o = k
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+98279, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aD
	goto c
x:
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[237])))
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
	aM = Fn9873(m, l3, l1+l2<<2, b+64, d, b+60, G, x, aL+10466, 1)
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
	m.Env.PyErr_SetString(m, aS, aQ+46286)
	a = m.M
	j = 1215
b:
	aw = m.G1
	Fn9771(m, aw+10439, j, aw+2156)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+98279, b)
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
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[239])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[240])))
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
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+15237)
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
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+46857)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[241])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[241])))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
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
