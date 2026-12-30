//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p123"
	"unsafe"
)

func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, w, x, J, aO, aP, g, y, K, z, L, h, aQ int32
	var N, O, aR, aS, aT, P, Q, A, R, u, B, k, S, T, aU, C int32
	var aV, l, U, V, aW, aX, aY, W, c, X, aZ, D, a0, n, Y, Z int32
	var a1, a2, a3, aa, d, a4, a5, E, F, ab, ac, ad, ae, i, af, e int32
	var ag, a6, f, ah, o, ai, aj, ak, al, am, an, a7, a8, G, H, ao int32
	var ap, aq, ar, j, as, p, at, au, av, aw, ax, ay, az, aA, aB, q int32
	var r, aC, aD, aE, aF, aG, aH, aI, s, v, aJ, aK, aL, t int32
	var a9 int64
	_ = aT
	I = 0
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aN = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	if l3 == I {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto b
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 51284
	aQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	if -1 < l2 {
		goto y
	}
	N = h + 7192
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = h + 27538
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, h+124398, b)
	a = m.M
b:
	aL = m.G1
	Fn907(m, aL+51262, 21, aL+4337)
	a = m.M
	t = 0
c:
	m.G0 = b + 32
	return t
l:
	T = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, C, aV)
	a = m.M
	if l == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		c = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	c = l
m:
	X = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if n == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	d = n
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	i = d
	af = b + 28
	e = 0
	ag = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	a6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if f == 0 {
		q = i
		r = e
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
G:
	o = m.Env.PyObject_Vectorcall(m, i, af, ag, f)
	a = m.M
	if e == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if o == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G12
	if a7 == a8 {
		goto H
	}
	j = 0
	as = b + 28
	p = c
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	au = Fn902(m, p, as, at)
	a = m.M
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
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if au != 0 {
		s = au
		goto J
	}
a:
	aI = m.G1
	Fn907(m, aI+51262, 32, aI+4337)
	a = m.M
	s = 0
J:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		t = s
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		t = s
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = s
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	S = k
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	k = u
	goto d
K:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= R {
		k = A
		goto d
	}
	u = A
	B = R
	goto h
L:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto K
	default:
		goto x
	}
k:
	aO = m.G1
	aP = Fn946(m, l3, l1+l2<<2, b+24, b+20, l2, w, aO+51284)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aP < 0 {
		goto L
	}
	if g != 0 {
		S = g
		goto l
	}
	y = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if K < 1073741824 {
		u = y
		B = K
		goto h
	}
	k = y
	goto d
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	goto k
M:
	z = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if L < 1073741824 {
		u = z
		B = L
		goto h
	}
	k = z
	goto d
y:
	N = h + 6718
	goto z
A:
	O = h + 124857
	goto B
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, V, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn904(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto m
o:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if r == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if q == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
f:
	aB = 0
	q = aB
	r = aB
	goto o
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, Z, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn904(m, D)
	a = m.M
	if aa == 0 {
		goto f
	}
	d = aa
	goto n
E:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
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
	i = E
	af = b + 24
	e = F
	ag = 1
	goto F
H:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
T:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	j = H
	as = b + 24
	p = G
	at = 2
	goto I
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aI, b, aJ, x, y, J, aK, aL, j, z, K, A, L, k, aM int32
	var N, O, aN, aO, aP, P, Q, B, R, t, C, n, D, S, aQ, E int32
	var aR, o, T, U, aS, aT, aU, V, c, W, aV, F, aW, p, X, Y int32
	var aX, aY, aZ, Z, aa, e, a0, a1, u, g, ab, ac, ad, ae, a2, af int32
	var G, a3, ag, h, q, r, ah, ai, aj, f, ak, al, am, an, ao, ap int32
	var aq, ar, as, a4, a5, at, au, av, aw, l, i, ax, ay, az, aA, aB int32
	var aC, aD, a6, H, v, aE, d, w, aF, aG, aH, s int32
	var a7 int64
	_ = aP
	I = 0
	aI = m.G0
	b = aI - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aJ = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 58975
	aM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if -1 < l2 {
		goto y
	}
	N = k + 7192
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = k + 27538
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, k+124398, b)
	a = m.M
b:
	aH = m.G1
	Fn907(m, aH+58953, 94, aH+4337)
	a = m.M
	s = 0
c:
	m.G0 = b + 48
	return s
k:
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	c = o
l:
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, F, aW)
	a = m.M
	if p == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	e = p
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G12
	if a0 != a1 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
F:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	a2 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if af == 0 {
		goto H
	}
	h = af
	q = u
	r = g
	ah = b + 32
	ai = 2
I:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
J:
	f = m.Env.PyObject_Vectorcall(m, q, ah, ai, h)
	a = m.M
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f != 0 {
		goto K
	}
	as = m.G1
	Fn907(m, as+58953, 95, as+4337)
	a = m.M
	d = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		s = d
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		s = d
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = d
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	D = n
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
	n = t
	goto d
L:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= R {
		n = B
		goto d
	}
	t = B
	C = R
	goto g
M:
	if j == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto x
	}
j:
	aK = m.G1
	aL = Fn946(m, l3, l1+l2<<2, b+32, b+28, l2, x, aK+58975)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aL < 0 {
		goto M
	}
	if j != 0 {
		D = j
		goto k
	}
	z = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K < 1073741824 {
		t = z
		C = K
		goto g
	}
	n = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	goto j
N:
	A = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		t = A
		C = L
		goto g
	}
	n = A
	goto d
y:
	N = k + 6718
	goto z
A:
	O = k + 124857
	goto B
r:
	if 1073741823 < H {
		d = v
		goto a
	}
	aE = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = v
	goto a
P:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		goto Q
	}
	aD = m.G1
	Fn907(m, aD+58953, 98, aD+4337)
	a = m.M
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = a6
	v = aC
	goto r
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if i == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aB = m.G1
	Fn907(m, aB+58953, 95, aB+4337)
	a = m.M
	d = 0
	goto a
t:
	aa = m.G1
	Fn907(m, aa+58953, 95, aa+4337)
	a = m.M
	d = 0
	goto a
C:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto R
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	V = Fn904(m, E)
	a = m.M
	if V == 0 {
		goto t
	}
	c = V
	goto l
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto u
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ != 0 {
		goto S
	}
	l = c
	i = 0
	goto e
u:
	Z = Fn904(m, F)
	a = m.M
	if Z != 0 {
		e = Z
		goto m
	}
	l = c
	i = 0
	goto e
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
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
	l = u
	i = e
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if ag == G {
		l = c
		i = e
		goto e
	}
	h = ag
	q = c
	r = G
	ah = b + 36
	ai = -2147483647
	goto I
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&32 == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(at <= 1073741823) {
		d = f
		goto a
	}
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	H = au
	v = f
	goto r
}
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, R, aM, S, C, D, T, E, U, aN, aO, V, q, W, F int32
	var aP, r, aQ, aR, aS, s, X, Y, t, Z, G, H, aa, u, ab, d int32
	var ac, g, ad, c, aT, ae, af, aU, j, I, h, aV, ag, ah, ai, aW int32
	var aX, aY, v, aj, ak, al, am, J, an, ao, ap, aq, k, ar, K, L int32
	var N, aZ, a0, O, as, a1, a2, a3, a4, P, a5, a6, l, at, w, n int32
	var au, av, aw, ax, Q, a7, ay, az, o, a8, i, aA, aB, a9, ba, x int32
	var y, z, aC, aD, aE, aF, bb, bc, bd, be, bf, f, aG, e, A, aH int32
	var aI, B, aJ, aK, p int32
	var bg int64
	_, _, _, _ = aS, aV, aY, bf
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	R = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54563
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ag = h + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto A
	}
	ah = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto C
	}
	ai = h + 27538
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	al = m.G1
	Fn992(m, al+54529, 22, al+4056)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		p = e
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		p = e
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		p = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = e
	goto e
a:
	aG = m.G1
	Fn992(m, aG+54529, f, aG+4056)
	a = m.M
	e = 0
	goto b
o:
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, bc+65605, b+32)
	a = m.M
	f = 26
	goto a
E:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		e = x
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = x
	goto b
p:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = y
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = y
	goto a
c:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if n == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	e = g
	goto b
f:
	n = base.B2i32(w < 1)
	goto c
k:
	if l != 0 {
		goto G
	}
	n = 1
	goto c
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = a5 - a6
	goto k
r:
	if 0 <= P {
		n = P
		goto c
	}
	y = 24
	z = c
	goto p
s:
	a3 = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	a4 = Fn1092(m, a3)
	a = m.M
	P = a4
	goto r
I:
	a1 = m.G10
	if af != a1 {
		goto s
	}
	a2 = Fn1091(m, c, d)
	a = m.M
	P = a2
	goto r
t:
	if k == 0 {
		n = ae
		goto c
	}
	if k == 1 {
		goto H
	}
	ar = k<<2 + 8
	K = d + ar
	L = k
	N = c + ar
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	O = aZ - a0
	if uint32(L) < 2 {
		l = O
		goto k
	}
	as = -4
	if O == 0 {
		K = K + as
		L = L + -1
		N = N + as
		goto J
	}
	l = O
	goto k
K:
	am = 3
	J = j & am
	an = I & am
	if uint32(J) <= uint32(an) {
		goto L
	}
	w = -1
	goto f
