//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128"
	"unsafe"
)

func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aD, b, aE, v, w, G, aF, aG, l, x, H, y, I, n, aH int32
	var J, K, aI, aJ, aK, L, N, z, O, t, A, o, P, Q, aL, B int32
	var aM, p, R, S, aN, aO, aP, T, c, U, aQ, C, aR, q, V, W int32
	var aS, aT, aU, X, d, f, aV, aW, D, E, Y, Z, aa, ab, g, ac int32
	var e, ad, aX, k, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, j, h, i, at, au, av, aw, ax, ay, az, r, u, aA int32
	var aB, aC, s int32
	var aY int64
	_ = aK
	F = 0
	aD = m.G0
	b = aD - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aE = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v <= -1 {
		goto b
	}
	if v == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44783
	aH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if -1 < l2 {
		goto w
	}
	J = n + 7192
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if -1 < l2 {
		goto y
	}
	K = n + 27538
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+124398, b)
	a = m.M
b:
	aC = m.G1
	Fn907(m, aC+44761, 82, aC+4337)
	a = m.M
	s = 0
d:
	m.G0 = b + 48
	return s
k:
	Q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if p == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		c = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	c = p
l:
	U = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if q == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	d = q
m:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto C
	}
	j = c
	h = d
	i = 0
c:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	az = m.G1
	Fn907(m, az+44761, 91, az+4337)
	a = m.M
	r = 0
D:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		s = r
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		s = r
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	s = r
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	P = o
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
	o = t
	goto e
E:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= O {
		o = z
		goto e
	}
	t = z
	A = O
	goto g
F:
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto E
	default:
		goto v
	}
j:
	aF = m.G1
	aG = Fn946(m, l3, l1+l2<<2, b+32, b+28, l2, v, aF+44783)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG < 0 {
		goto F
	}
	if l != 0 {
		P = l
		goto k
	}
	x = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if H < 1073741824 {
		t = x
		A = H
		goto g
	}
	o = x
	goto e
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	goto j
G:
	y = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I < 1073741824 {
		t = y
		A = I
		goto g
	}
	o = y
	goto e
w:
	J = n + 6718
	goto x
y:
	K = n + 124857
	goto z
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto I
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	T = Fn904(m, B)
	a = m.M
	if T == 0 {
		goto a
	}
	c = T
	goto l
o:
	as = 0
	j = c
	h = as
	i = as
	goto c
B:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, W, aT)
	a = m.M
	if aU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	X = Fn904(m, C)
	a = m.M
	if X == 0 {
		goto o
	}
	d = X
	goto m
C:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G12
	if aV == aW {
		goto K
	}
	g = c
	ac = b + 32 | 4
	e = 0
	ad = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	aX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	if k == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
N:
	af = m.Env.PyObject_Vectorcall(m, g, ac, ad, k)
	a = m.M
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if af == 0 {
		goto a
	}
	r = af
	goto D
K:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	g = D
	ac = b + 32
	e = E
	ad = 3
	goto L
M:
	if e == 0 {
		j = g
		h = d
		i = f
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		j = g
		h = d
		i = f
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		j = g
		h = d
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = g
	h = d
	i = f
	goto c
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, x, az, K, y, z, L, A, N, B, O, C, P, aA, aB int32
	var Q, aC, R, aD, S, g, T, h, U, i, aE, D, aF, E, j, V int32
	var W, k, X, F, G, H, Y, I, Z, aG, aa, aH, ab, J, l, ac int32
	var c, aI, ad, ae, aJ, aK, aL, d, e, aM, aN, n, o, af, ag, p int32
	var ah, ai, q, aj, ak, r, al, am, an, s, aO, aP, aQ, t, ao, ap int32
	var u, aq, ar, v, as, at, w, au, av, aw, f int32
	var ax, aR, aS int64
	_, _, _ = aI, aL, aQ
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	x = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aR = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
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
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, c+124398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aw = m.G1
	Fn992(m, aw+13197, 116, aw+4056)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+124398, b+32)
	a = m.M
	goto d
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = Fn1115(m, aM, aN, e, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		f = n
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		f = n
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = n
	goto c
k:
	E = 0
	switch l2 + -2 {
	case 0:
		F = E
		G = E
		goto q
	case 1:
		W = E
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	aA = m.G1
	aB = Fn1090(m, l3, l1+l2<<2, b+64, b+96, l2, y, aA+13284)
	a = m.M
	if aB < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		g = Q
		goto z
	}
	aC = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < R {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = R + 1
A:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	g = S
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		i = T
		goto B
	}
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i = h
B:
	if 1 < uint32(l2) {
		d = i
		e = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		an = l2
		goto p
	}
	D = l2 + 1
	if D == 2 {
		d = i
		e = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aF == 0 {
		an = D
		goto p
	}
	d = i
	e = g
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto n
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto J
	}
	aG = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aa {
		goto K
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa + 1
K:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	J = ab
J:
	if F != 0 {
		d = F
		e = J
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	d = l
	e = J
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	F = W
	G = k
	goto q
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	W = j
	goto r
u:
	ad = c + 7192
	goto v
w:
	ae = 2
	goto x
}
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, u, v, B, at, C, au, f, o, av, aw, ax, p int32
	var D, c, E, ay, w, az, k, F, q, aA, aB, aC, G, H, I, aD int32
	var aE, aF, J, K, d, aG, aH, x, y, L, N, O, P, Q, l, i int32
	var R, z, g, S, T, U, V, aI, W, aJ, X, aK, aL, Y, Z, aa int32
	var h, aM, ab, aN, ac, aO, aP, ad, ae, af, aQ, ag, aR, ah, aS, aT int32
	var aU, aV, ai, aj, ak, al, r, s, am, an, e, ao, j, t, ap, aq int32
	var n int32
	var aW int64
	_, _ = ax, aC
	A = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	as = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == A {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124398, b)
	a = m.M
b:
	K = m.G1
	Fn1486(m, K+91355, 155, K+4243)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		n = j
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	ao = m.G1
	Fn1486(m, ao+91355, e, ao+4243)
	a = m.M
	j = 0
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G12
	if aG == aH {
		goto q
	}
	Q = b + 60
	l = d
	i = 0
	R = -2147483648
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	g = Fn1478(m, l, Q, R, z)
	a = m.M
	if i == z {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if g != 0 {
		goto s
	}
	e = 156
	goto a
t:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto k
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF != 0 {
		goto u
	}
	e = 156
	goto a
v:
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
	a = m.M
	if k == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
	goto e
h:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto g
i:
	at = m.G1
	C = 0
	au = Fn1535(m, l3, l1+l2<<2, b+56, b+52, l2, u, at+93776, C)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < C {
		goto v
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124398, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
k:
	J = Fn1488(m, w)
	a = m.M
	if J != 0 {
		d = J
		goto e
	}
	e = 156
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
y:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Q = b + 56
	l = x
	i = y
	R = 1
	goto r
s:
	aI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if X == 0 {
		goto A
	}
	aK = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, g)
	a = m.M
	Y = aK
B:
	if 0 <= Y {
		goto C
	}
	r = g
	s = 156
D:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		e = s
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = s
	goto a
A:
	aL = m.Env.PyObject_SetAttr(m, c, W, g)
	a = m.M
	Y = aL
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h == 0 {
		e = 157
		goto a
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if ac == 0 {
		goto E
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, h)
	a = m.M
	ad = aO
F:
	if 0 <= ad {
		goto G
	}
	r = h
	s = 157
	goto D
E:
	aP = m.Env.PyObject_SetAttr(m, c, ab, h)
	a = m.M
	ad = aP
	goto F
G:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aQ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ah == 0 {
		goto H
	}
	aS = m.G5
	aT = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, aS)
	a = m.M
	ai = aT
I:
	if 0 <= ai {
		goto J
	}
	e = 158
	goto a
H:
	aU = m.G5
	aV = m.Env.PyObject_SetAttr(m, c, ag, aU)
	a = m.M
	ai = aV
	goto I
J:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		goto d
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	goto d
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1610(m, ap+72107, 228, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+72198)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1610(m, ap+72046, 287, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+72198)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1610(m, ap+68707, 437, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+68760)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn1610(m, ap+11380, 562, ap+1428)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+11429)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, t, at, k, F, u, G, v, H, w, I, x, J, au, av int32
	var y, K, z, L, A, N, B, O, l, aw, ax, ay, az, aA, P, Q int32
	var C, R, D, aB, S, T, E, c, d, aC, aD, aE, aF, U, V, f int32
	var g, h, aG, W, X, Y, Z, e, n, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, o, aH, aI, aJ, p, ai, aj, q, ak, al, r, am, an, s int32
	var ao, ap, aq, j int32
	var ar, aK, aL int64
	_, _ = ay, aJ
	as = m.G0
	b = as - 112
	m.G0 = b
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	t = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aq = m.G1
	Fn1992(m, aq+11167, 89, aq+2914)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+124398, b+32)
	a = m.M
	goto b
u:
	i = d + 2
	goto a
v:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aG = m.Env.PyObject_SetItem(m, f, g, h)
	a = m.M
	if -1 < aG {
		goto w
	}
	W = m.G1
	Fn1992(m, W+11167, 102, W+2914)
	a = m.M
	e = 0
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		j = e
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
q:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto x
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
y:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto y
	}
	E = S
x:
	if uint32(l2+-1) < 3 {
		goto e
	}
	c = b + 96 + E<<2
	d = E
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		i = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aD != 0 {
		goto A
	}
	i = d + 1
	goto a
r:
	az = m.G1
	aA = Fn2043(m, l3, F, b+64, b+96, l2, k, az+11429)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto q
l:
	if l2 != 4 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	au = m.G1
	av = Fn2043(m, l3, F, b+64, b+96, l2, k, au+11429)
	a = m.M
	if av < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto q
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aF == 0 {
		goto v
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto z
	}
	goto e
w:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto p
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto p
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, q, av, E, r, s, F, t, G, u, H, v, I, aw, ax int32
	var J, ay, K, az, L, f, aA, w, N, aB, x, aC, O, y, P, Q int32
	var g, R, S, z, A, T, B, U, aD, V, aE, W, C, D, X, d int32
	var aF, Y, Z, aG, aH, aI, c, aJ, aa, aK, h, ab, ac, i, ad, ae int32
	var af, ag, aL, j, ah, aM, ai, aN, aO, aj, k, aP, aQ, aR, l, ak int32
	var al, n, am, an, o, ao, ap, p, aq, ar, as, e int32
	var at, aS, aT int64
	_, _, _ = aF, aI, aR
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aS = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	Y = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto w
	}
	Z = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	as = m.G1
	Fn1992(m, as+13073, 117, as+2914)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, k+124398, b+32)
	a = m.M
	goto d
a:
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aL = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aL
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = m.G5
	if 1073741823 < ah {
		e = aM
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	aN = m.G5
	if ai != 0 {
		e = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = m.G5
	e = aO
	goto c
j:
	O = 1
	switch l2 + -2 {
	case 0:
		S = O
		z = 0
		goto q
	case 1:
		Q = O
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	aw = m.G1
	ax = Fn2043(m, l3, l1+l2<<2, b+64, b+96, l2, r, aw+13284)
	a = m.M
	if ax < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		f = J
		goto A
	}
	ay = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < K {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = K + 1
B:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	f = L
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		aj = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aC == 0 {
		aj = x
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	if z != 0 {
		C = z
		goto K
	}
	aD = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < V {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = V + 1
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	C = W
K:
	if S == 0 {
		c = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(E)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = C
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	S = Q
	z = g
	goto q
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Q = 0
	goto r
u:
	Y = d + 7192
	goto v
w:
	Z = 2
	goto x
}
func Fn2054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, q, av, E, r, s, F, t, G, u, H, v, I, aw, ax int32
	var J, ay, K, az, L, f, aA, w, N, aB, x, aC, O, y, P, Q int32
	var g, R, S, z, A, T, B, U, aD, V, aE, W, C, D, X, d int32
	var aF, Y, Z, aG, aH, aI, c, aJ, aa, aK, h, ab, ac, i, ad, ae int32
	var af, ag, aL, j, ah, aM, ai, aN, aO, aj, k, aP, aQ, aR, l, ak int32
	var al, n, am, an, o, ao, ap, p, aq, ar, as, e int32
	var at, aS, aT int64
	_, _, _ = aF, aI, aR
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aS = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 12659
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	Y = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto w
	}
	Z = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	as = m.G1
	Fn1992(m, as+12451, 145, as+2914)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 12659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, k+124398, b+32)
	a = m.M
	goto d
a:
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aL = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aL
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = m.G5
	if 1073741823 < ah {
		e = aM
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	aN = m.G5
	if ai != 0 {
		e = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = m.G5
	e = aO
	goto c
j:
	O = 1
	switch l2 + -2 {
	case 0:
		S = O
		z = 0
		goto q
	case 1:
		Q = O
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	aw = m.G1
	ax = Fn2043(m, l3, l1+l2<<2, b+64, b+96, l2, r, aw+12659)
	a = m.M
	if ax < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		f = J
		goto A
	}
	ay = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < K {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = K + 1
B:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	f = L
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		aj = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aC == 0 {
		aj = x
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	if z != 0 {
		C = z
		goto K
	}
	aD = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < V {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = V + 1
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	C = W
K:
	if S == 0 {
		c = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(E)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = C
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	S = Q
	z = g
	goto q
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Q = 0
	goto r
u:
	Y = d + 7192
	goto v
w:
	Z = 2
	goto x
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7738
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn2443(m, ap+7708, 108, ap+3187)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn2528(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+7738)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, q, as, r, s, C, t, D, u, E, v, F, at, au, G int32
	var av, H, aw, I, f, ax, ay, J, az, aA, aB, w, aC, K, x, L int32
	var N, g, O, P, y, z, Q, A, R, aD, S, aE, T, B, aF, U int32
	var aG, aH, d, aI, V, W, aJ, aK, aL, c, aM, X, aN, h, Y, Z int32
	var i, aa, ab, ac, ad, aO, j, ae, aP, af, aQ, aR, ag, k, aS, aT int32
	var aU, l, ah, ai, n, aj, ak, o, al, am, p, an, ao, ap, e int32
	var aq, aV, aW int64
	_, _, _ = aI, aL, aU
	ar = m.G0
	b = ar - 112
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aV = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto n
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7738
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 27538
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = d + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ap = m.G1
	Fn2443(m, ap+7656, 547, ap+3187)
	a = m.M
	e = 0
c:
	m.G0 = b + 112
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+124398, b+32)
	a = m.M
	goto d
a:
	aM = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < X {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = X + 1
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	aO = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		e = aO
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = m.G5
	if 1073741823 < ae {
		e = aP
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aQ = m.G5
	if af != 0 {
		e = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = m.G5
	e = aR
	goto c
j:
	K = 1
	switch l2 + -2 {
	case 0:
		P = K
		y = 0
		goto q
	case 1:
		N = K
		goto r
	case 2:
		goto z
	default:
		goto t
	}
k:
	at = m.G1
	au = Fn2528(m, l3, l1+l2<<2, b+64, b+96, l2, r, at+7738)
	a = m.M
	if au < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		f = G
		goto A
	}
	av = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < H {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	f = I
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
C:
	if 1 < uint32(l2) {
		c = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aB == 0 {
		ag = l2
		goto o
	}
	w = l2 + 1
	if w == 2 {
		c = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+w<<2)))
	if aC == 0 {
		ag = w
		goto o
	}
	c = f
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	goto m
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	if y != 0 {
		B = y
		goto K
	}
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	B = T
K:
	if P == 0 {
		c = B
		goto a
	}
	aF = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < U {
		goto M
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = U + 1
M:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	c = B
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	P = N
	y = g
	goto q
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	N = 0
	goto r
u:
	V = d + 7192
	goto v
w:
	W = 2
	goto x
}
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, av, b, d, x, y, e, z, A, B, t, u, C, v, D, E int32
	var aw, ax, ay, az, n, F, o, G, f, c, aA, H, aB, I, aC, p int32
	var aD, aE, aF, q, J, K, r, L, N, O, aG, P, Q, aH, R, aI int32
	var S, aJ, aK, i, aL, aM, T, U, w, aN, aO, s, aP, aQ, k, V int32
	var W, X, aR, Y, aS, Z, aT, aU, aa, aV, ab, aW, ac, aX, aY, ad int32
	var ae, af, ag, g, ah, l, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, h int32
	_ = aF
	j = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		h = j
		goto b
	}
	x = 2
	if x < l2 {
		goto p
	}
	y = x
q:
	e = m.Env.PyTuple_FromArray(m, l1+8, y+-2)
	a = m.M
	if e != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		h = j
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		aq = j
		goto g
	}
	h = j
b:
	m.G0 = b + 48
	return h
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	au = m.G1
	Fn3188(m, au+90897, 319, au+2677)
	a = m.M
	h = 0
	goto b
s:
	ar = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = aq
	goto b
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if l3 == B {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto c
	}
	if t == 0 {
		goto i
	}
	if uint32(l2) < 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	E = 0
	aw = m.G1
	ax = Fn3302(m, l3, l1+l2<<2, b+40, d, b+32, E, t, aw+93776, 1)
	a = m.M
	if ax < E {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = ay
	c = az
k:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if I == 0 {
		goto w
	}
	aC = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	P = aC
x:
	Q = 0
	if Q <= P {
		goto y
	}
	g = 320
a:
	ah = m.G1
	Fn3188(m, ah+90897, g, ah+2677)
	a = m.M
	l = Q
l:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= am {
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
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = l
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		h = l
		goto b
	}
	aq = l
	goto g
p:
	y = l2
	goto q
w:
	aG = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	P = aG
	goto x
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O < 1073741824 {
		goto s
	}
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if q == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, p+124398, b)
	a = m.M
	goto c
i:
	if l2 < 2 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	f = o
	c = n
	goto k
y:
	aH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[29])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if S == 0 {
		goto A
	}
	aJ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	i = aJ
B:
	if i != 0 {
		goto C
	}
	g = 321
	goto a
A:
	aK = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	i = aK
	goto B
C:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if aM&268435456 != 0 {
		goto D
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	s = 322
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = Fn3215(m, aQ, b+44, -2147483647, w)
	a = m.M
	if k == w {
		g = s
		goto a
	}
	V = 0
	Fn3223(m, k, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		g = s
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = s
	goto a
D:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Z == 0 {
		goto E
	}
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = aT
F:
	if 0 <= aa {
		goto G
	}
	g = 323
	goto a
E:
	aU = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = aU
	goto F
G:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[31])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ac == 0 {
		goto H
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, d)
	a = m.M
	ad = aX
I:
	if 0 <= ad {
		goto J
	}
	g = 324
	goto a
H:
	aY = m.Env.PyObject_SetAttr(m, c, ab, d)
	a = m.M
	ad = aY
	goto I
J:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		l = ae
		goto l
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	l = ag
	goto l
}
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, ao, w, x, C, y, ap, aq, i, p, ar, as, at, q int32
	var D, g, au, E, av, F, aw, r, ax, ay, az, G, H, aA, c, s int32
	var aB, z, I, aC, aD, aE, aF, J, K, L, N, aG, O, aH, P, aI int32
	var aJ, e, t, aK, Q, aL, R, aM, aN, d, S, T, aO, aP, U, V int32
	var h, aQ, W, aR, aS, X, aT, aU, aV, aW, Y, Z, u, aa, ab, ac int32
	var ad, aX, A, ae, aY, aZ, af, ag, k, l, n, ah, f, ai, aj, j int32
	var v, ak, al, am, o int32
	var a0 int64
	_, _ = at, az
	B = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ao = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == B {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+124398, b)
	a = m.M
a:
	am = m.G1
	Fn3445(m, am+53125, 333, am+4445)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
j:
	if c == 0 {
		goto s
	}
	s = 0
	aB = m.Env.PyObject_Size(m, c)
	a = m.M
	switch aB + 1 {
	case 0:
		k = s
		l = 336
		n = s
		goto c
	default:
	case 2:
		goto t
	}
	aC = m.G18
	if c == aC {
		goto k
	}
	aD = m.G17
	if c == aD {
		goto k
	}
	aE = m.G5
	if c != aE {
		goto u
	}
k:
	aF = m.G18
	N = base.B2i32(c == aF)
v:
	if N == 0 {
		goto w
	}
	aG = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[36])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if P == 0 {
		goto x
	}
	aI = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	e = aI
y:
	t = 340
	if e != 0 {
		goto z
	}
	k = 0
	l = t
	n = s
c:
	Fn3426(m, n)
	a = m.M
	Fn3426(m, k)
	a = m.M
	ah = m.G1
	Fn3445(m, ah+53125, l, ah+4445)
	a = m.M
	f = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		j = f
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		j = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		o = j
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		o = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto d
A:
	aA = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	c = aA
	goto j
B:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	au = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if F == 0 {
		goto A
	}
	aw = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	c = aw
	goto j
h:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	g = q
	goto g
i:
	y = 0
	ap = m.G1
	aq = Fn3571(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ap+53142, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq < y {
		goto B
	}
	if l2 != 0 {
		g = i
		goto g
	}
	if i != 0 {
		g = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 53142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124398, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
l:
	k = af
	l = ag
	n = 0
	goto c
s:
	L = m.G1
	Fn3445(m, L+53125, 335, L+4445)
	a = m.M
	j = 0
	goto f
t:
	z = 0
	I = Fn3588(m, c, z, z)
	a = m.M
	if I != 0 {
		f = I
		goto b
	}
	af = z
	ag = 337
	goto l
u:
	J = 0
	K = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if J <= K {
		N = K
		goto v
	}
	af = J
	ag = 338
	goto l
e:
	k = d
	l = t
	n = h
	goto c
w:
	aX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	f = aZ
	goto b
x:
	aJ = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	e = aJ
	goto y
z:
	aK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if R == 0 {
		goto E
	}
	aM = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aM
F:
	if d != 0 {
		goto G
	}
	k = 0
	l = t
	n = e
	goto c
E:
	aN = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aN
	goto F
G:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G13
	if aO != aP {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		h = c
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	h = c
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if W == 0 {
		goto I
	}
	aR = m.G1
	aS = m.Env.Py_EnterRecursiveCall(m, aR+12755)
	a = m.M
	if aS != 0 {
		goto e
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		u = X
		goto o
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT != 0 {
		goto e
	}
	aU = m.G1
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+51292)
	a = m.M
	goto e
H:
	V = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if V == 0 {
		k = d
		l = t
		n = s
		goto c
	}
	h = V
	goto n
o:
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
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		f = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		f = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = u
	goto b
I:
	Y = 0
	Z = m.Env.PyObject_Call(m, d, h, Y)
	a = m.M
	if Z == Y {
		goto e
	}
	u = Z
	goto o
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, aj, q, r, y, s, ak, al, g, l, am, an, ao, n int32
	var z, f, ap, A, aq, B, ar, o, as, at, au, C, D, av, e, E int32
	var F, aw, ax, c, G, t, H, I, J, K, L, ay, az, d, N, O int32
	var aA, P, Q, aB, aC, aD, aE, aF, R, S, u, T, v, aG, U, V int32
	var j, aH, W, X, Y, aI, w, Z, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aa, h, ab, ac, ad, ae, i, af, ag, ah, p int32
	var aQ int64
	var aR float64
	_, _, _ = ao, au, aP
	x = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	aj = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	if l3 == x {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 5460
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 124857
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124398, b+16)
	a = m.M
a:
	ah = m.G1
	Fn3445(m, ah+5408, 457, ah+4445)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
k:
	if e == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
u:
	F = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ax, b+72, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto f
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		I = t
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto f
	}
	I = H
v:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
w:
	L = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, az, b+72, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d != 0 {
		goto x
	}
	k = 465
b:
	aa = m.G1
	Fn3445(m, aa+5408, k, aa+4445)
	a = m.M
	h = 0
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		i = h
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		i = h
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		p = i
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = i
	goto e
y:
	av = m.Env.PyObject_GetAttr(m, f, A)
	a = m.M
	e = av
	goto k
z:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	ap = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[38])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if B == 0 {
		goto y
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	e = ar
	goto k
i:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		f = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	f = n
	goto d
j:
	s = 0
	ak = m.G1
	al = Fn3571(m, l3, l1+l2<<2, b+72, s, b+68, l2, q, ak+5460, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al < s {
		goto z
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 5460
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 124857
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+124398, b+48)
	a = m.M
	goto a
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto j
o:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = m.G1
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, aM+65605, b)
	a = m.M
	k = 467
	goto b
p:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35])))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		h = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	h = aK
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if v == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aG == 0 {
		goto o
	}
	U = 467
	V = m.G5
	j = m.Env.PySlice_New(m, d, V, V)
	a = m.M
	if j == 0 {
		k = U
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if W == 0 {
		k = U
		goto b
	}
	h = W
	goto g
h:
	if u == 0 {
		goto p
	}
	goto q
l:
	S = m.G1
	Fn3445(m, S+5408, 464, S+4445)
	a = m.M
	i = 0
	goto c
x:
	aA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	if d == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G26
	if Q != aB {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC&-6 != 10 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = base.B2i32(aD != 1)
	goto h
B:
	aE = m.G10
	if Q == aE {
		aR = *(*float64)(unsafe.Add(a, uint32(d)+8))
		u = base.F64_ne(aR, float64(-1))
		goto h
	}
	aF = m.Env.PyObject_RichCompare(m, d, P, int32(3))
	a = m.M
	R = Fn3579(m, aF)
	a = m.M
	if 0 <= R {
		u = R
		goto h
	}
	k = 466
	goto b
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ar, b, as, u, v, C, w, at, au, e, o, av, aw, ax, p int32
	var D, h, ay, E, az, F, aA, q, aB, aC, aD, G, H, aE, c, I int32
	var J, aF, x, aG, j, K, L, aH, aI, aJ, N, d, aK, aL, y, z int32
	var O, P, Q, R, k, i, S, T, U, l, V, W, X, Y, aM, aN int32
	var f, Z, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, A, aj, ak int32
	var al, am, an, g, t, ao, ap, aq, n int32
	var aO int64
	_, _ = ax, aD
	B = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	as = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == B {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+124398, b)
	a = m.M
b:
	aq = m.G1
	Fn3922(m, aq+64546, 118, aq+2454)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
t:
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aF, x, aG)
	a = m.M
	if j == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		d = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	d = j
k:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G12
	if aK == aL {
		goto v
	}
	k = d
	i = 0
	S = b + 60
	T = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = 0
	l = Fn3921(m, k, S, T, U)
	a = m.M
	if i == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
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
	if f == 0 {
		goto a
	}
	af = 0
	r = Fn4037(m, f, 1, af)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == af {
		goto x
	}
	if 1073741823 < s {
		g = r
		goto f
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		g = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = r
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = g
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		n = g
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = g
	goto c
y:
	aE = m.Env.PyObject_GetAttr(m, h, E)
	a = m.M
	c = aE
	goto j
z:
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
g:
	ay = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if F == 0 {
		goto y
	}
	aA = m.T0[F].(func(*base.Module, int32, int32) int32)(m, h, E)
	a = m.M
	c = aA
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	h = p
	goto g
i:
	w = 0
	at = m.G1
	au = Fn4005(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, at+64574, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < w {
		goto z
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124398, b+32)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
a:
	an = m.G1
	Fn3922(m, an+64546, 121, an+2454)
	a = m.M
	g = 0
	goto f
p:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	A = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ak = A
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj
C:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
	goto p
u:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto D
	}
	aH = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, L, aI)
	a = m.M
	if aJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	N = Fn3929(m, x)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	k = y
	i = z
	S = b + 56
	T = 2
	goto w
x:
	if 1073741823 < s {
		goto a
	}
	ah = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah == 0 {
		am = f
		goto p
	}
	goto a
	goto a
}
func Fn4095(m *base.Module) int32 {
	a := m.M
	var al, b, r, am, s, an, d, t, u, ao, v, e, ap, aq, w, x int32
	var ar, y, z, A, as, B, C, at, D, E, F, au, G, f, av, H int32
	var g, aw, ax, I, h, ay, az, J, i, aA, aB, K, j, aC, aD, L int32
	var k, aE, aF, N, l, aG, aH, O, P, aI, Q, aJ, aK, R, S, aL int32
	var T, aM, aN, U, n, aO, aP, aQ, V, W, aR, X, Y, Z, aS, aa int32
	var ab, o, aT, aU, ac, c, aV, aW, aX, aY, ad, ae, aZ, af, p, a0 int32
	var a1, ag, a2, a3, ah, a4, a5, ai, q, aj, ak int32
	var a6, a7, a8 int64
	al = m.G0
	b = al - 16
	m.G0 = b
	r = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = s
	if s == 0 {
		goto a
	}
	an = m.G1
	d = m.G5
	t = m.Env.PySlice_New(m, d, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ar, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	D = m.G5
	E = m.Env.PySlice_New(m, at, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = K
	if K == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86]))) = Q
	if Q == 0 {
		goto a
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = m.G1
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[87]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))) = T
	if T == 0 {
		goto a
	}
	aM = m.G52
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	aQ = m.G5
	V = m.Env.PySlice_New(m, aO, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	X = m.G5
	Y = m.Env.PySlice_New(m, aR, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94])))
	aa = m.G5
	ab = m.Env.PySlice_New(m, aS, aa, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98]))) = ac
	if ac == 0 {
		goto a
	}
	c = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104]))) = af
	if af == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107]))) = ag
	if ag == 0 {
		goto a
	}
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108]))) = ah
	if ah == 0 {
		goto a
	}
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))) = aj
	if aj != 0 {
		ak = 0
		goto b
	}
