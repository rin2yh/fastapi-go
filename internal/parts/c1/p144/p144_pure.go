//go:build !arm64 && !amd64

package p144

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p143"
	"unsafe"
)

func Fn298(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn299(m, l0, d, l1)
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
	aD = Fn299(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn306(m, p, ay, az, aA)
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
	as = Fn276(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn306(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn236(m, aB)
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
func Fn302(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn313(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn299(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn313(m *base.Module, l0 int32) int32 {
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
	z = Fn302(m, l0, b+4)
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
	j = Fn261(m, d, b+8|4, -2147483648, i)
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
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, j, b, ao, ap, t, aq, ar, as, d, D, at, au, av, k, aw int32
	var ax, E, F, l, n, G, H, I, ay, e, u, c, az, J, aA, v int32
	var K, w, L, N, x, y, aB, O, P, g, z, Q, R, aC, aD, aE int32
	var h, S, T, U, V, W, f, o, aF, X, p, Y, q, Z, aa, r int32
	var A, ab, ac, aG, i, aH, ad, ae, af, ag, ah, ai, aj, ak, B, aI int32
	var s, al, am, C int32
	_ = av
	an = m.G0
	j = an - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	}
f:
	m.G0 = j + 16
	return C
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	A = b + 12
	if r == 0 {
		i = q
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		i = q
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	i = aG
h:
	aH = m.G5
	if i != aH {
		goto r
	}
	ad = m.G1
	ae = ad + 905888
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag < 1073741824 {
		ai = ag
		aj = af
		ak = ae
		goto i
	}
	B = ae
j:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = aI
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	C = p
	goto f
a:
	Fn236(m, f)
	a = m.M
	o = 0
	Fn236(m, o)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == o {
		p = o
		goto b
	}
	X = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, X+37198, 503, X+2009)
	a = m.M
	p = o
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		p = U
		goto b
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	p = W
	goto b
l:
	Q = m.T0[z].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Q != 0 {
		Y = P
		q = Q
		Z = g
		aa = z
		goto g
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		h = g
		goto c
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn276(m, R, aD)
	a = m.M
	if aE == 0 {
		f = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	if O == 0 {
		f = l
		goto a
	}
	P = -1
	g = l
	z = O
	goto l
e:
	az = m.G11
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != az {
		goto t
	}
	if J <= e {
		h = c
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aA+e<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < 1073741824 {
		N = K
		x = v
		goto m
	}
	y = v
n:
	Y = e + 1
	q = y
	Z = c
	aa = 0
	goto g
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	if l2 == G {
		f = n
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		P = H
		g = n
		z = I
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = H
	u = ay
	c = n
	goto e
o:
	ap = m.G5
	if l2 == ap {
		goto u
	}
	t = 0
	if l2 == t {
		f = t
		goto a
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+38840)
	a = m.M
	f = t
	goto a
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = D + 98260
		at = m.G43
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, D+10711, j)
		a = m.M
		f = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = m.G11
	if k == aw {
		goto v
	}
	ax = m.G13
	if k != ax {
		goto w
	}
v:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		e = E
		u = k
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	e = E
	u = k
	c = d
	goto e
w:
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l != 0 {
		goto s
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	y = x
	goto n
t:
	if J <= e {
		h = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		y = w
		goto n
	}
	N = L
	x = w
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	B = ak
	goto j
r:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		B = A
		goto j
	}
	ai = ah
	aj = i
	ak = A
	goto i
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ad, c, ae, af, y, d, j, k, g, b, l, z, n, o, ag, A int32
	var B, ah, ai, C, D, aj, p, q, r, E, F, h, e, ak, G, al int32
	var s, H, I, J, t, K, am, L, N, an, O, ao, P, Q, u, R int32
	var ap, v, S, aq, f, ar, T, as, w, U, V, W, x, X, at, Y int32
	var Z, au, aa, av, ab, aw, ax, ac, ay, az, aA, aB, aC, aD, i int32
	_ = aB
	ad = m.G0
	c = ad - 16
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 == 0 {
		goto h
	}
	y = l2 + 4
	d = l5 << 2
	j = l2 + d
	k = 0
i:
	g = k << 2
	b = *(*int32)(unsafe.Add(a, uint32(l0+16+g)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto j
	}
	z = l
	n = y + d
	o = l4 + d
k:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if ag == b {
		goto l
	}
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		z = B
		n = n + A
		o = o + A
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = m.G33
	if ah != ai {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != -1 {
		p = l
		q = C
		goto n
	}
	D = m.Env.PyObject_Hash(m, b)
	a = m.M
	if D == -1 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	p = aj
	q = D
n:
	if p != 0 {
		goto o
	}
p:
	if l5 == 0 {
		goto f
	}
	v = l2
	S = d
q:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != ar {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != as {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = 2
	V = 7
	W = int32(uint32(w)>>(uint(U)%32)) & V
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W != int32(uint32(x)>>(uint(U)%32))&V {
		goto b
	}
	if w&32 == 0 {
		goto r
	}
	if w&64 != 0 {
		goto s
	}
	X = 28
t:
	Y = f + X
u:
	if x&32 == 0 {
		goto v
	}
	if x&64 != 0 {
		goto w
	}
	Z = 28
x:
	aa = b + Z
y:
	av = m.Env.Memcmp(m, Y, aa, W*T)
	a = m.M
	if av == 0 {
		goto z
	}
b:
	ab = S + -4
	if ab != 0 {
		v = v + 4
		S = ab
		goto q
	}
f:
	if l3 == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	ax = m.Env.PyDict_SetItem(m, l3, b, aw)
	a = m.M
	if ax != 0 {
		goto a
	}
c:
	ac = k + 1
	if ac != l6 {
		k = ac
		goto i
	}
	i = 0
d:
	m.G0 = c + 16
	return i
h:
	if l3 == 0 {
		goto A
	}
	aC = Fn591(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	i = aC
	goto d
a:
	i = -1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, ay+106975, c)
	a = m.M
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+ap<<2))) = u
	goto c
m:
	Q = Fn590(m, b, l2, j, c+12, l7)
	a = m.M
	if Q == 1 {
		goto g
	}
	if Q == -1 {
		goto a
	}
	goto f
o:
	F = p
	h = d
C:
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != ak {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != al {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = 2
	I = 7
	J = int32(uint32(s)>>(uint(H)%32)) & I
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J != int32(uint32(t)>>(uint(H)%32))&I {
		goto e
	}
	if s&32 == 0 {
		goto D
	}
	if s&64 != 0 {
		goto E
	}
	K = 28
F:
	L = e + K
G:
	if t&32 == 0 {
		goto H
	}
	if t&64 != 0 {
		goto I
	}
	N = 28
J:
	O = b + N
K:
	ao = m.Env.Memcmp(m, L, O, J*G)
	a = m.M
	if ao == 0 {
		goto L
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(y+h)))
	if P == 0 {
		goto p
	}
	F = P
	h = h + 4
	goto C
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
M:
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h >> 2
	goto g
D:
	am = *(*int32)(unsafe.Add(a, uint32(e)+28))
	L = am
	goto G
E:
	K = 20
	goto F
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = an
	goto K
I:
	N = 20
	goto J
r:
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Y = at
	goto u
s:
	X = 20
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = au
	goto y
w:
	Z = 20
	goto x
A:
	aD = Fn592(m, l0, l2, l4, l5, l6, l7)
	a = m.M
	i = aD
	goto d
}
func Fn635(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn636(m, l0, d, l1)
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
	aD = Fn636(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn643(m, p, ay, az, aA)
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
	as = Fn642(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn643(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn598(m, aB)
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
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn652(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn636(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn652(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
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
	y = Fn639(m, l0, b+4)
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
	i = Fn611(m, d, b+8|4, -2147483648)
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
func Fn799(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn814(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn796(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn814(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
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
	y = Fn799(m, l0, b+4)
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
	i = Fn772(m, d, b+8|4, -2147483648)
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
func Fn1346(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn1347(m, l0, d, l1)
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
	aD = Fn1347(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn1354(m, p, ay, az, aA)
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
	as = Fn1353(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1354(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1314(m, aB)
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
func Fn1350(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn1363(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1347(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn1363(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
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
	z = Fn1350(m, l0, b+4)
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
	j = Fn1326(m, d, b+8|4, -2147483648, i)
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
func Fn1929(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn1930(m, l0, d, l1)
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
	aD = Fn1930(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn1938(m, p, ay, az, aA)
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
	as = Fn1937(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn1938(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1893(m, aB)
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
func Fn1933(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn1947(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn1930(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn1947(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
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
	y = Fn1933(m, l0, b+4)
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
	i = Fn1906(m, d, b+8|4, -2147483648)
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
func Fn2086(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn2087(m, l0, d, l1)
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
	aD = Fn2087(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn2094(m, p, ay, az, aA)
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
	as = Fn2093(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2094(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2049(m, aB)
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
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn2103(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2087(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn2103(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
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
	y = Fn2090(m, l0, b+4)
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
	i = Fn2063(m, d, b+8|4, -2147483648)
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
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, K, b, L, l, n, q, N, O, d, g, P, Q, R, h, r int32
	var c, s, t, S, o, T, f, u, i, U, V, W, v, w, x, X int32
	var Y, Z, y, e, aa, ab, z, A, B, C, D, E, F, G, j, H int32
	var I, J, k int32
	var ac int64
	_, _ = R, W
	p = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == p {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 89616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107070
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+106450, b)
	a = m.M
a:
	J = m.G1
	Fn2071(m, J+89193, 430, J+2406)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		k = j
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	G = m.G1
	Fn2071(m, G+89193, 431, G+2406)
	a = m.M
	j = 0
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto j
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if z == 0 {
		goto b
	}
	j = z
	goto h
n:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto o
	}
	X = m.G20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, x, Y)
	a = m.M
	if Z == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	y = Fn2074(m, o)
	a = m.M
	if y == 0 {
		goto i
	}
	e = y
	goto e
p:
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
q:
	t = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, S, o, T)
	a = m.M
	if f == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	e = f
	goto e
f:
	if l2 != 1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto c
g:
	N = m.G1
	O = Fn2161(m, l3, l1+l2<<2, b+56, b+52, l2, l, N+89616)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O < 0 {
		goto p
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 89616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107070
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, g+106450, b+32)
	a = m.M
	goto a
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
}
func Fn2281(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn2282(m, l0, d, l1)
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
	aD = Fn2282(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn2289(m, p, ay, az, aA)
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
	as = Fn2288(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2289(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2243(m, aB)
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
func Fn2285(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn2298(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2282(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn2298(m *base.Module, l0 int32) int32 {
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
	z = Fn2285(m, l0, b+4)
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
	j = Fn2257(m, d, b+8|4, -2147483648, i)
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
func Fn2376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G25
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G25
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G26
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G14
	c = av
	goto d
f:
	au = m.G26
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G14
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G27
	if d != N {
		goto j
	}
	O = m.G26
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G26
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G27
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G26
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G33
	if d != X {
		goto r
	}
	Y = m.G26
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.G14
	ac = m.G26
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G25
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G26
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G42
	if d != ae {
		goto x
	}
	af = m.G26
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if C != ag {
		goto y
	}
	ah = Fn2377(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G26
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn2379(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn2378(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G42
	if D != ao {
		goto c
	}
	ap = Fn2380(m, l0, l1)
	a = m.M
	return ap
}
func Fn2472(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn2488(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2469(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn2488(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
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
	y = Fn2472(m, l0, b+4)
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
	i = Fn2476(m, d, b+8|4, -2147483648)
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
func Fn2610(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn2625(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2607(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn2625(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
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
	y = Fn2610(m, l0, b+4)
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
	i = Fn2583(m, d, b+8|4, -2147483648)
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
func Fn2767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, L, b, N, o, p, t, q, O, P, e, h, Q, R, S, i int32
	var u, d, T, v, U, w, V, j, W, X, Y, x, y, Z, c, z int32
	var A, aa, ab, f, B, r, C, D, E, k, l, F, G, H, g, I int32
	var J, K, n int32
	var ac int64
	_, _ = S, Y
	s = 0
	L = m.G0
	b = L - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	N = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == s {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 21196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107070
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+106450, b)
	a = m.M
a:
	K = m.G1
	Fn2591(m, K+21174, 530, K+2886)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483647), A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto e
	}
	r = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		D = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto e
	}
	D = C
m:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if f == 0 {
		goto b
	}
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto n
	}
	if 1073741823 < l {
		g = k
		goto f
	}
	F = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = k
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		n = g
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto d
o:
	Z = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = Z
	goto i
p:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	T = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if w == 0 {
		goto o
	}
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = V
	goto i
g:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	d = i
	goto c
h:
	q = 0
	O = m.G1
	P = Fn2694(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, O+21196, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P < q {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 21196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107070
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, h+106450, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
b:
	H = m.G1
	Fn2591(m, H+21174, 535, H+2886)
	a = m.M
	g = 0
	goto f
n:
	if 1073741823 < l {
		goto b
	}
	G = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2940(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn2941(m, l0, d, l1)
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
	aD = Fn2941(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn2948(m, p, ay, az, aA)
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
	as = Fn2947(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn2948(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2905(m, aB)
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
func Fn2944(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn2957(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn2941(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn2957(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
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
	y = Fn2944(m, l0, b+4)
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
	i = Fn2918(m, d, b+8|4, -2147483648)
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
func Fn3076(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn3077(m, l0, d, l1)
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
	aD = Fn3077(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn3084(m, p, ay, az, aA)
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
	as = Fn3083(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3084(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3045(m, aB)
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
func Fn3080(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn3093(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3077(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn3093(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if s == t {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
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
	y = Fn3080(m, l0, b+4)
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
	i = Fn3059(m, d, b+8|4, -2147483648)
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
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn3414(m, l0, d, l1)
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
	aD = Fn3414(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn3421(m, p, ay, az, aA)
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
	as = Fn3420(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3421(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3378(m, aB)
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
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, o, p, t, S, T, d, k, U, V, W, l, u int32
	var c, v, X, q, Y, i, w, n, Z, aa, ab, x, y, z, ac, ad int32
	var ae, A, B, e, C, D, E, F, G, H, r, I, J, K, L, af int32
	var ag, ah, ai, j, N, f, g, O, P, h int32
	var aj int64
	_, _ = W, ab
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	R = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == s {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, n+106450, b)
	a = m.M
a:
	B = m.G1
	Fn3396(m, B+73886, 80, B+2957)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		h = f
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+84))
	ah = m.G26
	ai = m.G14
	if ag&402653184 != 0 {
		goto m
	}
	j = ah
n:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = j
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	f = j
	g = c
	goto c
h:
	Fn3378(m, I)
	a = m.M
	J = m.G1
	Fn3396(m, J+73886, 81, J+2957)
	a = m.M
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		f = K
		g = L
		goto c
	}
	h = K
	goto b
d:
	C = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	if C == -1 {
		I = e
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if C != 0 {
		goto l
	}
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		r = F
		goto o
	}
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	r = H
o:
	if c != 0 {
		f = r
		g = c
		goto c
	}
	h = r
	goto b
p:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto q
	}
	ac = m.G20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_GivenExceptionMatches(m, z, ad)
	a = m.M
	if ae == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	A = Fn3399(m, q)
	a = m.M
	if A != 0 {
		e = A
		goto d
	}
r:
	I = 0
	goto h
s:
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
e:
	v = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, X, q, Y)
	a = m.M
	if i == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	e = i
	goto d
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	S = m.G1
	T = Fn3498(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+73909)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto s
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+106450, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
m:
	j = ai
	goto n
}
func Fn3569(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn3570(m, l0, d, l1)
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
	aD = Fn3570(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn3577(m, p, ay, az, aA)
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
	as = Fn3576(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn3577(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3529(m, aB)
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
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn3586(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn3570(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn3586(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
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
	z = Fn3573(m, l0, b+4)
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
	j = Fn3548(m, d, b+8|4, -2147483648, i)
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
func Fn4514(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn4515(m, l0, d, l1)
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
	aD = Fn4515(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn4522(m, p, ay, az, aA)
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
	as = Fn4521(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn4522(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4479(m, aB)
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
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	ac = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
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
	P = Fn4926(m, l3, l1+l2<<2, b+64, b+96, r, o, O+51932)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 51932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, s+96562, b+48)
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
	Fn4659(m, J+51905, 512, J+1823)
	a = m.M
	l = 0
f:
	m.G0 = b + 112
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 51932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 29262
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, h+106450, b+16)
	a = m.M
	goto a
n:
	q = Fn4986(m, c, d, e, f)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51932
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, p+96562, b)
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
func Fn5443(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+2957 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+950932+p<<2+352))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn5625(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn5626(m, l0, d, l1)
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
	aD = Fn5626(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn5633(m, p, ay, az, aA)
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
	as = Fn5632(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5633(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5583(m, aB)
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
func Fn5629(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn5641(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn5626(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn5641(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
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
	z = Fn5629(m, l0, b+4)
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
	j = Fn5607(m, d, b+8|4, -2147483648, i)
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
func Fn5735(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn5736(m, l0, d, l1)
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
	aD = Fn5736(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn5743(m, p, ay, az, aA)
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
	as = Fn5742(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn5743(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5701(m, aB)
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
func Fn6236(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, O, e, P, p, Q, q, j, R, S, k, r, T, U, V int32
	var W, c, s, t, X, u, v, Y, w, Z, x, f, aa, ab, y, ac int32
	var ad, z, ae, d, af, A, B, ag, C, ah, D, g, ai, aj, E, F int32
	var ak, al, am, an, l, G, ao, ap, aq, ar, H, h, as, I, n, at int32
	var au, J, av, aw, ax, ay, i, az, K, aA, aB, L, N int32
	b = m.Env.PyTuple_New(m, int32(16))
	a = m.M
	if b == 0 {
		goto a
	}
	o = 1073741824
	O = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	if e < o {
		goto e
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	j = e
b:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		c = j
		s = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = U
	s = W
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = 1073741824
	if c < t {
		goto g
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	v = c
h:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	f = v
c:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = m.G26
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y {
		goto i
	}
	ac = m.G26
	*(*int32)(unsafe.Add(a, uint32(ac))) = y + 1
i:
	ad = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	z = 1073741824
	ae = m.G14
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d < z {
		goto j
	}
	af = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	B = d
k:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	g = B
d:
	ai = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if 1073741823 < f {
		F = f
		goto l
	}
	aj = m.G5
	E = f + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	F = E
l:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if 1073741823 < g {
		goto m
	}
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(al))) = g + 1
m:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		H = l
		h = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = ar
	h = ap
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if 1073741823 < h {
		n = h
		goto o
	}
	as = m.G5
	I = h + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = I
	n = I
o:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = m.G14
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < J {
		goto p
	}
	av = m.G14
	*(*int32)(unsafe.Add(a, uint32(av))) = J + 1
p:
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	if 1073741823 < n {
		goto q
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = n + 1
q:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	az = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < K {
		goto r
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = K + 1
r:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aB
	return i
a:
	Fn6160(m, b)
	a = m.M
	L = 0
	Fn6160(m, L)
	a = m.M
	N = m.G1
	Fn6255(m, N+87830, 435, N+2714)
	a = m.M
	return L
e:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e == 1073741823 {
		j = o
		goto b
	}
	Q = m.G5
	q = e + 2
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	j = q
	goto b
s:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 2
	if 1073741821 < c {
		f = 1073741824
		goto c
	}
	Z = m.G5
	x = c + 3
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	f = x
	goto c
g:
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 1
	if c != 1073741823 {
		goto s
	}
	v = t
	goto h
t:
	C = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = d + 2
	if 1073741821 < d {
		g = 1073741824
		goto d
	}
	ah = m.G14
	D = d + 3
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	g = D
	goto d
j:
	A = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
	if d != 1073741823 {
		goto t
	}
	B = z
	goto k
}
func Fn6591(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+3484 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[42]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+958836+p<<2)+uint32(_consts[43]))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn6754(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, l, C, n, o, b, D, E, p, q, r, s, c, i, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var j int64
	_ = D
	k = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	if l < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 28 {
		goto c
	}
	n = m.G1
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = o
	b = *(*int32)(unsafe.Add(a, uint32(n+958836+o<<2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	D = m.Env.PyObject_Init(m, b, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
f:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	h = Fn6695(m, G, F+3522, H, c, I, J, K)
	a = m.M
	if h == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		A = c
		B = h
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
b:
	w = m.G1
	Fn6255(m, w+52473, 751, w+2714)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = e
	B = z
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	p = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if p != 0 {
		c = p
		goto e
	}
	q = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		e = q
		goto b
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = r + 1
	e = s
	goto b
}
func Fn7717(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn7718(m, l0, d, l1)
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
	aD = Fn7718(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn7725(m, p, ay, az, aA)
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
	as = Fn7724(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn7725(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7687(m, aB)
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
func Fn7721(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn7734(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn7718(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn7734(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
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
	z = Fn7721(m, l0, b+4)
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
	j = Fn7697(m, d, b+8|4, -2147483648, i)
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
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, ai, c, u, aj, v, q, w, ak, x, y, r, z, A, B, g int32
	var C, D, o, al, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, am, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, b, an, k, ad, ae, f, af, ag, l, n int32
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[54])))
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
func Fn8034(m *base.Module) int32 {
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
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	p = Fn8043(m, b+28, b+32, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = p
	if p == 0 {
		goto a
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	q = Fn8043(m, b+24, b+32, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	r = Fn8043(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = r
	if r == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	s = Fn8043(m, b+16, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	t = Fn8043(m, b+12, b+32, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	u = Fn8043(m, b+8, b+32, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	aA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aA, int64(32))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	v = Fn8043(m, b+4, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))) = v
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
func Fn8221(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+4636 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 72 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[103]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+977188+p<<2+2140))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn8277(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+4658 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+977188+p<<2+2536))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn8421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, T, b, j, U, V, q, W, X, Y, r, Z, k, aa, f, s int32
	var t, ab, ac, ad, u, v, c, ae, af, ag, ah, l, n, w, x, y int32
	var z, e, g, A, B, ai, aj, ak, C, h, D, E, F, G, H, I int32
	var J, K, i, L, N, O, al, am, an, o, P, Q, d, ao, R, ap int32
	var S int32
	_ = an
	p = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch U {
	case 0:
		goto k
	case 1:
		goto l
	default:
		S = p
	}
m:
	m.G0 = b + 32
	return S
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = ap
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8171(m, l0)
	a = m.M
	goto f
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ao == 0 {
		goto b
	}
	R = m.G1
	Fn8354(m)
	a = m.M
	Fn8160(m, R+43099, d, R+1010)
	a = m.M
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G32
	if ag == ah {
		goto o
	}
	e = 0
	g = c
	A = b + 20
	B = -2147483646
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	C = 0
	h = Fn8153(m, g, A, B, C)
	a = m.M
	if e == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	H = 392
	if h == 0 {
		d = H
		goto a
	}
	I = Fn8353(m, l0, h, b+28)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if I == 1 {
		goto q
	}
	if I != 0 {
		d = H
		goto a
	}
	goto b
l:
	if l2 != 0 {
		goto r
	}
	d = 392
	goto a
k:
	V = m.G5
	if l2 == V {
		goto s
	}
	q = 391
	if l2 == 0 {
		d = q
		goto a
	}
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+68036)
	a = m.M
	d = q
	goto a
s:
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, Z, k, aa)
	a = m.M
	if f == 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	c = f
	goto c
t:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto i
	}
	ab = m.G20
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_GivenExceptionMatches(m, t, ac)
	a = m.M
	if ad != 0 {
		goto u
	}
	d = 392
	goto a
i:
	u = Fn8163(m, k)
	a = m.M
	if u != 0 {
		c = u
		goto c
	}
	d = 392
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
r:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
n:
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 50401
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, O+67446, b)
	a = m.M
	o = 392
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		d = o
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto a
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto j
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	e = n
	g = l
	A = b + 16
	B = 3
	goto p
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn8454(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn8455(m, l0, d, l1)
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
	aD = Fn8455(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn8462(m, p, ay, az, aA)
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
	as = Fn8461(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8462(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8428(m, aB)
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
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn8595(m, l0, d, l1)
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
	aD = Fn8595(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn8601(m, p, ay, az, aA)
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
	as = Fn8586(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8601(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8550(m, aB)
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
func Fn8793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G25
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G25
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G26
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G14
	c = av
	goto d
f:
	au = m.G26
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G14
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G27
	if d != N {
		goto j
	}
	O = m.G26
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G26
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G27
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G26
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G33
	if d != X {
		goto r
	}
	Y = m.G26
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.G14
	ac = m.G26
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G25
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G26
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G42
	if d != ae {
		goto x
	}
	af = m.G26
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if C != ag {
		goto y
	}
	ah = Fn8794(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G26
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn8796(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn8795(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G42
	if D != ao {
		goto c
	}
	ap = Fn8797(m, l0, l1)
	a = m.M
	return ap
}
func Fn8806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, k, r, L, s, b, N, O, P, Q, R, h int32
	var t, u, S, v, T, i, l, w, x, y, z, A, f, B, n, o int32
	var p, U, V, C, D, W, X, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var ag, ah, F, ai, aj, ak, al, c, am, an, ao, ap, aq, j, G, H int32
	var d, ar, as int32
	var at, au, g float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G25
	if e != I {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = m.G25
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
	S = m.G27
	if e != S {
		goto j
	}
	if l0 == l1 {
		d = 1
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G27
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
	K = m.G27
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
	N = m.G26
	if b == N {
		goto d
	}
	O = m.G14
	if b == O {
		goto d
	}
	P = m.G5
	if b != P {
		goto t
	}
d:
	Q = m.G26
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
	Y = m.G33
	if e != Y {
		goto v
	}
	if l0 != l1 {
		goto w
	}
	return 1
k:
	W = m.G25
	if v != W {
		goto c
	}
	X = Fn8703(m, l0, l1)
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
	ac = m.G42
	if e != ac {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ab != 0)
x:
	ah = m.G38
	if e != ah {
		goto c
	}
	if l0 != l1 {
		goto z
	}
	return 1
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G42
	if E == ad {
		ae = Fn8807(m, l0, l1)
		a = m.M
		return ae
	}
	af = m.G38
	if E != af {
		goto c
	}
	ag = Fn8808(m, l0, l1)
	a = m.M
	return ag
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G38
	if F == ai {
		aj = Fn8809(m, l0, l1)
		a = m.M
		return aj
	}
	ak = m.G42
	if F != ak {
		goto c
	}
	al = Fn8810(m, l0, l1)
	a = m.M
	return al
i:
	am = m.G26
	if c == am {
		goto e
	}
	an = m.G14
	if c == an {
		goto e
	}
	ao = m.G5
	if c != ao {
		goto A
	}
e:
	ap = m.G26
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
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn8873(m, l0, d, l1)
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
	aD = Fn8873(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn8864(m, p, ay, az, aA)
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
	as = Fn8879(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn8864(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8814(m, aB)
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
func Fn9031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G25
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G25
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G26
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G14
	c = av
	goto d
f:
	au = m.G26
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G14
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G27
	if d != N {
		goto j
	}
	O = m.G26
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G26
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G27
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G26
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G33
	if d != X {
		goto r
	}
	Y = m.G26
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.G14
	ac = m.G26
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G25
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G26
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G42
	if d != ae {
		goto x
	}
	af = m.G26
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if C != ag {
		goto y
	}
	ah = Fn9032(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G26
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn9034(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn9033(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G42
	if D != ao {
		goto c
	}
	ap = Fn9035(m, l0, l1)
	a = m.M
	return ap
}
func Fn9243(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+5239 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 76 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+985924+p<<2+1520))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn9304(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+5261 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 72 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[108]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+985924+p<<2+1916))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn9724(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn9725(m, l0, d, l1)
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
	aD = Fn9725(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn9732(m, p, ay, az, aA)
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
	as = Fn9731(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn9732(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9681(m, aB)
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
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, b, J, l, n, p, K, L, e, g, N, O, P, h, q int32
	var c, r, s, Q, R, d, t, u, v, i, S, T, U, w, x, y int32
	var z, V, W, j, A, B, C, D, E, f, F, G, H, k int32
	var X int64
	_, _ = P, U
	o = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107070
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+106450, b)
	a = m.M
a:
	H = m.G1
	Fn9695(m, H+8532, 203, H+3039)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		k = f
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
l:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if j != 0 {
		goto m
	}
	C = m.G1
	Fn9695(m, C+8532, 211, C+3039)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		f = j
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto b
n:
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
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d != 0 {
		goto k
	}
	v = m.G1
	Fn9695(m, v+8532, 210, v+3039)
	a = m.M
	f = 0
	goto b
e:
	if l2 != 1 {
		goto j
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
f:
	K = m.G1
	L = Fn9797(m, l3, l1+l2<<2, b+56, b+52, l2, l, K+8542)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107070
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, g+106450, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, b, J, l, n, p, K, L, e, g, N, O, P, h, q int32
	var c, r, s, Q, R, d, t, u, v, i, S, T, U, w, x, y int32
	var z, V, W, j, A, B, C, D, E, f, F, G, H, k int32
	var X int64
	_, _ = P, U
	o = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8490
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107070
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+106450, b)
	a = m.M
a:
	H = m.G1
	Fn9695(m, H+8480, 213, H+3039)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		k = f
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
l:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if j != 0 {
		goto m
	}
	C = m.G1
	Fn9695(m, C+8480, 217, C+3039)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		f = j
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto b
n:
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
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d != 0 {
		goto k
	}
	v = m.G1
	Fn9695(m, v+8480, 216, v+3039)
	a = m.M
	f = 0
	goto b
e:
	if l2 != 1 {
		goto j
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
f:
	K = m.G1
	L = Fn9797(m, l3, l1+l2<<2, b+56, b+52, l2, l, K+8490)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 8490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107070
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, g+106450, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn9922(m *base.Module) int32 {
	a := m.M
	var D, b, p, c, d, E, F, G, H, I, J, K, L, N, q, f int32
	var O, P, Q, R, S, r, g, T, U, V, W, X, s, h, Y, Z int32
	var aa, ab, ac, t, i, ad, ae, af, ag, ah, u, j, ai, aj, ak, al int32
	var am, v, e, an, ao, ap, aq, ar, as, at, au, w, k, av, aw, ax int32
	var ay, az, x, y, z, n, A, o, B, C, l int32
	D = m.G0
	b = D - 64
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		l = p
		goto b
	}
	d = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	q = Fn9933(m, b+28, b+32, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	r = Fn9933(m, b+24, b+32, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	s = Fn9933(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	t = Fn9933(m, b+16, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	u = Fn9933(m, b+12, b+32, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	v = Fn9933(m, b+8, b+32, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	w = Fn9933(m, b+4, b+32, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	x = Fn9933(m, b, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 64
	return l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
func Fn10044(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn10045(m, l0, d, l1)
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
	aD = Fn10045(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn10036(m, p, ay, az, aA)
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
	as = Fn10051(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10036(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9990(m, aB)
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
func Fn10048(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn10059(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn10045(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn10059(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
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
	z = Fn10048(m, l0, b+4)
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
	j = Fn10007(m, d, b+8|4, -2147483648, i)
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
func Fn10320(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn10321(m, l0, d, l1)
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
	aD = Fn10321(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn10327(m, p, ay, az, aA)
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
	as = Fn10298(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10327(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10278(m, aB)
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
func Fn10425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G25
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G25
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G26
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G14
	c = av
	goto d
f:
	au = m.G26
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G14
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G27
	if d != N {
		goto j
	}
	O = m.G26
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G26
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G27
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G26
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G33
	if d != X {
		goto r
	}
	Y = m.G26
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.G14
	ac = m.G26
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G25
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G26
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G42
	if d != ae {
		goto x
	}
	af = m.G26
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if C != ag {
		goto y
	}
	ah = Fn10426(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G26
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn10428(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn10427(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G42
	if D != ao {
		goto c
	}
	ap = Fn10429(m, l0, l1)
	a = m.M
	return ap
}
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn10751(m, l0, d, l1)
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
	aD = Fn10751(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn10759(m, p, ay, az, aA)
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
	as = Fn10758(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn10759(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10692(m, aB)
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
func Fn10754(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+57949)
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
	af = Fn10768(m, e)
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
	ag = m.G35
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn10751(m, l0, F, l1)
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
	m.Env.PyErr_SetString(m, ax, av+11586)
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
	aj = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G15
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
	ao = m.G23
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
	ap = m.G23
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
	aq = m.G23
	c = base.B2i32(d == aq)
	goto a
}
func Fn10768(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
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
	z = Fn10754(m, l0, b+4)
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
	j = Fn10727(m, d, b+8|4, -2147483648, i)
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
func Fn10954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, N, b, O, s, t, x, u, P, Q, d, i, R, S, T, j int32
	var y, c, U, z, V, A, W, k, X, Y, Z, B, C, aa, l, e int32
	var ab, D, ac, E, ad, ae, f, v, af, F, ag, G, ah, ai, n, g int32
	var o, p, H, I, q, r, J, K, L, h int32
	var aj int64
	_, _ = T, Z
	w = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	O = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 3977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107070
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+106450, b)
	a = m.M
a:
	L = m.G1
	Fn10735(m, L+3947, 295, L+3421)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	e = 0
	if l == e {
		o = e
		p = e
		goto c
	}
	ab = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if E == 0 {
		goto j
	}
	ad = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	f = ad
k:
	v = 0
	if f == v {
		o = v
		p = v
		goto c
	}
	af = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[154])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if G == 0 {
		goto l
	}
	ah = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	n = ah
m:
	if n != 0 {
		goto n
	}
	o = f
	p = 0
c:
	Fn10692(m, l)
	a = m.M
	Fn10692(m, o)
	a = m.M
	Fn10692(m, p)
	a = m.M
	H = m.G1
	Fn10735(m, H+3947, 296, H+3421)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		h = e
		goto b
	}
	q = I
	r = e
o:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		h = r
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto b
p:
	aa = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	l = aa
	goto g
q:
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
	U = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[152])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if A == 0 {
		goto p
	}
	W = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	l = W
	goto g
e:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto d
f:
	u = 0
	P = m.G1
	Q = Fn10924(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, P+3977, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < u {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 3977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107070
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+106450, b+32)
	a = m.M
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	q = c
	r = g
	goto o
j:
	ae = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	f = ae
	goto k
l:
	ai = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	n = ai
	goto m
n:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto t
	}
	o = f
	p = n
	goto c
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, g, b, ag, ah, r, ai, aj, ak, e, A, al, am, an, j, ao int32
	var ap, B, C, k, l, D, E, F, aq, f, s, c, ar, G, as, t int32
	var H, u, I, J, v, w, at, K, L, h, x, N, O, au, av, aw int32
	var i, P, Q, R, S, T, U, y, V, W, n, X, Y, ax, ay, az int32
	var aA, aB, Z, aC, aD, aa, ab, o, ac, ad, d, p, aE, ae, q, z int32
	_ = an
	af = m.G0
	g = af - 16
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
	m.G0 = g + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10746(m, l0)
	a = m.M
	z = q
	goto g
a:
	Fn10692(m, d)
	a = m.M
	p = 0
	Fn10692(m, p)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == p {
		q = p
		goto b
	}
	ae = m.G1
	Fn10936(m)
	a = m.M
	Fn10735(m, ae+37198, 517, ae+3421)
	a = m.M
	q = p
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if n == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[155])))
	aA = m.Env.PyObject_GetOptionalAttr(m, ay, az, g+12)
	a = m.M
	if aA != 0 {
		goto o
	}
	aB = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Z {
		goto p
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = Z + 1
p:
	aD = m.G5
	ab = aD
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = ab
	goto g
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
		q = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	q = T
	goto b
j:
	N = m.T0[x].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N != 0 {
		U = L
		y = h
		V = x
		W = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		i = h
		goto c
	}
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = Fn10758(m, O, av)
	a = m.M
	if aw == 0 {
		d = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto c
r:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if K == 0 {
		d = k
		goto a
	}
	L = -1
	h = k
	x = K
	goto j
f:
	ar = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ar {
		goto s
	}
	if G <= f {
		i = c
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(as+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto k
	}
	w = t
l:
	U = f + 1
	y = c
	V = 0
	W = w
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if l2 == D {
		d = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		L = E
		h = l
		x = F
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	s = aq
	c = l
	goto f
m:
	ah = m.G5
	if l2 == ah {
		goto t
	}
	r = 0
	if l2 == r {
		d = r
		goto a
	}
	ai = m.G1
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+38840)
	a = m.M
	d = r
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = A + 98260
		al = m.G43
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+10711, g)
		a = m.M
		d = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = m.G11
	if j == ao {
		goto u
	}
	ap = m.G13
	if j != ap {
		goto v
	}
u:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = B
		s = j
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = B
	s = j
	c = e
	goto f
v:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto r
	}
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto l
s:
	if G <= f {
		i = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto l
	}
	J = I
	v = u
	goto k
o:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aa == 0 {
		d = y
		goto a
	}
	ab = aa
	goto q
}
func Fn11068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, f, v, o, aa, ab, ac, g, q, ad, ae, af, ag, r, h, s int32
	var t, w, ah, ai, aj, x, y, z, A, B, k, C, ak, u, al, n int32
	var D, E, am, an, ao, F, e, ap, G, aq, H, ar, as, b, I, J int32
	var c, at, K, au, L, av, aw, N, ax, ay, az, aA, O, p, P, Q int32
	var R, S, T, i, j, U, l, V, W, X, Y, d int32
	_ = ac
	Z = m.G0
	f = Z - 32
	m.G0 = f
	if l2 < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 20743
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o + 29262
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+106450, f)
	a = m.M
	d = v
a:
	m.G0 = f + 32
	return d
l:
	if l3 == 0 {
		goto e
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < g {
		d = g
		goto a
	}
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		r = q
		goto m
	}
	af = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if af == 0 {
		d = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = ag
m:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = g
		goto a
	}
	if r < 1 {
		k = h
		goto c
	}
	s = l1 + l2<<2
	t = l3 + 16
	w = r
n:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = m.Env.PyDict_SetItem(m, h, ah, ai)
	a = m.M
	if aj <= -1 {
		goto o
	}
	x = 4
	y = w + -1
	if y == 0 {
		k = h
		goto c
	}
	s = s + x
	t = t + x
	w = y
	goto n
f:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = X
	goto a
c:
	C = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if n == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		e = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	e = n
g:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto q
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	b = ar
r:
	if b != 0 {
		goto s
	}
	i = e
	j = 0
b:
	Fn10692(m, i)
	a = m.M
	Fn10692(m, j)
	a = m.M
	U = m.G1
	Fn10735(m, U+20724, 1081, U+3421)
	a = m.M
	l = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		d = l
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		d = l
		goto a
	}
	X = l
	Y = k
	goto f
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		k = B
		goto c
	}
	d = 0
	goto a
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = g
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A == 0 {
		X = g
		Y = h
		goto f
	}
	d = g
	goto a
h:
	T = 0
	i = T
	j = T
	goto b
p:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto t
	}
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, E, an)
	a = m.M
	if ao == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	F = Fn10742(m, u)
	a = m.M
	if F == 0 {
		goto h
	}
	e = F
	goto g
q:
	as = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	b = as
	goto r
s:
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
	c = m.Env.PyDict_Copy(m, k)
	a = m.M
	if c == 0 {
		i = 0
		j = b
		goto b
	}
	at = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[159])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if L == 0 {
		goto u
	}
	av = m.G1
	aw = m.Env.Py_EnterRecursiveCall(m, av+14230)
	a = m.M
	if aw != 0 {
		i = c
		j = b
		goto b
	}
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, K, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		p = N
		goto j
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		i = c
		j = b
		goto b
	}
	ay = m.G1
	az = m.G24
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+53042)
	a = m.M
	i = c
	j = b
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		l = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		l = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = p
	goto d
u:
	O = m.Env.PyObject_Call(m, b, K, c)
	a = m.M
	if O == 0 {
		i = c
		j = b
		goto b
	}
	p = O
	goto j
}
func Fn11807(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G15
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
	z = Fn11808(m, l0, d, l1)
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
	aD = Fn11808(m, l0, 0, l1)
	a = m.M
	r = aD
	goto f
j:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	av = m.G15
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
	Fn11816(m, p, ay, az, aA)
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
	as = Fn11815(m, e, h)
	a = m.M
	if as != 0 {
		goto j
	}
	Fn11816(m, p, e, c, f)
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
	au = m.G23
	l = base.B2i32(h == au)
	goto c
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11751(m, aB)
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
func Fn12080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G25
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G25
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G26
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G14
	c = av
	goto d
f:
	au = m.G26
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G14
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G27
	if d != N {
		goto j
	}
	O = m.G26
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G27
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G26
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G27
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G26
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G33
	if d != X {
		goto r
	}
	Y = m.G26
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G33
	if Z != aa {
		goto c
	}
	ab = m.G14
	ac = m.G26
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G25
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G26
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G42
	if d != ae {
		goto x
	}
	af = m.G26
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if C != ag {
		goto y
	}
	ah = Fn12081(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G26
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn12083(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn12082(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G42
	if D != ao {
		goto c
	}
	ap = Fn12084(m, l0, l1)
	a = m.M
	return ap
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, L, b, N, s, t, w, O, P, d, i, Q, R, S, j, x int32
	var c, T, y, U, z, V, k, W, X, Y, A, B, Z, l, e, aa int32
	var C, ab, D, ac, ad, f, u, ae, E, af, F, ag, ah, n, g, o int32
	var p, G, H, q, r, I, J, K, h int32
	var ai int64
	_, _ = S, Y
	v = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	N = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	if l3 == v {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 3652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107070
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+106450, b)
	a = m.M
a:
	K = m.G1
	Fn11792(m, K+3629, 911, K+1278)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	e = 0
	if l == e {
		o = e
		p = e
		goto c
	}
	aa = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[162])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if D == 0 {
		goto j
	}
	ac = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ac
k:
	u = 0
	if f == u {
		o = u
		p = u
		goto c
	}
	ae = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if F == 0 {
		goto l
	}
	ag = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	n = ag
m:
	if n != 0 {
		goto n
	}
	o = f
	p = 0
c:
	Fn11751(m, l)
	a = m.M
	Fn11751(m, o)
	a = m.M
	Fn11751(m, p)
	a = m.M
	G = m.G1
	Fn11792(m, G+3629, 919, G+1278)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		h = e
		goto b
	}
	q = H
	r = e
o:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		h = r
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto b
p:
	Z = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	l = Z
	goto g
q:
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
d:
	T = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if z == 0 {
		goto p
	}
	V = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	l = V
	goto g
e:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto d
f:
	O = m.G1
	P = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, O+3652)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P < 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 3652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107070
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+106450, b+32)
	a = m.M
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	q = c
	r = g
	goto o
j:
	ad = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = ad
	goto k
l:
	ah = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	n = ah
	goto m
n:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto t
	}
	o = f
	p = n
	goto c
}
func Fn12480(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+7114 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[164])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[164]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+1030756+p<<2+472))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
