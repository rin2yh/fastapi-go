//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn362(m, l0, d, l1)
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
	aD = Fn362(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn369(m, p, ay, az, aA)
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
	as = Fn368(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn369(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn326(m, aB)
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
func Fn365(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn378(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn362(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn378(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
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
	y = Fn365(m, l0, b+4)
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
	i = Fn339(m, d, b+8|4, -2147483648)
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
func Fn496(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn497(m, l0, d, l1)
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
	aD = Fn497(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn504(m, p, ay, az, aA)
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
	as = Fn503(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn504(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn465(m, aB)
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
func Fn500(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn513(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn497(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn513(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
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
	y = Fn500(m, l0, b+4)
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
	i = Fn479(m, d, b+8|4, -2147483648)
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
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, u, N, O, k, v, P, l, w, n, c, Q, R, S, T int32
	var U, h, x, y, V, z, W, i, o, A, B, C, D, E, f, F int32
	var p, q, r, X, Y, s, G, Z, aa, ab, ac, ad, ae, af, H, ag int32
	var ah, ai, aj, ak, I, al, am, an, ao, d, ap, aq, ar, as, at, j int32
	var J, K, b, au, av, t int32
	var aw, ax, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G33
	if e != L {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G33
	if u != N {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aw, ax) == 0 {
		return 1
	}
c:
	return 0
d:
	return base.B2i32(t != 0)
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = au - av
	goto d
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto j
	}
	return -1
g:
	V = m.G34
	if e != V {
		goto k
	}
	if l0 == l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G34
	if z != W {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != o {
		goto m
	}
	f = int32(uint32(i) >> 3)
n:
	if f != 0 {
		goto o
	}
	return 0
h:
	O = m.G34
	if u != O {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto p
	}
	v = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(g, base.F64_convert_i32_s(P*(v-k&3))) != 0 {
		b = v
		goto a
	}
	goto c
p:
	l = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = l
		goto a
	}
	w = k & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto q
	}
	n = 1
	if uint32(n) < uint32(w) {
		b = n
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = n
		goto a
	}
r:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto s
	}
	return -1
q:
	if w == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = l
		goto a
	}
	goto r
s:
	Q = m.G12
	if c == Q {
		goto e
	}
	R = m.G11
	if c == R {
		goto e
	}
	S = m.G5
	if c != S {
		goto t
	}
e:
	T = m.G12
	h = base.B2i32(c == T)
u:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return h
t:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	h = U
	goto u
k:
	ab = m.G20
	if e != ab {
		goto v
	}
	if l0 == l1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G20
	if ac != ad {
		goto b
	}
	ae = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ae == 0)
l:
	Z = m.G33
	if z != Z {
		goto b
	}
	aa = Fn590(m, l0, l1)
	a = m.M
	return aa
m:
	A = 3
	B = i & A
	if B != o&A {
		return 1
	}
	C = 1
	D = 3
	E = int32(uint32(i) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(o)>>(uint(D)%32)) != 0)&base.B2i32(B != C) != 0 {
		b = C
		goto a
	}
	f = E
	goto n
o:
	if f == 1 {
		goto i
	}
	F = f<<2 + 8
	p = l0 + F
	q = l1 + F
	r = f
w:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	s = X - Y
	if uint32(r) < 2 {
		t = s
		goto d
	}
	G = -4
	if s == 0 {
		p = p + G
		q = q + G
		r = r + -1
		goto w
	}
	t = s
	goto d
v:
	af = m.G35
	if e != af {
		goto x
	}
	if l0 == l1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G35
	if H != ag {
		goto y
	}
	ah = Fn591(m, l0, l1)
	a = m.M
	return ah
x:
	ak = m.G36
	if e != ak {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if I != al {
		goto z
	}
	am = Fn593(m, l0, l1)
	a = m.M
	return am
y:
	ai = m.G36
	if H != ai {
		goto b
	}
	aj = Fn592(m, l0, l1)
	a = m.M
	return aj
z:
	an = m.G35
	if I != an {
		goto b
	}
	ao = Fn594(m, l0, l1)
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
func Fn831(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn832(m, l0, d, l1)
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
	aD = Fn832(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn839(m, p, ay, az, aA)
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
	as = Fn838(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn839(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn796(m, aB)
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
func Fn835(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn848(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn832(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn848(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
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
	y = Fn835(m, l0, b+4)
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
	i = Fn811(m, d, b+8|4, -2147483648)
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
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn987(m, l0, d, l1)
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
	aD = Fn987(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn994(m, p, ay, az, aA)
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
	as = Fn993(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn994(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn946(m, aB)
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
func Fn1662(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn1663(m, l0, d, l1)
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
	aD = Fn1663(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn1670(m, p, ay, az, aA)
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
	as = Fn1669(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1670(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1627(m, aB)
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
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn1679(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1663(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn1679(m *base.Module, l0 int32) int32 {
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
	y = Fn1666(m, l0, b+4)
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
	i = Fn1643(m, d, b+8|4, -2147483648)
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
func Fn1873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn1868(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	b = m.Env.X_PyObject_GC_New(m, g)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
b:
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, h, c, aa, ab, p, ac, ad, ae, d, x, af, ag, ah, y, ai int32
	var aj, z, A, i, ak, B, C, D, al, am, j, b, g, e, an, ao int32
	var E, ap, q, F, r, G, s, H, t, I, J, aq, ar, as, K, L int32
	var N, O, P, u, Q, k, R, S, at, l, au, T, av, U, n, V int32
	var W, f, v, aw, X, Y, o, w int32
	_ = ah
	Z = m.G0
	h = Z - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aa {
	case 0:
		goto k
	case 1:
		goto l
	default:
		w = 0
	}
g:
	m.G0 = h + 16
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	w = o
	goto g
a:
	Fn1763(m, f)
	a = m.M
	v = 0
	Fn1763(m, v)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aw == v {
		o = v
		goto b
	}
	X = 0
	Fn2095(m, X)
	a = m.M
	Y = m.G1
	Fn1806(m, Y+31976, 212, Y+2056)
	a = m.M
	o = X
	goto b
c:
	e = j
m:
	if g != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = m.G30
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != ao {
		goto o
	}
	if E <= e {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ap+e<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F < 1073741824 {
		s = q
		H = F
		goto h
	}
	t = q
i:
	u = e + 1
	Q = t
p:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	at = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if l == au {
		e = u
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		U = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = av
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = U
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	if l2 == D {
		f = C
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = am
	b = C
	g = al
	goto c
k:
	ab = m.G5
	if l2 == ab {
		goto r
	}
	p = 0
	if l2 == p {
		f = p
		goto a
	}
	ac = m.G1
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+32934)
	a = m.M
	f = p
	goto a
r:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = x + 85806
		af = m.G37
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = m.Env.PyErr_Format(m, ag, x+9457, h)
		a = m.M
		f = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = m.G30
	if y == ai {
		goto s
	}
	aj = m.G31
	if y != aj {
		goto t
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z <= 1073741823 {
		goto u
	}
	j = 0
	b = d
	g = 0
	goto c
t:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto v
	}
	f = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = 0
	j = A
	b = d
	g = A
	goto c
v:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	if B == 0 {
		f = i
		goto a
	}
	j = -1
	b = i
	g = B
	goto c
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		o = N
		goto b
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	o = P
	goto b
n:
	I = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		u = e
		Q = I
		goto p
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto d
	}
	aq = m.G25
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = Fn1841(m, J, ar)
	a = m.M
	if as == 0 {
		f = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	t = s
	goto i
o:
	if E <= e {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		t = r
		goto i
	}
	s = r
	H = G
	goto h
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, n, N, o, r, O, P, c, d, e, f, g, s, Q, R int32
	var S, T, U, t, u, p, V, W, X, Y, q, v, w, x, y, z int32
	var A, B, C, h, Z, aa, ab, i, D, E, j, F, G, k, H, I int32
	var J, l int32
	var K, ac, ad int64
	_, _, _ = U, Y, ab
	L = m.G0
	b = L - 112
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	ac = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	r = 0
	O = m.G1
	P = Fn2072(m, l3, l1+l2<<2, b+64, b+96, r, o, O+45085)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P < r {
		goto l
	}
	if c != 0 {
		goto m
	}
	g = b + 64
b:
	s = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 45085
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, s+84514, b+48)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	J = m.G1
	Fn1806(m, J+45058, 512, J+2056)
	a = m.M
	l = 0
f:
	m.G0 = b + 112
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 45085
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 24961
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, h+94797, b+16)
	a = m.M
	goto a
n:
	q = Fn2132(m, c, d, e, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		l = q
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		l = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = q
	goto f
g:
	if l2 != 0 {
		goto h
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 45085
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, p+84514, b)
	a = m.M
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == 0 {
		g = b + 64 | 4
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		g = b + 64 | 8
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f != 0 {
		goto n
	}
	g = b + 64 | 12
	goto b
}
func Fn2769(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn2770(m, l0, d, l1)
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
	aD = Fn2770(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn2777(m, p, ay, az, aA)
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
	as = Fn2776(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2777(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2727(m, aB)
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
func Fn2773(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn2785(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2770(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn2785(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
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
	z = Fn2773(m, l0, b+4)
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
	j = Fn2751(m, d, b+8|4, -2147483648, i)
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
func Fn2878(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn2879(m, l0, d, l1)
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
	aD = Fn2879(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn2886(m, p, ay, az, aA)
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
	as = Fn2885(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2886(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2844(m, aB)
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
func Fn2882(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn2895(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2879(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn2895(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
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
	y = Fn2882(m, l0, b+4)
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
	i = Fn2861(m, d, b+8|4, -2147483648)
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
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn4033(m, l0, d, l1)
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
	aD = Fn4033(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn4040(m, p, ay, az, aA)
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
	as = Fn4039(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4040(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4002(m, aB)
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
func Fn4036(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn4049(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn4033(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn4049(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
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
	z = Fn4036(m, l0, b+4)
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
	j = Fn4012(m, d, b+8|4, -2147483648, i)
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
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, ai, c, u, aj, v, q, w, ak, x, y, r, z, A, B, g int32
	var C, D, o, al, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, am, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, b, an, k, ad, ae, f, af, ag, l, n int32
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	c = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if c != 0 {
		goto i
	}
	u = 0
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		b = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		b = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, am, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		b = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		b = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		b = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		b = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		b = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
r:
	if l2 == 6 {
		b = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
s:
	if l2 == 7 {
		b = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	b = d
a:
	if e != 0 {
		k = e
		goto t
	}
	an = m.Env.PyImport_ImportModuleLevelObject(m, l0, ai, j, b, int32(0))
	a = m.M
	k = an
t:
	if b == 0 {
		f = k
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		f = k
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = k
e:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		l = f
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
u:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto v
	}
	return 0
i:
	if l1 == 0 {
		goto w
	}
	if l2 == 0 {
		n = c
		goto d
	}
	q = l1
	w = l2
x:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, c, ak)
	a = m.M
	if x != 0 {
		goto y
	}
	y = 6
z:
	if x == -1 {
		goto A
	}
	r = y
B:
	if r == 0 {
		goto C
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto u
	}
j:
	v = -1
	goto k
w:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = c
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto D
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al != 0 {
		goto E
	}
	E = 0
F:
	p = E
D:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
C:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto x
	}
	n = c
	goto d
y:
	y = 0
	goto z
A:
	r = 5
	goto B
E:
	E = -1
	goto F
v:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
}
func Fn4347(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, h, C, D, E, F, G, H, p, j, I, J, K int32
	var L, N, q, d, O, P, Q, R, S, T, U, V, W, X, r, e int32
	var Y, Z, aa, ab, ac, ad, ae, af, s, i, ag, ah, ai, aj, ak, al int32
	var t, f, am, an, ao, ap, aq, ar, as, at, u, g, au, av, aw, ax int32
	var ay, az, v, w, x, l, y, n, z, A, k int32
	var aA int64
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	h = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	p = Fn4356(m, b+28, b+32, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = p
	if p == 0 {
		goto a
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	q = Fn4356(m, b+24, b+32, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	r = Fn4356(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = r
	if r == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	s = Fn4356(m, b+16, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	t = Fn4356(m, b+12, b+32, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	u = Fn4356(m, b+8, b+32, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	aA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aA, int64(32))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	v = Fn4356(m, b+4, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn4735(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn4736(m, l0, d, l1)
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
	aD = Fn4736(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn4743(m, p, ay, az, aA)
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
	as = Fn4742(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4743(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4709(m, aB)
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
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn4752(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn4736(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn4752(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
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
	y = Fn4739(m, l0, b+4)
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
	i = Fn4720(m, d, b+8|4, -2147483648)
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
func Fn4874(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn4875(m, l0, d, l1)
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
	aD = Fn4875(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn4881(m, p, ay, az, aA)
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
	as = Fn4866(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4881(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4830(m, aB)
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
func Fn4878(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn4890(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn4875(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn4890(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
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
	y = Fn4878(m, l0, b+4)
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
	i = Fn4845(m, d, b+8|4, -2147483648)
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
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, e, h, K, L, N, i, q int32
	var d, O, r, P, s, Q, j, R, S, T, t, u, U, c, V, v int32
	var W, w, X, Y, Z, aa, ab, ac, x, ad, ae, af, y, z, f, A int32
	var B, C, g, D, E, F, k int32
	var ag int64
	var ah float64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 37670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+94797, b)
	a = m.M
a:
	F = m.G1
	Fn4859(m, F+37651, 373, F+1878)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if c == 0 {
		goto i
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	W = m.G12
	if c == v {
		f = W
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = m.G34
	if w != X {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = m.G11
	if Y&-6 != 8 {
		f = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = m.G11
	ac = m.G12
	if aa == 1 {
		goto m
	}
	x = ab
n:
	f = x
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = f
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		g = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		k = g
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto d
o:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto h
p:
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
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto o
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto c
g:
	I = m.G1
	J = Fn4959(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+37670)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto p
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 37670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+94797, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	Fn4830(m, c)
	a = m.M
	C = m.G1
	Fn4859(m, C+37651, 375, C+1878)
	a = m.M
	g = 0
	goto e
l:
	ad = m.G33
	if w != ad {
		goto r
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ae = m.G11
	af = m.G12
	if base.F64_eq(ah, float64(1)) != 0 {
		goto s
	}
	y = ae
t:
	f = y
	goto b
m:
	x = ac
	goto n
r:
	z = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if z == 0 {
		goto i
	}
	f = z
	goto b
s:
	y = af
	goto t
}
func Fn5085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, k, r, L, s, b, N, O, P, Q, R, h int32
	var t, u, S, v, T, i, l, w, x, y, z, A, f, B, n, o int32
	var p, U, V, C, D, W, X, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var ag, ah, F, ai, aj, ak, al, c, am, an, ao, ap, aq, j, G, H int32
	var d, ar, as int32
	var at, au, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G33
	if e != I {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = m.G33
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
	S = m.G34
	if e != S {
		goto j
	}
	if l0 == l1 {
		d = 1
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G34
	if v != T {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != l {
		goto l
	}
	f = int32(uint32(i) >> 3)
m:
	if f == 0 {
		d = 1
		goto a
	}
	if f == 1 {
		goto h
	}
	B = f<<2 + 8
	n = l0 + B
	o = l1 + B
	p = f
n:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	C = U - V
	if uint32(p) < 2 {
		goto o
	}
	D = -4
	if C == 0 {
		n = n + D
		o = o + D
		p = p + -1
		goto n
	}
o:
	return base.B2i32(C == 0)
g:
	K = m.G34
	if q != K {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto p
	}
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(g, base.F64_convert_i32_s(L*(r-k&3))) != 0 {
		d = r
		goto a
	}
	goto b
p:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto b
	}
	s = k & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto q
	}
	if 1 < uint32(s) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
r:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto s
	}
	return -1
q:
	if s == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto r
s:
	N = m.G12
	if b == N {
		goto d
	}
	O = m.G11
	if b == O {
		goto d
	}
	P = m.G5
	if b != P {
		goto t
	}
d:
	Q = m.G12
	h = base.B2i32(b == Q)
u:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
t:
	R = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = R
	goto u
j:
	Y = m.G20
	if e != Y {
		goto v
	}
	if l0 != l1 {
		goto w
	}
	return 1
k:
	W = m.G33
	if v != W {
		goto c
	}
	X = Fn4982(m, l0, l1)
	a = m.M
	return X
l:
	w = 3
	x = i & w
	if x != l&w {
		return 0
	}
	y = 0
	z = 3
	A = int32(uint32(i) >> (uint(z) % 32))
	if base.B2i32(A-int32(uint32(l)>>(uint(z)%32)) != y)&base.B2i32(x != 1) != 0 {
		d = y
		goto a
	}
	f = A
	goto m
v:
	ac = m.G35
	if e != ac {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G20
	if Z != aa {
		goto c
	}
	ab = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ab != 0)
x:
	ah = m.G36
	if e != ah {
		goto c
	}
	if l0 != l1 {
		goto z
	}
	return 1
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G35
	if E == ad {
		ae = Fn5086(m, l0, l1)
		a = m.M
		return ae
	}
	af = m.G36
	if E != af {
		goto c
	}
	ag = Fn5087(m, l0, l1)
	a = m.M
	return ag
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G36
	if F == ai {
		aj = Fn5088(m, l0, l1)
		a = m.M
		return aj
	}
	ak = m.G35
	if F != ak {
		goto c
	}
	al = Fn5089(m, l0, l1)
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
func Fn5151(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn5152(m, l0, d, l1)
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
	aD = Fn5152(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn5143(m, p, ay, az, aA)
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
	as = Fn5158(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5143(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5093(m, aB)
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
func Fn5155(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn5166(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5152(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn5166(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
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
	y = Fn5155(m, l0, b+4)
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
	i = Fn5122(m, d, b+8|4, -2147483648)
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
func Fn5496(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn5511(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5493(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn5511(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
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
	y = Fn5496(m, l0, b+4)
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
	i = Fn5470(m, d, b+8|4, -2147483648)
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
func Fn5837(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn5850(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5834(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn5850(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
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
	y = Fn5837(m, l0, b+4)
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
	i = Fn5815(m, d, b+8|4, -2147483648)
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
func Fn6000(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn6001(m, l0, d, l1)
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
	aD = Fn6001(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn6008(m, p, ay, az, aA)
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
	as = Fn6007(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6008(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5957(m, aB)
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
func Fn6004(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn6016(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6001(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn6016(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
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
	y = Fn6004(m, l0, b+4)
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
	i = Fn5976(m, d, b+8|4, -2147483648)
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
func Fn6319(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn6320(m, l0, d, l1)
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
	aD = Fn6320(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn6311(m, p, ay, az, aA)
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
	as = Fn6326(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6311(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6265(m, aB)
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
func Fn6323(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn6334(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6320(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn6334(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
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
	z = Fn6323(m, l0, b+4)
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
	j = Fn6282(m, d, b+8|4, -2147483648, i)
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
func Fn6434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, u, N, O, P, Q, v, R, h, k, w, x, y, z, A int32
	var f, B, l, n, o, S, T, p, C, U, q, D, V, r, E, s int32
	var c, W, X, Y, Z, aa, i, F, G, ab, ac, ad, ae, af, H, ag int32
	var ah, ai, aj, ak, I, al, am, an, ao, d, ap, aq, ar, as, at, j int32
	var J, K, b, au, av, t int32
	var aw, ax, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G33
	if e != L {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G33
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
	Q = m.G34
	if e != Q {
		goto k
	}
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = m.G34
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
	O = m.G34
	if u != O {
		goto c
	}
	P = Fn6437(m, l0, l1)
	a = m.M
	return P
k:
	ab = m.G20
	if e != ab {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G20
	if ac != ad {
		goto c
	}
	ae = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ae == 0)
l:
	U = m.G33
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
	af = m.G35
	if e != af {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G35
	if H != ag {
		goto y
	}
	ah = Fn6438(m, l0, l1)
	a = m.M
	return ah
x:
	ak = m.G36
	if e != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if I != al {
		goto z
	}
	am = Fn6440(m, l0, l1)
	a = m.M
	return am
y:
	ai = m.G36
	if H != ai {
		goto c
	}
	aj = Fn6439(m, l0, l1)
	a = m.M
	return aj
z:
	an = m.G35
	if I != an {
		goto c
	}
	ao = Fn6441(m, l0, l1)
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
func Fn6594(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn6595(m, l0, d, l1)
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
	aD = Fn6595(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn6601(m, p, ay, az, aA)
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
	as = Fn6572(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn6601(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6552(m, aB)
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
func Fn6598(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn6608(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn6595(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn6608(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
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
	y = Fn6598(m, l0, b+4)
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
	i = Fn6570(m, d, b+8|4, -2147483648)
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
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn7024(m, l0, d, l1)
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
	aD = Fn7024(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn7032(m, p, ay, az, aA)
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
	as = Fn7031(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn7032(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6965(m, aB)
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
func Fn7027(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn7041(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7024(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn7041(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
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
	z = Fn7027(m, l0, b+4)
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
	j = Fn7000(m, d, b+8|4, -2147483648, i)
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
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, J, b, K, k, l, q, n, L, N, e, f, O, P, Q, g int32
	var r, c, s, t, R, S, d, u, v, w, x, T, U, y, z, o int32
	var A, B, C, D, h, E, F, i, V, W, X, G, H, I, j int32
	var Y int64
	_, _ = Q, X
	p = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	K = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 95378
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+94797, b)
	a = m.M
a:
	I = m.G1
	Fn7008(m, I+658, 383, I+4278)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
j:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, S, b+56, int32(-2147483647), t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
m:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	y = m.Env.PyObject_VectorcallMethod(m, U, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		B = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A
n:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if y != 0 {
		h = y
		goto o
	}
l:
	D = m.G1
	Fn7008(m, D+658, 384, D+4278)
	a = m.M
	h = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		j = h
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto b
f:
	n = 0
	L = m.G1
	N = Fn7196(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, L+689, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N < n {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, f+94797, b+32)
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
func Fn7344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, i, b, ah, ai, r, aj, ak, al, e, C, am, an, ao, j, ap int32
	var aq, D, E, k, l, F, G, H, ar, f, s, c, as, I, at, t int32
	var J, u, K, L, v, w, au, N, O, g, x, P, Q, av, aw, ax int32
	var h, R, S, T, U, V, W, y, X, Y, n, Z, aa, ay, ab, z int32
	var az, ac, aA, aB, A, o, ad, ae, d, p, aC, af, q, B int32
	_ = ao
	ag = m.G0
	i = ag - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = 0
	}
g:
	m.G0 = i + 16
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	B = q
	goto g
a:
	Fn6965(m, d)
	a = m.M
	p = 0
	Fn6965(m, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aC == p {
		q = p
		goto b
	}
	af = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, af+31976, 1123, af+4278)
	a = m.M
	q = p
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	ay = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if ac == 0 {
		goto o
	}
	aA = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, z, ab)
	a = m.M
	A = aA
p:
	if A == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = A
	goto g
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		q = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	q = V
	goto b
j:
	P = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if P != 0 {
		W = O
		y = g
		X = x
		Y = P
		goto h
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		h = g
		goto c
	}
	av = m.G25
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = Fn7031(m, Q, aw)
	a = m.M
	if ax == 0 {
		d = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
q:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if N == 0 {
		d = k
		goto a
	}
	O = -1
	g = k
	x = N
	goto j
f:
	as = m.G30
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != as {
		goto r
	}
	if I <= f {
		h = c
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(at+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J < 1073741824 {
		L = J
		v = t
		goto k
	}
	w = t
l:
	W = f + 1
	y = c
	X = 0
	Y = w
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		d = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		O = G
		g = l
		x = H
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = G
	s = ar
	c = l
	goto f
m:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	r = 0
	if l2 == r {
		d = r
		goto a
	}
	aj = m.G1
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+32934)
	a = m.M
	d = r
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = C + 85806
		am = m.G37
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, C+9457, i)
		a = m.M
		d = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = m.G30
	if j == ap {
		goto t
	}
	aq = m.G31
	if j != aq {
		goto u
	}
t:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		f = D
		s = j
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	f = D
	s = j
	c = e
	goto f
u:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto q
	}
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	w = v
	goto l
r:
	if I <= f {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		w = u
		goto l
	}
	L = K
	v = u
	goto k
o:
	aB = m.Env.PyObject_GetAttr(m, z, ab)
	a = m.M
	A = aB
	goto p
}
func Fn7740(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn7756(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7737(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn7756(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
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
	y = Fn7740(m, l0, b+4)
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
	i = Fn7744(m, d, b+8|4, -2147483648)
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
func Fn8026(m *base.Module) int32 {
	a := m.M
	var K, b, e, L, N, i, j, O, k, l, n, P, o, p, Q, q int32
	var r, s, R, t, u, v, S, w, f, T, U, x, g, V, W, y int32
	var z, X, A, Y, Z, B, aa, C, ab, D, h, ac, ad, E, ae, c int32
	var af, ag, F, ah, ai, G, aj, ak, H, d, al, am, an, I, J int32
	K = m.G0
	b = K - 16
	m.G0 = b
	e = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	i = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	k = m.G5
	l = m.Env.PySlice_New(m, k, k, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	o = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	q = m.G5
	r = m.Env.PySlice_New(m, q, Q, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	t = m.G5
	u = m.Env.PySlice_New(m, R, t, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	w = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	x = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	y = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	A = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115]))) = A
	if A == 0 {
		goto a
	}
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Z = m.G1
	B = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116]))) = B
	if B == 0 {
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	C = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	D = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	E = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = E
	if E == 0 {
		goto a
	}
	ae = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G48
	if af != ag {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
d:
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123]))) = c
b:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = m.G1
	H = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[124]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	I = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = I
	if I != 0 {
		J = 0
		goto e
	}
a:
	J = -1
e:
	m.G0 = b + 16
	return J
c:
	ai = m.G1
	G = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[123]))) = G
	if G == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8078(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn8079(m, l0, d, l1)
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
	aD = Fn8079(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn8087(m, p, ay, az, aA)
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
	as = Fn8086(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8087(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8022(m, aB)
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
func Fn8082(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn8096(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8079(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn8096(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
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
	y = Fn8082(m, l0, b+4)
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
	i = Fn8056(m, d, b+8|4, -2147483648)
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
func Fn8269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, L, u, N, O, k, v, P, l, w, n, c, Q, R, S, T int32
	var U, h, x, y, V, z, W, i, o, A, B, C, D, E, f, F int32
	var p, q, r, X, Y, s, G, Z, aa, ab, ac, ad, ae, af, H, ag int32
	var ah, ai, aj, ak, I, al, am, an, ao, d, ap, aq, ar, as, at, j int32
	var J, K, b, au, av, t int32
	var aw, ax, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G33
	if e != L {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G33
	if u != N {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aw, ax) == 0 {
		return 1
	}
c:
	return 0
d:
	return base.B2i32(t != 0)
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = au - av
	goto d
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto j
	}
	return -1
g:
	V = m.G34
	if e != V {
		goto k
	}
	if l0 == l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G34
	if z != W {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != o {
		goto m
	}
	f = int32(uint32(i) >> 3)
n:
	if f != 0 {
		goto o
	}
	return 0
h:
	O = m.G34
	if u != O {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto p
	}
	v = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(g, base.F64_convert_i32_s(P*(v-k&3))) != 0 {
		b = v
		goto a
	}
	goto c
p:
	l = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = l
		goto a
	}
	w = k & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto q
	}
	n = 1
	if uint32(n) < uint32(w) {
		b = n
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = n
		goto a
	}
r:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto s
	}
	return -1
q:
	if w == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = l
		goto a
	}
	goto r
s:
	Q = m.G12
	if c == Q {
		goto e
	}
	R = m.G11
	if c == R {
		goto e
	}
	S = m.G5
	if c != S {
		goto t
	}
e:
	T = m.G12
	h = base.B2i32(c == T)
u:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return h
t:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	h = U
	goto u
k:
	ab = m.G20
	if e != ab {
		goto v
	}
	if l0 == l1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G20
	if ac != ad {
		goto b
	}
	ae = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ae == 0)
l:
	Z = m.G33
	if z != Z {
		goto b
	}
	aa = Fn8272(m, l0, l1)
	a = m.M
	return aa
m:
	A = 3
	B = i & A
	if B != o&A {
		return 1
	}
	C = 1
	D = 3
	E = int32(uint32(i) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(o)>>(uint(D)%32)) != 0)&base.B2i32(B != C) != 0 {
		b = C
		goto a
	}
	f = E
	goto n
o:
	if f == 1 {
		goto i
	}
	F = f<<2 + 8
	p = l0 + F
	q = l1 + F
	r = f
w:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	s = X - Y
	if uint32(r) < 2 {
		t = s
		goto d
	}
	G = -4
	if s == 0 {
		p = p + G
		q = q + G
		r = r + -1
		goto w
	}
	t = s
	goto d
v:
	af = m.G35
	if e != af {
		goto x
	}
	if l0 == l1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G35
	if H != ag {
		goto y
	}
	ah = Fn8273(m, l0, l1)
	a = m.M
	return ah
x:
	ak = m.G36
	if e != ak {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if I != al {
		goto z
	}
	am = Fn8275(m, l0, l1)
	a = m.M
	return am
y:
	ai = m.G36
	if H != ai {
		goto b
	}
	aj = Fn8274(m, l0, l1)
	a = m.M
	return aj
z:
	an = m.G35
	if I != an {
		goto b
	}
	ao = Fn8276(m, l0, l1)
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
func Fn8291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, L, N, r, O, h, k, s, t, u, v, w int32
	var f, x, l, n, o, P, Q, y, z, R, p, A, S, B, b, T int32
	var U, V, W, X, i, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var ag, ah, F, ai, aj, ak, al, c, am, an, ao, ap, aq, j, G, H int32
	var d, ar, as int32
	var at, au, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G33
	if e != I {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = m.G33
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
	N = m.G34
	if e != N {
		goto j
	}
	if l0 == l1 {
		d = 1
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = m.G34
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
	K = m.G34
	if q != K {
		goto c
	}
	L = Fn8309(m, l0, l1)
	a = m.M
	return L
j:
	Y = m.G20
	if e != Y {
		goto p
	}
	if l0 != l1 {
		goto q
	}
	return 1
k:
	R = m.G33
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
	ac = m.G35
	if e != ac {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G20
	if Z != aa {
		goto c
	}
	ab = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ab != 0)
x:
	ah = m.G36
	if e != ah {
		goto c
	}
	if l0 != l1 {
		goto z
	}
	return 1
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G35
	if E == ad {
		ae = Fn8310(m, l0, l1)
		a = m.M
		return ae
	}
	af = m.G36
	if E != af {
		goto c
	}
	ag = Fn8311(m, l0, l1)
	a = m.M
	return ag
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G36
	if F == ai {
		aj = Fn8312(m, l0, l1)
		a = m.M
		return aj
	}
	ak = m.G35
	if F != ak {
		goto c
	}
	al = Fn8313(m, l0, l1)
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
func Fn8440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, L, b, N, o, p, t, O, P, d, i, Q, R, S, j, u int32
	var e, T, v, U, w, V, k, W, X, Y, x, y, Z, c, g, aa int32
	var z, ab, A, ac, ad, f, B, C, D, q, r, E, F, G, H, l int32
	var n, I, J, K, h int32
	var ae int64
	_, _ = S, Y
	s = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	N = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 95378
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+94797, b)
	a = m.M
a:
	K = m.G1
	Fn8063(m, K+65156, 1371, K+1558)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if c == g {
		q = g
		r = g
		goto g
	}
	aa = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if A == 0 {
		goto m
	}
	ac = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = ac
n:
	if f != 0 {
		goto o
	}
	q = 0
	r = c
g:
	Fn8022(m, r)
	a = m.M
	Fn8022(m, q)
	a = m.M
	E = m.G1
	Fn8063(m, E+65156, 1380, E+1558)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		l = F
		n = g
		goto h
	}
	h = g
	goto b
p:
	Z = m.Env.PyObject_GetAttr(m, e, v)
	a = m.M
	c = Z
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
	T = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if w == 0 {
		goto p
	}
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, v)
	a = m.M
	c = V
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	e = j
	goto c
e:
	O = m.G1
	P = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, o, O+65294)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P < 0 {
		goto q
	}
	if l2 != 0 {
		e = d
		goto c
	}
	if d != 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+94797, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		h = n
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	l = e
	n = D
	goto h
m:
	ad = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = ad
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	D = Fn8350(m, e, f)
	a = m.M
	if D != 0 {
		goto t
	}
	q = f
	r = 0
	goto g
}
func Fn8868(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn8869(m, l0, d, l1)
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
	aD = Fn8869(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn8860(m, p, ay, az, aA)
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
	as = Fn8859(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8860(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8822(m, aB)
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
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn8882(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8869(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn8882(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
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
	y = Fn8872(m, l0, b+4)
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
	i = Fn8842(m, d, b+8|4, -2147483648)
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
func Fn9055(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn9047(m, l0, d, l1)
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
	aD = Fn9047(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn9062(m, p, ay, az, aA)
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
	as = Fn9061(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn9062(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9009(m, aB)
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
func Fn9058(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn9070(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn9047(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn9070(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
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
	y = Fn9058(m, l0, b+4)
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
	i = Fn9033(m, d, b+8|4, -2147483648)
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
func Fn9368(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn9369(m, l0, d, l1)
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
	aD = Fn9369(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn9376(m, p, ay, az, aA)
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
	as = Fn9375(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn9376(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9332(m, aB)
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
func Fn9372(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn9385(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn9369(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn9385(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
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
	y = Fn9372(m, l0, b+4)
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
	i = Fn9344(m, d, b+8|4, -2147483648)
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
func Fn9597(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn9598(m, l0, d, l1)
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
	aD = Fn9598(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn9605(m, p, ay, az, aA)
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
	as = Fn9604(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn9605(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9557(m, aB)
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
func Fn9601(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn9614(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn9598(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn9614(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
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
	y = Fn9601(m, l0, b+4)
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
	i = Fn9572(m, d, b+8|4, -2147483648)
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
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn10218(m, l0, d, l1)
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
	aD = Fn10218(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn10225(m, p, ay, az, aA)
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
	as = Fn10224(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10225(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10178(m, aB)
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
func Fn10221(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn10234(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn10218(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn10234(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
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
	z = Fn10221(m, l0, b+4)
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
	j = Fn10190(m, d, b+8|4, -2147483648, i)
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
func Fn10694(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn10695(m, l0, d, l1)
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
	aD = Fn10695(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn10702(m, p, ay, az, aA)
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
	as = Fn10701(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10702(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10648(m, aB)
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
func Fn10698(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn10711(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn10695(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn10711(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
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
	y = Fn10698(m, l0, b+4)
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
	i = Fn10663(m, d, b+8|4, -2147483648)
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
func Fn10915(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn10916(m, l0, d, l1)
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
	aD = Fn10916(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn10923(m, p, ay, az, aA)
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
	as = Fn10922(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10923(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10880(m, aB)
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
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn10932(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn10916(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn10932(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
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
	y = Fn10919(m, l0, b+4)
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
	i = Fn10892(m, d, b+8|4, -2147483648)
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
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn11051(m, l0, d, l1)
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
	aD = Fn11051(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn11058(m, p, ay, az, aA)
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
	as = Fn11057(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn11058(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11010(m, aB)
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
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn11067(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn11051(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn11067(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[147])))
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
	y = Fn11054(m, l0, b+4)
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
	i = Fn11022(m, d, b+8|4, -2147483648)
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
func Fn11288(m *base.Module) int32 {
	a := m.M
	var C, b, n, d, g, D, E, F, G, H, o, h, I, J, K, L int32
	var N, p, i, O, P, Q, R, S, q, c, T, U, V, W, X, Y int32
	var Z, r, aa, ab, ac, ad, ae, s, af, ag, ah, ai, t, f, aj, ak int32
	var al, u, am, an, ao, ap, v, e, aq, ar, as, at, au, av, aw, ax int32
	var ay, w, x, y, k, z, l, A, B, j int32
	C = m.G0
	b = C - 96
	m.G0 = b
	n = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = n
		goto b
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	o = Fn11306(m, b+28, b+32, F, G, H, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	p = Fn11306(m, b+24, b+32, K, L, N, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	q = Fn11306(m, b+20, b+32, Q, R, S, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	t = Fn11306(m, b+16, b+32, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	v = Fn11306(m, b+12, b+32, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	w = Fn11306(m, b+8, b+32, aw, ax, ay, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = w
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		j = 0
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	k = 0
	if y == k {
		B = k
		goto c
	}
	j = k
b:
	m.G0 = b + 96
	return j
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = B
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		j = n
		goto b
	}
	l = -1
	A = z + l
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		j = l
		goto b
	}
	B = l
	goto c
}
func Fn11320(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn11321(m, l0, d, l1)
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
	aD = Fn11321(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn11328(m, p, ay, az, aA)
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
	as = Fn11327(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn11328(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11283(m, aB)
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
func Fn11324(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn11337(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn11321(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn11337(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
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
	y = Fn11324(m, l0, b+4)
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
	i = Fn11296(m, d, b+8|4, -2147483648)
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
func Fn11796(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G25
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
	z = Fn11797(m, l0, d, l1)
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
	aD = Fn11797(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G25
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
	Fn11788(m, p, ay, az, aA)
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
	as = Fn11803(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn11788(m, p, e, c, f)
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
	au = m.G18
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11753(m, aB)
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
func Fn11800(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+49784)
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
	af = Fn11812(m, e)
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
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn11797(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+10302)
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
	aj = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G25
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
	ao = m.G18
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
	ap = m.G18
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
	aq = m.G18
	c = base.B2i32(d == aq)
	goto a
}
func Fn11812(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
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
	z = Fn11800(m, l0, b+4)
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
	j = Fn11805(m, d, b+8|4, -2147483648, i)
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