a:
	ak = -1
b:
	m.G0 = b + 16
	return ak
}
func Fn4323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, D, aq, k, E, s, F, t, G, ar, as, u, H, v, I int32
	var l, at, au, av, aw, ax, J, w, x, K, ay, L, N, y, d, e int32
	var az, aA, aB, aC, O, P, aD, z, aE, g, Q, R, aF, aG, aH, S int32
	var c, aI, aJ, A, B, T, U, V, W, f, X, h, Y, aK, aL, i int32
	var Z, aa, ab, ac, C, ad, ae, af, n, ag, ah, o, ai, aj, j, p int32
	var aM, aN, aO, q, ak, al, r, am, an, ao int32
	var aP int64
	_, _ = av, aO
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 72220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124398, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ao = m.G1
	Fn4106(m, ao+72202, 1357, ao+3479)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+124398, b+32)
	a = m.M
	goto c
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
f:
	P = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aD, z, aE)
	a = m.M
	if g == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	c = g
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G12
	if aI == aJ {
		goto v
	}
	f = 0
	X = -2147483647
	h = c
	Y = b + 60
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	i = Fn4115(m, h, Y, X)
	a = m.M
	if f == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	C = 0
	Fn4154(m, i, C, C, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	af = m.G1
	Fn4106(m, af+72202, 1358, af+3479)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
n:
	J = (2 - l2) & 3
	if J == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	K = J
y:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		j = w
		goto a
	}
	L = w + 1
	N = K + -1
	if N != 0 {
		w = L
		x = x + 4
		K = N
		goto y
	}
	y = L
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = y
	e = b + 72 + y<<2
