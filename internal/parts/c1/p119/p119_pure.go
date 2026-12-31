//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p118"
	"math"
	"unsafe"
)

func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, C, D, P, E, Q, F, aP, aQ, R, aR, t, S int32
	var G, aS, u, aT, aU, aV, v, T, U, w, V, H, I, W, aW, x int32
	var X, y, d, J, Y, K, aX, aY, g, Z, aZ, a0, e, aa, ab, ac int32
	var ad, a1, ae, a2, af, a3, l, a4, ag, ah, ai, a5, a6, a7, z, aj int32
	var ak, al, a8, c, a9, am, ba, an, L, bb, bc, N, ao, bd, be, bf int32
	var bg, ap, aq, n, ar, as, at, bh, h, au, bi, bj, av, aw, ax, ay int32
	var az, i, j, k, aA, aB, aC, aD, o, p, aE, q, r, aF, aG, aH int32
	var aI, f, A, aJ, aK, B, aL, aM, s int32
	var bk int64
	_, _, _ = aV, a4, a7
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9699
	a4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = l + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto B
	}
	ah = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto D
	}
	ai = l + 29040
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, l+106331, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	al = m.G1
	Fn1659(m, al+9678, 65, al+2352)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		s = f
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	goto d
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		f = r
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto a
b:
	aE = m.G1
	Fn1659(m, aE+9678, p, aE+2352)
	a = m.M
	q = o
	r = 0
	goto n
F:
	o = n
	p = 68
	goto b
e:
	aD = m.G1
	Fn1659(m, aD+9678, 66, aD+2352)
	a = m.M
	f = 0
	goto a
G:
	if 1073741823 < K {
		goto e
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
p:
	if c != 0 {
		goto H
	}
	o = 0
	p = 67
	goto b
I:
	a8 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	c = a8
	goto p
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		K = J
		goto J
	}
	Y = J + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	K = Y
J:
	aX = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aY = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	if g == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
K:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	e = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), g)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if e == 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto I
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	c = a3
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		goto s
	case 1:
		goto L
	default:
		goto y
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
l:
	F = 0
	aP = m.G1
	aQ = Fn1705(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aP+9699, F)
	a = m.M
	if aQ < F {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		G = R
		goto M
	}
	aR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	G = t
M:
	if l2 != 0 {
		y = G
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS != 0 {
		y = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 9699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+106331, b+32)
	a = m.M
	goto h
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto l
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		y = H
		goto f
	}
	aW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto f
L:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto s
z:
	ag = l + 8377
	goto A
B:
	ah = 1
	goto C
D:
	ai = l + 106951
	goto E
H:
	a9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+64))
	if an == 0 {
		goto T
	}
	L = 67
	bb = m.G1
	bc = m.Env.Py_EnterRecursiveCall(m, bb+14034)
	a = m.M
	if bc == 0 {
		goto U
	}
	i = c
	j = L
	k = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA <= 1073741823 {
		goto V
	}
	o = k
	p = j
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bh = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	if h == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
Y:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[8])))
	av = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483646), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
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
	if av == 0 {
		goto F
	}
	q = n
	r = av
	goto n
T:
	ap = 0
	aq = m.Env.PyObject_Call(m, c, am, ap)
	a = m.M
	if aq != 0 {
		n = aq
		goto t
	}
	i = c
	j = 67
	k = ap
	goto g
U:
	N = 0
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ao != 0 {
		n = ao
		goto t
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd != 0 {
		i = c
		j = L
		k = N
		goto g
	}
	be = m.G1
	bf = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+53150)
	a = m.M
	i = c
	j = L
	k = N
	goto g
X:
	i = e
	j = 68
	k = n
	goto g
V:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		o = k
		p = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = k
	p = j
	goto b
}
func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aW, b, d, H, I, f, J, K, aX, C, D, L, N, O, aY int32
	var aZ, g, P, Q, R, S, T, U, V, W, X, Y, v, Z, w, a0 int32
	var a1, a2, h, a3, aa, a4, a5, a6, l, a7, ab, a8, ac, a9, ba, ad int32
	var ae, af, ag, n, bb, bc, bd, ah, ai, aj, x, E, be, bf, bg, ak int32
	var al, bh, bi, i, am, an, bj, ao, bk, ap, bl, bm, c, aq, ar, e int32
	var bn, as, F, bo, bp, at, bq, br, bs, bt, au, y, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, j, o, p, aE, aF, z, A, aG, aH, q, aI int32
	var G, aJ, t, u, aK, aL, s, aM, aN, aO, aP, aQ, B, bu, bv, bw int32
	var aR, aS, aT, aU, aV, r int32
	var bx int64
	_, _ = a2, bw
	k = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		r = k
		goto b
	}
	H = 1
	if H < l2 {
		goto x
	}
	I = H
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	if f != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = k
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		aQ = k
		goto g
	}
	r = k
b:
	m.G0 = b + 80
	return r
a:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G1
	Fn2266(m, aV+11780, 457, aV+777)
	a = m.M
	r = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106951
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+106331, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	if l2 == 0 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
A:
	N = 1
	if l2 < N {
		goto C
	}
	O = N
D:
	aY = m.G1
	aZ = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, O, C, aY+11825, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto E
	}
	if 0 < l2 {
		h = g
		goto e
	}
	P = (1 - l2) & 7
	if P == 0 {
		U = l2
		goto F
	}
	Q = l2
	R = P
G:
	if g == 0 {
		goto j
	}
	S = Q + 1
	T = R + -1
	if T != 0 {
		Q = S
		R = T
		goto G
	}
	U = S
F:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	V = U + -1
H:
	if g == 0 {
		goto j
	}
	W = V + 8
	if W != 0 {
		V = W
		goto H
	}
	h = g
e:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	a4 = m.Env.PyDict_Pop(m, d, aa, b+64)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = m.G21
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetObject(m, a6, aa)
	a = m.M
	q = 458
c:
	aI = m.G1
	Fn2266(m, aI+11780, q, aI+777)
	a = m.M
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == G {
		s = G
		goto f
	}
	t = aJ
	u = G
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		s = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		s = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	s = u
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		r = s
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		r = s
		goto b
	}
	aQ = s
	goto g
x:
	I = l2
	goto y
k:
	if l2 < 1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = v
	goto e
C:
	O = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+106331, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 458
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[11])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto L
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, l)
	a = m.M
	ad = a9
M:
	ae = 0
	if ae <= ad {
		goto N
	}
	j = l
	o = ae
	p = 458
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		q = p
		goto c
	}
	z = o
	A = p
O:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		q = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		q = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto c
L:
	ba = m.Env.PyObject_SetAttr(m, h, ab, l)
	a = m.M
	ad = ba
	goto M
o:
	q = 459
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		bb = m.G1
		bc = m.G6
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		m.Env.PyErr_SetString(m, bd, bb+52997)
		a = m.M
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	if E != be {
		goto Q
	}
	ak = 24
R:
	al = *(*int32)(unsafe.Add(a, uint32(x+ak)))
	if al == 0 {
		goto q
	}
	bh = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ai, -2147483646, 0)
	a = m.M
	i = bh
S:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto o
	}
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto T
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	c = bl
U:
	if c != 0 {
		goto V
	}
	j = i
	o = 0
	p = 459
	goto d