g:
	ac = 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = m.Env.PyObject_Size(m, g)
	a = m.M
	if ad == -1 {
		f = ac
		goto a
	}
	c = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if c == 0 {
		f = ac
		goto a
	}
	aT = m.G5
	if c == aT {
		goto s
	}
	ae = 1
	if c == d {
		n = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G26
	if af != aU {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != I {
		goto K
	}
	k = int32(uint32(j) >> 3)
	goto t
l:
	switch l2 + -1 {
	case 0:
		G = 0
		goto u
	case 1:
		goto M
	default:
		goto x
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aN = m.G1
	aO = Fn1090(m, l3, l1+l2<<2, b+72, b+88, l2, C, aN+54563)
	a = m.M
	if aO < 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V != 0 {
		F = V
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	F = q
N:
	if l2 != 0 {
		d = F
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		d = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 54563
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 124857
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+124398, b+48)
	a = m.M
	goto h
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto n
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if G != 0 {
		d = G
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	d = u
	goto g
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	G = t
	goto u
y:
	ag = h + 7192
	goto z
A:
	ah = 1
	goto B
C:
	ai = h + 124857
	goto D
L:
	if !(uint32(an) <= uint32(J)) {
		w = 1
		goto f
	}
	ao = 3
	ap = int32(uint32(j) >> (uint(ao) % 32))
	aq = (ap - int32(uint32(I)>>(uint(ao)%32))) * (1 - J)
	if aq != 0 {
		w = aq
		goto f
	}
	k = ap
	goto t
G:
	if j&2 != 0 {
		goto U
	}
	at = l
V:
	w = at
	goto f
U:
	at = 0 - l
	goto V
F:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if Q == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if a7 == 0 {
		goto o
	}
	ay = 26
	az = m.G5
	o = m.Env.PySlice_New(m, az, d, az)
	a = m.M
	if o == 0 {
		f = ay
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if i == 0 {
		f = ay
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[9])))
	x = m.Env.PyNumber_Add(m, i, ba)
	a = m.M
	if x != 0 {
		goto E
	}
	y = 26
	z = i
	goto p
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, j, aK, C, aL, k, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, l, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, n, aW, aX int32
	var ai, aY, o, aj, ak, h, al, am, an, ao, ap, aq, e, p, ar, as int32
	var q, at, au, r, av, aw, ax, s, aZ, a0, a1, t, ay, az, u, aA int32
	var aB, v, aC, aD, aE, i int32
	var a2, a3, w int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 25433
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+124398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aE = m.G1
	Fn992(m, aE+25399, 51, aE+4056)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+124398, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aS != 36 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+954676+aa<<2)+872))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	aT = m.Env.PyObject_Init(m, d, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	o = Fn1101(m, aW, aV+410, aX, c, ai, ai, aY)
	a = m.M
	if o == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = o
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = o
		goto q
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn1090(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+25433)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		j = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	j = P
D:
	if 1 < uint32(l2) {
		f = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = j
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	D = k
	goto r
u:
	V = g + 7192
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn992(m, al+25399, 51, al+4056)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+124398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn2443(m, ax+87357, 188, ax+3187)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 87387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+124398, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn2528(m, l3, G, b+64, b+96, l2, i, aG+87387)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn2528(m, l3, G, b+64, b+96, l2, i, aB+87387)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn2443(m, ag+87357, 196, ag+3187)
	a = m.M
	f = 0
	goto q
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, B, C, F, av, aw, f, q, ax, ay, az, r, G int32
	var g, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, d, j, L int32
	var t, N, aH, O, P, h, aI, aJ, Q, R, S, T, e, U, k, u int32
	var v, w, x, aK, c, aL, V, y, W, X, Y, Z, aa, ab, ac, ad int32
	var aM, aN, D, aO, aP, aQ, l, ae, af, ag, aR, aS, aT, i, ah, ai int32
	var aU, aV, aj, ak, al, n, o, am, an, z, A, ao, ap, aq, p int32
	var aW, ar, as int64
	_, _, _, _ = az, aF, aI, aS
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	au = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == E {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+124398, b)
	a = m.M
a:
	aq = m.G1
	Fn2443(m, aq+44359, 372, aq+3187)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if d == j {
		n = j
		o = j
		goto c
	}
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[25])))
	if N < 1 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aH != 20 {
		goto j
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[25]))) = P
	h = *(*int32)(unsafe.Add(a, uint32(O+966164+P<<2)+1668))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	aI = m.Env.PyObject_Init(m, h, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
v:
	k = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	c = m.Env.X_PyObject_GC_New(m, aK)
	a = m.M
	if c == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aL = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1226
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
w:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(y)
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	if v == y {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	if w == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	if u == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	if x == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if aM == D {
		goto x
	}
	aO = m.G1
	aP = m.G9
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+54673)
	a = m.M
	n = D
	o = c
c:
	Fn2420(m, n)
	a = m.M
	Fn2420(m, o)
	a = m.M
	am = m.G1
	Fn2443(m, am+44359, 379, am+3187)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		p = j
		goto b
	}
	z = an
	A = j
y:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		p = A
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		p = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	goto b
z:
	aG = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	d = aG
	goto i
A:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto z
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	d = aC
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	g = r
	goto e
h:
	av = m.G1
	aw = Fn2528(m, l3, l1+l2<<2, b+64, b+76, l2, B, av+44395)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto A
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 44395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124398, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto h
f:
	n = d
	o = 0
	goto c
x:
	aR = m.G5
	aS = Fn2461(m, c, aR, b+64)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 0 {
		goto D
	}
	n = 0
	o = c
	goto c
d:
	ae = m.G1
	Fn2443(m, ae+33991, 379, ae+3187)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+152))
	Q = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if Q != 0 {
		e = Q
		goto u
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto d
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto d
D:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	aj = m.Env.PyUnicode_Join(m, aV, i)
	a = m.M
	if aj == 0 {
		n = i
		o = 0
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	z = g
	A = aj
	goto y
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, D, E, g, aI, x, y, F, G, H, aJ, aK, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, z, U, p, aL, aM, aN int32
	var V, aO, A, aP, i, W, X, aQ, aR, aS, Y, d, aT, Z, aU, aa int32
	var aV, aW, f, q, ab, aX, aY, j, k, ac, ad, B, C, ae, af, e int32
	var c, r, s, aZ, ag, a0, h, ah, t, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, u, aA, aB, aC int32
	var aD, v, a1, a2, a3, aE, aF, aG, n int32
	var a4 int64
	_, _ = aN, a3
	w = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	D = 1
	if D < l2 {
		goto s
	}
	E = D
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if g == 0 {
		n = w
		goto c
	}
	aI = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	if l2 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
u:
	G = 1
	if l2 < G {
		goto w
	}
	H = G
x:
	aJ = m.G1
	aK = Fn2528(m, l3, l1+l2<<2, b+64, b+60, H, x, aJ+96687)
	a = m.M
	if aK < 0 {
		goto y
	}
	if 0 < l2 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto z
	}
	K = l2
	L = J
A:
	if I == 0 {
		goto j
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto A
	}
	P = N
z:
	if uint32(l2+6) < 7 {
		goto d
	}
	Q = P + -1
B:
	if I == 0 {
		goto j
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto B
	}
d:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
k:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto D
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aV
E:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < q {
		goto l
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G12
	if aX == aY {
		goto G
	}
	e = f
	c = 0
	r = -2147483647
	s = b + 68
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	ag = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	if h == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
I:
	t = m.Env.PyObject_Vectorcall(m, e, s, r, h)
	a = m.M
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if t == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		n = l
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
c:
	m.G0 = b + 80
	return n
s:
	E = l2
	goto t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aG = m.G1
	Fn2443(m, aG+96650, 510, aG+3187)
	a = m.M
	n = w
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 96687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+124398, b+32)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto d
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
w:
	H = l2
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 96687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124398, b)
	a = m.M
	goto b
a:
	az = m.G1
	Fn2443(m, az+96650, 511, az+3187)
	a = m.M
	l = 0
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, X, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn2446(m, A)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto k
D:
	aW = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aW
	goto E
r:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
F:
	if 1073741823 < q {
		goto a
	}
	ax = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto r
G:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
N:
	B = 2
	C = b + 64
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	r = B
	s = C
	goto e
H:
	if c == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		ay = e
		goto r
	}
	goto a
	goto a
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, D, E, g, aI, x, y, F, G, H, aJ, aK, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, z, U, p, aL, aM, aN int32
	var V, aO, A, aP, i, W, X, aQ, aR, aS, Y, d, aT, Z, aU, aa int32
	var aV, aW, f, q, ab, aX, aY, j, k, ac, ad, B, C, ae, af, e int32
	var c, r, s, aZ, ag, a0, h, ah, t, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, u, aA, aB, aC int32
	var aD, v, a1, a2, a3, aE, aF, aG, n int32
	var a4 int64
	_, _ = aN, a3
	w = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	D = 1
	if D < l2 {
		goto s
	}
	E = D
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if g == 0 {
		n = w
		goto c
	}
	aI = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	if l2 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
u:
	G = 1
	if l2 < G {
		goto w
	}
	H = G
x:
	aJ = m.G1
	aK = Fn2528(m, l3, l1+l2<<2, b+64, b+60, H, x, aJ+97211)
	a = m.M
	if aK < 0 {
		goto y
	}
	if 0 < l2 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto z
	}
	K = l2
	L = J
A:
	if I == 0 {
		goto j
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto A
	}
	P = N
z:
	if uint32(l2+6) < 7 {
		goto d
	}
	Q = P + -1
B:
	if I == 0 {
		goto j
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto B
	}
d:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
k:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto D
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aV
E:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < q {
		goto l
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G12
	if aX == aY {
		goto G
	}
	e = f
	c = 0
	r = -2147483647
	s = b + 68
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	ag = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	if h == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
I:
	t = m.Env.PyObject_Vectorcall(m, e, s, r, h)
	a = m.M
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if t == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		n = l
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
c:
	m.G0 = b + 80
	return n
s:
	E = l2
	goto t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aG = m.G1
	Fn2443(m, aG+97174, 513, aG+3187)
	a = m.M
	n = w
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 97211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+124398, b+32)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto d
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
w:
	H = l2
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 97211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124398, b)
	a = m.M
	goto b