z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az == 0 {
		j = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	aw = m.G1
	ax = Fn4198(m, l3, E, b+56, b+72, l2, k, aw+72220)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ar = m.G1
	as = Fn4198(m, l3, E, b+56, b+72, l2, k, ar+72220)
	a = m.M
	if as < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
A:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aC == 0 {
		goto t
	}
	O = d + 4
	if O != 2 {
		d = O
		e = e + 16
		goto z
	}
	goto f
u:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto F
	}
	aF = m.G22
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, R, aG)
	a = m.M
	if aH == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	S = Fn4119(m, z)
	a = m.M
	if S == 0 {
		goto b
	}
	c = S
	goto l
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
G:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = B
	X = 2
	h = A
	Y = b + 56
	goto w
}
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ak, b, al, q, r, u, am, an, f, k, ao, ap, aq, l, v int32
	var c, w, x, ar, as, e, y, z, A, B, C, at, au, av, aw, ax int32
	var n, ay, az, aA, D, E, aB, aC, i, F, G, H, aD, I, aE, aF int32
	var s, aG, aH, J, aI, K, aJ, aK, aL, aM, d, L, N, aN, aO, O int32
	var o, P, aP, aQ, aR, Q, p, R, S, aS, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, g, h, ai, aj, j int32
	var aT int64
	_, _, _ = aq, ax, aA
	t = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	al = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 67011
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+124398, b+16)
	a = m.M
a:
	aa = m.G1
	Fn4106(m, aa+66993, 1491, aa+3479)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		j = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto c
b:
	ah = m.G1
	Fn4106(m, ah+66993, 1492, ah+3479)
	a = m.M
	g = 0
	h = c
	goto d
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4106(m, ae+66993, 1492, ae+3479)
	a = m.M
	ag = 0
	if af != 0 {
		g = ag
		h = af
		goto d
	}
	j = ag
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto b
	}
	ad = e
	goto i
t:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	i = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	I = b + 84
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	aF = m.G27
	s = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aE != s {
		goto u
	}
	J = 24
v:
	aI = m.G27
	K = *(*int32)(unsafe.Add(a, uint32(aI+J)))
	if K == 0 {
		goto l
	}
	aJ = m.G27
	aK = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, I, -2147483646, 0)
	a = m.M
	d = aK
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G14
	if aN != aO {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= o {
		goto n
	}
	if o <= O>>1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aP+o<<2))) = d
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		h = c
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
	h = c
	goto d
z:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
A:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, as, b+80, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto p
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if B == 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		goto t
	}
B:
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = m.G1
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, au+65605, b)
	a = m.M
	goto j
g:
	if l2 != 1 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto f
h:
	am = m.G1
	an = Fn4198(m, l3, l1+l2<<2, b+80, b+76, l2, q, am+67011)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 67011
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 124857
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+124398, b+48)
	a = m.M
	goto a
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
l:
	aL = m.G27
	aM = m.Env.PyObject_VectorcallDict(m, aL, I, int32(-2147483646), int32(0))
	a = m.M
	d = aM
	goto w
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aG&8 == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	J = aH
	goto v
q:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		ad = d
		goto i
	}
	goto b
n:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto e
	}
	goto q
x:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Q = 0
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), Q)
	a = m.M
	if p == Q {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, au, A, B, G, av, aw, f, s, ax, ay, az, t, H int32
	var c, I, u, aA, aB, e, J, K, v, aC, aD, aE, L, N, d, C int32
	var D, w, E, g, O, j, aF, P, Q, R, S, T, aG, aH, U, x int32
	var V, aI, aJ, aK, aL, W, y, X, Y, Z, aa, ab, ac, ad, ae, k int32
	var l, n, af, ag, ah, ai, o, aj, ak, h, i, al, p, q, am, an int32
	var ao, ap, z, aq, ar, as, r int32
	var aM int64
	_, _ = az, aE
	F = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	au = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == F {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+124398, b)
	a = m.M
b:
	as = m.G1
	Fn4106(m, as+12299, 1611, as+3479)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
l:
	if e == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = p
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		r = p
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto c
a:
	al = m.G1
	Fn4106(m, al+12299, i, al+3479)
	a = m.M
	p = 0
	q = h
	goto l
v:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto w
	}
	h = u
	i = 1613
	goto a
x:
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
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), u)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e != 0 {
		goto v
	}
	h = u
	i = 1612
	goto a
j:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto g
k:
	av = m.G1
	aw = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, A, av+12317)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto x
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, s+124398, b+32)
	a = m.M
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
w:
	C = m.Env.PyObject_Size(m, e)
	a = m.M
	if C != -1 {
		goto B
	}
	ad = 1614
	ae = 0
C:
	k = 0
	l = ad
	n = ae
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if k == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	o = 0
	if n == o {
		h = o
		i = l
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		h = o
		i = l
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		h = o
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	i = l
	goto a
B:
	if C < 1 {
		goto p
	}
	D = 0
	w = D
D:
	E = 1613
	g = Fn4116(m, e, w, 1)
	a = m.M
	if g == 0 {
		ad = E
		ae = D
		goto C
	}
	O = 1
	j = Fn4116(m, e, w+O, O)
	a = m.M
	if j == 0 {
		k = g
		l = E
		n = D
		goto n
	}
	aF = m.Env.PyDict_SetItem(m, d, g, j)
	a = m.M
	if aF == 0 {
		goto E
	}
	k = g
	l = E
	n = j
	goto n
p:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G14
	if aG != aH {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U <= x {
		goto q
	}
	if x <= U>>1 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aI+x<<2))) = d
d:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		ac = Z
		goto H
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	ac = ab
H:
	p = ac
	q = d
	goto l
E:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto r
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto s
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	T = w + 2
	if T < C {
		w = T
		goto D
	}
	goto p
i:
	h = d
	i = 1615
	goto a
F:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = 0
	y = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483646), W)
	a = m.M
	if y == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
q:
	aJ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aJ {
		goto d
	}
	goto i
	goto i
}
func Fn4392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, v, w, B, at, au, f, p, av, aw, ax, q, C int32
	var c, ay, D, az, E, aA, r, aB, aC, aD, F, G, aE, e, aF, aG int32
	var aH, aI, H, I, J, K, aJ, L, aK, N, aL, aM, d, s, aN, O int32
	var P, Q, k, x, R, S, t, aO, T, U, V, aP, aQ, aR, y, aS int32
	var aT, W, X, aU, aV, aW, g, Y, Z, aa, ab, aX, aY, u, ac, ad int32
	var ae, af, ag, ah, ai, aj, h, i, ak, al, j, am, z, an, l, n int32
	var ao, ap, aq, o int32
	var aZ int64
	_, _ = ax, aD
	A = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	as = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 44959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+124398, b)
	a = m.M
a:
	aq = m.G1
	Fn4106(m, aq+44941, 1735, aq+3479)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
l:
	if e != 0 {
		goto v
	}
	j = 1736
c:
	am = m.G1
	Fn4106(m, am+44941, j, am+3479)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == z {
		o = z
		goto e
	}
	l = an
	n = z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		o = n
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		o = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto e
w:
	aE = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = aE
	goto l
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if E == 0 {
		goto w
	}
	aA = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = aA
	goto l
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	at = m.G1
	au = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+44959)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 44959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+124398, b+32)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
v:
	aF = m.G18
	if e == aF {
		goto n
	}
	aG = m.G17
	if e == aG {
		goto n
	}
	aH = m.G5
	if e != aH {
		goto A
	}
n:
	aI = m.G18
	I = base.B2i32(e == aI)
B:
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
	if I == 0 {
		goto C
	}
	aJ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[124])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if N == 0 {
		goto D
	}
	aL = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aL
E:
	if d != 0 {
		goto F
	}
	j = 1737
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		j = h
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
A:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= H {
		I = H
		goto B
	}
	h = 1736
	i = e
	goto f
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		l = c
		n = ah
		goto m
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	l = c
	n = aj
	goto m
p:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if u != 0 {
		goto H
	}
	j = 1739
	goto c
D:
	aM = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aM
	goto E
F:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+84))
	O = aN & 96
	if O == 32 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		goto h
	}
	k = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if k != 0 {
		goto I
	}
	h = 1737
	i = d
	goto f
b:
	if 0 <= g {
		goto J
	}
	h = 1737
	i = d
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aO == 0 {
		goto r
	}
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 0 {
		y = T
		goto s
	}
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if V < 0 {
		goto K
	}
	y = V + -1
s:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	g = aT
	goto b
I:
	x = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, d, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		g = x
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
	goto b
r:
	if O != 32 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X == 0 {
		goto i
	}
	aU = Fn4393(m, d, X, -1)
	a = m.M
	g = aU
	goto b
K:
	aP = m.G34
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_ExceptionMatches(m, aQ)
	a = m.M
	if aR == 0 {
		h = 1737
		i = d
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = T
	goto s
i:
	aV = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	aW = Fn4394(m, d, aV)
	a = m.M
	g = aW
	goto b
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ag = d
		goto p
	}
	goto d
H:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto d
	}
	ag = u
	goto p
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, av, b, x, y, z, G, A, H, B, aw, ax, I, ay, J, az int32
	var K, d, L, aA, N, aB, O, e, P, aC, Q, aD, R, f, aE, C int32
	var aF, D, S, E, T, aG, U, aH, aI, aJ, V, aK, aL, aM, W, aN int32
	var X, aO, aP, g, aQ, aR, aS, h, i, j, aT, aU, k, l, Y, Z int32
	var n, aa, ab, o, ac, ad, p, ae, af, q, ag, ah, ai, r, aV, aW int32
	var aX, s, aj, ak, t, al, am, u, an, ao, v, ap, aq, w, ar, as int32
	var at, c int32
	var au, aY, aZ, a0 int64
	_, _ = aS, aX
	F = 0
	av = m.G0
	b = av - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == F {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+124398, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	at = m.G1
	Fn4873(m, at+16297, 85, at+2233)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 16329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+124398, b+32)
	a = m.M
	goto d
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn4958(m, aT, aU, i, h, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		c = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		c = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		c = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = k
	goto b
m:
	if l2 != 2 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	aG = m.G18
	U = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < U {
		goto u
	}
	aH = m.G18
	*(*int32)(unsafe.Add(a, uint32(aH))) = U + 1
u:
	aI = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < V {
		goto v
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = V + 1
v:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	aM = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < W {
		goto w
	}
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(aN))) = W + 1
w:
	X = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	aO = m.G18
	aP = m.G5
	h = aP
	i = aO
	j = X
	goto c
n:
	B = 0
	aw = m.G1
	ax = Fn4950(m, l3, l1+l2<<2, b+64, B, b+96, l2, y, aw+16329, B)
	a = m.M
	if ax < B {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		d = I
		goto x
	}
	ay = m.G18
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto y
	}
	az = m.G18
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
y:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	d = K
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		e = L
		goto z
	}
	aA = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < N {
		goto A
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = N + 1
A:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P != 0 {
		f = P
		goto B
	}
	aC = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Q {
		goto C
	}
	aD = m.G17
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q + 1
C:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	f = R
B:
	if 1 < uint32(l2) {
		h = e
		i = d
		j = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		ai = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		h = e
		i = d
		j = f
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aF == 0 {
		ai = C
		goto p
	}
	h = e
	i = d
	j = f
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
}
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, at, b, w, x, y, J, z, K, A, L, au, av, N, aw, O int32
	var ax, P, c, Q, ay, R, az, S, d, aA, B, aB, C, aC, D, T int32
	var E, U, F, V, aD, h, aE, W, aF, G, i, aG, aH, aI, e, f int32
	var aJ, aK, aL, j, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae int32
	var p, af, ag, H, q, aM, aN, aO, r, ah, ai, s, aj, ak, t, al int32
	var am, u, an, ao, v, ap, aq, ar, g int32
	var as, aP, aQ, aR int64
	_, _ = aI, aO
	I = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	w = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == I {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 26240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+124398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ar = m.G1
	Fn5391(m, ar+26213, 276, ar+2478)
	a = m.M
	g = 0
c:
	m.G0 = b + 128
	return g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 26240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+124398, b+32)
	a = m.M
	goto d
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = Fn5536(m, aJ, aK, aL, f, e)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		g = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		g = j
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = j
	goto c
n:
	if l2 != 3 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aD = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	if h < 1073741824 {
		goto x
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
r:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	e = G
	f = G
	goto a
o:
	au = m.G1
	av = Fn5500(m, l3, l1+l2<<2, b+64, b+96, l2, x, au+26240)
	a = m.M
	if av < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		c = N
		goto y
	}
	aw = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < O {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = O + 1
z:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	c = P
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q != 0 {
		d = Q
		goto A
	}
	ay = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < R {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = R + 1
B:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	d = S
A:
	if 2 < uint32(l2) {
		e = d
		f = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aA != 0 {
		goto C
	}
	H = l2
	goto i
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto p
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto q
C:
	B = l2 + 1
	if B == 3 {
		e = d
		f = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aB == 0 {
		H = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		e = d
		f = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aC == 0 {
		H = C
		goto i
	}
	e = d
	f = c
	goto a
x:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if h == 1073741823 {
		goto r
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = h + 2
	goto r
}
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, p, G, v, H, w, I, av, aw, x, J, y, K int32
	var q, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, C, h, aH, D, aI, l, S, T, aJ, aK int32
	var aL, U, c, d, V, W, X, Y, Z, aa, aM, aN, aO, aP, i, ab int32
	var ac, ad, ae, af, ag, ah, ai, E, aj, j, k, ak, al, e, r, am int32
	var an, n, s, aQ, aR, aS, t, ao, ap, u, aq, ar, as, o int32
	var aT int64
	_, _ = az, aS
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aT = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 99557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	as = m.G1
	Fn5576(m, as+99504, 19, as+3314)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 99557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124398, b+32)
	a = m.M
	goto b
v:
	n = f + 2
	goto a
w:
	n = f + 3
	goto a
e:
	R = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if l == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	c = l
k:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		af = c
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if Z == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto m
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aM
n:
	if i == 0 {
		ag = d
		ah = c
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		j = i
		k = h
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		j = i
		k = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		e = j
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		e = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = j
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		o = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = e
	goto d
q:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
B:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		n = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto B
	}
	B = O
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		n = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto D
	}
	n = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn5616(m, l3, G, b+56, b+72, l2, p, aA+99557)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto q
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5616(m, l3, G, b+56, b+72, l2, p, av+99557)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto j
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto C
	}
	goto e
o:
	Fn5563(m, ah)
	a = m.M
	Fn5563(m, ag)
	a = m.M
	ai = m.G1
	Fn5576(m, ai+99504, 20, ai+3314)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == E {
		e = E
		goto h
	}
	j = E
	k = aj
	goto g
l:
	ag = 0
	ah = af
	goto o
r:
	af = 0
	goto l
x:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto I
	}
	aJ = m.G22
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, T, aK)
	a = m.M
	if aL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	U = Fn5582(m, D)
	a = m.M
	if U == 0 {
		goto r
	}
	c = U
	goto k
m:
	if Y == 0 {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aN != 0 {
		aO = Fn5622(m, c, d)
		a = m.M
		i = aO
		goto n
	}
J:
	aP = Fn5623(m, c, d)
	a = m.M
	i = aP
	goto n
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, B, am, n, C, t, D, u, E, an, ao, v, F, w, G int32
	var o, ap, aq, ar, as, at, H, x, y, I, au, J, K, z, g, h int32
	var av, aw, ax, ay, L, i, d, N, az, aA, c, O, P, aB, aC, aD int32
	var aE, Q, R, S, T, aF, A, aG, j, U, V, aH, aI, aJ, W, X int32
	var Y, p, Z, e, aa, ab, f, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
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
	C = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+124398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ak = m.G1
	Fn5680(m, ak+4581, 1129, ak+3791)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 4632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+124398, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto w
	}
	aB = m.G18
	if c == aB {
		goto m
	}
	aC = m.G17
	if c == aC {
		goto m
	}
	aD = m.G5
	if c != aD {
		goto x
	}
m:
	aE = m.G18
	S = base.B2i32(c == aE)
y:
	if S != 0 {
		goto z
	}
	T = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aF, A, aG)
	a = m.M
	if j == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		f = e
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		f = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
i:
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
	if i == 0 {
		l = f
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = f
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
C:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		k = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto C
	}
	z = J
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = z
	h = b + 72 + z<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av == 0 {
		k = g
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw != 0 {
		goto E
	}
	k = g + 1
	goto a
q:
	as = m.G1
	at = Fn5882(m, l3, C, b+56, b+72, l2, n, as+4632)
	a = m.M
	if at < 0 {
		goto b
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	an = m.G1
	ao = Fn5882(m, l3, C, b+56, b+72, l2, n, an+4632)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
E:
	ax = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ay == 0 {
		goto u
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto D
	}
	goto e
g:
	Z = m.G1
	Fn5680(m, Z+4581, p, Z+3791)
	a = m.M
	e = 0
	goto f
w:
	R = m.G1
	Fn5680(m, R+4581, 1130, R+3791)
	a = m.M
	f = 0
	goto i
x:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Q {
		S = Q
		goto y
	}
	p = 1131
	goto g
z:
	X = 0
	Y = Fn5877(m, c, X, X)
	a = m.M
	if Y != 0 {
		e = Y
		goto f
	}
	p = 1133
	goto g
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto p
	}
	aH = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, V, aI)
	a = m.M
	if aJ != 0 {
		goto J
	}
	p = 1132
	goto g
p:
	W = Fn5683(m, A)
	a = m.M
	if W != 0 {
		e = W
		goto f
	}
	p = 1132
	goto g
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
}
func Fn6209(m *base.Module) int32 {
	a := m.M
	var L, b, s, d, g, N, O, P, Q, R, S, T, t, h, U, V int32
	var W, X, Y, Z, u, i, aa, ab, ac, ad, ae, af, v, j, ag, ah int32
	var ai, aj, ak, al, w, k, am, an, ao, ap, aq, x, l, ar, as, at int32
	var au, av, y, n, aw, ax, ay, az, aA, z, c, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, p, aT int32
	var aU, aV, aW, aX, aY, aZ, B, e, a0, a1, a2, a3, a4, a5, a6, C int32
	var D, a7, a8, a9, ba, E, f, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var F, G, H, q, I, r, J, K, o int32
	var bk, bl int64
	L = m.G0
	b = L - 160
	m.G0 = b
	s = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = s
		goto b
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	t = Fn6225(m, b+44, b+48, R, S, T, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(bk, int64(32))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	u = Fn6225(m, b+40, b+48, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	v = Fn6225(m, b+36, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	w = Fn6225(m, b+32, b+48, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	x = Fn6225(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	y = Fn6225(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	z = Fn6225(m, b+20, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bl
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	B = Fn6225(m, b+16, b+48, aY, aX, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	E = Fn6225(m, b+12, b+48, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	F = Fn6225(m, b+8, b+48, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		o = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	o = q
b:
	m.G0 = b + 160
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		o = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		o = r
		goto b
	}
	K = r
	goto c
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, s, t, C, u, aq, ar, g, j, as, at, au, k int32
	var D, v, h, av, aw, ax, l, ay, az, aA, E, F, G, H, I, n int32
	var w, aB, aC, aD, J, K, aE, aF, e, L, N, O, P, aG, aH, c int32
	var Q, x, R, S, T, aI, aJ, aK, U, V, W, y, z, o, X, d int32
	var Y, aL, aM, Z, aa, aN, p, ab, ac, ad, ae, af, ag, ah, ai, aO int32
	var A, q, aj, ak, al, f, r, am, an, i int32
	var aP int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 99635
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+124398, b)
	a = m.M
a:
	ak = m.G1
	Fn6524(m, ak+99564, 354, ak+2958)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		i = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		i = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto b
e:
	al = m.G1
	Fn6524(m, al+99564, 355, al+2958)
	a = m.M
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[215])))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[216])))
	if w != aB {
		goto u
	}
	J = 24
v:
	K = *(*int32)(unsafe.Add(a, uint32(n+J)))
	if K == 0 {
		goto l
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, H, -2147483646, 0)
	a = m.M
	e = aE
w:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto f
	}
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		S = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G14
	if aI != aJ {
		goto n
	}
	aK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aK == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto z
	}
	d = c
g:
	Y = 0
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[218])))
	Z = m.Env.PySequence_Contains(m, d, aM)
	a = m.M
	if Y <= Z {
		goto A
	}
	ah = 356