q:
	bi = m.Env.PyObject_VectorcallDict(m, x, ai, int32(-2147483646), int32(0))
	a = m.M
	i = bi
	goto S
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if bf&8 == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = bg
	goto R
T:
	bm = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	c = bm
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		z = c
		A = 459
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if as == 0 {
		goto W
	}
	F = 459
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+14034)
	a = m.M
	if bp != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		y = at
		goto t
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	br = m.G1
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+53150)
	a = m.M
	j = e
	o = c
	p = F
	goto d
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = h
		u = aB
		goto l
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = h
	u = aD
	goto l
W:
	au = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if au != 0 {
		y = au
		goto t
	}
	j = e
	o = c
	p = 459
	goto d
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2602(m, l0)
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
	Fn2761(m)
	a = m.M
	Fn2591(m, bt+91044, n, bt+2886)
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
	bQ = m.G13
	if aE == bQ {
		goto F
	}
	bR = m.G11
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
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn2615(m, aw, bO)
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
	bL = m.G11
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
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+38697)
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
	bE = m.G11
	if ak == bE {
		goto R
	}
	bF = m.G13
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
	b4 = Fn2729(m)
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
	be = 29040
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bd + be
	b5 = m.G34
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, bd+55460, f+32)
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
	bU = m.G34
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+106415, f)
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
	aM = 29040
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL + aM
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aL+55460, f+16)
	a = m.M
	k = b
	l = h
	goto b
ab:
	aM = 106951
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
	b2 = Fn2728(m, b1, 2)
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
	be = 106951
	goto W
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, L, aP, C, D, N, E, O, F, aQ, aR, P, aS, Q, aT int32
	var R, G, aU, q, aV, aW, aX, r, S, T, s, U, H, I, V, aY int32
	var W, aZ, X, f, a0, Y, a1, Z, a2, a3, e, a4, a5, a6, d, n int32
	var aa, ab, ac, a7, ad, a8, ae, a9, i, g, h, ba, bb, bc, j, bd int32
	var af, ag, ah, be, bf, bg, t, ai, aj, ak, al, am, an, u, J, bh int32
	var bi, bj, ao, ap, bk, bl, c, aq, ar, as, at, bm, bn, v, au, K int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, bo, aE, bp, bq, w, x, y int32
	var z, aF, k, l, o, aG, aH, aI, aJ, A, aK, aL, B, aM, aN, p int32
	var br int64
	_, _, _ = aX, bd, bg
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	br = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86808
	bd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	af = j + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto A
	}
	ag = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto C
	}
	ah = j + 29040
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, j+106331, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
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
	ak = m.G1
	Fn2591(m, ak+82980, 991, ak+2886)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	if l == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		p = k
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		p = k
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = k
	goto b
c:
	aF = m.G1
	Fn2591(m, aF+82980, x, aF+2886)
	a = m.M
	k = 0
	l = y
	o = z
	goto h
d:
	x = 993
	y = 0
	z = w
	goto c
E:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = m.G5
	if 1073741823 < aD {
		w = bo
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	bp = m.G5
	if aE != 0 {
		w = bp
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bq = m.G5
	w = bq
	goto d
F:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	J = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	if J != bh {
		goto H
	}
	ao = 24
I:
	ap = *(*int32)(unsafe.Add(a, uint32(u+ao)))
	if ap == 0 {
		goto q
	}
	bk = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, am, -2147483646, 0)
	a = m.M
	c = bk
J:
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
	as = 995
	if c == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto k
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aw = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto k
	}
	aw = av
L:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		l = i
		o = g
		goto h
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	l = i
	o = g
	goto h
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
M:
	a1 = m.G5
	if f != a1 {
		i = 0
		g = f
		goto N
	}
	Z = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	e = Fn2580(m, a3, b+64, 1)
	a = m.M
	a4 = m.G5
	if e == 0 {
		w = a4
		goto d
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
	d = Fn2581(m, e, a6)
	a = m.M
	if d == 0 {
		goto E
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
O:
	a7 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ad {
		goto u
	}
	a8 = m.G5
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	if ae != 0 {
		goto u
	}
	a9 = m.G5
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	i = d
	g = d
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto F
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+52997)
	a = m.M
	x = 995
	y = i
	z = g
	goto c
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto v
	case 1:
		goto P
	default:
		goto x
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	aQ = m.G1
	aR = Fn2694(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aQ+86808, F)
	a = m.M
	if aR < F {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P != 0 {
		G = P
		goto Q
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
R:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	G = R
Q:
	if l2 != 0 {
		f = G
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		f = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+106331, b+32)
	a = m.M
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto n
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto o
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		f = H
		goto e
	}
	aY = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < W {
		goto V
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W + 1
V:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	f = X
	goto e
P:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	H = s
	goto v
y:
	af = j + 8377
	goto z
A:
	ag = 1
	goto B
C:
	ah = j + 106951
	goto D
q:
	bl = m.Env.PyObject_VectorcallDict(m, u, am, int32(-2147483646), int32(0))
	a = m.M
	c = bl
	goto J
H:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bi&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ao = bj
	goto I
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aQ, b, L, z, A, N, B, O, C, P, D, aR, aS, Q, aT int32
	var R, aU, S, p, aV, E, aW, q, T, F, G, U, H, V, aX, W int32
	var aY, X, h, aZ, Y, Z, a0, a1, a2, i, c, aa, a3, ab, a4, I int32
	var a5, j, ac, ad, a6, a7, a8, ae, d, a9, ba, J, K, af, ag, ah int32
	var ai, aj, k, f, ak, g, al, am, an, ao, bb, e, ap, bc, bd, aq int32
	var ar, as, at, au, av, aw, l, ax, ay, az, aA, aB, n, r, aC, aD int32
	var s, aE, aF, t, aG, aH, aI, u, be, bf, bg, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, o int32
	var bh, bi int64
	_, _, _ = aZ, a2, bg
	y = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == y {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 29207
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29040
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	Y = h + 7696
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto D
	}
	Z = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, h+106331, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aP = m.G1
	Fn2841(m, aP+29187, 56, aP+2281)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 29207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106331, b+32)
	a = m.M
	goto e
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if j == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	d = j
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G32
	if a9 == ba {
		goto H
	}
	aj = b + 68
	k = d
	f = 0
	ak = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = Fn2848(m, k, aj, ak)
	a = m.M
	if f == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bb = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	if e == 0 {
		l = g
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
J:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[28])))
	aq = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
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
	if aq != 0 {
		n = aq
		goto K
	}
d:
	aB = m.G1
	Fn2841(m, aB+29187, 64, aB+2281)
	a = m.M
	n = 0
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		o = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		o = n
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		F = y
		goto w
	case 1:
		goto L
	default:
		goto A
	}