a:
	az = m.G1
	Fn2443(m, az+97174, 514, az+3187)
	a = m.M
	l = 0
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, X, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn2446(m, A)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto k
D:
	aW = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aW
	goto E
r:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
F:
	if 1073741823 < q {
		goto a
	}
	ax = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto r
G:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
N:
	B = 2
	C = b + 64
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	r = B
	s = C
	goto e
H:
	if c == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		ay = e
		goto r
	}
	goto a
	goto a
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, Q, aD, o, R, C, S, D, T, E, aE, aF, F, U, G int32
	var V, p, aG, aH, aI, H, aJ, aK, W, I, J, X, aL, Y, Z, K int32
	var g, h, aM, aN, aO, aP, aa, c, ab, aQ, q, aR, aS, aT, aU, ac int32
	var L, aV, ad, aW, aX, d, ae, aY, N, aZ, af, a0, a1, a2, a3, r int32
	var ag, ah, s, a4, a5, j, k, ai, aj, t, i, ak, u, v, e, al int32
	var am, an, a6, ao, ap, aq, ar, w, O, P, as, f, x, at, au, y int32
	var av, aw, l, z, a7, a8, a9, A, ax, ay, B, az, aA, aB, n int32
	var ba int64
	_, _ = aI, a9
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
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
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+124398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	aB = m.G1
	Fn3188(m, aB+13775, 357, aB+2677)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 13784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+124398, b+32)
	a = m.M
	goto b
u:
	l = g + 2
	goto a
v:
	l = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	aT = m.Env.PyObject_HasAttrWithError(m, c, aS)
	a = m.M
	switch aT + 1 {
	case 0:
		u = q
		v = 359
		e = q
		goto g
	case 1:
		goto x
	default:
	}
	i = Fn3339(m, c, aQ, 1)
	a = m.M
	if i != 0 {
		goto y
	}
	ak = 362
z:
	u = 0
	v = ak
	e = q
g:
	Fn3163(m, u)
	a = m.M
	al = m.G1
	Fn3188(m, al+13775, v, al+2677)
	a = m.M
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	O = c
	P = a6
A:
	if 1073741823 < P {
		f = w
		goto i
	}
	as = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	if as != 0 {
		f = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = f
	goto d
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto B
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
C:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if aL == 0 {
		l = I
		goto a
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto C
	}
	K = Y
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 72 + K<<2
D:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		l = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto E
	}
	l = g + 1
	goto a
r:
	H = 0
	aJ = m.G1
	aK = Fn3302(m, l3, R, b+56, H, b+72, l2, o, aJ+13784, H)
	a = m.M
	if aK < H {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	aE = m.G1
	aF = Fn3302(m, l3, R, b+56, E, b+72, l2, o, aE+13784, E)
	a = m.M
	if aF < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
E:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto v
	}
	aa = g + 4
	if aa != 2 {
		g = aa
		h = h + 16
		goto D
	}
	goto e
y:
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
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		f = i
		goto i
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	w = i
	O = i
	P = ar
	goto A
x:
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto J
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	d = aW
K:
	ae = 360
	if d == 0 {
		ak = ae
		goto z
	}
	aY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[42])))
	aZ = m.G5
	if N == aZ {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	a1 = m.G27
	if af == a1 {
		goto p
	}
	if a0&268435456 == 0 {
		goto p
	}
L:
	a2 = m.Env.PyNumber_Remainder(m, N, d)
	a = m.M
	r = a2
M:
	if r == 0 {
		u = d
		v = ae
		e = q
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	j = Fn3215(m, a5, b+60, -2147483647, s)
	a = m.M
	if j == s {
		t = s
		goto k
	}
	k = 0
	Fn3223(m, j, k, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		t = k
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		t = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = k
k:
	u = t
	v = 361
	e = r
	goto g
J:
	aX = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	d = aX
	goto K
p:
	a3 = m.Env.PyUnicode_Format(m, N, d)
	a = m.M
	r = a3
	goto M
}
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, D, as, l, E, s, F, t, G, u, at, au, v, H, w int32
	var I, n, av, aw, ax, x, ay, az, J, y, z, K, aA, L, N, A int32
	var h, i, aB, aC, aD, aE, O, c, f, P, aF, aG, e, Q, R, S int32
	var aH, aI, aJ, aK, T, U, V, aL, B, W, aM, aN, d, aO, X, aP int32
	var Y, aQ, aR, Z, aa, ab, ac, ad, ae, af, ag, aS, o, C, ah, g int32
	var ai, aj, ak, al, j, p, aT, aU, aV, q, am, an, r, ao, ap, aq int32
	var k int32
	var aW int64
	_, _ = ax, aV
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aW = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124398, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aq = m.G1
	Fn3445(m, aq+54993, 279, aq+4445)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 55010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+124398, b+32)
	a = m.M
	goto c
u:
	j = h + 2
	goto a
v:
	j = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if e != 0 {
		goto x
	}
	S = m.G1
	Fn3445(m, S+54993, 280, S+4445)
	a = m.M
	g = 0
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if c == 0 {
		k = g
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		k = g
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
n:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	K = J
z:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA == 0 {
		j = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto z
	}
	A = L
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = A
	i = b + 72 + A<<2
A:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB == 0 {
		j = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aC != 0 {
		goto B
	}
	j = h + 1
	goto a
r:
	x = 0
	ay = m.G1
	az = Fn3571(m, l3, E, b+56, x, b+72, l2, l, ay+55010, x)
	a = m.M
	if az < x {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	at = m.G1
	au = Fn3571(m, l3, E, b+56, u, b+72, l2, l, at+55010, u)
	a = m.M
	if au < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aE == 0 {
		goto v
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto A
	}
	goto f
x:
	aH = m.G18
	if c == aH {
		goto o
	}
	aI = m.G17
	if c == aI {
		goto o
	}
	aJ = m.G5
	if c != aJ {
		goto G
	}
o:
	aK = m.G18
	U = base.B2i32(c == aK)
H:
	if U == 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	d = c
i:
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if Y == 0 {
		goto J
	}
	aQ = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, X, d)
	a = m.M
	Z = aQ
K:
	if Z < 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto M
	}
	g = e
	goto g
q:
	if 1073741823 < C {
		g = o
		goto g
	}
	ah = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		g = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = o
	goto g
b:
	ag = m.G1
	Fn3445(m, ag+54993, 281, ag+4445)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	o = 0
	C = aS
	goto q
G:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto b
	}
	U = T
	goto H
I:
	aL = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[47])))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		d = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	d = aN
	goto i
J:
	aR = m.Env.PyObject_SetAttr(m, e, X, d)
	a = m.M
	Z = aR
	goto K
L:
	if d == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
M:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	o = e
	C = ad
	goto q
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aD, b, aE, o, O, u, P, v, aF, aG, w, aH, aI, aJ, p int32
	var aK, aL, aM, x, Q, R, aN, y, aO, j, S, q, aP, aQ, aR, T int32
	var aS, aT, aU, U, e, aV, V, aW, W, aX, aY, c, z, X, Y, aZ int32
	var k, a0, a1, A, a2, a3, a4, f, a5, a6, a7, a8, a9, B, Z, aa int32
	var ab, ac, ba, l, ad, ae, af, C, ag, ah, D, ai, aj, ak, al, bb int32
	var g, bc, bd, be, d, am, an, bf, bg, bh, ao, ap, r, aq, ar, as int32
	var at, E, F, G, au, H, I, J, K, L, av, h, i, aw, ax, s int32
	var ay, az, t, aA, aB, aC, n int32
	var bi int64
	_, _ = aM, aR
	N = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aE = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == N {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+124398, b)
	a = m.M
a:
	aC = m.G1
	Fn3445(m, aC+98254, 630, aC+4445)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
c:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		n = h
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto b
g:
	Fn3426(m, J)
	a = m.M
	Fn3426(m, I)
	a = m.M
	Fn3426(m, H)
	a = m.M
	av = m.G1
	Fn3445(m, av+98254, L, av+4445)
	a = m.M
	h = 0
	i = K
	goto c
h:
	au = 0
	H = E
	I = F
	J = au
	K = au
	L = G
	goto g
m:
	at = 0
	E = at
	F = at
	G = 631
	goto h
i:
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if W == 0 {
		goto v
	}
	aX = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = aX
w:
	z = 631
	if c != 0 {
		goto x
	}
	E = 0
	F = e
	G = z
	goto h
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto z
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, T, aT)
	a = m.M
	if aU == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	U = Fn3464(m, y)
	a = m.M
	if U == 0 {
		goto m
	}
	e = U
	goto i
j:
	R = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if j == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	e = j
	goto i
k:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
s:
	w = 0
	aH = m.G1
	aI = Fn3571(m, l3, O, b+64, w, b+60, l2, o, aH+99176, w)
	a = m.M
	if aI < w {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+124398, b+32)
	a = m.M
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = 0
	aF = m.G1
	aG = Fn3571(m, l3, O, b+64, v, b+60, l2, o, aF+99176, v)
	a = m.M
	if v <= aG {
		goto j
	}
	goto l
v:
	aY = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = aY
	goto w
x:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[52])))
	a0 = m.G5
	if k != a0 {
		goto C
	}
	a1 = m.G5
	if c != a1 {
		goto d
	}
	l = 1
e:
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
	if l == 0 {
		goto D
	}
	af = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= ag {
		g = C
		goto p
	}
	aj = af + 974232
	ak = ag
	al = C
E:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = bb
p:
	bc = m.G5
	if g != bc {
		d = g
		goto F
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[54])))
	d = be
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
G:
	an = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn3662(m, b+64, 3, bh+ao, ap<<25>>31+int32(uint32(ap)>>2)&ao)
	a = m.M
	if r != 0 {
		goto H
	}
	aq = 0
	H = aq
	I = aq
	J = d
	K = g
	L = 632
	goto g
I:
	ba = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(ba != 0)
	goto e
