//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p129"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn341(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn320(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn307(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	if aG != aH {
		goto x
	}
	W = Fn338(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn334(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn309(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn329(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn330(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn330(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn400(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn404(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+66158)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn453(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn439(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn406(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	if aG != aH {
		goto x
	}
	W = Fn450(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn444(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn404(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn438(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn440(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn440(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, H, I, J, h, i, K int32
	var j, k, L, l, N, n, O, o, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, p, ac, q, r, s, ad, t, u, ae, af, v int32
	var ag, w, x, ah, ai, aj, ak, y, al, b int32
	var am, an, z, e, A float64
	_ = Y
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G35
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G35
	if d != D {
		goto h
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_mul(am, an))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
c:
	A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(A, float64(0)) != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto j
	}
	b = l0
	goto a
g:
	Z = m.G36
	if f != Z {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
	if aa != ab {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = ac * (1 - p&3)
	if q != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= 1073741823 {
		goto n
	}
	b = l0
	goto a
h:
	F = m.G36
	if d != F {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = base.F64_convert_i32_s(G * (1 - g&3))
	goto c
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if I&1 == 0 {
		goto e
	}
	J = m.G35
	h = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto e
	}
	K = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = K
	goto a
p:
	z = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		e = z
		goto c
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto c
	}
	b = 0
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto b
	}
	L = m.G41
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if L != l {
		b = l
		goto a
	}
	N = m.G41
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n {
		goto b
	}
	O = m.G41
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	if o != 0 {
		goto b
	}
	P = m.G41
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	if l2 == 0 {
		goto q
	}
	Q = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(Q)
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+98679, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto r
	}
	aj = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
	a = m.M
	b = aj
	goto a
d:
	ai = Fn581(m, l0, l1, l2)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G36
	w = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto d
	}
	ah = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ah
	goto a
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto s
	}
	b = l1
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ad * (1 - s&3)
	if t != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= 1073741823 {
		goto u
	}
	b = l1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	b = l0
	goto a
t:
	ae = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(t)*base.I64_extend_i32_s(q))
	a = m.M
	b = ae
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
r:
	ak = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = ak
	goto a
i:
	al = m.Env.PyFloat_FromDouble(m, base.F64_mul(e, A))
	a = m.M
	b = al
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, h, i, H, I, J, K int32
	var j, k, L, l, n, N, o, O, p, P, q, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, r, ad, s, t, u, ae, v, w int32
	var af, ag, x, ah, y, z, ai, aj, ak, al, b int32
	var am, an, A, e, ao float64
	_ = Z
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G35
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G35
	if d != D {
		goto h
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_add(am, an))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
g:
	aa = m.G36
	if f != aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G36
	if ab != ac {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ad * (1 - r&3)
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto l
	}
	b = l1
	goto a
h:
	F = m.G36
	if d != F {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = G * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if J&1 == 0 {
		goto d
	}
	K = m.G35
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto d
	}
	L = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = L
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(e, ao))
	a = m.M
	b = I
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		e = A
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto b
	}
	N = m.G41
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G41
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G41
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G41
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	if l2 == 0 {
		goto q
	}
	R = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(R)
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+98679, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ak = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ak
	goto a
c:
	aj = Fn597(m, l0, l1, l2)
	a = m.M
	b = aj
	goto a
f:
	ah = m.G36
	y = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ai = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ai
	goto a
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ae * (1 - u&3)
	if v != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto u
	}
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	b = l1
	goto a
t:
	af = m.Env.PyLong_FromSsize_t(m, v+s)
	a = m.M
	b = af
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
r:
	al = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = al
	goto a
}
func Fn630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, e, F, G, f, H, g, h, I, J, K, L, i, j, N int32
	var O, k, P, l, Q, n, R, S, o, T, U, V, p, W, q, r int32
	var s, X, t, u, Y, Z, v, aa, w, x, ab, ac, y, z, ad, A int32
	var ae, B, af, C, ag, ah, ai, aj, ak, al, am, an, ao, ap, b int32
	var D, d, aq float64
	_ = ao
	E = m.G0
	c = E - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G35
	if e != F {
		goto g
	}
	G = m.G5
	if l1 == G {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	U = m.G36
	if e != U {
		goto l
	}
	V = m.G5
	if l1 == V {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = W * (1 - p&3)
	if q != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	N = m.G41
	O = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	if N != k {
		b = k
		goto a
	}
	P = m.G41
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l {
		goto b
	}
	Q = m.G41
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	if n != 0 {
		goto b
	}
	R = m.G41
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	S = m.G1
	o = 0
	T = m.G5
	Fn527(m, l0, T, S+98236, o)
	a = m.M
	b = o
	goto a
e:
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	J = m.Env.PyFloat_FromDouble(m, base.F64_add(d, aq))
	a = m.M
	b = J
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	D = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		d = D
		goto e
	}
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ap = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = ap
	goto a
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ad = m.G41
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != A {
		b = A
		goto a
	}
	ae = m.G41
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < B {
		goto c
	}
	af = m.G41
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = C
	if C != 0 {
		goto c
	}
	ag = m.G41
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+98679, c)
	a = m.M
	b = 0
	goto a
f:
	aa = m.G36
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto d
	}
	ab = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ab
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = X * (1 - s&3)
	if t != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	b = l1
	goto a
q:
	Y = m.Env.PyLong_FromSsize_t(m, t+q)
	a = m.M
	b = Y
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, e, C, D, f, E, g, h, F, G, H, I, i, j, J int32
	var K, k, L, l, N, n, O, P, Q, R, S, o, p, T, q, r int32
	var U, V, W, s, X, t, u, Y, Z, v, w, aa, x, ab, y, ac int32
	var z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, b int32
	var A, d, ap float64
	_ = am
	B = m.G0
	c = B - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G35
	if e != C {
		goto g
	}
	D = m.G5
	if l1 == D {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = E * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	R = m.G36
	if e != R {
		goto l
	}
	S = m.G5
	if l1 == S {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(p) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = T * (1 - p&3)
	if q != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	J = m.G41
	K = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	if J != k {
		b = k
		goto a
	}
	L = m.G41
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < l {
		goto b
	}
	N = m.G41
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	if n != 0 {
		goto b
	}
	O = m.G41
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	P = m.G1
	Q = m.G5
	Fn527(m, l0, Q, P+98234, l2)
	a = m.M
	b = 0
	goto a
e:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ap, d))
	a = m.M
	b = G
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		d = A
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	if l2 == 0 {
		goto p
	}
	an = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto c
	}
	aa = m.G41
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aa != x {
		b = x
		goto a
	}
	ab = m.G41
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y {
		goto c
	}
	ac = m.G41
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	if z != 0 {
		goto c
	}
	ad = m.G41
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	ae = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ae)
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+98679, c)
	a = m.M
	b = 0
	goto a
f:
	X = m.G36
	t = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto d
	}
	Y = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Y
	goto a
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W&1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto r
	}
	b = l0
	goto a
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.Env.PyLong_FromSsize_t(m, U*(1-o&3)-q)
	a = m.M
	b = V
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	b = l0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	ao = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ao
	goto a
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, F, b, G, l, n, q, o, H, I, e, h, J, K, L, i int32
	var r, d, N, s, O, t, P, j, Q, R, S, u, v, T, c, U int32
	var V, W, X, w, x, y, z, Y, Z, f, A, B, g, C, D, E int32
	var k int32
	var aa int64
	_, _ = L, S
	p = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	G = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+98279, b)
	a = m.M