m:
	D = 0
	aR = m.G1
	aS = Fn2888(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aR+29207, D)
	a = m.M
	if aS < D {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		p = Q
		goto M
	}
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto N
	}
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
N:
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	p = S
M:
	if 1 < uint32(l2) {
		i = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aV == 0 {
		aI = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		i = p
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aW == 0 {
		aI = E
		goto p
	}
	i = p
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		i = F
		goto a
	}
	aX = m.G14
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < W {
		goto T
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = W + 1
T:
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	i = X
	goto a
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	F = q
	goto w
B:
	Y = h + 8377
	goto C
D:
	Z = 2
	goto E
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if l == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
i:
	l = 0
	goto s
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ae = Fn2847(m, I)
	a = m.M
	if ae == 0 {
		goto i
	}
	d = ae
	goto q
H:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto y
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aj = b + 64
	k = J
	f = K
	ak = 2
	goto I
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29040
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+106331, b)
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
	Fn2841(m, aL+64241, 123, aL+2281)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106331, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[28])))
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
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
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
	aO = Fn2888(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+64695, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G26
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
	aV = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G26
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
	W = h + 8377
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn2841(m, ax+64241, 124, ax+2281)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn2847(m, H)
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
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 24052
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29040
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+106331, b)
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
	Fn2841(m, aL+24021, 126, aL+2281)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106331, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[32])))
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
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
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
	aO = Fn2888(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+24052, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G26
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
	aV = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G26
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
	W = h + 8377
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn2841(m, ax+24021, 127, ax+2281)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn2847(m, H)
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+106331, b)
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
	Fn3230(m, aR+94155, 65, aR+1058)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106331, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[37]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+932404+ak<<2)+636))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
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
	a1 = Fn3343(m, l3, R, b+64, b+96, l2, n, a0+94439)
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
	aW = Fn3343(m, l3, R, b+64, b+96, l2, n, aV+94439)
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
	Fn3230(m, av+94155, 65, av+1058)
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
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, V, A, W, B, X, C, Y, D, Z, E, aX int32
	var aY, F, aa, G, ab, H, ac, I, ad, n, aZ, a0, a1, J, a2, a3 int32
	var ae, af, K, ag, L, a4, ah, ai, N, f, g, a5, a6, a7, a8, aj int32
	var ak, al, o, O, P, Q, R, am, a9, an, ao, e, ba, bb, ap, aq int32
	var ar, as, c, at, au, av, aw, bc, h, bd, be, bf, bg, bh, p, ax int32
	var ay, S, az, i, aA, T, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, U int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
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
	V = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106331, b)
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
	Fn3811(m, aT+94370, 1207, aT+1634)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106331, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	al = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	if am < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47]))) = ao
	e = *(*int32)(unsafe.Add(a, uint32(an+936756+ao<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	p = Fn3990(m, bd, bc+2017, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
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
	ae = 0
	af = (ae - l2) & 3
	if af == ae {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ag = af
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		K = K + 4
		ag = ai
		L = ah
		goto F
	}
	N = ah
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
	a3 = Fn3972(m, l3, V, b+64, J, b+96, l2, l, a2+94439, J)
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
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn3972(m, l3, V, b+64, E, b+96, l2, l, aX+94439, E)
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
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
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
	aj = 4
	ak = g + aj
	if ak != aj {
		f = f + 16
		g = ak
		goto G
	}
	goto e
j:
	aA = m.G1
	Fn3811(m, aA+94370, 1207, aA+1634)
	a = m.M
	T = 0
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = T
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		d = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = T
	goto f
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ap = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ap != 0 {
		c = ap
		goto z
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto j
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto j
}
func Fn4245(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4246(m, l0, a, 1)
	return b
}
func Fn5131(m *base.Module, l0 int32) float64 {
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
	bb = m.G67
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
	bh = m.G67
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
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+106331, b)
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
	Fn5594(m, aL+63417, 34, aL+1976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+106331, b+32)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[57])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	ao = 0
	s = Fn5607(m, l, am, an, ao)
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
	Fn5594(m, ay+63417, e, ay+1976)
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
	aT = Fn5685(m, l3, R, b+64, b+80, l2, p, aS+63493)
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
	aO = Fn5685(m, l3, R, b+64, b+80, l2, p, aN+63493)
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
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ad, a2)
	a = m.M
	if a3 != 0 {
		goto T
	}
	e = 36
	goto a
t:
	ae = Fn5615(m, K)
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
	bd = m.G33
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106331, b)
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
	Fn6255(m, aT+82105, 249, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[63]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[64])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+82189, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+82189, E)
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
	Fn6255(m, ax+82105, 249, ax+2714)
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
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+106331, b)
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
	Fn6255(m, aT+70900, 1399, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+106331, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 48 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74]))) = am
	d = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[75])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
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
	a3 = Fn6687(m, l3, T, b+64, K, b+96, l2, n, a2+70925, K)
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
	aY = Fn6687(m, l3, T, b+64, F, b+96, l2, n, aX+70925, F)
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
	Fn6255(m, ax+70900, 1399, ax+2714)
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
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, n, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, o, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, p, P, Q, R, S, ak, a9, al, am, c, ba, bb, an, ao int32
	var ap, aq, d, ar, as, at, au, bc, i, bd, be, bf, bg, bh, q, av int32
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
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+106331, b)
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
	Fn6255(m, aT+76837, 2096, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 76869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+106331, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[79])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 52 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80]))) = am
	c = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	ba = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	q = Fn6695(m, bd, bc+3530, be, d, bf, bg, bh)
	a = m.M
	if q == 0 {
		j = d
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = q
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		aB = d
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
	a3 = Fn6687(m, l3, T, b+64, K, b+96, l2, n, a2+76869, K)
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
	aY = Fn6687(m, l3, T, b+64, F, b+96, l2, n, aX+76869, F)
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
	Fn6255(m, ax+76837, 2096, ax+2714)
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
		d = an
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
func Fn6908(m *base.Module, l0 int32) float64 {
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
	bb = m.G67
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
	bh = m.G67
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106331, b)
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
	Fn6255(m, aT+70862, 2471, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[87])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70925, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70925, E)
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
	Fn6255(m, ax+70862, 2471, ax+2714)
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106331, b)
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
	Fn6255(m, aT+70786, 3295, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[92])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70925, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70925, E)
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
	Fn6255(m, ax+70786, 3295, ax+2714)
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
func Fn7556(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, c, aK, K, aL, aM, aN, L, N, k, l, O, P, Q, R, S int32
	var T, t, aO, aP, aQ, aR, u, U, v, V, aS, w, aT, x, aU, W int32
	var y, X, Y, z, Z, aa, A, n, B, C, ab, aV, ac, ad, o, aW int32
	var p, aX, ae, af, ag, ah, D, E, aY, aZ, a0, ai, a1, aj, i, ak int32
	var al, am, an, a2, a3, ao, a4, d, a5, a6, a7, F, a8, a9, ba, bb int32
	var G, bc, bd, ap, be, bf, e, H, aq, ar, bg, bh, f, as, bi, bj int32
	var bk, at, bl, bm, bn, q, bo, bp, bq, br, g, bs, j, au, bt, bu int32
	var bv, av, aw, h, ax, bw, bx, by, ay, az, aA, aB, r, aC, aD, b int32
	var bz, aE, bA, bB, I, aF, s, bC, aG, aH, bD, bE, bF, bG, bH, bI int32
	var aI, J int32
	_, _ = aS, bs
	aJ = m.G0
	c = aJ - 256
	m.G0 = c
	aK = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
	if K == 0 {
		goto i
	}
	if K != l0 {
		goto j
	}
	J = 0
e:
	m.G0 = c + 256
	return J
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
k:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95]))) = l0
	k = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96]))) = k
	l = 0
	if k == l {
		b = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
l:
	P = m.G1
	Q = m.Env.PyImport_AddModuleRef(m, P+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97]))) = Q
	if Q == 0 {
		b = l
		goto a
	}
	R = m.G1
	S = m.Env.PyImport_AddModuleRef(m, R+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[98]))) = S
	if S == 0 {
		b = l
		goto a
	}
	T = 0
	t = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	aQ = m.Env.PyObject_SetAttrString(m, aO, t+88099, aP)
	a = m.M
	if aQ < T {
		b = T
		goto a
	}
	aR = m.G7
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	if u&-65536 == 51314688 {
		goto m
	}
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(u) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(u)>>(uint(U)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 21894
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v + 57703
	V = c + 48
	aS = m.Env.PyOS_snprintf(m, V, int32(200), v+79118, c+U)
	a = m.M
	w = 0
	aT = m.Env.PyErr_WarnEx(m, w, V, int32(1))
	a = m.M
	if aT < w {
		b = w
		goto a
	}
m:
	x = 0
	aU = m.G1
	W = m.Env.PyTuple_New(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[99]))) = W
	if W == x {
		b = x
		goto a
	}
	y = 0
	X = m.G1
	Y = m.Env.PyBytes_FromStringAndSize(m, X+106951, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[100]))) = Y
	if Y == y {
		b = y
		goto a
	}
	z = 0
	Z = m.G1
	aa = m.Env.PyUnicode_FromStringAndSize(m, Z+106951, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))) = aa
	if aa == z {
		b = z
		goto a
	}
	A = 0
	n = A
	B = A
	C = A