d:
	f = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if f != 0 {
		goto J
	}
	E = c
	F = 0
	G = z
	goto h
C:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G10
	if A == a2 {
		goto d
	}
	a3 = m.G26
	if A != a3 {
		goto K
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
K:
	a4 = m.G27
	if A != a4 {
		goto d
	}
	if c != k {
		goto I
	}
	l = 1
	goto e
J:
	a5 = m.G18
	if f == a5 {
		goto q
	}
	a6 = m.G17
	if f == a6 {
		goto q
	}
	a7 = m.G5
	if f != a7 {
		goto L
	}
q:
	a8 = m.G18
	B = base.B2i32(f == a8)
M:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ab = 0
	if ab <= B {
		l = B
		goto e
	}
	ac = 0
	H = c
	I = ac
	J = ab
	K = ac
	L = z
	goto g
L:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	B = a9
	goto M
D:
	ah = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[57])))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		g = D
		goto p
	}
	aj = ah + 973988
	ak = ai
	al = D
	goto E
H:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		h = r
		i = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = r
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = r
	i = g
	goto c
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, w, x, E, y, aC, aD, F, aE, G, aF, H, z int32
	var aG, o, aH, aI, aJ, p, I, J, A, K, aK, L, aL, N, q, O int32
	var P, aM, B, aN, i, Q, r, aO, aP, aQ, s, R, S, T, U, aR int32
	var aS, aT, V, c, aU, W, aV, X, aW, aX, d, t, Y, aY, aZ, g int32
	var e, Z, aa, ab, ac, a0, ad, C, a1, ae, f, j, k, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, h, as, at, au, av, l int32
	var u, aw, ax, v, ay, az, n int32
	var a2 int64
	_, _ = aJ, aQ
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a2 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+124398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	T = m.G1
	Fn3445(m, T+13331, 848, T+4445)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = l
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		n = l
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
a:
	av = m.G1
	Fn3445(m, av+13331, 853, av+4445)
	a = m.M
	l = 0
	goto m
h:
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if X == 0 {
		goto u
	}
	aW = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aW
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	Y = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G12
	if aY != aZ {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a0 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	if ad == 0 {
		goto A
	}
	f = ad
	j = g
	k = e
	af = b + 64
	ag = 2
B:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, j, af, ag, f)
	a = m.M
	if k == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ai == 0 {
		goto a
	}
	l = ai
	goto m
D:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto E
	}
	aR = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	V = Fn3464(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto h
j:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	B = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aM, B, aN)
	a = m.M
	if i == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		c = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	c = i
	goto h
k:
	if l2 != 1 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aK = m.G18
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < L {
		goto G
	}
	aL = m.G18
	*(*int32)(unsafe.Add(a, uint32(aL))) = L + 1
G:
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	q = N
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	y = 0
	aC = m.G1
	aD = Fn3571(m, l3, l1+l2<<2, b+64, y, b+56, l2, w, aC+13344, y)
	a = m.M
	if aD < y {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != 0 {
		z = F
		goto H
	}
	aE = m.G18
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < G {
		goto I
	}
	aF = m.G18
	*(*int32)(unsafe.Add(a, uint32(aF))) = G + 1
I:
	H = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	z = H
H:
	if l2 != 0 {
		q = z
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG != 0 {
		q = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 13344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+124398, b+32)
	a = m.M
	goto e
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto l
u:
	aX = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aX
	goto v
r:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto a
	}
	au = h
	goto r
K:
	h = d
	goto d
w:
	if 1073741823 < t {
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		au = c
		goto r
	}
	goto a
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		h = g
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		h = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
	if ae == C {
		goto K
	}
	f = ae
	j = d
	k = C
	af = b + 68
	ag = -2147483647
	goto B
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, ay, az, g, n, aA, aB, aC, o, B int32
	var c, aD, C, aE, D, aF, p, aG, aH, aI, E, F, aJ, d, q, aK int32
	var aL, aM, aN, G, H, I, J, aO, K, aP, L, aQ, aR, e, N, O int32
	var aS, aT, i, P, v, Q, R, S, aU, aV, T, U, V, w, W, x int32
	var aW, aX, h, X, aY, aZ, r, Y, Z, aa, ab, ac, ad, a0, ae, a1 int32
	var af, a2, a3, a4, a5, ag, ah, ai, s, aj, ak, al, am, an, f, ao int32
	var y, ap, aq, ar, as, j, k, at, au, av, l int32
	var a6 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == z {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+124398, b)
	a = m.M
b:
	av = m.G1
	Fn4106(m, av+55467, 209, av+3479)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	q = 210
	if d == 0 {
		f = q
		goto a
	}
	aK = m.G18
	if d == aK {
		goto j
	}
	aL = m.G17
	if d == aL {
		goto j
	}
	aM = m.G5
	if d != aM {
		goto s
	}
j:
	aN = m.G18
	H = base.B2i32(d == aN)
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if H == 0 {
		goto d
	}
	aO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[63])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if L == 0 {
		goto u
	}
	aQ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = aQ
v:
	if e == 0 {
		f = q
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
w:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto e
	}
	v = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		R = v
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q
x:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		f = q
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[65])))
	T = Fn4206(m, i, aV)
	a = m.M
	if 0 <= T {
		goto y
	}
	s = i
z:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		f = q
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	al = 210
	if ak != 0 {
		f = al
		goto a
	}
	am = s
	an = al
A:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	f = an
a:
	ao = m.G1
	Fn4106(m, ao+55467, f, ao+3479)
	a = m.M
	y = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == y {
		l = y
		goto c
	}
	j = y
	k = ap
l:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		l = j
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
B:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto i
C:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto B
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto i
g:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	ay = m.G1
	az = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+55482)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+124398, b+32)
	a = m.M
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
d:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		j = aq
		k = c
		goto l
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	j = as
	k = c
	goto l
s:
	G = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= G {
		H = G
		goto t
	}
	s = d
	goto z
u:
	aR = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aR
	goto v
y:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if T == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto F
	}
	W = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	x = W
F:
	aW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	if h == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
H:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	r = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), h)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if r != 0 {
		goto I
	}
	f = 211
	goto a
G:
	if x <= 1073741823 {
		goto J
	}
	f = 211
	goto a
I:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if af == 0 {
		goto K
	}
	a2 = m.G5
	a3 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, a2)
	a = m.M
	ag = a3
L:
	if 0 <= ag {
		goto d
	}
	f = 212
	goto a
K:
	a4 = m.G5
	a5 = m.Env.PyObject_SetAttr(m, c, ae, a4)
	a = m.M
	ag = a5
	goto L
J:
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = 211
	if ah != 0 {
		f = ai
		goto a
	}
	am = c
	an = ai
	goto A
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, n, C, t, D, u, E, au, av, v, F, w, G int32
	var o, aw, ax, ay, az, aA, H, x, y, I, aB, J, K, z, g, h int32
	var aC, aD, aE, aF, L, aG, N, i, c, aH, O, aI, aJ, d, p, aK int32
	var aL, aM, aN, P, Q, R, S, aO, T, aP, U, aQ, aR, e, V, W int32
	var aS, aT, X, Y, A, Z, aa, ab, ac, aU, aV, ad, ae, af, ag, ah int32
	var f, ai, j, aj, ak, al, am, k, q, aW, aX, aY, r, an, ao, s int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aY
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aZ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ar = m.G1
	Fn4106(m, ar+59649, 238, ar+3479)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+124398, b+32)
	a = m.M
	goto c
t:
	k = g + 2
	goto b
u:
	k = g + 3
	goto b
f:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[63])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if O == 0 {
		goto v
	}
	aI = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aI
w:
	p = 239
	if d == 0 {
		f = p
		goto a
	}
	aK = m.G18
	if d == aK {
		goto k
	}
	aL = m.G17
	if d == aL {
		goto k
	}
	aM = m.G5
	if d != aM {
		goto x
	}
k:
	aN = m.G18
	Q = base.B2i32(d == aN)
y:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if Q == 0 {
		goto z
	}
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[63])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto A
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aQ
B:
	V = 240
	if e == 0 {
		f = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	X = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		aa = A
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if X == 0 {
		f = V
		goto a
	}
	j = X
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if i == 0 {
		l = j
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		l = j
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto e
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto E
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
F:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		k = x
		goto b
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto F
	}
	z = J
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = z
	h = b + 72 + z<<2
G:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto H
	}
	k = g + 1
	goto b
q:
	az = m.G1
	aA = Fn4198(m, l3, C, b+56, b+72, l2, n, az+59664)
	a = m.M
	if aA < 0 {
		goto c
	}
	goto o
i:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	au = m.G1
	av = Fn4198(m, l3, C, b+56, b+72, l2, n, au+59664)
	a = m.M
	if av < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
H:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto u
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto G
	}
	goto f
v:
	aJ = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aJ
	goto w
a:
	ai = m.G1
	Fn4106(m, ai+59649, f, ai+3479)
	a = m.M
	j = 0
	goto m
M:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		f = p
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto a
x:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		goto M
	}
	Q = P
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ad != 0 {
		j = ad
		goto m
	}
	f = 242
	goto a
A:
	aR = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = aR
	goto B
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ar, b, as, v, w, D, at, au, g, p, av, aw, ax, q, E int32
	var c, F, G, ay, az, h, H, I, x, d, r, J, K, y, aA, aB int32
	var L, N, aC, z, aD, l, O, s, aE, aF, aG, P, Q, R, aH, aI int32
	var aJ, S, f, T, t, U, aK, A, aL, V, aM, aN, aO, aP, j, n int32
	var aQ, aR, o, W, X, B, Y, Z, aS, aa, aT, ab, aU, aV, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, e, al, k, am, an, i, ao, ap, aq int32
	var u int32
	var aW int64
	_, _ = ax, aG
	C = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	as = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 45554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+124398, b)
	a = m.M