B:
	ai = m.G1
	Fn6524(m, ai+99564, ah, ai+2958)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aO
	q = Y
C:
	if 1073741823 < A {
		f = q
		goto b
	}
	aj = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		f = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto b
D:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+51173)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	v = k
	goto h
j:
	u = 0
	aq = m.G1
	ar = Fn6625(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, aq+99635, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < u {
		goto D
	}
	if l2 != 0 {
		v = g
		goto h
	}
	if g != 0 {
		v = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, j+124398, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
l:
	aF = m.Env.PyObject_VectorcallDict(m, n, H, int32(-2147483646), int32(0))
	a = m.M
	e = aF
	goto w
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aC&8 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	J = aD
	goto v
G:
	if 1073741823 < y {
		goto o
	}
	af = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ag = m.G1
	Fn6524(m, ag+99564, 355, ag+2958)
	a = m.M
	goto k
p:
	if 1073741823 < z {
		d = o
		goto g
	}
	X = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		d = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto g
n:
	W = m.Env.PySequence_List(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		goto G
	}
	z = y
	o = W
	goto p
z:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	z = V
	o = c
	goto p
A:
	if Z != 1 {
		goto d
	}
	aa = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[218])))
	p = Fn6668(m, aa+1006612, d, aN)
	a = m.M
	if p != 0 {
		goto H
	}
	ah = 357
	goto B
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto I
	}
	f = d
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
I:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	A = ae
	q = d
	goto C
}
func Fn7416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, l, C, r, D, s, E, t, ao, ap, u, F, v int32
	var G, n, aq, ar, as, w, at, au, H, x, y, I, av, J, K, z int32
	var e, f, aw, ax, ay, az, L, c, N, g, aA, O, aB, P, aC, aD int32
	var d, Q, aE, aF, h, R, A, S, T, U, aG, aH, V, W, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah int32
	var ai, q, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	al = m.G1
	Fn7328(m, al+71669, 184, al+2057)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 71706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+124398, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto v
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aC
w:
	if d == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		T = A
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto h
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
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
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if V == 0 {
		goto f
	}
	i = V
z:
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
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
B:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto B
	}
	z = J
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		j = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto D
	}
	j = e + 1
	goto a
p:
	w = 0
	at = m.G1
	au = Fn7379(m, l3, C, b+56, w, b+72, l2, l, at+71706, w)
	a = m.M
	if au < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ao = m.G1
	ap = Fn7379(m, l3, C, b+56, t, b+72, l2, l, ao+71706, t)
	a = m.M
	if ap < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto C
	}
	goto e
v:
	aD = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aD
	goto w
f:
	ac = m.G1
	Fn7328(m, ac+71669, 189, ac+2057)
	a = m.M
	i = 0
	goto z
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, k, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, l, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var f, g, aw, ax, ay, az, N, aA, c, e, O, aB, aC, d, P, Q int32
	var n, aD, aE, aF, aG, R, S, T, U, V, W, aH, aI, X, Y, Z int32
	var aa, ab, h, ac, o, ad, ae, p, af, ag, i, q, aJ, aK, aL, r int32
	var ah, ai, s, aj, ak, al, j int32
	var aM int64
	_, _ = as, aL
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124398, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	al = m.G1
	Fn7328(m, al+58994, 291, al+2057)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+124398, b+32)
	a = m.M
	goto c
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
f:
	aA = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == e {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	n = 293
	if d == 0 {
		h = n
		goto b
	}
	aD = m.G18
	if d == aD {
		goto l
	}
	aE = m.G17
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto x
	}
l:
	aG = m.G18
	S = base.B2i32(d == aG)
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if S == 0 {
		goto z
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	if c != 0 {
		o = e
		goto h
	}
	p = e
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = p
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto e
n:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
D:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		i = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto D
	}
	B = K
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = B
	g = b + 72 + B<<2
E:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto F
	}
	i = f + 1
	goto a
q:
	y = 0
	at = m.G1
	au = Fn7379(m, l3, D, b+56, y, b+72, l2, k, at+59031, y)
	a = m.M
	if au < y {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn7379(m, l3, D, b+56, v, b+72, l2, k, ao+59031, v)
	a = m.M
	if ap < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto u
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto E
	}
	goto f
h:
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
	if e == 0 {
		j = o
		goto e
	}
	p = o
	goto B
b:
	ac = m.G1
	Fn7328(m, ac+58994, h, ac+2057)
	a = m.M
	o = 0
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto b
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if X != 0 {
		o = X
		goto h
	}
	h = 295
	goto b
x:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto K
	}
	S = R
	goto y
}
func Fn8281(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, c, cs, d, ct, cu, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[233])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[234])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[236])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[237])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[238])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[239])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[240])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[241])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[244])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[245])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[246])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[247])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[248])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[249])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[250])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[251])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[252])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[253])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[254])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[255])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[256])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[257])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[258])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[259])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[260])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[261])))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+144))
	ch = m.Env.PyDict_SetItem(m, b, ce, cg)
	a = m.M
	if ch < 0 {
		goto a
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[262])))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+148))
	cm = m.Env.PyDict_SetItem(m, b, cj, cl)
	a = m.M
	if cm < 0 {
		goto a
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[263])))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+152))
	cr = m.Env.PyDict_SetItem(m, b, co, cq)
	a = m.M
	if cr < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cs = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d {
		goto c
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	return c
b:
	g = m.G1
	Fn8298(m, g+94800, 220, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8293(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(35))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[235])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[236])))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	ae = m.Env.PyDict_SetItem(m, b, ab, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[237])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[238])))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	ao = m.Env.PyDict_SetItem(m, b, al, an)
	a = m.M
	if ao < 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[239])))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = m.Env.PyDict_SetItem(m, b, aq, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	ay = m.Env.PyDict_SetItem(m, b, av, ax)
	a = m.M
	if ay < 0 {
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[241])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	aD = m.Env.PyDict_SetItem(m, b, aA, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[242])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[243])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.Env.PyDict_SetItem(m, b, aK, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[244])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[245])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[246])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[247])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[248])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[249])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[251])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+96))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[250])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+100))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[252])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+104))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[253])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+108))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[254])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[255])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+116))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[256])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+120))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
		goto a
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[259])))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+124))
	bV = m.Env.PyDict_SetItem(m, b, bS, bU)
	a = m.M
	if bV < 0 {
		goto a
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[260])))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	b0 = m.Env.PyDict_SetItem(m, b, bX, bZ)
	a = m.M
	if b0 < 0 {
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[261])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+132))
	b5 = m.Env.PyDict_SetItem(m, b, b2, b4)
	a = m.M
	if b5 < 0 {
		goto a
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[257])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+136))
	ca = m.Env.PyDict_SetItem(m, b, b7, b9)
	a = m.M
	if ca < 0 {
		goto a
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[258])))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+140))
	cf = m.Env.PyDict_SetItem(m, b, cc, ce)
	a = m.M
	if cf < 0 {
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[262])))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+144))
	ck = m.Env.PyDict_SetItem(m, b, ch, cj)
	a = m.M
	if ck < 0 {
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[263])))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+148))
	cp = m.Env.PyDict_SetItem(m, b, cm, co)
	a = m.M
	if cp < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn8298(m, l+94800, 1327, l+2515)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aB, b, c, aC, B, s, t, C, aD, aE, h, u, D, v, E int32
	var i, aF, F, G, aG, aH, aI, H, I, w, J, q, x, g, K, aJ int32
	var aK, L, y, aL, aM, N, aN, aO, l, O, P, Q, R, S, aP, z int32
	var aQ, n, T, U, aR, aS, aT, V, d, e, W, X, aU, aV, aW, A int32
	var aX, aY, aZ, a0, a1, a2, Y, Z, a3, aa, a4, ab, a5, a6, ac, a7 int32
	var a8, a9, ba, ad, ae, af, ag, ah, ai, j, k, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, f, at, r, au, av, aw, ax, ay, az, aA, o int32
	var bb int64
	_ = aI
	p = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto d
	}
	aC = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto b
	}
	if s == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70061
	aF = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if -1 < l2 {
		goto w
	}
	F = i + 7192
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if -1 < l2 {
		goto y
	}
	G = i + 27538
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+124398, b)
	a = m.M
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aA = m.G1
	Fn8298(m, aA+70035, 462, aA+2515)
	a = m.M
	o = p
d:
	m.G0 = b + 32
	return o
c:
	K = 0
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[227])))
	L = m.Env.PyDict_Contains(m, c, aK)
	a = m.M
	if K <= L {
		goto A
	}
	f = 486
a:
	at = m.G1
	Fn8298(m, at+70035, f, at+2515)
	a = m.M
	r = K
B:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		o = r
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		o = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	g = q
	goto c
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= J {
		g = w
		goto c
	}
	q = w
	x = J
	goto f
D:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto E
	case 1:
		goto C
	default:
		goto v
	}