n:
	ab = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ab+432544+n))))
	ac = aV & 63
	ad = 0
	o = m.Env.PyUnicode_DecodeUTF8(m, ab+432672+B, ac, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	if o == ad {
		p = o
		goto f
	}
	if uint32(C) < 6 {
		p = o
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = aW
f:
	if p != 0 {
		goto o
	}
	b = 0
a:
	bz = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	if aE == 0 {
		goto p
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[96])))
	if b^1|base.B2i32(bB == 0) != 0 {
		s = aE
		goto q
	}
	I = m.G1
	Fn7561(m, I+21889, 1, I+1790)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	if aF == 0 {
		goto b
	}
	s = aF
q:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[95]))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	if bI != 0 {
		goto r
	}
	aI = -1
s:
	J = aI
	goto e
j:
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+102070)
	a = m.M
	J = -1
	goto e
t:
	ag = m.G1
	ah = m.Env.PyBytes_FromStringAndSize(m, ag+432672+ae, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[102]))) = ah
	D = 0
	if ah == D {
		b = D
		goto a
	}
	E = 92
u:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+971812+E)))
	a0 = m.Env.PyObject_Hash(m, aZ)
	a = m.M
	if a0 == -1 {
		b = D
		goto a
	}
	ai = E + 4
	if ai != 216 {
		E = ai
		goto u
	}
	a1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	aj = 1
	i = m.Env.PyTuple_Pack(m, aj, c)
	a = m.M
	if i == 0 {
		goto v
	}
	ak = m.G1
	al = Fn7557(m, 0, ak+828064, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[103]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		ao = al
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[103])))
	ao = a3
w:
	if ao != 0 {
		goto y
	}
v:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 != 0 {
		b = aj
		goto a
	}
y:
	d = 1
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		b = d
		goto a
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	if a7 == 0 {
		goto z
	}
	F = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	bb = m.Env.PyObject_SetAttr(m, a8, a9, ba)
	a = m.M
	if bb < 0 {
		b = d
		goto a
	}
z:
	G = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if G == 0 {
		b = d
		goto a
	}
	bc = m.G1
	bd = m.Env.PyDict_GetItemString(m, G, bc+21894)
	a = m.M
	if bd != 0 {
		goto A
	}
	ap = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	bf = m.Env.PyDict_SetItemString(m, G, ap+21894, be)
	a = m.M
	if bf < 0 {
		b = d
		goto a
	}
A:
	e = m.G1
	H = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = e + 972020
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = e + 972000
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = e + 971988
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = ar
	if ar == 0 {
		b = d
		goto a
	}
	bg = Fn7558(m)
	a = m.M
	if bg < 0 {
		b = d
		goto a
	}
	bh = Fn7559(m)
	a = m.M
	if bh < 0 {
		b = d
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = d
		goto a
	}
	as = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	bk = m.Env.PyDict_SetItem(m, f, bi, bj)
	a = m.M
	if bk < 0 {
		goto c
	}
	at = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[117])))
	bm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto c
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	g = Fn7560(m, bo, bp, bq, br)
	a = m.M
	if g == 0 {
		goto c
	}
	bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	bv = m.Env.PyDict_SetItem(m, bt, bu, g)
	a = m.M
	if bv < 0 {
		r = g
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = d
		goto a
	}
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[122])))
	by = m.Env.PyDict_SetItem(m, bw, bx, h)
	a = m.M
	if by < 0 {
		r = h
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
o:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX+971812+n+92))) = p
	ae = B + ac
	af = C + 1
	if af != 30 {
		n = n + 4
		B = ae
		C = af
		goto n
	}
	goto t
g:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		b = d
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = d
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		b = d
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = d
	goto a
p:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		goto b
	}
	bE = m.G1
	bF = m.G3
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.Env.PyErr_SetString(m, bG, bE+21889)
	a = m.M
	goto b
r:
	aI = 0
	goto s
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
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+106331, b)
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
	Fn7830(m, aR+94041, 162, aR+2662)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106331, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[126])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[127])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[127]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+974100+ak<<2)+1840))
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
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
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
	a1 = Fn7962(m, l3, R, b+64, b+96, l2, n, a0+94439)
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
	aW = Fn7962(m, l3, R, b+64, b+96, l2, n, aV+94439)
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
	Fn7830(m, av+94041, 162, av+2662)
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
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, h, aN, G, H, L, aO, aP, N, aQ, O, aR, P, i, aS int32
	var j, k, l, n, Q, o, I, R, aT, S, T, p, aU, J, aV, aW int32
	var aX, aY, q, aZ, a0, a1, r, a2, a3, a4, a5, U, V, W, X, c int32
	var Y, Z, aa, ab, ac, ad, a6, e, a7, a8, a9, ba, bb, s, ae, af int32
	var f, ag, ah, ai, aj, ak, al, d, t, am, an, u, ao, ap, v, aq int32
	var ar, w, as, at, x, au, av, y, aw, ax, z, ay, bc, bd, be, bf int32
	var bg, A, az, aA, B, aB, aC, C, aD, aE, D, aF, aG, E, aH, aI int32
	var F, aJ, aK, aL, g int32
	var K, bh, bi, bj int64
	_, _, _, _, _ = aU, aY, a1, a4, bg
	aM = m.G0
	b = aM - 160
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	bh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+106331, b+16)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if F == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aL = m.G1
	Fn7830(m, aL+93440, 241, aL+2662)
	a = m.M
	g = 0
d:
	m.G0 = b + 160
	return g
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
e:
	ay = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ay+96443, b+80)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		g = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		g = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = d
	goto d
s:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = ak
	goto b
