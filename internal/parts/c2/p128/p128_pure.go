//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn272(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn257(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn272(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn260(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn236(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+783188+f<<2)+3572))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, N, b, O, o, p, t, q, P, Q, d, h, R, S, T, i int32
	var u, c, U, v, V, w, W, j, X, Y, Z, x, y, aa, e, k int32
	var ab, z, ac, A, ad, ae, f, B, C, r, D, E, F, G, H, I int32
	var l, n, J, K, L, g int32
	var af int64
	_, _ = T, Z
	s = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	if l3 == s {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 32346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+104387, b)
	a = m.M
a:
	L = m.G1
	Fn225(m, L+32294, 370, L+2828)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	k = 0
	if e == k {
		r = k
		goto g
	}
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if A == 0 {
		goto m
	}
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = ad
n:
	B = 0
	if f == B {
		r = B
		goto g
	}
	C = Fn415(m, e, f)
	a = m.M
	if C != 0 {
		goto o
	}
	r = f
g:
	Fn206(m, e)
	a = m.M
	Fn206(m, r)
	a = m.M
	D = m.G1
	Fn225(m, D+32294, 373, D+2828)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		l = E
		n = k
		goto h
	}
	g = k
	goto b
p:
	aa = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	e = aa
	goto f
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
c:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if w == 0 {
		goto p
	}
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	e = W
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	q = 0
	P = m.G1
	Q = Fn351(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, P+32346, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < q {
		goto q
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 32346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104387, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = n
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	l = c
	n = C
	goto h
m:
	ae = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = ae
	goto n
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn594(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn578(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn594(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn581(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn587(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn734(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn718(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn734(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn721(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn701(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn918(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn918(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn925(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn924(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn925(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn871(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn933(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn918(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn933(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn921(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn895(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, J, b, K, n, o, r, L, N, e, h, O, P, Q, i, s int32
	var c, d, R, S, t, j, u, T, k, U, V, W, v, w, X, Y int32
	var x, l, y, z, Z, A, p, B, C, D, E, F, f, G, H, I int32
	var g int32
	var aa int64
	_, _ = Q, W
	q = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	K = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	if l3 == q {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+104387, b)
	a = m.M
a:
	I = m.G1
	Fn886(m, I+602, 1593, I+2447)
	a = m.M
	g = 0
c:
	m.G0 = b + 64
	return g
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = f
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto c
b:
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
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		f = D
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	f = F
	goto e
f:
	Fn871(m, d)
	a = m.M
	A = m.G1
	Fn886(m, A+602, 1594, A+2447)
	a = m.M
	p = 0
	if c == p {
		g = p
		goto c
	}
	f = p
	goto e
j:
	Z = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= Z {
		goto b
	}
	goto f
m:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = 0
	l = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483646), x)
	a = m.M
	if l == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
n:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = m.G37
	if R != S {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= j {
		goto j
	}
	if j <= t>>1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(T+j<<2))) = d
	goto b
g:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
h:
	L = m.G1
	N = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, n, L+620)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, h+104387, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto h
}
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn1298(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn1298(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1305(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn1304(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1305(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1265(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn1314(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1298(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn1314(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn1301(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn1281(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn1670(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn1670(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1678(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn1677(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1678(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1635(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn1673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn1687(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1670(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn1687(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn1673(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn1652(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn1799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn1800(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn1800(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1807(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn1806(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1807(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1760(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn1816(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1800(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn1816(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn1803(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn1776(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn2186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn2187(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn2187(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2194(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn2193(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2194(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2148(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn2190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn2203(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2187(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn2203(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn2190(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn2168(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn2477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn2478(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn2478(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2485(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn2484(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2485(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2410(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn2481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn2494(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2478(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn2494(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn2481(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn2447(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn3028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn3040(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3025(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn3040(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn3028(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn2997(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, b, J, k, l, p, K, L, e, f, N, O, P, g, q int32
	var c, r, s, Q, R, d, t, u, v, w, S, T, x, y, n, z int32
	var A, B, C, h, D, E, i, U, V, W, F, G, H, j int32
	var X int64
	_, _ = P, W
	o = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104387, b)
	a = m.M
a:
	H = m.G1
	Fn3157(m, H+82974, 51, H+1858)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
j:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, T, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		A = n
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z
n:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if x != 0 {
		h = x
		goto o
	}
l:
	C = m.G1
	Fn3157(m, C+82974, 52, C+1858)
	a = m.M
	h = 0
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = h
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = h
	goto c
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto b
f:
	K = m.G1
	L = Fn3241(m, l3, l1+l2<<2, b+56, b+52, l2, k, K+83022)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < 0 {
		goto j
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+104387, b+32)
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
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn3320(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn3320(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3327(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn3326(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3327(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3280(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn3336(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3320(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn3336(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn3323(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn3295(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn3482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, K, b, L, k, l, p, n, N, O, d, g, P, Q, R, h int32
	var q, c, S, r, T, s, U, i, V, W, X, t, u, Y, e, v int32
	var w, Z, x, y, z, A, B, aa, ab, C, D, E, F, G, f, H int32
	var I, J, j int32
	var ac int64
	_, _ = R, X
	o = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+104387, b)
	a = m.M
a:
	J = m.G1
	Fn3304(m, J+85388, 770, J+2006)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if e != 0 {
		goto l
	}
	F = 771
m:
	G = m.G1
	Fn3304(m, G+85388, F, G+2006)
	a = m.M
	f = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		j = f
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto c
n:
	Y = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = Y
	goto g
o:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	S = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if s == 0 {
		goto n
	}
	U = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = U
	goto g
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	n = 0
	N = m.G1
	O = Fn3405(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, N+86042, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O < n {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104795
	P = m.G13
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, g+104387, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	Z = m.G5
	if e != Z {
		goto q
	}
	x = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		f = x
		goto d
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	f = z
	goto d
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483647), B)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if C != 0 {
		f = C
		goto d
	}
	F = 774
	goto m
}
func Fn3523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn3524(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn3524(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3531(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn3530(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3531(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3489(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn3527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn3540(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3524(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn3540(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn3527(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn3506(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn3659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn3660(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn3660(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3668(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn3667(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3668(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3620(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn3677(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3660(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn3677(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn3663(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn3647(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, c, n, Q, d, o, e, p, R, q, S, r, T, h, U, V int32
	var W, s, X, b, t, u, Y, k, Z, g, v, w, aa, ab, ac, x int32
	var f, ad, ae, y, z, A, B, C, D, E, F, l, G, H, I, J int32
	var i, K, L, N, O, j int32
	_ = W
	P = m.G0
	c = P - 32
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto c
	}
	Q = m.G1
	Fn4217(m, Q+84580, l3)
	a = m.M
d:
	s = m.G1
	Fn4108(m, s+84310, 387, s+1242)
	a = m.M
	j = 0
b:
	m.G0 = c + 32
	return j
e:
	if b == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
l:
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, k, Z)
	a = m.M
	if g == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	f = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	y = m.Env.PyObject_VectorcallMethod(m, ae, c+20, int32(-2147483645), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	if y == 0 {
		goto a
	}
	i = y
n:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		j = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto b
o:
	X = m.Env.PyObject_GetAttr(m, d, q)
	a = m.M
	b = X
	goto e
c:
	if l2 != 2 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
r:
	R = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if r == 0 {
		goto o
	}
	T = m.T0[r].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	b = T
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 84580
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 21106
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+104387, c)
	a = m.M
	goto d
a:
	J = m.G1
	Fn4108(m, J+84310, 388, J+1242)
	a = m.M
	i = 0
	goto n
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto a
	}
	l = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		H = l
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto t
	}
	aa = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_GivenExceptionMatches(m, w, ab)
	a = m.M
	if ac == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	x = Fn4110(m, k)
	a = m.M
	if x == 0 {
		goto k
	}
	f = x
	goto f
}
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn4258(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn4258(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4265(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn4264(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4265(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4225(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn4274(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn4258(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn4274(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn4261(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn4239(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn4696(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn4696(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4703(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn4702(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4703(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4641(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn4712(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn4696(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn4712(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn4699(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn4668(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, g, T, k, w, b, d, x, U, V, W, l, y, n, X, Y int32
	var Z, aa, ab, o, z, p, h, q, r, ac, c, A, ad, ae, af, ag int32
	var i, s, B, ah, C, ai, D, aj, E, ak, F, al, G, H, am, an int32
	var ao, t, e, ap, u, aq, ar, I, J, K, f, L, N, O, P, v int32
	var as, Q, j, R int32
	_, _ = W, af
	S = m.G0
	g = S - 32
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		R = 0
		goto j
	}
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 0
	b = m.Env.PyList_New(m, w)
	a = m.M
	if b == w {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d != 0 {
		goto k
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 99464
	U = m.G35
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, x+5851, g)
	a = m.M
b:
	f = 0
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	v = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == v {
		j = v
		goto d
	}
	Q = m.G1
	Fn4823(m)
	a = m.M
	Fn4675(m, Q+29050, 154, Q+1805)
	a = m.M
	j = v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4691(m, l0)
	a = m.M
	R = j
j:
	m.G0 = g + 32
	return R
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		n = l
		goto l
	}
	y = l + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	n = y
l:
	X = m.G5
	if d == X {
		Y = m.G1
		Z = m.G13
		aa = *(*int32)(unsafe.Add(a, uint32(Z)))
		m.Env.PyErr_SetString(m, aa, Y+104512)
		a = m.M
		ab = m.G5
		f = ab
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == -1 {
		f = d
		goto c
	}
	if 1073741823 < n {
		goto g
	}
	z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if o < 1 {
		j = b
		goto d
	}
	p = 0
	h = p
	q = p
	r = p
m:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if c == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = A + 3913
		ad = m.G14
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = m.Env.PyErr_Format(m, ae, A+50000, g+16)
		a = m.M
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ag) <= uint32(h) {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if s == 0 {
		goto q
	}
	if i&64 != 0 {
		goto r
	}
	F = 28
s:
	G = c + F
t:
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	if H != -1 {
		t = H
		goto e
	}
	goto b
e:
	e = m.Env.PyUnicode_FromOrdinal(m, t)
	a = m.M
	if e == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap <= u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aq+u<<2))) = e
h:
	K = h + 2
	if K < o {
		h = K
		q = q + 4
		r = r + 8
		goto m
	}
	j = b
	goto d
n:
	am = m.G1
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.Env.PyErr_SetString(m, ao, am+53006)
	a = m.M
	goto b
p:
	if s == 0 {
		goto v
	}
	if i&64 != 0 {
		goto w
	}
	D = 28
x:
	E = c + D
y:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E+q))))
	t = ak
	goto e
o:
	if s == 0 {
		goto z
	}
	if i&64 != 0 {
		goto A
	}
	B = 28
B:
	C = c + B
C:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C+h))))
	t = ai
	goto e
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = ah
	goto C
A:
	B = 20
	goto B
v:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = aj
	goto y
w:
	D = 20
	goto x
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = al
	goto t
r:
	F = 20
	goto s
u:
	ar = m.Env.PyList_Append(m, b, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ar != 0 {
		f = e
		goto c
	}
	goto h
	goto h
}
func Fn5093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn5094(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn5094(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5102(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn5101(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5102(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5034(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn5097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn5111(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5094(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn5111(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn5097(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn5063(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn5343(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn5343(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5350(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn5349(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5350(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5298(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn5346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn5359(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5343(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn5359(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn5346(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn5318(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn5533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn5534(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn5534(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5541(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn5540(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5541(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5484(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn5550(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5534(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn5550(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn5537(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn5509(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn5654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, L, N, r, O, h, k, s, t, u, v, w int32
	var f, x, l, n, o, P, Q, y, z, R, p, A, S, B, b, T int32
	var U, V, W, X, i, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var ag, ah, F, ai, aj, ak, al, c, am, an, ao, ap, aq, j, G, H int32
	var d, ar, as int32
	var at, au, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G23
	if e != I {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = m.G23
	if q != J {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(at, au) == 0 {
		return 1
	}
b:
	return 0
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(ar-as == 0)
a:
	return d
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto i
	}
	return -1
f:
	N = m.G24
	if e != N {
		goto j
	}
	if l0 == l1 {
		d = 1
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = m.G24
	if r != O {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != k {
		goto l
	}
	f = int32(uint32(h) >> 3)
m:
	if f == 0 {
		d = 1
		goto a
	}
	if f == 1 {
		goto h
	}
	x = f<<2 + 8
	l = l0 + x
	n = l1 + x
	o = f
n:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	y = P - Q
	if uint32(o) < 2 {
		goto o
	}
	z = -4
	if y == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto n
	}
o:
	return base.B2i32(y == 0)
g:
	K = m.G24
	if q != K {
		goto c
	}
	L = Fn5662(m, l0, l1)
	a = m.M
	return L
j:
	Y = m.G25
	if e != Y {
		goto p
	}
	if l0 != l1 {
		goto q
	}
	return 1
k:
	R = m.G23
	if r != R {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto r
	}
	A = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(g, base.F64_convert_i32_s(S*(A-p&3))) != 0 {
		d = A
		goto a
	}
	goto b
l:
	s = 3
	t = h & s
	if t != k&s {
		return 0
	}
	u = 0
	v = 3
	w = int32(uint32(h) >> (uint(v) % 32))
	if base.B2i32(w-int32(uint32(k)>>(uint(v)%32)) != u)&base.B2i32(t != 1) != 0 {
		d = u
		goto a
	}
	f = w
	goto m
r:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto b
	}
	B = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	if 1 < uint32(B) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
t:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto u
	}
	return -1
s:
	if B == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto t
u:
	T = m.G12
	if b == T {
		goto d
	}
	U = m.G11
	if b == U {
		goto d
	}
	V = m.G5
	if b != V {
		goto v
	}
d:
	W = m.G12
	i = base.B2i32(b == W)
w:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
v:
	X = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = X
	goto w
p:
	ac = m.G39
	if e != ac {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G25
	if Z != aa {
		goto c
	}
	ab = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ab != 0)
x:
	ah = m.G40
	if e != ah {
		goto c
	}
	if l0 != l1 {
		goto z
	}
	return 1
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G39
	if E == ad {
		ae = Fn5663(m, l0, l1)
		a = m.M
		return ae
	}
	af = m.G40
	if E != af {
		goto c
	}
	ag = Fn5664(m, l0, l1)
	a = m.M
	return ag
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G40
	if F == ai {
		aj = Fn5665(m, l0, l1)
		a = m.M
		return aj
	}
	ak = m.G39
	if F != ak {
		goto c
	}
	al = Fn5666(m, l0, l1)
	a = m.M
	return al
i:
	am = m.G12
	if c == am {
		goto e
	}
	an = m.G11
	if c == an {
		goto e
	}
	ao = m.G5
	if c != ao {
		goto A
	}
e:
	ap = m.G12
	j = base.B2i32(c == ap)
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		d = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	goto a
A:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = aq
	goto B
}
func Fn6022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, r, s, v, R, S, e, i, T, U, V, j, w int32
	var f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, c, l, ad int32
	var ae, B, C, D, af, n, t, E, d, F, G, H, I, J, o, p int32
	var K, g, q, L, N, O, h int32
	var ag int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	Q = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
a:
	O = m.G1
	Fn5905(m, O+83783, 300, O+1278)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	l = 0
	if c == l {
		o = l
		p = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = m.G25
	if ad != ae {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B <= 1073741823 {
		goto n
	}
	d = c
d:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == -1 {
		o = l
		p = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	I = 0
	J = m.Env.PyLong_FromSsize_t(m, F)
	a = m.M
	if J != 0 {
		g = J
		goto o
	}
	o = I
	p = I
c:
	Fn5883(m, o)
	a = m.M
	Fn5883(m, p)
	a = m.M
	K = m.G1
	Fn5905(m, K+83783, 301, K+1278)
	a = m.M
	g = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = g
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	c = ac
	goto h
q:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	c = Y
	goto h
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	R = m.G1
	S = Fn5962(m, l3, l1+l2<<2, b+64, b+76, l2, r, R+83929)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+104387, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
j:
	if 1073741823 < t {
		d = n
		goto d
	}
	E = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto d
m:
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D != 0 {
		goto t
	}
	o = c
	p = 0
	goto c
n:
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	n = c
	t = C
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	t = af
	goto j
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, r, s, v, R, S, e, i, T, U, V, j, w int32
	var f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, c, l, ad int32
	var ae, B, C, D, af, n, t, E, d, F, G, H, I, J, o, p int32
	var K, g, q, L, N, O, h int32
	var ag int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	Q = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
a:
	O = m.G1
	Fn5905(m, O+83739, 482, O+1278)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	l = 0
	if c == l {
		o = l
		p = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = m.G25
	if ad != ae {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B <= 1073741823 {
		goto n
	}
	d = c
d:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == -1 {
		o = l
		p = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	I = 0
	J = m.Env.PyLong_FromSsize_t(m, F)
	a = m.M
	if J != 0 {
		g = J
		goto o
	}
	o = I
	p = I
c:
	Fn5883(m, o)
	a = m.M
	Fn5883(m, p)
	a = m.M
	K = m.G1
	Fn5905(m, K+83739, 483, K+1278)
	a = m.M
	g = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = g
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	c = ac
	goto h
q:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	c = Y
	goto h
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	R = m.G1
	S = Fn5962(m, l3, l1+l2<<2, b+64, b+76, l2, r, R+83929)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+104387, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
j:
	if 1073741823 < t {
		d = n
		goto d
	}
	E = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto d
m:
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D != 0 {
		goto t
	}
	o = c
	p = 0
	goto c
n:
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	n = c
	t = C
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	t = af
	goto j
}
func Fn6265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn6266(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn6266(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6273(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn6272(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6273(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6228(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn6269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn6282(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6266(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn6282(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn6269(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn6243(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn6429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn6430(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn6430(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6437(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn6436(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6437(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6378(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn6433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn6446(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6430(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn6446(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn6433(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn6392(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn6703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn6704(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn6704(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6711(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn6710(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6711(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6677(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn6707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn6721(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6704(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn6721(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn6707(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn6713(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn6824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn6825(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn6825(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6832(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn6831(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6832(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6783(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn6828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn6841(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6825(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn6841(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn6828(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn6806(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn7048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn7049(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn7049(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7056(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn7055(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn7056(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6994(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn7052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn7065(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7049(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn7065(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn7052(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn7021(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn7370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn7382(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7367(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn7382(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn7370(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn7343(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, o, p, x, q, W, X, c, Y, h, Z, y, z int32
	var A, e, r, aa, ab, B, C, ac, s, D, ad, ae, af, t, E, F int32
	var G, i, j, ag, H, u, v, ah, d, ai, I, J, aj, ak, al, K int32
	var L, k, N, O, P, l, f, am, Q, R, an, n, S, ao, T, ap int32
	var aq, g int32
	var ar int64
	_ = al
	U = m.G0
	b = U - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	ar = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	if l3 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o <= -1 {
		goto a
	}
	if o == 0 {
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 10422
	ai = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if -1 < l2 {
		goto l
	}
	I = d + 5039
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if -1 < l2 {
		goto n
	}
	J = d + 21106
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, d+104387, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	P = m.G1
	Fn7649(m, P+10400, 20, P+1729)
	a = m.M
	g = 0
b:
	m.G0 = b + 48
	return g
d:
	if 1073741823 < l {
		goto p
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = l + 1
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	an = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		g = an
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = m.G5
	if 1073741823 < S {
		g = ao
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	ap = m.G5
	if T != 0 {
		g = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aq = m.G5
	g = aq
	goto b
q:
	if c == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto k
	}
g:
	q = 0
	W = m.G1
	X = Fn7715(m, l3, l1+l2<<2, b+24, q, b+40, l2, o, W+10422, q)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X < q {
		goto q
	}
	Y = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	if c != 0 {
		e = h
		r = c
		goto t
	}
	if 1073741823 < h {
		z = h
		goto u
	}
	Z = m.G5
	y = h + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	z = y
u:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	e = z
	r = A
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa != 0 {
		l = e
		f = r
		goto d
	}
	if 1073741823 < e {
		C = e
		goto v
	}
	ab = m.G5
	B = e + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	C = B
v:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	l = C
	f = r
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	goto g
e:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	l = u
	f = v
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if 1073741823 < i {
		u = i
		v = j
		goto e
	}
	ag = m.G5
	H = i + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = H
	u = H
	v = j
	goto e
r:
	af = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	if t < 1073741824 {
		goto x
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	u = t
	v = E
	goto e
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
y:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	j = s
	goto i
x:
	F = m.G5
	G = t + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	i = G
	j = F
	goto i
l:
	I = d + 4536
	goto m
n:
	J = d + 104795
	goto o
}
func Fn7812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn7813(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn7813(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7820(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn7819(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn7820(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7769(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn7816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn7829(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7813(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn7829(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn7816(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn7783(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn8000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8015(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7997(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn8015(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8000(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn7984(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn8150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn8151(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn8151(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8158(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn8157(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8158(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8116(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn8154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8167(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8151(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn8167(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn8154(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn8142(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn8304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn8305(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn8305(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8312(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn8311(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8312(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8256(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn8308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8321(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8305(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn8321(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8308(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn8274(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, N, b, O, o, p, t, q, P, Q, d, h, R, S, T, i int32
	var u, c, U, v, V, w, W, j, X, Y, Z, x, y, aa, e, k int32
	var ab, z, ac, A, ad, ae, f, B, C, r, D, E, F, G, H, I int32
	var l, n, J, K, L, g int32
	var af int64
	_, _ = T, Z
	s = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	if l3 == s {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 20985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+104387, b)
	a = m.M
a:
	L = m.G1
	Fn8287(m, L+20955, 533, L+1665)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	k = 0
	if e == k {
		r = k
		goto g
	}
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if A == 0 {
		goto m
	}
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = ad
n:
	B = 0
	if f == B {
		r = B
		goto g
	}
	C = Fn8461(m, e, f)
	a = m.M
	if C != 0 {
		goto o
	}
	r = f
g:
	Fn8256(m, e)
	a = m.M
	Fn8256(m, r)
	a = m.M
	D = m.G1
	Fn8287(m, D+20955, 535, D+1665)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		l = E
		n = k
		goto h
	}
	g = k
	goto b
p:
	aa = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	e = aa
	goto f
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
c:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if w == 0 {
		goto p
	}
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	e = W
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	q = 0
	P = m.G1
	Q = Fn8405(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, P+20985, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < q {
		goto q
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 20985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104387, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = n
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	l = c
	n = C
	goto h
m:
	ae = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = ae
	goto n
}
func Fn8656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8671(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8653(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn8671(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8656(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn8623(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn8927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn8928(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn8928(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8935(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn8934(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8935(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8880(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn8931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8944(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8928(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn8944(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8931(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn8906(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn9049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, u, N, O, P, Q, v, R, h, k, w, x, y, z, A int32
	var f, B, l, n, o, S, T, p, C, U, q, D, V, r, E, s int32
	var c, W, X, Y, Z, aa, i, F, G, ab, ac, ad, ae, af, H, ag int32
	var ah, ai, aj, ak, I, al, am, an, ao, d, ap, aq, ar, as, at, j int32
	var J, K, b, au, av, t int32
	var aw, ax, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G23
	if e != L {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G23
	if u != N {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aw, ax) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(t != 0)
b:
	return 0
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = au - av
	goto d
a:
	return b
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto j
	}
	return -1
g:
	Q = m.G24
	if e != Q {
		goto k
	}
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = m.G24
	if v != R {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != k {
		goto m
	}
	f = int32(uint32(h) >> 3)
n:
	if f != 0 {
		goto o
	}
	return 0
h:
	O = m.G24
	if u != O {
		goto c
	}
	P = Fn9050(m, l0, l1)
	a = m.M
	return P
k:
	ab = m.G25
	if e != ab {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G25
	if ac != ad {
		goto c
	}
	ae = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ae == 0)
l:
	U = m.G23
	if v != U {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(q) {
		goto q
	}
	D = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(g, base.F64_convert_i32_s(V*(D-q&3))) != 0 {
		b = D
		goto a
	}
	goto b
m:
	w = 3
	x = h & w
	if x != k&w {
		return 1
	}
	y = 1
	z = 3
	A = int32(uint32(h) >> (uint(z) % 32))
	if base.B2i32(A-int32(uint32(k)>>(uint(z)%32)) != 0)&base.B2i32(x != y) != 0 {
		b = y
		goto a
	}
	f = A
	goto n
o:
	if f == 1 {
		goto i
	}
	B = f<<2 + 8
	l = l0 + B
	n = l1 + B
	o = f
r:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	p = S - T
	if uint32(o) < 2 {
		t = p
		goto d
	}
	C = -4
	if p == 0 {
		l = l + C
		n = n + C
		o = o + -1
		goto r
	}
	t = p
	goto d
q:
	r = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = r
		goto a
	}
	E = q & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	s = 1
	if uint32(s) < uint32(E) {
		b = s
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = s
		goto a
	}
t:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto u
	}
	return -1
s:
	if E == 0 {
		b = r
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = r
		goto a
	}
	goto t
u:
	W = m.G12
	if c == W {
		goto e
	}
	X = m.G11
	if c == X {
		goto e
	}
	Y = m.G5
	if c != Y {
		goto v
	}
e:
	Z = m.G12
	i = base.B2i32(c == Z)
w:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		b = i
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		b = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return i
v:
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	i = aa
	goto w
p:
	af = m.G39
	if e != af {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G39
	if H != ag {
		goto y
	}
	ah = Fn9051(m, l0, l1)
	a = m.M
	return ah
x:
	ak = m.G40
	if e != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G40
	if I != al {
		goto z
	}
	am = Fn9053(m, l0, l1)
	a = m.M
	return am
y:
	ai = m.G40
	if H != ai {
		goto c
	}
	aj = Fn9052(m, l0, l1)
	a = m.M
	return aj
z:
	an = m.G39
	if I != an {
		goto c
	}
	ao = Fn9054(m, l0, l1)
	a = m.M
	return ao
j:
	ap = m.G12
	if d == ap {
		goto f
	}
	aq = m.G11
	if d == aq {
		goto f
	}
	ar = m.G5
	if d != ar {
		goto A
	}
f:
	as = m.G12
	j = base.B2i32(d == as)
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		b = j
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = j
	goto a
A:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	j = at
	goto B
}
func Fn9252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ao, b, o, B, C, p, c, D, e, E, f, F, ap, h, i int32
	var j, G, H, I, J, K, L, aq, ar, s, N, t, O, u, P, k int32
	var Q, R, S, as, T, v, U, V, w, W, at, X, x, Y, au, l int32
	var Z, av, aw, aa, ab, ax, ay, az, aA, aB, y, ac, ad, ae, n, af int32
	var aC, q, ag, ah, aD, g, ai, aj, ak, al, d, z, am, an, r int32
	A = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == D {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
g:
	ap = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e != h {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != e {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = j
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		S = j
		goto h
	}
	g = j
b:
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = g
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
a:
	z = Fn9253(m, l0, d, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = z
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
f:
	m.G0 = b + 16
	return r
i:
	aD = Fn9253(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G27
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if aa == ab {
		goto k
	}
	ax = m.Env.PyType_IsSubtype(m, aa, ab)
	a = m.M
	if ax != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9260(m, p, ay, az, aA)
	a = m.M
	goto i
u:
	T = 1
	if i == h {
		l = T
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if v == 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if V < 1 {
		l = U
		goto c
	}
	w = v + 16
	W = V
w:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == h {
		goto x
	}
	X = W + -1
	if X == 0 {
		l = U
		goto c
	}
	w = w + 4
	W = X
	goto w
r:
	as = Fn9259(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn9260(m, p, e, c, f)
	a = m.M
	goto i
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = S
	goto b
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if aq&4 == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N < 1073741824 {
		u = s
		P = N
		goto l
	}
	k = s
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		g = k
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = k
		goto b
	}
	S = k
	goto h
p:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		d = J
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	d = L
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	k = u
	goto m
y:
	t = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		k = t
		goto m
	}
	u = t
	P = O
	goto l
n:
	if Z == 0 {
		g = c
		goto b
	}
	goto j
c:
	Z = l
	goto n
v:
	x = i
z:
	if x == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if Y != h {
		x = Y
		goto z
	}
	l = T
	goto c
x:
	Z = 1
	goto n
A:
	au = m.G19
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9202(m, aB)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		q = ae
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aC
B:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = n
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = n
	goto a
}
func Fn9256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+43162)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn9270(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G28
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn9253(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+6674)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G19
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G19
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G19
	c = base.B2i32(d == aq)
	goto a
}
func Fn9270(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, u, v, w, d, g, x, i, j, k, l, y int32
	var h, n, e, f, o, p, c int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	w = m.Env.PyObject_GetOptionalAttr(m, l0, v, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	l = -1
	y = Fn9256(m, l0, b+4)
	a = m.M
	if y == l {
		goto f
	}
	h = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = h
		goto a
	}
	e = n
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn9244(m, d, b+8|4, -2147483648)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if i != 0 {
		e = i
		f = 0
		goto b
	}
	c = -1
	goto a
f:
	h = l
	goto g
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, g, b, ag, ah, s, ai, aj, ak, e, A, al, am, an, j, ao int32
	var ap, B, C, k, l, D, E, F, aq, f, t, d, ar, G, as, u int32
	var H, v, I, J, w, x, at, K, L, h, y, N, O, au, av, aw int32
	var i, P, Q, R, S, T, U, n, V, W, o, X, Y, ax, ay, Z int32
	var aa, az, aA, aB, aC, ab, p, ac, ad, c, q, aD, ae, r, z int32
	_, _ = an, aB
	af = m.G0
	g = af - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		z = 0
	}
g:
	m.G0 = g + 32
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9248(m, l0)
	a = m.M
	z = r
	goto g
a:
	Fn9202(m, c)
	a = m.M
	q = 0
	Fn9202(m, q)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == q {
		r = q
		goto b
	}
	ae = m.G1
	Fn9428(m)
	a = m.M
	Fn9234(m, ae+29050, 1057, ae+2736)
	a = m.M
	r = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if Z != 0 {
		goto o
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa + 36122
	az = m.G14
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, aa+50000, g+16)
	a = m.M
	c = n
	goto a
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		r = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	r = T
	goto b
j:
	N = m.T0[y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N != 0 {
		U = L
		n = h
		V = y
		W = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		i = h
		goto c
	}
	au = m.G27
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = Fn9259(m, O, av)
	a = m.M
	if aw == 0 {
		c = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if K == 0 {
		c = k
		goto a
	}
	L = -1
	h = k
	y = K
	goto j
e:
	ar = m.G37
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != ar {
		goto q
	}
	if G <= f {
		i = d
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(as+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H < 1073741824 {
		J = H
		w = u
		goto k
	}
	x = u
l:
	U = f + 1
	n = d
	V = 0
	W = x
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if l2 == D {
		c = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F != 0 {
		L = E
		h = l
		y = F
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = aq
	d = l
	goto e
m:
	ah = m.G5
	if l2 == ah {
		goto r
	}
	s = 0
	if l2 == s {
		c = s
		goto a
	}
	ai = m.G1
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+29677)
	a = m.M
	c = s
	goto a
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = A + 99464
		al = m.G35
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+5851, g)
		a = m.M
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = m.G37
	if j == ao {
		goto s
	}
	ap = m.G32
	if j != ap {
		goto t
	}
s:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = B
		t = j
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = B
	t = j
	d = e
	goto e
t:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto p
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	x = w
	goto l
q:
	if G <= f {
		i = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		x = v
		goto l
	}
	J = I
	w = v
	goto k
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn9436(m, Z, aC)
	a = m.M
	if ab == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = ab
	goto g
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, g, b, ag, ah, s, ai, aj, ak, e, A, al, am, an, j, ao int32
	var ap, B, C, k, l, D, E, F, aq, f, t, d, ar, G, as, u int32
	var H, v, I, J, w, x, at, K, L, h, y, N, O, au, av, aw int32
	var i, P, Q, R, S, T, U, n, V, W, o, X, Y, ax, ay, Z int32
	var aa, az, aA, aB, aC, ab, p, ac, ad, c, q, aD, ae, r, z int32
	_, _ = an, aB
	af = m.G0
	g = af - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		z = 0
	}
g:
	m.G0 = g + 32
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9248(m, l0)
	a = m.M
	z = r
	goto g
a:
	Fn9202(m, c)
	a = m.M
	q = 0
	Fn9202(m, q)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == q {
		r = q
		goto b
	}
	ae = m.G1
	Fn9428(m)
	a = m.M
	Fn9234(m, ae+29050, 1082, ae+2736)
	a = m.M
	r = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if Z != 0 {
		goto o
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa + 36122
	az = m.G14
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, aa+50000, g+16)
	a = m.M
	c = n
	goto a
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		r = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	r = T
	goto b
j:
	N = m.T0[y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N != 0 {
		U = L
		n = h
		V = y
		W = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		i = h
		goto c
	}
	au = m.G27
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = Fn9259(m, O, av)
	a = m.M
	if aw == 0 {
		c = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if K == 0 {
		c = k
		goto a
	}
	L = -1
	h = k
	y = K
	goto j
e:
	ar = m.G37
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != ar {
		goto q
	}
	if G <= f {
		i = d
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(as+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H < 1073741824 {
		J = H
		w = u
		goto k
	}
	x = u
l:
	U = f + 1
	n = d
	V = 0
	W = x
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if l2 == D {
		c = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F != 0 {
		L = E
		h = l
		y = F
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = aq
	d = l
	goto e
m:
	ah = m.G5
	if l2 == ah {
		goto r
	}
	s = 0
	if l2 == s {
		c = s
		goto a
	}
	ai = m.G1
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+29677)
	a = m.M
	c = s
	goto a
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = A + 99464
		al = m.G35
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+5851, g)
		a = m.M
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = m.G37
	if j == ao {
		goto s
	}
	ap = m.G32
	if j != ap {
		goto t
	}
s:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = B
		t = j
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = B
	t = j
	d = e
	goto e
t:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto p
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	x = w
	goto l
q:
	if G <= f {
		i = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		x = v
		goto l
	}
	J = I
	w = v
	goto k
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn9436(m, Z, aC)
	a = m.M
	if ab == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = ab
	goto g
}