i:
	aD = m.G1
	aE = Fn8423(m, l3, l1+l2<<2, b+24, c, b+20, l2, s, aD+70061, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE < 0 {
		goto D
	}
	if h != 0 {
		g = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if D < 1073741824 {
		q = u
		x = D
		goto f
	}
	g = u
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	goto i
E:
	v = *(*int32)(unsafe.Add(a, uint32(B)+8))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E < 1073741824 {
		q = v
		x = E
		goto f
	}
	g = v
	goto c
w:
	F = i + 6718
	goto x
y:
	G = i + 124857
	goto z
A:
	if L != 1 {
		goto G
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	N = 487
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = Fn8283(m, aO, b+28, -2147483647, y)
	a = m.M
	if l == y {
		f = N
		goto a
	}
	O = 0
	Fn8332(m, l, O, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		f = N
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	R = 487
	if Q == 0 {
		ar = R
		as = l
		goto l
	}
	f = R
	goto a
l:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = ar
	goto a
G:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[265])))
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, z, aQ)
	a = m.M
	if n == 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	d = n
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	W = 0
	j = W
	k = W
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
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
	an = 488
	if k == 0 {
		f = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		f = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 488
	if ap != 0 {
		f = aq
		goto a
	}
	ar = aq
	as = k
	goto l
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	aR = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT != 0 {
		goto J
	}
	f = 488
	goto a
p:
	V = Fn8301(m, z)
	a = m.M
	if V != 0 {
		d = V
		goto m
	}
	f = 488
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	X = 0
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[228])))
	aW = m.Env.PyDict_SetItem(m, e, aV, g)
	a = m.M
	if !(X <= aW) {
		j = X
		k = e
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+84))
	aY = m.G35
	if A == aY {
		goto q
	}
	if aX&536870912 != 0 {
		goto q
	}
	aZ = m.G35
	a0 = m.Env.PyType_IsSubtype(m, A, aZ)
	a = m.M
	if a0 == 0 {
		goto K
	}
q:
	a1 = Fn8440(m, e, c)
	a = m.M
	Y = a1
L:
	Z = 0
	if Y < Z {
		goto e
	}
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[268])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto M
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+12755)
	a = m.M
	if a6 != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		ae = ac
		goto r
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		goto e
	}
	a8 = m.G1
	a9 = m.G20
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51292)
	a = m.M
e:
	j = e
	k = Z
	goto n
K:
	a2 = Fn8441(m, e, c)
	a = m.M
	Y = a2
	goto L
r:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	r = ae
	goto B
M:
	ad = m.Env.PyObject_Call(m, d, aa, e)
	a = m.M
	if ad == 0 {
		goto e
	}
	ae = ad
	goto r
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, w, aw, ax, f, p, ay, az, aA, q int32
	var C, e, aB, D, aC, E, aD, r, aE, aF, aG, F, G, aH, h, H int32
	var I, aI, J, aJ, x, aK, l, K, L, aL, aM, aN, N, d, aO, O int32
	var aP, P, aQ, aR, c, s, Q, aS, R, aT, S, aU, aV, i, aW, aX int32
	var y, z, T, U, V, W, n, X, j, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, k, aq, g, t, ar int32
	var as, at, o int32
	var aY int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	av = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == A {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+124398, b)
	a = m.M
a:
	at = m.G1
	Fn8298(m, at+74933, 884, at+2515)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	if h != 0 {
		goto t
	}
	k = 890
b:
	aq = m.G1
	Fn8298(m, aq+74933, k, aq+2515)
	a = m.M
	g = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = g
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		o = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	h = aH
	goto j
v:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[229])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto u
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	h = aD
	goto j
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto e
i:
	w = 0
	aw = m.G1
	ax = Fn8423(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aw+74959, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < w {
		goto v
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124398, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
t:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aI = m.G5
	if h == aI {
		goto y
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[270])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, x, aK)
	a = m.M
	if l == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
l:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[271])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto A
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aQ
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto C
	}
	if 1073741823 < s {
		goto m
	}
	Q = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[229])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto D
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	i = aU
E:
	if i == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G12
	if aW == aX {
		goto G
	}
	n = c
	X = b + 60
	j = 0
	Y = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = 0
	aa = Fn8283(m, n, X, Y, Z)
	a = m.M
	if j == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aa != 0 {
		g = aa
		goto d
	}
g:
	k = 891
	goto b
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
F:
	am = 891
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		k = am
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		k = am
		goto b
	}
	ap = c
	goto p
C:
	ak = 891
	if 1073741823 < s {
		k = ak
		goto b
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		ap = d
		goto p
	}
	k = ak
	goto b
y:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	g = aj
	goto d
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto I
	}
	aL = m.G22
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, L, aM)
	a = m.M
	if aN == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	N = Fn8301(m, x)
	a = m.M
	if N == 0 {
		goto g
	}
	d = N
	goto l
A:
	aR = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aR
	goto B
D:
	aV = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	i = aV
	goto E
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = y
	X = b + 56
	j = z
	Y = 2
	goto H
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8736(m, ak+82518, 849, ak+3760)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124398, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8873(m, l3, z, b+64, b+56, l2, k, as+82558)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8873(m, l3, z, b+64, b+56, l2, k, an+82558)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8736(m, ab+82518, 858, ab+3760)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83168
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8736(m, ak+83128, 860, ak+3760)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124398, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8873(m, l3, z, b+64, b+56, l2, k, as+83168)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8873(m, l3, z, b+64, b+56, l2, k, an+83168)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8736(m, ab+83128, 869, ab+3760)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124398, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8736(m, ak+83072, 871, ak+3760)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124398, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8873(m, l3, z, b+64, b+56, l2, k, as+83112)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8873(m, l3, z, b+64, b+56, l2, k, an+83112)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8736(m, ab+83072, 880, ab+3760)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, u, E, v, F, an, ao, w, G, x, H int32
	var n, ap, aq, ar, as, at, I, y, z, J, au, K, L, A, e, f int32
	var av, aw, ax, ay, N, d, O, c, P, az, aA, g, Q, R, aB, o int32
	var aC, aD, i, B, S, T, U, aE, aF, V, W, X, j, Y, p, Z int32
	var aa, ab, h, ac, ad, ae, af, k, q, aG, aH, aI, r, ag, ah, s int32
	var ai, aj, ak, t int32
	var aJ int64
	_, _ = ar, aI
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ak = m.G1
	Fn8736(m, ak+80659, 939, ak+3760)
	a = m.M
	t = 0
g:
	m.G0 = b + 80
	return t
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+124398, b+32)
	a = m.M
	goto b
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if g == 0 {
		goto u
	}
	aB = m.G5
	if g != aB {
		goto v
	}
	o = 950
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[282])))
	i = Fn8723(m, aD)
	a = m.M
	if i == 0 {
		j = o
		goto e
	}
	B = 0
	Fn8771(m, i, B, B, B)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		j = o
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		j = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
e:
	Y = m.G1
	Fn8736(m, Y+80659, j, Y+3760)
	a = m.M
	p = 0
w:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = p
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
h:
	if c == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		t = h
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		t = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = h
	goto g
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
y:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if au == 0 {
		k = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto y
	}
	A = K
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = A
	f = b + 72 + A<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	k = e + 1
	goto a
o:
	as = m.G1
	at = Fn8873(m, l3, D, b+56, b+72, l2, l, as+80699)
	a = m.M
	if at < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto d
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	an = m.G1
	ao = Fn8873(m, l3, D, b+56, b+72, l2, l, an+80699)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto s
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto z
	}
	goto d
u:
	ab = m.G1
	Fn8736(m, ab+80659, 948, ab+3760)
	a = m.M
	h = 0
	goto h
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if V != 0 {
		p = V
		goto w
	}
	j = 951
	goto e
}
func Fn9867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, E, k, F, s, G, t, H, u, I, an, ao, v, J int32
	var w, K, x, L, l, ap, aq, ar, as, at, N, O, y, z, au, A int32
	var B, d, e, av, aw, ax, ay, P, az, Q, g, f, aA, R, aB, aC int32
	var c, S, aD, aE, T, U, C, V, W, X, Y, h, Z, aa, ab, ac int32
	var n, ad, ae, i, o, aF, aG, aH, p, af, ag, q, ah, ai, r, aj int32
	var ak, al, j int32
	var aI, aJ int64
	_, _ = ar, aH
	D = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == D {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 67165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn9626(m, al+67024, 2603, al+2429)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 67165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+124398, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + z
	goto a
e:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[286])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto u
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aB
v:
	if c == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto h
	}
	C = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		W = C
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto h
	}
	W = V
y:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if T != 0 {
		h = T
		goto z
	}
w:
	Y = m.G1
	Fn9626(m, Y+67024, 2612, Y+2429)
	a = m.M
	h = 0
z:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		j = h
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		j = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto A
	}
	y = b + 80 + l2<<2
	z = 0
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		goto t
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto B
	}
	B = l2 + A
A:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + B<<2
	e = B
C:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto D
	}
	i = e + 1
	goto a
o:
	as = m.G1
	at = Fn9730(m, l3, F, b+64, b+80, l2, k, as+67165)
	a = m.M
	if at < 0 {
		goto b
	}
	goto n
j:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	an = m.G1
	ao = Fn9730(m, l3, F, b+64, b+80, l2, k, an+67165)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto C
	}
	goto e