p:
	ag = m.G1
	Fn7830(m, ag+93440, 241, ag+2662)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		d = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto b
	}
	ak = aj
	al = f
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
C:
	a6 = m.G2
	e = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	s = Fn7975(m, a7, a6+4487, a8, c, a9, ba, bb)
	a = m.M
	if s == 0 {
		f = c
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = s
		al = c
		goto s
	}
	d = s
	goto b
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto p
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto p
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, r+106331, b+48)
	a = m.M
	goto a
q:
	if l2 != 1 {
		goto w
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 94439
	aV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, J+96443, b)
	a = m.M
	goto a
r:
	aO = m.G1
	aP = Fn7962(m, l3, l1+l2<<2, b+96, b+128, l2, G, aO+94439)
	a = m.M
	if aP < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		i = N
		goto E
	}
	aQ = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < O {
		goto F
	}
	aR = m.G14
	*(*int32)(unsafe.Add(a, uint32(aR))) = O + 1
F:
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	i = P
E:
	if l2 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aS == 0 {
		goto D
	}
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto H
	}
	z = b + 96 | 4
	goto e
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto r
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k == 0 {
		z = b + 96 | 8
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l == 0 {
		z = b + 96 | 12
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n == 0 {
		z = b + 112
		goto e
	}
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[141])))
	if R < 1 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT != 196 {
		goto u
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[141]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+974100+T<<2)+1912))
	base.MemoryFill(m, p, int32(0), int32(196))
	aU = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto t
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 65628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+106331, b)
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
	Fn8430(m, aN+65620, 85, aN+2696)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 65628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29040
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106331, b+32)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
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
	c = Fn8429(m, l, aj, ak)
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
	p = Fn8429(m, f, w, x)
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
	aW = Fn8506(m, l3, R, b+56, b+72, l2, u, aV+65628)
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
	aR = Fn8506(m, l3, R, b+56, b+72, l2, u, aQ+65628)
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
	Fn8430(m, aC+65620, 92, aC+2696)
	a = m.M
	r = 0
	goto s
h:
	aB = m.G1
	Fn8430(m, aB+65620, 91, aB+2696)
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
	ae = Fn8436(m, K)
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
func Fn8759(m *base.Module, l0 int32) float64 {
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
	bb = m.G67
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
	bh = m.G67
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
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, w, aN, x, y, N, z, O, A, P, B, Q, aO, aP, R int32
	var aQ, i, S, f, aR, C, aS, D, aT, j, T, E, F, U, G, V int32
	var H, W, aU, k, X, g, aV, Y, Z, aW, aX, aY, e, aZ, aa, I int32
	var a0, ab, a1, a2, a3, ac, c, ad, a4, ae, a5, a6, af, a7, ag, a8 int32
	var a9, ah, ai, ba, aj, bb, ak, bc, bd, al, be, am, bf, an, bg, bh int32
	var ao, ap, aq, ar, J, as, bi, l, K, at, d, n, au, av, o, aw int32
	var ax, p, ay, az, q, aA, aB, L, r, bj, bk, bl, s, aC, aD, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, aK, h int32
	var aL, bm, bn int64
	_, _, _ = aV, aY, bl
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	w = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto w
	}
	Y = g + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto y
	}
	Z = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+106331, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aK = m.G1
	Fn9922(m, aK+81245, 26, aK+3230)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+106331, b+32)
	a = m.M
	goto e
a:
	aZ = m.G27
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ab {
		goto A
	}
	a1 = m.G27
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[150])))
	ac = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		goto r
	}
	a4 = m.G27
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	if ae != 0 {
		goto r
	}
	a5 = m.G27
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	if c == 0 {
		goto B
	}
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[151])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ag == 0 {
		goto C
	}
	a8 = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, I)
	a = m.M
	ah = a8
D:
	ai = 0
	if ai <= ah {
		goto E
	}
	J = 28
s:
	as = m.G1
	Fn9922(m, as+81245, J, as+3230)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ai
	K = bi
F:
	if 1073741823 < K {
		d = l
		goto d
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = d
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		h = d
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = d
	goto c
m:
	switch l2 + -3 {
	case 0:
		E = 0
		goto t
	case 1:
		goto G
	default:
		goto v
	}
n:
	aO = m.G1
	aP = Fn9962(m, l3, l1+l2<<2, b+64, b+96, l2, x, aO+81512)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		f = R
		goto H
	}
	aQ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[149])))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	f = i
H:
	if 2 < uint32(l2) {
		e = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aR != 0 {
		goto J
	}
	L = l2
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto q
J:
	C = l2 + 1
	if C == 3 {
		e = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aS == 0 {
		L = C
		goto i
	}
	D = l2 + 2
	if D == 3 {
		e = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aT == 0 {
		L = D
		goto i
	}
	e = f
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		e = E
		goto a
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[149])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
	goto a
G:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	E = j
	goto t
w:
	Y = g + 8377
	goto x
y:
	Z = 3
	goto z
T:
	ar = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	l = c
	K = ar
	goto F
B:
	aq = m.G1
	Fn9922(m, aq+81245, 27, aq+3230)
	a = m.M
	d = 0
	goto d
C:
	a9 = m.Env.PyObject_SetAttr(m, c, af, I)
	a = m.M
	ah = a9
	goto D
E:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[152])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto U
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, aa)
	a = m.M
	al = bc
V:
	if 0 <= al {
		goto W
	}
	J = 29
	goto s
U:
	bd = m.Env.PyObject_SetAttr(m, c, aj, aa)
	a = m.M
	al = bd
	goto V
W:
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if an == 0 {
		goto X
	}
	bg = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, e)
	a = m.M
	ao = bg
Y:
	if 0 <= ao {
		goto Z
	}
	J = 30
	goto s
X:
	bh = m.Env.PyObject_SetAttr(m, c, am, e)
	a = m.M
	ao = bh
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto T
	}
	d = c
	goto d
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, d, aM, aN, D, aO, aP, aQ, aR, E, v, aS, F, aT, aU int32
	var g, aV, aW, G, H, I, J, K, aX, aY, q, L, N, j, O, aZ int32
	var a0, a1, h, P, Q, a2, a3, a4, a5, R, S, a6, T, w, a7, U int32
	var a8, a9, i, ba, bb, V, W, X, Y, Z, bc, bd, r, aa, ab, f int32
	var ac, be, ad, x, bf, ae, bg, bh, k, bi, bj, e, af, ag, ah, ai int32
	var aj, s, ak, al, bk, bl, bm, bn, am, y, an, ao, ap, aq, ar, n int32
	var bo, bp, bq, br, as, at, au, av, aw, l, ax, ay, bs, bt, az, aA int32
	var aB, z, aC, aD, A, aE, bu, aF, t, aG, aH, o, p, aI, aJ, b int32
	var B, bv, aK, u, C int32
	aL = m.G0
	c = aL - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		C = 0
	}
i:
	m.G0 = c + 16
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10030(m, l0)
	a = m.M
	C = u
	goto i
a:
	B = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == B {
		u = B
		goto c
	}
	aK = m.G1
	Fn10226(m)
	a = m.M
	Fn10013(m, aK+71491, b, aK+1036)
	a = m.M
	u = B
	goto c
f:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		b = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = p
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
x:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[157])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ae == 0 {
		goto y
	}
	bg = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, x, ad)
	a = m.M
	k = bg