b:
	aq = m.G1
	Fn4106(m, aq+45536, 1362, aq+3479)
	a = m.M
	u = 0
f:
	m.G0 = b + 64
	return u
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		u = i
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		u = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = i
	goto f
d:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = k
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = k
	goto c
a:
	al = m.G1
	Fn4106(m, al+45536, e, al+3479)
	a = m.M
	k = K
	goto d
t:
	ak = m.G1
	Fn4106(m, ak+45536, 1363, ak+3479)
	a = m.M
	i = 0
	goto c
u:
	if 1073741823 < t {
		goto j
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aj = m.G1
	Fn4106(m, aj+45536, 1364, aj+3479)
	a = m.M
	k = 0
	goto d
v:
	if 1073741823 < r {
		goto k
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ah = m.G1
	Fn4106(m, ah+45536, 1363, ah+3479)
	a = m.M
	i = 0
	goto c
w:
	aS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[75])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if ab == 0 {
		goto x
	}
	aU = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, d)
	a = m.M
	ac = aU
y:
	if 0 <= ac {
		goto z
	}
	e = 1366
	goto a
l:
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[74])))
	aL = m.G5
	if A == aL {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+84))
	aN = m.G27
	if V == aN {
		goto m
	}
	if aM&268435456 == 0 {
		goto m
	}
A:
	aO = m.Env.PyNumber_Remainder(m, A, d)
	a = m.M
	j = aO
B:
	n = 1365
	if j == 0 {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aQ = m.G9
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	o = Fn4115(m, aR, b+60, -2147483647)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		e = n
		goto a
	}
	B = 0
	Fn4154(m, o, B, B, B)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		e = n
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto a
g:
	T = Fn4266(m, d, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if T < 0 {
		goto u
	}
	if 1073741823 < t {
		goto o
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if T != 0 {
		goto w
	}
	goto l
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto D
	}
	aH = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, R, aI)
	a = m.M
	if aJ == 0 {
		e = y
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	S = Fn4119(m, z)
	a = m.M
	if S == 0 {
		e = y
		goto a
	}
	f = S
	goto g
E:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto p
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto t
	}
	x = 0
	d = Fn4116(m, h, x, x)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == x {
		goto v
	}
	if 1073741823 < r {
		goto q
	}
	J = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	K = 0
	y = 1364
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[65])))
	L = Fn4265(m, aB, d)
	a = m.M
	if L < K {
		e = y
		goto a
	}
	if L == 0 {
		goto l
	}
	N = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aC, z, aD)
	a = m.M
	if l == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	f = l
	goto g
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		c = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	c = q
	goto e
i:
	at = m.G1
	au = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+45554)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto E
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 45554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+124398, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
m:
	aP = m.Env.PyUnicode_Format(m, A, d)
	a = m.M
	j = aP
	goto B
x:
	aV = m.Env.PyObject_SetAttr(m, c, aa, d)
	a = m.M
	ac = aV
	goto y
z:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto d
}
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124398, b)
	a = m.M
b:
	at = m.G1
	Fn4106(m, at+7567, 1413, at+3479)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4106(m, aq+7567, 1414, aq+3479)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4119(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+7585)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124398, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4115(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4116(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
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
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 114865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124398, b)
	a = m.M
b:
	at = m.G1
	Fn4106(m, at+114847, 1421, at+3479)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4106(m, aq+114847, 1422, aq+3479)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4119(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+114865)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 114865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124398, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4115(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4116(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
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
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124398, b)
	a = m.M
b:
	at = m.G1
	Fn4106(m, at+13405, 1451, at+3479)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4106(m, aq+13405, 1452, aq+3479)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4119(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+13423)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 13423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124398, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4115(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4116(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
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
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, s, t, w, an, ao, f, k, ap, aq, ar, l, x int32
	var c, y, z, as, at, g, A, B, u, j, n, C, D, au, av, h int32
	var E, F, o, aw, ax, ay, G, H, I, az, aA, d, J, K, aB, aC int32
	var L, p, N, aD, aE, aF, O, q, P, Q, R, S, aG, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, i, af, ag, ah, ai, e, aj int32
	var ak, r int32
	var aH int64
	_, _ = ar, ay
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == v {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b)
	a = m.M
a:
	ac = m.G1
	Fn4106(m, ac+54729, 1552, ac+3479)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = e
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = e
	goto e
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if h == 0 {
		e = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		e = i
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
	goto b
j:
	i = 0
	goto f
k:
	ae = m.G1
	Fn4106(m, ae+54729, ad, ae+3479)
	a = m.M
	goto j
c:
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
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto f
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto f
w:
	W = m.G1
	Fn4106(m, W+54729, 1553, W+3479)
	a = m.M
	e = 0
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	V = m.G1
	Fn4106(m, V+54729, 1555, V+3479)
	a = m.M
	goto j
o:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto c
	}
	goto m
x:
	if 1073741823 < n {
		goto p
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = m.G1
	Fn4106(m, S+54729, 1553, S+3479)
	a = m.M
	e = 0
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d != 0 {
		goto A
	}
	ad = 1555
	goto k
B:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
C:
	z = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto w
	}
	u = 0
	j = Fn4116(m, g, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == u {
		goto x
	}
	if 1073741823 < n {
		goto s
	}
	C = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto y
	}
	ad = 1554
	goto k
g:
	if l2 != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
h:
	an = m.G1
	ao = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, s, an+54747)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto B
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124398, b+32)
	a = m.M
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G14
	if aB != aC {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= p {
		goto o
	}
	if p <= L>>1 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+p<<2))) = d
	goto c
F:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = 0
	q = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), O)
	a = m.M
	if q == O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, e, k, aq, ar, as, l, z int32
	var c, A, B, at, au, f, C, D, u, h, n, E, F, av, aw, i int32
	var G, H, v, ax, ay, I, az, aA, w, o, aB, aC, aD, J, K, aE int32
	var aF, L, aG, N, aH, aI, aJ, aK, d, O, P, aL, aM, Q, p, R int32
	var aN, aO, aP, S, q, T, U, V, W, aQ, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, ai, g, aj, ak, al, r int32
	var aR int64
	_, _ = as, aD
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124398, b)
	a = m.M
a:
	al = m.G1
	Fn4106(m, al+66919, 1563, al+3479)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = g
	goto e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		g = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = j
	goto b
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto f
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto f
j:
	j = 0
	goto f
k:
	ab = m.G1
	Fn4106(m, ab+66919, 1565, ab+3479)
	a = m.M
	goto j
y:
	aa = m.G1
	Fn4106(m, aa+66919, 1564, aa+3479)
	a = m.M
	g = 0
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	Z = m.G1
	Fn4106(m, Z+66919, 1565, Z+3479)
	a = m.M
	goto j
n:
	aQ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aQ {
		goto c
	}
	goto l
z:
	if 1073741823 < n {
		goto o
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	W = m.G1
	Fn4106(m, W+66919, 1564, W+3479)
	a = m.M
	g = 0
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G14
	if aL != aM {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= p {
		goto n
	}
	if p <= Q>>1 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN+p<<2))) = d
	goto c
r:
	aJ = m.G27
	aK = m.Env.PyObject_VectorcallDict(m, aJ, I, int32(-2147483645), int32(0))
	a = m.M
	d = aK
	goto p
s:
	aG = m.G27
	N = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	if N == 0 {
		goto r
	}
	aH = m.G27
	aI = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, I, -2147483645, 0)
	a = m.M
	d = aI
	goto p
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aE&8 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	L = aF
	goto s
D:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
E:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto t
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto y
	}
	u = 0
	h = Fn4116(m, f, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == u {
		goto z
	}
	if 1073741823 < n {
		goto u
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aw, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto v
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	I = b + 64 | 4
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	aA = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if az != w {
		goto C
	}
	L = 24
	goto s
g:
	if l2 != 1 {
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto d
h:
	ao = m.G1
	ap = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+66937)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto D
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+124398, b+32)
	a = m.M
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = 0
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), S)
	a = m.M
	if q == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, y, z, D, aA, aB, h, t, aC, aD, aE, u, E int32
	var c, aF, F, aG, G, aH, v, aI, aJ, aK, H, I, aL, d, aM, J int32
	var aN, K, aO, aP, e, A, aQ, aR, L, w, N, aS, aT, aU, aV, O int32
	var x, P, Q, R, S, T, U, i, aW, V, aX, W, aY, aZ, X, Y int32
	var Z, a0, aa, a1, ab, a2, a3, f, a4, ac, a5, ad, a6, a7, g, ae int32
	var af, a8, ag, a9, ah, ba, bb, ai, aj, ak, al, am, an, ao, k, l int32
	var n, ap, aq, o, p, ar, as, j, at, B, au, q, r, av, aw, ax int32
	var s int32
	var bc int64
	_, _ = aE, aK
	C = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == C {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+124398, b)
	a = m.M
a:
	ax = m.G1
	Fn4106(m, ax+52283, 1878, ax+3479)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
i:
	if d != 0 {
		goto u
	}
	j = 1879
b:
	at = m.G1
	Fn4106(m, at+52283, j, at+3479)
	a = m.M
	B = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == B {
		s = B
		goto c
	}
	q = au
	r = B
j:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		s = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
v:
	aL = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aL
	goto i
w:
	if h == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aF = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[90])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if G == 0 {
		goto v
	}
	aH = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aH
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto e
h:
	aA = m.G1
	aB = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, y, aA+52301)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto w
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+124398, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
u:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[91])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto z
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = aO
A:
	A = 1879
	if e != 0 {
		goto B
	}
	k = d
	l = 0
	n = A
f:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		j = n
		goto b
	}
	o = l
	p = n
l:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = p
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	goto b
z:
	aP = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = aP
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G14
	if aQ != aR {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= w {
		goto m
	}
	if w <= L>>1 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aS+w<<2))) = e
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto E
	}
	j = 1880
	goto b
C:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	x = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), O)
	a = m.M
	if x == O {
		k = d
		l = e
		n = A
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
m:
	aT = m.Env.PyList_Append(m, d, e)
	a = m.M
	if aT < 0 {
		k = d
		l = e
		n = A
		goto f
	}
	goto d
E:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[91])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if W == 0 {
		goto F
	}
	aY = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, i)
	a = m.M
	X = aY
G:
	if 0 <= X {
		goto H
	}
	o = i
	p = 1880
	goto l
F:
	aZ = m.Env.PyObject_SetAttr(m, c, V, i)
	a = m.M
	X = aZ
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto I
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = a2
J:
	if f != 0 {
		goto K
	}
	j = 1881
	goto b
I:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = a3
	goto J
K:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[81])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto L
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = a6
M:
	if g != 0 {
		goto N
	}
	o = f
	p = 1881
	goto l
L:
	a7 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = a7
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto O
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = ba
P:
	aj = 0
	if aj <= ai {
		goto Q
	}
	k = g
	l = aj
	n = 1881
	goto f
O:
	bb = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = bb
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		q = c
		r = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	q = c
	r = ao
	goto j
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aC, b, aD, E, F, K, aE, aF, f, r, aG, aH, aI, s, L int32
	var j, aJ, N, aK, O, aL, t, aM, aN, aO, P, Q, aP, c, u, G int32
	var R, v, S, aQ, T, U, h, aR, aS, V, W, X, Y, g, Z, aT int32
	var k, aU, aV, aW, aX, aY, d, aa, ab, ac, ad, aZ, a0, H, a1, a2 int32
	var a3, l, w, ae, af, ag, a4, a5, I, i, ah, ai, a6, a7, n, x int32
	var y, aj, ak, al, a8, a9, ba, e, am, an, bb, bc, bd, ao, ap, aq int32
	var ar, as, z, A, B, C, at, au, av, o, p, aw, ax, D, ay, az int32
	var aA, q int32
	var be, aB int64
	_, _, _, _ = aI, aO, aR, a5
	J = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aD = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == J {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+124398, b)
	a = m.M
a:
	aA = m.G1
	Fn4502(m, aA+98173, 230, aA+3222)
	a = m.M
	q = 0
b:
	m.G0 = b + 80
	return q
j:
	u = 231
	if c != 0 {
		goto t
	}
	G = 0
	z = G
	A = G
	B = G
	C = u
d:
	Fn4485(m, A)
	a = m.M
	Fn4485(m, B)
	a = m.M
	at = m.G1
	Fn4502(m, at+98173, C, at+3222)
	a = m.M
	o = z
	p = 0
u:
	if o == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		q = p
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		q = p
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = p
	goto b
v:
	aP = m.Env.PyObject_GetAttr(m, j, N)
	a = m.M
	c = aP
	goto j
w:
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[93])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, j, N)
	a = m.M
	c = aL
	goto j
h:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	j = s
	goto f
i:
	aE = m.G1
	aF = Fn4585(m, l3, l1+l2<<2, b+64, b+60, l2, E, aE+99176)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto w
	}
	if l2 != 0 {
		j = f
		goto f
	}
	if f != 0 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124398, b+32)
	a = m.M
	goto a
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	o = n
	p = ap
	goto u
t:
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	if S < 1 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aQ != 20 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95]))) = U
	h = *(*int32)(unsafe.Add(a, uint32(T+984740+U<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aR = m.Env.PyObject_Init(m, h, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	g = h
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	aT = m.G2
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	d = Fn4613(m, aU, aT+2398, aV, g, aW, aX, aY)
	a = m.M
	if d == 0 {
		l = g
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a0)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if aZ == H {
		goto C
	}
	a1 = m.G1
	a2 = m.G9
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+54673)
	a = m.M
	z = 0
	A = H
	B = d
	C = u
	goto d
o:
	z = aq
	A = 0
	B = ar
	C = as
	goto d
D:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a8 = m.G5
	if n != a8 {
		e = n
		goto E
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[101])))
	e = ba
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
F:
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = Fn4614(m, b+64, 3, bd+15, ao<<25>>31+int32(uint32(ao)>>2)&7)
	a = m.M
	if ap != 0 {
		goto z
	}
	aq = n
	ar = e
	as = 232
	goto o
c:
	aj = 0
	z = aj
	A = x
	B = aj
	C = y
	goto d
C:
	a4 = m.G5
	a5 = Fn4518(m, d, a4, b+64)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(I)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == I {
		aq = I
		ar = d
		as = u
		goto o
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
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	n = m.Env.PyUnicode_Join(m, a7, i)
	a = m.M
	if n != 0 {
		goto D
	}
	x = i
	y = u
	goto c
g:
	w = 231
	ae = m.G1
	Fn4502(m, ae+35570, w, ae+3222)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		x = c
		y = w
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		x = c
		y = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = c
	y = w
	goto c
l:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		g = V
		goto A
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto g
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, w, x, A, y, ah, ai, h, n, aj, ak, al, o int32
	var B, j, C, p, D, am, E, F, d, an, q, ao, ap, aq, G, H int32
	var ar, I, J, K, L, N, e, O, r, s, i, t, as, c, at, P int32
	var u, Q, R, k, S, T, U, V, W, X, Y, Z, aa, ab, f, v int32
	var ac, ad, l int32
	var au, g, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 26424
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+124398, b)
	a = m.M
a:
	N = m.G1
	Fn4873(m, N+26392, 234, N+2233)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		l = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		l = f
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = f
	goto c
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = ab
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if s == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		f = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		f = c
		goto b
	}
	aa = e
	ab = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	S = m.G1
	Fn4873(m, S+26392, 234, S+2233)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		f = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 0
	if U != 0 {
		f = V
		goto b
	}
	aa = k
	ab = V
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
q:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		k = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 2581
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if i == u {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if I != 0 {
		e = I
		goto l
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		k = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	k = L
	goto e
t:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	C = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	if D < 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if am != 64 {
		goto m
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+987860+F<<2)+996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	an = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto l
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	j = o
	goto f
h:
	y = 0
	ah = m.G1
	ai = Fn4950(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+26424, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto t
	}
	if l2 != 0 {
		j = h
		goto f
	}
	if h != 0 {
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+124398, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, F, az, n, G, w, H, x, I, aA, aB, y, J, z, K int32
	var o, aC, aD, aE, aF, aG, L, A, B, N, aH, O, P, C, f, g int32
	var aI, aJ, aK, aL, Q, e, R, aM, aN, aO, D, E, S, T, U, V int32
	var W, i, h, X, c, Y, Z, aa, ab, aP, aQ, aR, aS, aT, aU, aV int32
	var p, ac, ad, ae, aW, q, af, ag, ah, d, ai, aX, aY, aZ, aj, ak int32
	var al, am, an, ao, j, r, ap, aq, s, ar, as, k, t, a0, a1, a2 int32
	var u, at, au, v, av, aw, ax, l int32
	var a3 int64
	_, _ = aE, a2
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 113509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124398, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ax = m.G1
	Fn5680(m, ax+113445, 725, ax+3791)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 113509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+124398, b+32)
	a = m.M
	goto d
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G12
	if aN == aO {
		goto x
	}
	W = b + 60
	i = e
	h = 0
	X = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = Fn5667(m, i, W, X)
	a = m.M
	if h == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto b
	}
	aP = m.G5
	if c != aP {
		goto z
	}
	aQ = m.G1
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+62359)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	an = c
A:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ao = m.G1
	Fn5680(m, ao+113445, 725, ao+3791)
	a = m.M
	j = 0
B:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		l = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto f
o:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
D:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto D
	}
	C = O
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = C
	g = b + 72 + C<<2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto F
	}
	k = f + 1
	goto a
r:
	aF = m.G1
	aG = Fn5882(m, l3, G, b+56, b+72, l2, n, aF+113509)
	a = m.M
	if aG < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aA = m.G1
	aB = Fn5882(m, l3, G, b+56, b+72, l2, n, aA+113509)
	a = m.M
	if aB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto v
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto E
	}
	goto g
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = b + 56
	i = D
	h = E
	X = 2
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G16
	if aT != aU {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 1 {
		goto N
	}
	d = c
c:
	ai = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	aZ = m.Env.PyDict_SetItem(m, d, aX, aY)
	a = m.M
	if -1 < aZ {
		j = d
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto b
	}
	an = d
	goto A
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = ah
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	aW = m.G16
	q = Fn5667(m, aW, b+60, -2147483647)
	a = m.M
	if q == ae {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		d = q
		goto c
	}
	ah = q
	goto q
N:
	p = m.Env.PyDict_Copy(m, c)
	a = m.M
	if p == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ah = p
		goto q
	}
	d = p
	goto c
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, at, b, au, w, x, D, y, av, aw, i, q, ax, ay, az, r int32
	var E, g, F, G, aA, aB, c, H, I, aC, aD, aE, aF, s, aG, aH int32
	var aI, J, K, L, N, j, O, P, aJ, z, aK, l, Q, R, aL, aM int32
	var aN, S, d, aO, T, aP, U, aQ, aR, h, t, V, aS, aT, A, B int32
	var W, X, Y, Z, n, aa, k, ab, e, ac, ad, ae, af, aU, aV, aW int32
	var aX, ag, ah, ai, aj, aY, aZ, o, ak, u, al, am, an, ao, ap, f int32
	var v, aq, ar, as, p int32
	var a0 int64
	_, _ = az, aI
	C = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	au = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+124398, b)
	a = m.M
c:
	as = m.G1
	Fn7328(m, as+42682, 120, as+2057)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
a:
	ap = m.G1
	Fn7328(m, ap+42682, 125, ap+2057)
	a = m.M
	f = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a
w:
	if 1073741823 < t {
		goto a
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto a
	}
	ao = d
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am == 0 {
		ao = u
		goto i
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto x
	}
	if 1073741823 < j {
		goto l
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, z, aK)
	a = m.M
	if l == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	d = l
m:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto z
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	h = aQ
A:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	V = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = m.G12
	if aS == aT {
		goto B
	}
	n = h
	aa = b + 60
	k = 0
	ab = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn7321(m, n, aa, ab)
	a = m.M
	if k == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		goto a
	}
	aU = m.G18
	if e == aU {
		goto p
	}
	aV = m.G17
	if e == aV {
		goto p
	}
	aW = m.G5
	if e != aW {
		goto D
	}
p:
	aX = m.G18
	ah = base.B2i32(e == aX)
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aY = m.G18
	aZ = m.G17
	if ah != 0 {
		goto F
	}
	o = aY
G:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	f = o
	goto b
H:
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < 0 {
		u = c
		goto j
	}
	N = L
	goto k
I:
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
J:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto r
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	aC = m.G18
	if c == aC {
		goto s
	}
	aD = m.G17
	if c == aD {
		goto s
	}
	aE = m.G5
	if c != aE {
		goto H
	}
s:
	aF = m.G18
	N = base.B2i32(c == aF)
	goto k
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto f
h:
	y = 0
	av = m.G1
	aw = Fn7379(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, av+42708, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < y {
		goto I
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 42708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124398, b+32)
	a = m.M
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	if 1073741823 < j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto M
	}
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, R, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	S = Fn7330(m, z)
	a = m.M
	if S != 0 {
		d = S
		goto m
	}
	goto a
z:
	aR = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	h = aR
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	n = A
	aa = b + 56
	k = B
	ab = 2
	goto C
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ag < 0 {
		u = e
		goto j
	}
	ah = ag
	goto E
F:
	o = aZ
	goto G
}
func Fn7575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 144
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn7462(m, aI+37476, b, aI+1676)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G22
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 144
	goto a
f:
	K = Fn7469(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 144
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 144
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[126])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 145
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&268435456 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G12
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn7459(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 150
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&268435456 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[124])))
	i = Fn7458(m, a0)
	a = m.M
	if i == 0 {
		b = 148
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128])))
	o = Fn7496(m, i, a2)
	a = m.M
	if o == 0 {
		u = 148
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn7495(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 148
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 148
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	c = Fn7458(m, ba)
	a = m.M
	if ad&134217728 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 152
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 150
	goto a
m:
	ah = Fn7469(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 150
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 154
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	r = Fn7496(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn7495(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 154
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[128])))
	q = Fn7496(m, c, bc)
	a = m.M
	if q == 0 {
		w = 152
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn7495(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 152
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 152
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 154
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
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
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn7576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 158
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn7462(m, aI+37365, b, aI+1676)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G22
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 158
	goto a
f:
	K = Fn7469(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 158
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 158
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[126])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 159
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&134217728 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G12
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn7459(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 164
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&134217728 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[124])))
	i = Fn7458(m, a0)
	a = m.M
	if i == 0 {
		b = 162
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[129])))
	o = Fn7496(m, i, a2)
	a = m.M
	if o == 0 {
		u = 162
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn7495(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 162
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 162
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	c = Fn7458(m, ba)
	a = m.M
	if ad&268435456 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 166
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 164
	goto a
m:
	ah = Fn7469(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 164
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 168
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	r = Fn7496(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn7495(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 168
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	q = Fn7496(m, c, bc)
	a = m.M
	if q == 0 {
		w = 166
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn7495(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 166
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 166
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 168
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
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
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn7895(m, aw+106440, 101, aw+2740)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124398, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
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
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn8023(m, l3, L, b+64, b+80, l2, j, aD+107059)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn8023(m, l3, L, b+64, b+80, l2, j, ay+107059)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn7895(m, ah+106440, 105, ah+2740)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn7895(m, ag+106440, 106, ag+2740)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 66487
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 124857
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+124398, c)
	a = m.M
c:
	ao = m.G1
	Fn8298(m, ao+66461, 875, ao+2515)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 878
b:
	Fn8254(m, h)
	a = m.M
	aj = m.G1
	Fn8298(m, aj+66461, i, aj+2515)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn8423(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+66487, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 66487
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+124398, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 880
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G47
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[137])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 881
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 882
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G18
	if e == aO {
		goto l
	}
	aP = m.G17
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G18
	W = base.B2i32(e == aR)
H:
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
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[137])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 66487
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 124857
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+124398, c)
	a = m.M
c:
	ao = m.G1
	Fn8298(m, ao+66407, 1778, ao+2515)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 1781
b:
	Fn8254(m, h)
	a = m.M
	aj = m.G1
	Fn8298(m, aj+66407, i, aj+2515)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn8423(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+66487, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 66487
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+124398, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 1783
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G47
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[137])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 1784
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 1785
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G18
	if e == aO {
		goto l
	}
	aP = m.G17
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G18
	W = base.B2i32(e == aR)
H:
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
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[137])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aS, b, i, aT, D, Q, c, R, e, S, aU, aV, aW, aX, T int32
	var aY, aZ, a0, U, a1, a2, V, a3, W, X, Y, Z, l, aa, ab, a4 int32
	var a5, E, F, ac, ad, a6, s, t, o, G, H, d, ae, af, u, a7 int32
	var v, a8, ag, ah, w, a9, ai, aj, I, ak, ba, J, bb, p, al, am int32
	var bc, bd, be, an, f, bf, bg, x, K, ao, ap, aq, ar, q, as, at int32
	var au, bh, bi, y, av, aw, ax, ay, az, g, L, aA, bj, aB, bk, N int32
	var bl, O, aC, aD, z, aE, aF, n, j, k, aG, aH, aI, aJ, h, A int32
	var aK, aL, B, aM, aN, aO, aP, P, bm, aQ, r, aR int32
	_, _ = aW, a0
	C = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		aR = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto a
	}
	Q = 0
	c = m.Env.PyList_New(m, Q)
	a = m.M
	if c == Q {
		h = D
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 117058
	aU = m.G41
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, S+9011, b)
	a = m.M
	n = R
b:
	j = n
	k = 0
c:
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
	if j == 0 {
		h = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		h = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = k
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	P = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == P {
		r = P
		goto d
	}
	aQ = m.G1
	Fn8887(m)
	a = m.M
	Fn8736(m, aQ+35791, 2987, aQ+3760)
	a = m.M
	r = P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8749(m, l0)
	a = m.M
	aR = r
t:
	m.G0 = b + 48
	return aR
u:
	aX = m.G5
	if e == aX {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 20011
		aY = m.G4
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
		a0 = m.Env.PyErr_Format(m, aZ, T+124562, b+16)
		a = m.M
		n = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G16
	a2 = m.G1
	if U == a1 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[139])))
	a3 = m.G35
	if U != a3 {
		goto w
	}
v:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X <= 1073741823 {
		goto x
	}
	o = e
	G = 1
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		d = o
		ae = G
		af = H
		goto o
	}
	n = 0
	goto b
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
y:
	a7 = Fn8893(m, d, af, b+44, b+40, b+36, ae)
	a = m.M
	switch a7 + 1 {
	case 0:
		j = d
		k = u
		goto c
	case 1:
		goto z
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	if w == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	ak = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[141])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == I {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	f = p
p:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G12
	if bf == bg {
		goto B
	}
	q = f
	as = 0
	at = -2147483647
	au = b + 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = Fn8729(m, q, au, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		n = d
		goto b
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		n = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		aB = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = bj
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bl+N<<2))) = g
	z = 0
l:
	if z == 0 {
		goto y
	}
	j = d
	k = g
	goto c
r:
	d = l
	ae = Z
	af = 0
	goto o