u:
	aC = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aC
	goto v
}
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, v, ay, w, x, I, y, J, z, K, A, L, az, aA, N int32
	var aB, O, aC, P, g, Q, aD, R, aE, S, h, aF, B, aG, C, i int32
	var T, U, j, V, D, E, F, W, G, X, aH, Y, aI, Z, H, aJ int32
	var aa, aK, ab, c, aL, ac, ad, aM, aN, aO, d, e, aP, aQ, k, l int32
	var ae, af, n, ag, ah, o, ai, aj, p, ak, al, am, q, aR, aS, aT int32
	var r, an, ao, s, ap, aq, t, ar, as, u, at, au, av, f int32
	var aw, aU, aV int64
	_, _, _ = aL, aO, aT
	ax = m.G0
	b = ax - 112
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	v = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	aU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 75386
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 27538
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ac = c + 6718
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto w
	}
	ad = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, c+124398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	av = m.G1
	Fn9626(m, av+75357, 3117, av+2429)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 75386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124398, b+32)
	a = m.M
	goto d
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn9879(m, aP, aQ, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		f = k
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	C = 0
	switch l2 + -2 {
	case 0:
		D = C
		E = C
		goto q
	case 1:
		U = C
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	az = m.G1
	aA = Fn9730(m, l3, l1+l2<<2, b+64, b+96, l2, w, az+75386)
	a = m.M
	if aA < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N != 0 {
		g = N
		goto z
	}
	aB = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < O {
		goto A
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	g = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		h = Q
		goto B
	}
	aD = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < R {
		goto C
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = R + 1
C:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	h = S
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aF == 0 {
		am = l2
		goto p
	}
	B = l2 + 1
	if B == 2 {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aG == 0 {
		am = B
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto J
	}
	aH = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Y {
		goto K
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	H = Z
J:
	if D != 0 {
		d = D
		e = H
		goto a
	}
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
L:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	d = ab
	e = H
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	D = U
	E = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	U = i
	goto r
u:
	ac = c + 7192
	goto v
w:
	ad = 2
	goto x
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, af, u, v, c, d, j, w, x, k, ag, ah, y, z, A int32
	var l, n, o, B, C, p, D, q, ai, E, F, aj, ak, r, G, s int32
	var H, I, al, am, J, K, L, N, O, P, Q, R, S, t, T, e int32
	var an, ao, ap, aq, U, ar, f, V, W, X, as, Y, at, au, g, av int32
	var aw, ax, h, Z, aa, ab, ac, ad, i int32
	var ay int64
	_, _ = ap, ax
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	c = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
l:
	x = 1
	if l2 < x {
		goto n
	}
	k = x
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&4 == 0 {
		goto p
	}
	y = 2
	z = l1 + l2<<(uint(y)%32)
	A = k << (uint(y) % 32)
	l = b + 64 + A
	n = 0
q:
	o = n << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto r
	}
	p = l + 4
	D = C
	q = b + 72 + A
s:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai == B {
		goto t
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto s
	}
r:
	aj = m.G1
	ak = Fn10682(m, B, b+64, l, b+76, aj+93776)
	a = m.M
	switch ak + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto u
	}
g:
	I = n + 1
	if I != d {
		n = I
		goto q
	}
v:
	if 0 < l2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto w
	}
	L = K
	N = l2
x:
	if J == 0 {
		goto h
	}
	O = N + 1
	P = L + -1
	if P != 0 {
		L = P
		N = O
		goto x
	}
	Q = O
w:
	if uint32(l2+6) < 7 {
		goto c
	}
	R = Q + -1
y:
	if J == 0 {
		goto h
	}
	S = R + 8
	if S != 0 {
		R = S
		goto y
	}
c:
	aq = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < U {
		goto z
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = U + 1
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	as = m.G5
	if 1073741823 < X {
		i = as
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	at = m.G5
	if Y != 0 {
		i = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = m.G5
	i = au
e:
	m.G0 = b + 80
	return i
j:
	v = l2
	goto k
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ad = m.G1
	Fn10566(m, ad+88142, 80, ad+2275)
	a = m.M
	i = 0
	goto e
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+124398, b+32)
	a = m.M
	goto b
f:
	if l2 < 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto c
n:
	k = l2
	goto o
p:
	al = m.G1
	am = Fn10683(m, l3, b+64, b+72, k, d, al+93776, 1)
	a = m.M
	if am < 0 {
		goto b
	}
	goto v
u:
	s = *(*int32)(unsafe.Add(a, uint32(z+o)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto g
t:
	r = *(*int32)(unsafe.Add(a, uint32(z+o)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+124398, b)
	a = m.M
	goto a
}
func Fn11724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, aL, r, I, c, j, J, aM, aN, aO, K, aP, aQ, L, N int32
	var O, s, P, aR, Q, b, t, w, f, aS, aT, R, aU, x, S, y int32
	var T, U, z, A, V, W, aV, aW, aX, X, Y, B, Z, u, aa, ab int32
	var ac, aY, C, aZ, o, ad, ae, a0, a1, a2, af, d, a3, ag, D, a4 int32
	var ah, a5, a6, l, a7, a8, E, F, ai, aj, ak, al, p, am, n, an int32
	var ao, k, ap, aq, ar, as, at, au, av, a9, G, ba, bb, aw, ax, v int32
	var ay, az, g, h, i, aA, aB, aC, aD, aE, aF, aG, aH, H, bc, aI int32
	var q, aJ int32
	_ = aO
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aL != 0 {
		aJ = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c == I {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j != 0 {
		goto u
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 117058
	aM = m.G41
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, J+9011, e)
	a = m.M
	v = 0
e:
	ay = v
	az = 0
v:
	g = 0
	h = ay
	i = az
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	H = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == H {
		q = H
		goto c
	}
	aI = m.G1
	Fn11652(m)
	a = m.M
	Fn11507(m, aI+35791, 1181, aI+2541)
	a = m.M
	q = H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11520(m, l0)
	a = m.M
	aJ = q
t:
	m.G0 = e + 16
	return aJ
u:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G14
	if K == aP {
		goto w
	}
	aQ = m.G13
	if K != aQ {
		goto x
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L <= 1073741823 {
		goto y
	}
	b = j
	t = 0
	w = 0
k:
	f = w
l:
	if t != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS != aT {
		goto A
	}
	if R <= f {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aU+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S < 1073741824 {
		U = S
		z = x
		goto m
	}
	A = x
n:
	B = f + 1
	Z = A
B:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	if u == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ac = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[292])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	d = o
o:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[294])))
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto D
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	l = a5
E:
	if l != 0 {
		goto F
	}
	g = d
	h = b
	i = 0
	goto b
x:
	O = 0
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto G
	}
	ay = 0
	az = O
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	N = 0
	b = j
	t = N
	w = N
	goto k
G:
	P = 0
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Q == P {
		g = P
		h = s
		i = O
		goto b
	}
	b = s
	t = Q
	w = -1
	goto k
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		q = c
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = c
	goto c
z:
	V = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if V != 0 {
		B = f
		Z = V
		goto B
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto d
	}
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn11531(m, W, aW)
	a = m.M
	if aX == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	A = z
	goto n
A:
	if R <= f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		A = y
		goto n
	}
	U = T
	z = y
	goto m
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ae, a1)
	a = m.M
	if a2 == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn11510(m, C)
	a = m.M
	if af == 0 {
		v = b
		goto e
	}
	d = af
	goto o
D:
	a6 = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	l = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G12
	if a7 == a8 {
		goto I
	}
	p = d
	am = -2147483647
	n = 0
	an = e + 12
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = 0
	k = Fn11494(m, p, an, am, ao)
	a = m.M
	if n == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 0
	if k != 0 {
		goto K
	}
	g = av
	h = b
	i = 0
	goto b
I:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	p = E
	am = 2
	n = F
	an = e + 8
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(a9 <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
		ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = k
		f = B
		goto l
	}
	bb = m.Env.PyList_Append(m, c, k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if bb == 0 {
		f = B
		goto l
	}
	g = av
	h = b
	i = k
	goto b
}
func Fn11725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, aL, r, I, c, j, J, aM, aN, aO, K, aP, aQ, L, N int32
	var O, s, P, aR, Q, b, t, w, f, aS, aT, R, aU, x, S, y int32
	var T, U, z, A, V, W, aV, aW, aX, X, Y, B, Z, u, aa, ab int32
	var ac, aY, C, aZ, o, ad, ae, a0, a1, a2, af, d, a3, ag, D, a4 int32
	var ah, a5, a6, l, a7, a8, E, F, ai, aj, ak, al, p, am, n, an int32
	var ao, k, ap, aq, ar, as, at, au, av, a9, G, ba, bb, aw, ax, v int32
	var ay, az, g, h, i, aA, aB, aC, aD, aE, aF, aG, aH, H, bc, aI int32
	var q, aJ int32
	_ = aO
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aL != 0 {
		aJ = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c == I {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j != 0 {
		goto u
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 117058
	aM = m.G41
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, J+9011, e)
	a = m.M
	v = 0
e:
	ay = v
	az = 0
v:
	g = 0
	h = ay
	i = az
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	H = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == H {
		q = H
		goto c
	}
	aI = m.G1
	Fn11652(m)
	a = m.M
	Fn11507(m, aI+35791, 1177, aI+2541)
	a = m.M
	q = H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11520(m, l0)
	a = m.M
	aJ = q
t:
	m.G0 = e + 16
	return aJ
u:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G14
	if K == aP {
		goto w
	}
	aQ = m.G13
	if K != aQ {
		goto x
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L <= 1073741823 {
		goto y
	}
	b = j
	t = 0
	w = 0
k:
	f = w
l:
	if t != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS != aT {
		goto A
	}
	if R <= f {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aU+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S < 1073741824 {
		U = S
		z = x
		goto m
	}
	A = x
n:
	B = f + 1
	Z = A
B:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	if u == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ac = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[292])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	d = o
o:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[294])))
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto D
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	l = a5
E:
	if l != 0 {
		goto F
	}
	g = d
	h = b
	i = 0
	goto b
x:
	O = 0
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto G
	}
	ay = 0
	az = O
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	N = 0
	b = j
	t = N
	w = N
	goto k
G:
	P = 0
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Q == P {
		g = P
		h = s
		i = O
		goto b
	}
	b = s
	t = Q
	w = -1
	goto k
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		q = c
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = c
	goto c
z:
	V = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if V != 0 {
		B = f
		Z = V
		goto B
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto d
	}
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn11531(m, W, aW)
	a = m.M
	if aX == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	A = z
	goto n
A:
	if R <= f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		A = y
		goto n
	}
	U = T
	z = y
	goto m
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ae, a1)
	a = m.M
	if a2 == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn11510(m, C)
	a = m.M
	if af == 0 {
		v = b
		goto e
	}
	d = af
	goto o
D:
	a6 = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	l = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G12
	if a7 == a8 {
		goto I
	}
	p = d
	am = -2147483647
	n = 0
	an = e + 12
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = 0
	k = Fn11494(m, p, an, am, ao)
	a = m.M
	if n == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 0
	if k != 0 {
		goto K
	}
	g = av
	h = b
	i = 0
	goto b
I:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	p = E
	am = 2
	n = F
	an = e + 8
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(a9 <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
		ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = k
		f = B
		goto l
	}
	bb = m.Env.PyList_Append(m, c, k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if bb == 0 {
		f = B
		goto l
	}
	g = av
	h = b
	i = k
	goto b
}