z:
	if k == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	e = m.Env.PyObject_VectorcallMethod(m, bj, c+8, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if e != 0 {
		goto B
	}
	b = 1139
	goto a
l:
	if S == 0 {
		goto b
	}
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if U == 0 {
		goto C
	}
	a8 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, w, T)
	a = m.M
	i = a8
D:
	if i != 0 {
		goto E
	}
	b = 1137
	goto a
w:
	if l2 != 0 {
		goto b
	}
	b = 1142
	goto a
v:
	aN = m.G5
	if l2 == aN {
		goto F
	}
	D = 1133
	if l2 == 0 {
		b = D
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+38697)
	a = m.M
	b = D
	goto a
F:
	aR = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if F == 0 {
		goto G
	}
	aT = m.T0[F].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	g = aT
H:
	if g != 0 {
		goto I
	}
	b = 1134
	goto a
G:
	aU = m.Env.PyObject_GetAttr(m, v, E)
	a = m.M
	g = aU
	goto H
I:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[155])))
	G = Fn10143(m, g, aW)
	a = m.M
	if !(0 <= G) {
		o = g
		p = 1134
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if G == 0 {
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	q = Fn9997(m, aY, c+12, -2147483647, J)
	a = m.M
	if q != 0 {
		goto J
	}
	b = 1135
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a1, c+8, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h != 0 {
		goto L
	}
	b = 1136
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	a2 = m.G26
	if h == a2 {
		goto o
	}
	a3 = m.G14
	if h == a3 {
		goto o
	}
	a4 = m.G5
	if h != a4 {
		goto M
	}
o:
	a5 = m.G26
	S = base.B2i32(h == a5)
	goto l
M:
	R = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= R {
		S = R
		goto l
	}
	b = 1137
	goto a
C:
	a9 = m.Env.PyObject_GetAttr(m, w, T)
	a = m.M
	i = a9
	goto D
E:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[155])))
	V = Fn10143(m, i, bb)
	a = m.M
	if !(0 <= V) {
		o = i
		p = 1137
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if V == 0 {
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[160])))
	r = Fn9997(m, bd, c+12, -2147483647, Y)
	a = m.M
	if r == 0 {
		b = 1138
		goto a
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
y:
	bh = m.Env.PyObject_GetAttr(m, x, ad)
	a = m.M
	k = bh
	goto z
q:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if ap == 0 {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = m.G26
	if n == bo {
		goto s
	}
	bp = m.G14
	if n == bp {
		goto s
	}
	bq = m.G5
	if n != bq {
		goto O
	}
s:
	br = m.G26
	aw = base.B2i32(n == br)
P:
	if aw == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Q:
	ay = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	az = m.Env.PyObject_VectorcallMethod(m, bt, c+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if az != 0 {
		goto R
	}
	b = 1141
	goto a
A:
	y = 1139
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		b = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	goto a
B:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
S:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if s == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	bk = m.G26
	if e == bk {
		goto u
	}
	bl = m.G14
	if e == bl {
		goto u
	}
	bm = m.G5
	if e != bm {
		goto T
	}
u:
	bn = m.G26
	ap = base.B2i32(e == bn)
	goto q
T:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		ap = am
		goto q
	}
	o = e
	p = 1139
	goto f
N:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		u = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	u = av
	goto c
O:
	as = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= as {
		aw = as
		goto P
	}
	b = 1140
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		aF = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = bu
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = aF
	goto i
R:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn10971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, A, B, L, C, aT, aU, h, t, aV, aW, aX, u int32
	var N, d, O, aY, D, aZ, o, P, v, a0, a1, a2, Q, R, S, a3 int32
	var a4, a5, T, U, e, a6, V, a7, W, a8, a9, c, w, X, ba, bb int32
	var bc, bd, Y, Z, aa, be, E, ab, bf, bg, i, bh, bi, F, G, ac int32
	var ad, ae, af, p, ag, n, ah, ai, f, aj, ak, al, am, an, ao, ap int32
	var x, aq, bj, ar, as, j, bk, bl, at, au, av, aw, ax, ay, az, aA int32
	var aB, k, aC, bm, q, bn, bo, bp, bq, br, y, aD, aE, aF, aG, r int32
	var aH, aI, aJ, aK, aL, aM, aN, H, I, g, aO, l, z, aP, aQ, s int32
	var bs, J int64
	_, _, _ = aX, a2, bk
	K = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aS = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 6902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+106331, b)
	a = m.M
b:
	U = m.G1
	Fn10725(m, U+6871, 365, U+3421)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = l
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		s = l
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto c
a:
	aO = m.G1
	Fn10725(m, aO+6871, g, aO+3421)
	a = m.M
	l = 0
	goto d
e:
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[167])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if W == 0 {
		goto x
	}
	a8 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = a8
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto m
	}
	X = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ba = m.G26
	if d == ba {
		goto n
	}
	bb = m.G14
	if d == bb {
		goto n
	}
	bc = m.G5
	if d != bc {
		goto A
	}
n:
	bd = m.G26
	Z = base.B2i32(d == bd)
B:
	if Z == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		i = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	i = d
f:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G32
	if bh == bi {
		goto D
	}
	p = c
	ag = b + 60
	n = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ai = 0
	f = Fn10717(m, p, ag, ah, ai)
	a = m.M
	if n == ai {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if f != 0 {
		goto F
	}
	g = 369
	goto a
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto q
	}
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto H
	}
	g = 369
	goto a
I:
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if o == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	e = o
	goto e
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
l:
	C = 0
	aT = m.G1
	aU = Fn10914(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aT+6902, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < C {
		goto I
	}
	if l2 != 0 {
		d = h
		goto h
	}
	if h != 0 {
		d = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+106331, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
q:
	T = Fn10732(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	g = 369
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	a9 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = a9
	goto y
i:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = I
	goto a
j:
	aH = 368
	aI = m.G1
	Fn10725(m, aI+33740, aH, aI+3421)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		g = aH
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 368
	if aM != 0 {
		g = aN
		goto a
	}
	H = f
	I = aN
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
L:
	bm = m.G2
	q = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	y = Fn10925(m, bn, bm+6085, bo, k, bp, bq, br)
	a = m.M
	if y == 0 {
		r = k
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		l = y
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		l = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = y
	goto d
M:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto N
	}
	g = 369
	goto a
z:
	if w <= 1073741823 {
		goto O
	}
	g = 369
	goto a
A:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Y < 0 {
		goto M
	}
	Z = Y
	goto B
C:
	be = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[168])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		i = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[168])))
	i = bg
	goto f
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = F
	ag = b + 56
	n = G
	ah = 2
	goto E
F:
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[169])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[170])))
	if aq < 1 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bj == 28 {
		ar = m.G1
		as = aq + -1
		*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[170]))) = as
		j = *(*int32)(unsafe.Add(a, uint32(ar+1016148+as<<2)+3688))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
		J = 0
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(j))) = J
		bk = m.Env.PyObject_Init(m, j, x)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		k = j
		goto s
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if at != 0 {
		k = at
		goto s
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		r = au
		goto j
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	r = aw
	goto j
O:
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 369
	if ax == 0 {
		H = e
		I = ay
		goto i
	}
	g = ay
	goto a
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = 369
	if aA != 0 {
		g = aB
		goto a
	}
	H = c
	I = aB
	goto i
}
func Fn11418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bl = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[176])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 67633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 106951
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, C+106331, b)
	a = m.M