a:
	E = m.G1
	Fn393(m, E+58794, 3184, E+1936)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if c == 0 {
		goto g
	}
	U = m.G31
	if c == U {
		goto h
	}
	V = m.G30
	if c == V {
		goto h
	}
	W = m.G5
	if c != W {
		goto m
	}
h:
	X = m.G31
	x = base.B2i32(c == X)
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	Y = m.G31
	Z = m.G30
	if x != 0 {
		goto o
	}
	f = Y
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		g = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	g = f
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = g
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
q:
	T = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = T
	goto f
r:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	N = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if t == 0 {
		goto q
	}
	P = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = P
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	d = i
	goto b
e:
	o = 0
	H = m.G1
	I = Fn529(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+58813, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto r
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 58813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+98279, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn373(m, c)
	a = m.M
	B = m.G1
	Fn393(m, B+58794, 3190, B+1936)
	a = m.M
	g = 0
	goto j
m:
	w = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if w < 0 {
		goto g
	}
	x = w
	goto n
o:
	f = Z
	goto p
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, K, b, L, s, t, x, u, N, O, d, g, P, Q, R, h int32
	var y, c, S, z, T, A, U, i, V, W, X, B, C, Y, j, e int32
	var Z, aa, D, v, E, k, l, n, o, p, F, G, q, r, H, I int32
	var J, f int32
	var ab int64
	_, _ = R, X
	w = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	L = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	if l3 == w {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+98279, b)
	a = m.M
a:
	J = m.G1
	Fn393(m, J+90318, 3810, J+1936)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
g:
	e = 0
	if j == e {
		o = e
		p = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G17
	if Z != aa {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	k = c
h:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto l
	}
	o = 0
	p = k
c:
	Fn373(m, j)
	a = m.M
	Fn373(m, p)
	a = m.M
	Fn373(m, o)
	a = m.M
	F = m.G1
	Fn393(m, F+90318, 3811, F+1936)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		f = e
		goto b
	}
	q = G
	r = e
m:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		f = r
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto b
n:
	Y = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	j = Y
	goto g
o:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	S = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if A == 0 {
		goto n
	}
	U = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	j = U
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	u = 0
	N = m.G1
	O = Fn529(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, N+90386, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < u {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, g+98279, b+32)
	a = m.M
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	q = c
	r = n
	goto m
k:
	v = 0
	E = m.Env.PyObject_Str(m, c)
	a = m.M
	if E == v {
		o = v
		p = v
		goto c
	}
	k = E
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto r
	}
	o = l
	p = 0
	goto c
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn974(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn957(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn975(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	if aG != aH {
		goto x
	}
	W = Fn971(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn962(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[9])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn966(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn956(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn958(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn958(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1213(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1212(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+66158)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn1261(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn1246(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn1262(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11])))
	if aG != aH {
		goto x
	}
	W = Fn1258(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn1251(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[12])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn1212(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn1245(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn1247(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn1247(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1363(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1367(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+66158)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn1407(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn1391(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn1408(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	if aG != aH {
		goto x
	}
	W = Fn1404(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn1396(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn1367(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn1390(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn1392(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn1392(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1631(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn1637(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G25
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn1671(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn1655(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn1672(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	if aH != aI {
		goto x
	}
	W = Fn1668(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G14
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G14
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn1660(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn1637(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn1654(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn1656(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn1656(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn1964(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn1968(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, K, b, L, o, p, s, q, N, O, d, i, P, Q, R, j int32
	var t, c, S, u, T, v, U, k, V, W, X, w, x, Y, e, y int32
	var z, Z, l, aa, ab, f, A, B, C, g, D, E, F, G, h, H int32
	var I, J, n int32
	var ac int64
	_, _ = R, X
	r = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == r {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 98896
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, k+98279, b)
	a = m.M
a:
	J = m.G1
	Fn2586(m, J+74580, 149, J+1061)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
g:
	if e != 0 {
		goto l
	}
	g = 150
b:
	D = m.G1
	Fn2586(m, D+74580, g, D+1061)
	a = m.M
	h = 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		n = h
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = h
	goto d
m:
	Y = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	e = Y
	goto g
n:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	S = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if v == 0 {
		goto m
	}
	U = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	e = U
	goto g
e:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto c
f:
	q = 0
	N = m.G1
	O = Fn2696(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, N+74628, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O < q {
		goto n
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+98279, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto f
p:
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto h
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto h
l:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	Z = m.G5
	if e != Z {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	l = 151
	aa = m.G74
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = Fn2590(m, ab, b+60, -2147483648)
	a = m.M
	if f == 0 {
		g = l
		goto b
	}
	A = 0
	Fn2620(m, f, A, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		g = l
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
	goto b
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, G, b, H, j, k, n, I, J, d, f, K, L, N, g, o int32
	var c, O, p, P, q, Q, R, h, S, T, U, r, s, V, W, t int32
	var u, X, v, Y, w, Z, aa, ab, ac, x, y, z, A, B, C, e int32
	var D, E, F, i int32
	var ad int64
	_, _ = N, U
	l = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	H = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	F = m.G1
	Fn3033(m, F+81185, 75, F+1449)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	u = 0
	if u <= t {
		goto j
	}
	B = 76
k:
	C = m.G1
	Fn3033(m, C+81185, B, C+1449)
	a = m.M
	e = u
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		i = e
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
l:
	V = m.G5
	W = m.Env.PyObject_SetAttr(m, c, p, V)
	a = m.M
	t = W
	goto f
m:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	O = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(P)+76))
	if q == 0 {
		goto l
	}
	Q = m.G5
	R = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, Q)
	a = m.M
	t = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	I = m.G1
	J = Fn3205(m, l3, l1+l2<<2, b+64, b+76, l2, j, I+81865)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto m
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+98279, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	if w == 0 {
		goto o
	}
	Z = m.G30
	aa = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, v, Z)
	a = m.M
	x = aa
p:
	if 0 <= x {
		goto q
	}
	B = 77
	goto k
o:
	ab = m.G30
	ac = m.Env.PyObject_SetAttr(m, c, v, ab)
	a = m.M
	x = ac
	goto p
q:
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		e = y
		goto g
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	e = A
	goto g
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 14645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+98279, b)
	a = m.M
a:
	F = m.G1
	Fn3470(m, F+14624, 63, F+1529)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn3470(m, C+14624, 64, C+1529)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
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
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn3576(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+14645)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 14645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn3593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, l, n, p, G, H, e, h, I, J, K, i, q int32
	var d, L, r, N, s, O, j, P, Q, R, t, u, S, c, T, U int32
	var V, W, v, w, x, y, X, Y, f, z, A, g, B, C, D, k int32
	var Z int64
	_, _ = K, R
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == o {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+98279, b)
	a = m.M
a:
	D = m.G1
	Fn3470(m, D+143, 110, D+1529)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if c == 0 {
		goto g
	}
	T = m.G31
	if c == T {
		goto h
	}
	U = m.G30
	if c == U {
		goto h
	}
	V = m.G5
	if c != V {
		goto m
	}
h:
	W = m.G31
	w = base.B2i32(c == W)
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	X = m.G31
	Y = m.G30
	if w != 0 {
		goto o
	}
	f = X
p:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		g = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	g = f
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		k = g
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
q:
	S = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = S
	goto f
r:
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
b:
	L = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if s == 0 {
		goto q
	}
	O = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = O
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto b
e:
	G = m.G1
	H = Fn3576(m, l3, l1+l2<<2, b+64, b+76, l2, l, G+164)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < 0 {
		goto r
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98279, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn3447(m, c)
	a = m.M
	A = m.G1
	Fn3470(m, A+143, 112, A+1529)
	a = m.M
	g = 0
	goto j
m:
	v = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if v < 0 {
		goto g
	}
	w = v
	goto n
o:
	f = Y
	goto p
}
func Fn4071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, U, o, V, p, q, r int32
	var W, s, t, X, Y, u, Z, v, w, aa, ab, x, y, ac, z, ad int32
	var A, ae, B, af, ag, ah, ai, aj, ak, al, am, an, ao, b int32
	var C, d, ap float64
	_ = an
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G35
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	T = m.G36
	if e != T {
		goto l
	}
	U = m.G5
	if l1 == U {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = V * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G41
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G41
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G41
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G41
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G1
	S = m.G5
	Fn3964(m, l0, S, R+98236, 1)
	a = m.M
	b = 0
	goto a
e:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ap))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ao = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ao
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ac = m.G41
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ac != z {
		b = z
		goto a
	}
	ad = m.G41
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < A {
		goto c
	}
	ae = m.G41
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	if B != 0 {
		goto c
	}
	af = m.G41
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15659
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, ak+98679, c)
	a = m.M
	b = 0
	goto a
f:
	Z = m.G36
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = W * (1 - r&3)
	if s != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
q:
	X = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = X
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+98279, b)
	a = m.M
a:
	F = m.G1
	Fn4117(m, F+56212, 202, F+1880)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn4117(m, C+56212, 204, C+1880)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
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
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+56251)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 56251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, U, o, V, p, q, r int32
	var W, s, t, X, Y, u, Z, v, w, aa, ab, x, y, ac, z, ad int32
	var A, ae, B, af, ag, ah, ai, aj, ak, al, am, an, ao, b int32
	var C, d, ap float64
	_ = an
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G35
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	T = m.G36
	if e != T {
		goto l
	}
	U = m.G5
	if l1 == U {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = V * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G41
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G41
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G41
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G41
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G1
	S = m.G5
	Fn4229(m, l0, S, R+98236, 1)
	a = m.M
	b = 0
	goto a
e:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ap))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ao = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ao
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ac = m.G41
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ac != z {
		b = z
		goto a
	}
	ad = m.G41
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < A {
		goto c
	}
	ae = m.G41
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	if B != 0 {
		goto c
	}
	af = m.G41
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15659
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, ak+98679, c)
	a = m.M
	b = 0
	goto a
f:
	Z = m.G36
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = W * (1 - r&3)
	if s != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
q:
	X = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = X
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
}
func Fn4335(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn4341(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn4344(m, G+68266, 131, G+1095)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn4344(m, D+68266, 133, D+1095)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn4471(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+68293, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 68293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4699(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn4697(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+39254, 56, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+39254, 57, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+39285, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+36798, 59, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+36798, 60, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+36829, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67002
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+66971, 62, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+66971, 63, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+67002, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 67002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 65253
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+65222, 76, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+65222, 77, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+65253, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 65253
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 65323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+65292, 79, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+65292, 80, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+65323, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 65323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 65170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn5357(m, G+65139, 82, G+1957)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5357(m, D+65139, 83, D+1957)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn5397(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+65170, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 65170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn5448(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn5445(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn6097(m, G+67349, 63, G+1329)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn6097(m, D+67349, 64, D+1329)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn6144(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+67395, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 67395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn6448(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn6454(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn6831(m *base.Module, l0 int32) {
	a := m.M
	var I, e, J, f, c, n, g, o, h, p, d, b, K, q, L, r int32
	var N, i, s, t, O, P, j, u, v, w, x, y, z, Q, R, S int32
	var T, U, V, W, X, Y, k, A, B, Z, aa, l, C, D, E, F int32
	var G, H int32
	_, _ = P, aa
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	n = 0
	d = n
	b = n
d:
	K = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	if q != L {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if N != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	i = Fn6815(m, r, e+12, -2147483647)
	a = m.M
	if i != 0 {
		goto o
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O == b {
		goto k
	}
	P = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto l
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		d = g
		b = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	d = g
	b = h
	goto d
l:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	if c != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		goto m
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	if q == S {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = m.G1
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_WarnFormat(m, W, int32(1), U+72515, e)
	a = m.M
	if -1 < X {
		goto q
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
q:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if b == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	goto l
o:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = Fn6832(m, l0, e+8)
	a = m.M
	if Y != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
c:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == b {
		goto b
	}
	aa = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, O, b, n, o, c, P, j, k, p, q, r, Q, s, R, t int32
	var u, v, w, x, y, z, A, B, e, C, D, l, E, f, S, T int32
	var U, V, F, W, g, G, H, I, X, J, Y, Z, h, aa, ab, ac int32
	var K, L, N, d int32
	var ad int64
	_, _ = U, ac
	i = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	n = 1
	if n < l2 {
		goto h
	}
	o = n
i:
	c = m.Env.PyTuple_FromArray(m, l1+4, o+-1)
	a = m.M
	if c == 0 {
		d = i
		goto b
	}
	P = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l2 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
j:
	q = 1
	if l2 < q {
		goto l
	}
	r = q
m:
	Q = m.G1
	s = 0
	R = Fn7073(m, l3, l1+l2<<2, b+64, 0, b+76, r, j, Q+78436, s)
	a = m.M
	if R < s {
		goto n
	}
	if 0 < l2 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = (1 - l2) & 7
	if u == 0 {
		z = l2
		goto o
	}
	v = l2
	w = u
p:
	if t == 0 {
		goto f
	}
	x = v + 1
	y = w + -1
	if y != 0 {
		v = x
		w = y
		goto p
	}
	z = x
o:
	if uint32(l2+6) < 7 {
		goto c
	}
	A = z + -1
q:
	if t == 0 {
		goto f
	}
	B = A + 8
	if B != 0 {
		A = B
		goto q
	}
c:
	V = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < F {
		goto r
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = F + 1
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	X = m.G5
	if 1073741823 < I {
		d = X
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	Y = m.G5
	if J != 0 {
		d = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = m.G5
	d = Z
b:
	m.G0 = b + 80
	return d
h:
	o = l2
	goto i
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	N = m.G1
	Fn6817(m, N+78015, 837, N+2180)
	a = m.M
	d = i
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, h+98279, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto c
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
l:
	r = l2
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, f+98279, b)
	a = m.M
	goto a
}
func Fn7213(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn7227(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn7458(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn7449(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G25
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn7501(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn7487(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn7453(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[54])))
	if aH != aI {
		goto x
	}
	W = Fn7498(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G14
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G14
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn7492(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[55])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn7449(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn7486(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn7488(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn7488(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn7532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	b = 0
a:
	return b
}
func Fn8123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn7932(m, e)
	a = m.M
	Fn7932(m, g)
	a = m.M
	Fn7932(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, Y+29334, 143, Y+1698)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 91938
		ac = m.G27
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+11032, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G20
	if C == af {
		goto l
	}
	ag = m.G21
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G20
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G17
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G22
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn7990(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn7932(m, e)
	a = m.M
	Fn7932(m, g)
	a = m.M
	Fn7932(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, Y+29334, 278, Y+1698)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 91938
		ac = m.G27
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+11032, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G20
	if C == af {
		goto l
	}
	ag = m.G21
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G20
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G17
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G22
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn7990(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn7932(m, e)
	a = m.M
	Fn7932(m, g)
	a = m.M
	Fn7932(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, Y+29334, 282, Y+1698)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 91938
		ac = m.G27
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+11032, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G20
	if C == af {
		goto l
	}
	ag = m.G21
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G20
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G17
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G22
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn7990(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn8159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn7932(m, e)
	a = m.M
	Fn7932(m, g)
	a = m.M
	Fn7932(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, Y+29334, 305, Y+1698)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 91938
		ac = m.G27
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+11032, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G20
	if C == af {
		goto l
	}
	ag = m.G21
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G20
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G17
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G22
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn7990(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, K, b, L, l, n, t, o, N, O, e, h, P, Q, R, i int32
	var u, c, v, S, j, T, U, V, w, x, y, z, A, k, B, d int32
	var W, C, X, D, Y, Z, p, q, r, E, F, G, f, H, I, J int32
	var g int32
	var aa int64
	_, _ = R, V
	s = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	L = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == s {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, j+98279, b)
	a = m.M
a:
	J = m.G1
	Fn7966(m, J+65607, 411, J+1698)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if c == 0 {
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = f
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto c
e:
	Fn7932(m, q)
	a = m.M
	E = m.G1
	Fn7966(m, E+65607, r, E+1698)
	a = m.M
	f = v
	goto c
l:
	k = 0
	B = 415
	d = Fn8133(m, c, k, k)
	a = m.M
	if d == k {
		q = k
		r = B
		goto e
	}
	W = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if D == 0 {
		goto m
	}
	Y = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	p = Y
n:
	if p != 0 {
		goto k
	}
	q = d
	r = B
	goto e
o:
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		f = y
		goto c
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	f = A
	goto c
p:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	v = 0
	S = m.Env.PyObject_Size(m, c)
	a = m.M
	switch S + 1 {
	case 0:
		q = v
		r = 413
		goto e
	default:
		goto l
	case 2:
		goto o
	}
f:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	c = i
	goto d
g:
	o = 0
	N = m.G1
	O = Fn8112(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, N+65781, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < o {
		goto p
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, h+98279, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
m:
	Z = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	p = Z
	goto n
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, K, b, L, k, l, q, n, N, O, e, h, P, Q, R, i int32
	var r, c, s, j, S, T, U, t, u, v, w, x, y, d, V, z int32
	var W, A, X, Y, o, B, C, D, E, F, G, H, f, I, J, g int32
	var Z int64
	_, _ = R, U
	p = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	L = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, j+98279, b)
	a = m.M
a:
	D = m.G1
	Fn7966(m, D+43097, 549, D+1698)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if c == 0 {
		g = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		g = f
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn7932(m, F)
	a = m.M
	H = m.G1
	Fn7966(m, H+43097, G, H+1698)
	a = m.M
	f = 0
	goto c
h:
	F = 0
	G = E
	goto g
l:
	if 2 < s {
		goto m
	}
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		f = v
		goto c
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	f = x
	goto c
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
	s = m.Env.PyObject_Size(m, c)
	a = m.M
	if s != -1 {
		goto l
	}
	E = 551
	goto h
e:
	if l2 != 1 {
		goto k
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
	n = 0
	N = m.G1
	O = Fn8112(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, N+43133, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < n {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, h+98279, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
m:
	y = 553
	d = Fn8133(m, c, -1, 1)
	a = m.M
	if d == 0 {
		E = y
		goto h
	}
	V = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if A == 0 {
		goto p
	}
	X = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	o = X
q:
	if o == 0 {
		F = d
		G = y
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	f = o
	goto c
p:
	Y = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	o = Y
	goto q
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, K, b, L, o, p, u, q, N, O, d, g, P, Q, R, h int32
	var v, c, S, T, w, U, V, i, W, X, Y, x, y, z, Z, r int32
	var e, aa, A, B, ab, ac, j, C, k, D, E, F, s, G, l, n int32
	var H, I, J, f int32
	var ad int64
	_, _ = R, Y
	t = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	L = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == t {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+98279, b)
	a = m.M
a:
	J = m.G1
	Fn7966(m, J+83133, 947, J+1698)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		f = l
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto b
h:
	Fn7932(m, E)
	a = m.M
	Fn7932(m, D)
	a = m.M
	F = m.G1
	Fn7966(m, F+83133, 948, F+1698)
	a = m.M
	s = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == s {
		f = s
		goto b
	}
	l = s
	n = G
	goto g
l:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		D = j
		E = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	l = k
	n = c
	goto g
i:
	D = 0
	E = C
	goto h
c:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	B = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if B == 0 {
		goto m
	}
	ab = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	j = ab
n:
	if j != 0 {
		goto l
	}
	C = e
	goto i
o:
	z = m.Env.PyObject_Str(m, c)
	a = m.M
	if z != 0 {
		goto p
	}
	C = 0
	goto i
q:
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
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = m.G17
	if S != T {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	U = m.G17
	if 1073741823 < w {
		r = U
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	V = m.G17
	r = V
	e = c
	goto c
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	q = 0
	N = m.G1
	O = Fn8112(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, N+83169, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < q {
		goto q
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 83169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, g+98279, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = Z
	e = z
	goto c
m:
	ac = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	j = ac
	goto n
}
func Fn8363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[60]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8364(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, e, g, K, L, N, h, q int32
	var c, O, r, P, s, Q, i, R, S, T, t, u, U, d, V, v int32
	var W, w, X, Y, x, Z, aa, ab, ac, y, z, j, A, B, C, f int32
	var D, E, F, k int32
	var ad int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+98279, b)
	a = m.M
a:
	F = m.G1
	Fn8378(m, F+58313, 463, F+1789)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto b
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(W)+64))
	if w == 0 {
		goto l
	}
	X = m.G1
	Y = m.Env.Py_EnterRecursiveCall(m, X+15237)
	a = m.M
	if Y != 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if x != 0 {
		j = x
		goto i
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+46857)
	a = m.M
b:
	Fn8364(m, d)
	a = m.M
	C = m.G1
	Fn8378(m, C+58313, 465, C+1789)
	a = m.M
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = f
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
m:
	U = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = U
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
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto m
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = Q
	goto h
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto c
g:
	I = m.G1
	J = Fn8419(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+58344)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 58344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+98279, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		f = j
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto e
l:
	y = 0
	z = m.Env.PyObject_Call(m, d, v, y)
	a = m.M
	if z == y {
		goto b
	}
	j = z
	goto i
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, e, g, K, L, N, h, q int32
	var c, O, r, P, s, Q, i, R, S, T, t, u, U, d, V, v int32
	var W, w, X, Y, x, Z, aa, ab, ac, y, z, j, A, B, C, f int32
	var D, E, F, k int32
	var ad int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 11162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+98279, b)
	a = m.M
a:
	F = m.G1
	Fn8378(m, F+11131, 467, F+1789)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto b
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[65])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(W)+64))
	if w == 0 {
		goto l
	}
	X = m.G1
	Y = m.Env.Py_EnterRecursiveCall(m, X+15237)
	a = m.M
	if Y != 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if x != 0 {
		j = x
		goto i
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+46857)
	a = m.M
b:
	Fn8364(m, d)
	a = m.M
	C = m.G1
	Fn8378(m, C+11131, 469, C+1789)
	a = m.M
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = f
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
m:
	U = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = U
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
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto m
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = Q
	goto h
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto c
g:
	I = m.G1
	J = Fn8419(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+11162)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 11162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+98279, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		f = j
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto e
l:
	y = 0
	z = m.Env.PyObject_Call(m, d, v, y)
	a = m.M
	if z == y {
		goto b
	}
	j = z
	goto i
}
func Fn8498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[66]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8499(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8515(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn8511(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn8545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G25
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn8548(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn8532(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn8549(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	if aH != aI {
		goto x
	}
	W = Fn8545(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G14
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G14
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn8537(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn8511(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn8531(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn8533(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn8533(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn8633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[71]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8634(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[73]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8710(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+98279, b)
	a = m.M
a:
	F = m.G1
	Fn8725(m, F+84483, 283, F+801)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn8725(m, C+84483, 284, C+801)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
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
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn8772(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+85637)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn8827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8828(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8832(m *base.Module) int32 {
	a := m.M
	var K, b, k, L, l, g, N, O, n, o, P, p, q, Q, r, h int32
	var R, S, s, t, T, u, i, U, V, v, w, W, x, y, z, X int32
	var A, B, Y, C, f, Z, aa, ab, D, c, j, ac, ad, E, d, F int32
	var ae, G, e, H, af, I, J int32
	K = m.G0
	b = K - 32
	m.G0 = b
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = l
	if l == 0 {
		goto a
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, W, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = D
	if D == 0 {
		goto a
	}
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	E = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))) = E
	if E == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	G = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109]))) = G
	if G == 0 {
		goto a
	}
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	H = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	I = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111]))) = I
	if I != 0 {
		J = 0
		goto b
	}
a:
	J = -1
b:
	m.G0 = b + 32
	return J
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, k, l, r, n, J, K, d, f, L, N, O, g int32
	var s, c, o, t, p, P, Q, e, u, R, S, v, w, x, y, z int32
	var h, T, U, V, A, B, C, D, i, E, F, G, j int32
	var W int64
	_, _ = O, V
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	if l3 == q {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+98279, b)
	a = m.M
a:
	G = m.G1
	Fn8843(m, G+10314, 72, G+1735)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		j = i
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto d
b:
	D = m.G1
	Fn8843(m, D+10314, 73, D+1735)
	a = m.M
	i = 0
	goto g
l:
	if 1073741823 < p {
		goto b
	}
	C = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		p = o
		goto n
	}
	t = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	p = t
n:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81])))
	if e == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
o:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[113])))
	v = m.Env.PyObject_VectorcallMethod(m, S, b+56, int32(-2147483647), e)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if v == 0 {
		goto b
	}
	i = v
	goto g
e:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto c
f:
	n = 0
	J = m.G1
	K = Fn8889(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+10335, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 10335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98279, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn8946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8947(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9012(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9077(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn9131(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn9114(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn9132(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[120])))
	if aG != aH {
		goto x
	}
	W = Fn9128(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn9119(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn9090(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn9113(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn9115(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn9115(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn9231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9232(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn9286(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn9270(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn9287(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[124])))
	if aG != aH {
		goto x
	}
	W = Fn9283(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn9275(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn9246(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn9269(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn9271(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn9271(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn9424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[126]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9425(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9441(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[128])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn9439(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+66158)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G25
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+51657)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn9480(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn9464(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn9481(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[129])))
	if aH != aI {
		goto x
	}
	W = Fn9477(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G14
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G14
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn9469(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[130])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn9439(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn9463(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn9465(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn9465(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn9567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn9425(m, e)
	a = m.M
	Fn9425(m, g)
	a = m.M
	Fn9425(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn9569(m)
	a = m.M
	Fn9448(m, Y+29334, 141, Y+741)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9459(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 91938
		ac = m.G27
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+11032, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G20
	if C == af {
		goto l
	}
	ag = m.G21
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G20
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G17
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G22
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn9470(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn9620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[131]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9621(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[133]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9747(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+91941)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+66027)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+35192)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+87619, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+42567)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+89877, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10905)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+89946, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+20372)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+89304, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, P, b, l, Q, R, n, S, T, U, e, o, p, V, W, c int32
	var q, r, h, X, Y, Z, aa, s, t, u, v, f, w, x, ab, ac int32
	var g, y, z, A, B, C, D, j, E, F, i, G, H, I, J, d int32
	var ad, K, L, N, ae, af, O int32
	k = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Q {
	case 0:
		goto k
	case 1:
		goto l
	default:
		O = k
	}
m:
	m.G0 = b + 16
	return O
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = af
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9782(m, l0)
	a = m.M
	goto e
b:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = N + 1
	goto c
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ad == 0 {
		goto c
	}
	K = m.G1
	Fn9940(m)
	a = m.M
	Fn9771(m, K+16805, d, K+2156)
	a = m.M
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		d = h
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
l:
	if l2 != 0 {
		goto b
	}
	d = 1135
	goto a
k:
	R = m.G5
	if l2 == R {
		goto o
	}
	n = 1129
	if l2 == 0 {
		d = n
		goto a
	}
	S = m.G1
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+30419)
	a = m.M
	d = n
	goto a
o:
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = m.Env.PyObject_VectorcallMethod(m, W, b+4, int32(-2147483647), p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	h = 1134
	if c == 0 {
		d = h
		goto a
	}
	X = m.G31
	if c == X {
		goto g
	}
	Y = m.G30
	if c == Y {
		goto g
	}
	Z = m.G5
	if c != Z {
		goto q
	}
g:
	aa = m.G31
	t = base.B2i32(c == aa)
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if t == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = m.Env.PyObject_VectorcallMethod(m, ac, b+4, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	A = 1135
	if g == 0 {
		d = A
		goto a
	}
	B = Fn9977(m, l0, g, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if B == 1 {
		goto t
	}
	if B != 0 {
		d = A
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
q:
	s = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if s < 0 {
		goto n
	}
	t = s
	goto r
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
}