w:
	if V == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, V, b+28, int32(-2147483647), Z)
	a = m.M
	if l != 0 {
		goto G
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	n = aa
	goto b
x:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	o = e
	G = Y
	H = W
	goto n
e:
	o = s
	G = 0
	H = t
	goto n
F:
	a6 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	s = a6
	t = 0
	goto e
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = m.G13
	if ab == a4 {
		goto r
	}
	a5 = m.G14
	if ab == a5 {
		goto r
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		s = E
		t = F
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		s = E
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = E
	t = F
	goto e
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		r = c
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	goto d
A:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto H
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be == 0 {
		j = d
		k = u
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	an = Fn8739(m, J)
	a = m.M
	if an == 0 {
		j = d
		k = u
		goto c
	}
	f = an
	goto p
B:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = K
	as = x
	at = 2
	au = b + 28
	goto C
E:
	O = m.Env.PyList_Append(m, c, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		z = O
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		z = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = O
	goto l
}
func Fn9294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9125(m, aw+106152, 1239, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124398, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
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
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9182(m, l3, L, b+64, b+80, l2, j, aD+107059)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9182(m, l3, L, b+64, b+80, l2, j, ay+107059)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9125(m, ah+106152, 1243, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9125(m, ag+106152, 1244, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9125(m, aw+106895, 1278, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124398, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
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
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9182(m, l3, L, b+64, b+80, l2, j, aD+107059)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9182(m, l3, L, b+64, b+80, l2, j, ay+107059)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9125(m, ah+106895, 1282, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9125(m, ag+106895, 1283, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9125(m, aw+106724, 1319, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124398, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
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
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9182(m, l3, L, b+64, b+80, l2, j, aD+107059)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9182(m, l3, L, b+64, b+80, l2, j, ay+107059)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9125(m, ah+106724, 1323, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9125(m, ag+106724, 1324, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn10176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, j, b, a2, a3, U, H, a4, a5, a6, f, V, a7, a8, a9, t int32
	var ba, bb, W, X, Y, I, u, Z, bc, aa, v, ab, ac, ad, bd, g int32
	var J, e, be, ae, bf, K, af, L, ag, N, ah, O, ai, k, P, aj int32
	var ak, bg, bh, bi, al, am, l, an, w, ao, ap, bj, x, aq, bk, bl int32
	var bm, bn, ar, bo, as, bp, bq, c, at, Q, au, av, aw, ax, br, bs int32
	var bt, bu, d, ay, az, aA, y, aB, bv, aC, aD, h, bw, bx, aE, aF int32
	var aG, aH, o, p, q, n, aI, aJ, aK, aL, aM, i, aN, by, r, bz int32
	var bA, bB, bC, bD, aO, aP, aQ, aR, aS, z, aT, aU, s, aV, aW, aX int32
	var aY, A, B, aZ, C, D, E, F, R, bE, a0, G, S int32
	var T int64
	_, _, _ = a9, bm, bw
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		S = 0
	}
j:
	m.G0 = j + 32
	return S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10040(m, l0)
	a = m.M
	S = G
	goto j
c:
	Fn10003(m, E)
	a = m.M
	Fn10003(m, D)
	a = m.M
	Fn10003(m, F)
	a = m.M
	R = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == R {
		G = R
		goto b
	}
	a0 = m.G1
	Fn10158(m)
	a = m.M
	Fn10027(m, a0+35791, C, a0+1596)
	a = m.M
	G = R
	goto b
d:
	aZ = 0
	C = A
	D = B
	E = aZ
	F = aZ
	goto c
f:
	aV = 180
	aW = m.G1
	Fn10027(m, aW+33619, aV, aW+1596)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	C = aV
	D = 0
	E = l
	F = d
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
z:
	by = m.G2
	r = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	aO = Fn10157(m, bz, by+5530, bA, i, bB, bC, bD)
	a = m.M
	if aO == 0 {
		s = i
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aO
	goto j
e:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		G = aK
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	G = aM
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = k
	goto e
a:
	C = o
	D = p
	E = q
	F = 0
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if w == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if x != 0 {
		goto B
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq + 56813
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, aq+62460, j+16)
	a = m.M
	o = 181
	p = 0
	q = l
	goto a
q:
	aj = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aj != 0 {
		al = ai
		am = aj
		l = k
		an = P
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		n = k
		goto e
	}
	bg = m.G25
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn10051(m, ak, bh)
	a = m.M
	if bi != 0 {
		goto A
	}
	o = 184
	p = 0
	q = k
	goto a
i:
	be = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != be {
		goto C
	}
	if ae <= g {
		n = e
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bf+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		N = K
		ah = af
		goto r
	}
	O = K
s:
	al = g + 1
	am = O
	l = e
	an = 0
	goto p
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if l2 != 0 {
		goto D
	}
	o = 180
	p = ab
	q = v
	goto a
x:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	U = 180
	H = 0
	if l2 == H {
		A = U
		B = H
		goto d
	}
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+36494)
	a = m.M
	A = U
	B = H
	goto d
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = V + 117058
		a7 = m.G41
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, V+9011, j)
		a = m.M
		A = 184
		B = 0
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = m.G14
	if t == ba {
		goto F
	}
	bb = m.G13
	if t != bb {
		goto G
	}
F:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		g = W
		J = t
		e = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	g = W
	J = t
	e = f
	goto i
G:
	Y = 184
	I = 0
	u = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if u == I {
		A = Y
		B = I
		goto d
	}
	Z = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if aa == Z {
		C = Y
		D = I
		E = u
		F = Z
		goto c
	}
	ai = -1
	k = u
	P = aa
	goto q
D:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad != 0 {
		ai = ac
		k = v
		P = ad
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = ac
	J = bd
	e = v
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	O = N
	goto s
C:
	if ae <= g {
		n = e
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		O = L
		goto s
	}
	N = L
	ah = ag
	goto r
B:
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[150])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto H
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, x, ar)
	a = m.M
	c = bp
I:
	at = 181
	if c != 0 {
		goto J
	}
	o = at
	p = 0
	q = l
	goto a
H:
	bq = m.Env.PyObject_GetAttr(m, x, ar)
	a = m.M
	c = bq
	goto I
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto t
	}
	br = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	d = br
u:
	if d == 0 {
		o = at
		p = c
		q = l
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[156])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[157])))
	if aB < 1 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bv != 28 {
		goto w
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[157]))) = aD
	h = *(*int32)(unsafe.Add(a, uint32(aC+1044740+aD<<2)+1528))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	bw = m.Env.PyObject_Init(m, h, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
	goto l
t:
	if av == 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bs != 0 {
		bt = Fn10035(m, c, Q)
		a = m.M
		d = bt
		goto u
	}
K:
	bu = Fn10036(m, c, Q)
	a = m.M
	d = bu
	goto u
w:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+152))
	aE = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto l
	}
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		s = aF
		goto f
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	s = aH
	goto f
}
func Fn10943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, G, aH, y, z, H, A, aI, aJ, i, aK, I, aL, J, q int32
	var K, aM, L, aN, B, N, aO, aP, aQ, O, P, Q, R, C, r, aR int32
	var j, aS, S, T, aT, aU, aV, U, V, s, W, X, Y, k, Z, t int32
	var g, aa, u, ab, aW, ac, ad, l, aX, aY, ae, af, ag, ah, ai, e int32
	var aj, c, D, E, ak, al, aZ, a0, a1, am, a2, a3, a4, n, a5, a6 int32
	var a7, a8, d, o, a9, ba, bb, bc, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, bd, ax, ay, v, F, az, h, f, aA, aB, w, aC, aD, x int32
	var aE, aF, p int32
	var be int64
	_, _ = aV, aX
	aG = m.G0
	b = aG - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	G = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14756
	aS = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if -1 < l2 {
		goto x
	}
	S = j + 7192
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if -1 < l2 {
		goto z
	}
	T = j + 27538
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, j+124398, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Y = m.G1
	Fn10869(m, Y+14734, 30, Y+2645)
	a = m.M
	p = 0
c:
	m.G0 = b + 48
	return p
k:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[160])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	if ab < 1 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161]))) = ad
	l = *(*int32)(unsafe.Add(a, uint32(ac+1053188+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aX = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
C:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto D
	}
	D = e
	E = 35
m:
	ak = m.G1
	Fn10869(m, ak+14734, E, ak+2645)
	a = m.M
	ar = D
E:
	h = ar
	f = 0
d:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		p = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		p = f
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
b:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	t = Z
	g = k
	goto k
F:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		goto w
	}
j:
	A = 0
	aI = m.G1
	aJ = Fn10935(m, l3, l1+l2<<2, b+24, A, b+40, l2, y, aI+14756, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ < A {
		goto F
	}
	if i != 0 {
		q = i
		goto I
	}
	aK = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < I {
		goto J
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = I + 1
J:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	q = J
I:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		t = K
		g = q
		goto k
	}
	aM = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < L {
		k = q
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = L + 1
	k = q
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if 1073741823 < C {
		k = r
		goto b
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = C + 1
	k = r
	goto b
G:
	aQ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if O < 1073741824 {
		goto L
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	k = P
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	r = B
	goto o
L:
	Q = m.G5
	R = O + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	C = R
	r = Q
	goto o
x:
	S = j + 6718
	goto y
z:
	T = j + 124857
	goto A
p:
	if 1073741823 < F {
		h = e
		f = v
		goto d
	}
	az = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		h = e
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = e
	f = v
	goto d
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto O
	}
	h = e
	f = d
	goto d
q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	F = bd
	goto p
r:
	av = m.G1
	Fn10869(m, av+14734, au, av+2645)
	a = m.M
	aw = 0
	goto q
s:
	if as == 0 {
		goto N
	}
	at = Fn10944(m, d, g)
	a = m.M
	if at != 0 {
		aw = at
		goto q
	}
	au = 49
	goto r
D:
	al = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[162])))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	a1 = m.Env.PyDict_SetItem(m, c, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto g
	}
	am = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	a4 = m.Env.PyDict_SetItem(m, c, a2, a3)
	a = m.M
	if a4 < 0 {
		goto g
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	d = Fn10865(m, n+928292, a5, e, a6, a7, a8)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	a9 = m.G18
	if g == a9 {
		goto t
	}
	ba = m.G17
	if g == ba {
		goto t
	}
	bb = m.G5
	if g != bb {
		goto P
	}
t:
	bc = m.G18
	as = base.B2i32(g == bc)
	goto s
l:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		e = ae
		goto B
	}
	af = 30
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		D = ag
		E = af
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	D = ai
	E = af
	goto m
g:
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
	Fn10869(m, aq+14734, 35, aq+2645)
	a = m.M
	ar = e
	goto E
P:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	au = 48
	goto r
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	v = d
	F = ay
	goto p
}
func Fn11327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, k, aK, C, aL, l, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, n, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, o, aW, aX int32
	var ai, aY, p, aj, ak, h, al, am, an, ao, ap, aq, e, q, ar, as int32
	var r, at, au, s, av, aw, ax, t, aZ, a0, a1, u, ay, az, v, aA int32
	var aB, w, aC, aD, aE, i int32
	var a2, a3, j int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17830
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+124398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aE = m.G1
	Fn11198(m, aE+17803, 99, aE+1772)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+124398, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[171])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != 40 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+1055988+aa<<2)+1072))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	aT = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	o = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	p = Fn11318(m, aW, aV+6139, aX, c, ai, ai, aY)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = p
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn11299(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+17830)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
D:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = k
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	D = l
	goto r
u:
	V = g + 7192
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn11198(m, al+17803, 99, al+1772)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn11340(m *base.Module) int32 {
	a := m.M
	var G, b, f, H, g, h, I, i, d, J, K, j, k, L, l, n int32
	var N, o, p, O, q, r, P, s, t, Q, u, v, R, w, x, S int32
	var y, z, T, A, B, U, C, e, V, D, c, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var E, F int32
	var bt, bu, bv, bw, bx int64
	G = m.G0
	b = G - 384
	m.G0 = b
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(bx, int64(32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	E = m.Env.PyTuple_FromArray(m, b, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 384
	return F
}