b:
	ad = m.G1
	Fn11349(m, ad+67603, 91, ad+1730)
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
	Fn11349(m, aL+67603, e, aL+1730)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[179])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[181])))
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
	f = Fn11348(m, s, aq, ar)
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
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	v = Fn11346(m, u+888352, bf, c, bg, bh, bi)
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
	i = Fn11348(m, w, aA, aB)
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
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[177])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	if T < 1 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aX != 12 {
		goto q
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178]))) = V
	q = *(*int32)(unsafe.Add(a, uint32(U+1022084+V<<2)+480))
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
	aT = Fn11410(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aS+67633, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 106951
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, z+106331, b+32)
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
	ai = Fn11356(m, I)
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
func Fn12107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aH, b, aI, x, y, C, aJ, aK, i, r, aL, aM, aN, s, D int32
	var e, E, aO, F, aP, G, aQ, t, aR, aS, aT, H, I, aU, g, J int32
	var aV, aW, K, L, N, O, P, aX, u, z, Q, c, aY, R, aZ, S int32
	var a0, a1, h, a2, a3, T, U, V, W, a4, v, A, X, d, a5, a6 int32
	var Y, a7, Z, aa, ab, a8, ac, ad, a9, ba, ae, bb, af, ag, bc, bd int32
	var ah, ai, be, aj, bf, ak, bg, al, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, f, am, an, ao, ap, bs, bt, aq, ar, as, at, au, j int32
	var k, l, n, av, aw, ax, ay, az, aA, aB, aC, o, aD, p, w, aE int32
	var aF, aG, q int32
	var bu int64
	_, _, _ = aN, aT, bp
	B = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aI = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	if l3 == B {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 18254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 106951
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106331, b+16)
	a = m.M
b:
	aG = m.G1
	Fn11782(m, aG+18231, 750, aG+1278)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
n:
	J = 752
	if g != 0 {
		goto A
	}
	O = 0
B:
	P = 0
	j = P
	k = O
	l = P
	n = J
o:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if k == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if l == 0 {
		o = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		o = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
d:
	aD = m.G1
	Fn11782(m, aD+18231, o, aD+1278)
	a = m.M
	p = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		q = p
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		q = p
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
D:
	aU = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	g = aU
	goto n
E:
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
F:
	aO = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[186])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if G == 0 {
		goto D
	}
	aQ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	g = aQ
	goto n
l:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	e = s
	goto j
m:
	aJ = m.G1
	aK = Fn11968(m, l3, l1+l2<<2, b+72, b+68, l2, x, aJ+18254)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK < 0 {
		goto E
	}
	if l2 != 0 {
		e = i
		goto j
	}
	if i != 0 {
		e = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 18254
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+106331, b+48)
	a = m.M
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto m
e:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[187])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S == 0 {
		goto I
	}
	a0 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	h = a0
J:
	if h != 0 {
		goto K
	}
	W = 0
L:
	j = c
	k = W
	l = 0
	n = 753
	goto o
q:
	if 1073741823 < z {
		c = u
		goto e
	}
	Q = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		c = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = u
	goto e
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	u = N
	z = aX
	goto q
A:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G27
	if aV != aW {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K <= 1073741823 {
		goto O
	}
	c = g
	goto e
N:
	N = m.Env.PyNumber_Long(m, g)
	a = m.M
	if N != 0 {
		goto M
	}
	O = g
	goto B
O:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	u = g
	z = L
	goto q
I:
	a1 = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	h = a1
	goto J
f:
	a5 = m.G5
	if c == a5 {
		goto P
	}
	a6 = m.G5
	if d == a6 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = a7 * (1 - Y&3)
	if Z != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	f = d
a:
	if f == 0 {
		goto r
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aq != 0 {
		p = aq
		goto C
	}
	o = 752
	goto d
w:
	if 1073741823 < A {
		d = v
		goto f
	}
	X = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		d = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = v
	goto f
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	v = V
	A = a4
	goto w
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = m.G27
	if a2 != a3 {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T <= 1073741823 {
		goto U
	}
	d = h
	goto f
T:
	V = m.Env.PyNumber_Long(m, h)
	a = m.M
	if V != 0 {
		goto S
	}
	W = h
	goto L
U:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	v = h
	A = U
	goto w
r:
	j = c
	k = 0
	l = d
	n = J
	goto o
P:
	bq = m.G5
	br = m.Env.PyNumber_Or(m, bq, d)
	a = m.M
	f = br
	goto a
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	if ai == 0 {
		goto g
	}
	be = m.G39
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if be != aj {
		f = aj
		goto a
	}
	bf = m.G39
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto g
	}
	bg = m.G39
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = al
	if al != 0 {
		goto g
	}
	bh = m.G39
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+106731, b)
	a = m.M
	goto r
x:
	bb = m.G27
	af = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	if ag == 0 {
		goto k
	}
	bc = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	f = bc
	goto a
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&1 == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	f = c
	goto a
R:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = a8 * (1 - ab&3)
	if ac != 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	f = c
	goto a
V:
	a9 = m.Env.PyLong_FromSsize_t(m, ac|Z)
	a = m.M
	f = a9
	goto a
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, C, D, J, aN, aO, i, s, aP, aQ, aR, t, K int32
	var h, aS, L, aT, N, aU, u, aV, aW, aX, O, P, aY, f, aZ, a0 int32
	var Q, R, S, a1, v, E, T, c, a2, U, a3, V, a4, a5, g, a6 int32
	var a7, W, X, Y, a8, w, F, Z, e, a9, ba, aa, ab, bb, ac, ad int32
	var bc, bd, be, ae, bf, af, ag, bg, bh, ah, ai, bi, aj, bj, ak, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, d, am, an, ao int32
	var ap, aq, bw, bx, l, G, ar, as, at, by, bz, bA, bB, bC, bD, bE int32
	var bF, au, av, bG, n, aw, x, y, H, ax, ay, o, p, z, A, az int32
	var aA, j, aB, aC, aD, q, aE, aF, k, B, aG, aH, aI, r int32
	var bH, bI, bJ, aJ, aK int64
	var bK float64
	_, _, _ = aR, aX, bt
	I = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aM = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == I {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 24914
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+106331, b+16)
	a = m.M
b:
	aI = m.G1
	Fn11782(m, aI+24891, 771, aI+1278)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
q:
	if f == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G27
	if aZ != a0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= 1073741823 {
		goto B
	}
	c = f
h:
	a2 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[186])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if V == 0 {
		goto C
	}
	a4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	g = a4
D:
	if g != 0 {
		goto E
	}
	z = 0
	A = c
F:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		j = z
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		j = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = z
i:
	if j == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aD = m.G1
	Fn11782(m, aD+24891, 774, aD+1278)
	a = m.M
	k = 0
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		r = k
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		r = k
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = k
	goto e
G:
	aY = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	f = aY
	goto q
H:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[189])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if N == 0 {
		goto G
	}
	aU = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	f = aU
	goto q
o:
	if l2 != 1 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	h = t
	goto k
p:
	aN = m.G1
	aO = Fn11968(m, l3, l1+l2<<2, b+80, b+92, l2, C, aN+24914)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < 0 {
		goto H
	}
	if l2 != 0 {
		h = i
		goto k
	}
	if i != 0 {
		h = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 24914
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 106951
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106331, b+48)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto p
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		k = q
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		k = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = q
	goto j
c:
	if p == 0 {
		j = o
		goto i
	}
	z = o
	A = p
	goto F
r:
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		o = H
		p = x
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		o = H
		p = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = H
	p = x
	goto c
s:
	x = 0
	y = aw
	goto r
t:
	if 1073741823 < E {
		c = v
		goto h
	}
	T = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		c = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = v
	goto h
A:
	S = m.Env.PyNumber_Long(m, f)
	a = m.M
	if S == 0 {
		aw = f
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S
	E = a1
	goto t
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	v = f
	E = R
	goto t
C:
	a5 = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	g = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G27
	if a6 != a7 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W <= 1073741823 {
		goto L
	}
	e = g
m:
	a9 = m.G5
	if c == a9 {
		goto M
	}
	ba = m.G5
	if e == ba {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ab) {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bb * (1 - ab&3)
	if ac != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
a:
	if d == 0 {
		o = e
		p = c
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	bx = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[190])))
	if aq != bw {
		goto P
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G&1 == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		q = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
	q = l
	goto l
x:
	if 1073741823 < F {
		e = w
		goto m
	}
	Z = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto m
K:
	Y = m.Env.PyNumber_Long(m, g)
	a = m.M
	if Y == 0 {
		x = c
		y = g
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = Y
	F = a8
	goto x
L:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	w = g
	F = X
	goto x
M:
	bu = m.G5
	bv = m.Env.PyNumber_Subtract(m, bu, e)
	a = m.M
	d = bv
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai == 0 {
		goto g
	}
	bi = m.G39
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if bi != aj {
		d = aj
		goto a
	}
	bj = m.G39
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ak {
		goto g
	}
	bk = m.G39
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = al
	if al != 0 {
		goto g
	}
	bl = m.G39
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+106731, b)
	a = m.M
	o = e
	p = c
	goto c
u:
	bf = m.G27
	af = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto n
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	d = bg
	goto a
N:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if be&1 == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	d = c
	goto a
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = m.Env.PyLong_FromSsize_t(m, bc*(1-aa&3)-ac)
	a = m.M
	d = bd
	goto a
d:
	if n != 0 {
		q = n
		goto l
	}
	aw = d
	goto s
R:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto S
	}
	av = au
T:
	bG = m.Env.PyLong_FromLong(m, av+1)
	a = m.M
	n = bG
	goto d
P:
	bD = m.G25
	if aq != bD {
		goto U
	}
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bE = m.Env.PyFloat_FromDouble(m, base.F64_add(bK, float64(1)))
	a = m.M
	n = bE
	goto d
Q:
	as = G & 2
	at = int32(uint32(G) >> 3)
	if at == 1 {
		goto R
	}
	if at != 2 {
		goto V
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aJ = bI<<30 | bJ
	if as != 0 {
		goto W
	}
	aK = aJ
X:
	by = m.Env.PyLong_FromLongLong(m, aK+1)
	a = m.M
	n = by
	goto d
V:
	bz = m.G27
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = bC
	goto d
W:
	aK = 0 - aJ
	goto X
U:
	bF = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = bF
	goto d
S:
	av = 0 - au
	goto T
}
func Fn12197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aG, b, aH, y, z, F, aI, aJ, j, t, aK, aL, aM, u, G int32
	var c, aN, H, aO, I, aP, v, aQ, aR, aS, J, K, aT, n, aU, k int32
	var aV, aW, aX, L, N, O, w, A, aY, aZ, a0, P, Q, a1, a2, d int32
	var R, S, T, U, B, a3, a4, V, W, C, X, Y, Z, aa, D, a5 int32
	var a6, ab, ac, ad, ae, h, a7, af, a8, ag, a9, ba, e, bb, bc, bd int32
	var be, ah, ai, aj, ak, bf, bg, f, bh, al, bi, am, bj, bk, g, an int32
	var ao, ap, aq, ar, as, at, au, av, l, aw, ax, q, r, ay, o, p int32
	var az, aA, aB, aC, i, x, aD, aE, aF, s int32
	var bl int64
	_, _ = aM, aS
	E = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aH = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == E {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+106331, b)
	a = m.M
a:
	aF = m.G1
	Fn11782(m, aF+88875, 1998, aF+1278)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
k:
	if n == 0 {
		goto y
	}
	aU = m.G5
	if n != aU {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto A
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+52997)
	a = m.M
	q = 2001
	r = 0
e:
	ay = m.G1
	Fn11782(m, ay+88875, q, ay+1278)
	a = m.M
	o = r
	p = 0
l:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		i = p
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		i = p
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = i
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto d
B:
	aT = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	n = aT
	goto k
C:
	if j == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[191])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if I == 0 {
		goto B
	}
	aP = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	n = aP
	goto k
i:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto g
j:
	aI = m.G1
	aJ = Fn11968(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+89497)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto C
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+106331, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
n:
	o = h
	p = h
	goto l
o:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[193])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto F
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	e = a9
G:
	if e == 0 {
		goto b
	}
	bb = m.G26
	if e == bb {
		goto p
	}
	bc = m.G14
	if e == bc {
		goto p
	}
	bd = m.G5
	if e != bd {
		goto H
	}
p:
	be = m.G26
	ai = base.B2i32(e == be)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if ai == 0 {
		goto J
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[194])))
	f = m.Env.PyNumber_Add(m, h, bg)
	a = m.M
	if f == 0 {
		goto b
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[193])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto K
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
L:
	if g == 0 {
		l = f
		goto c
	}
	an = 0
	ao = Fn12010(m, f, g, an)
	a = m.M
	if ao == an {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	o = h
	p = ao
	goto l
y:
	ae = m.G1
	Fn11782(m, ae+88875, 1999, ae+1278)
	a = m.M
	i = 0
	goto f
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
N:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), D)
	a = m.M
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
	if ab != 0 {
		h = ab
		goto o
	}
	q = 2003
	r = D
	goto e
A:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	N = b + 68
	O = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[196])))
	if A != aY {
		goto P
	}
	P = 24
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(w+P)))
	if Q == 0 {
		goto u
	}
	a1 = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, N, -2147483646, 0)
	a = m.M
	d = a1
R:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	T = 2001
	if d != 0 {
		goto S
	}
	q = T
	r = 0
	goto e
u:
	a2 = m.Env.PyObject_VectorcallDict(m, w, N, int32(-2147483646), int32(0))
	a = m.M
	d = a2
	goto R
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aZ&8 == 0 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	P = a0
	goto Q
S:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
T:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	V = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), B)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto h
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Y = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X
U:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if V == 0 {
		q = T
		r = B
		goto e
	}
	h = V
	goto o
F:
	ba = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	e = ba
	goto G
b:
	q = 2004
	r = h
	goto e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
H:
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ah < 0 {
		l = e
		goto c
	}
	ai = ah
	goto I
M:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		l = f
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto c
J:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
	goto n
K:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto L
}
func Fn12354(m *base.Module, l0 int32) float64 {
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
	bb = m.G67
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
	bh = m.G67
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
